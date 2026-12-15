// Package storage owns the encrypted snapshot and the lifetime of workspace locks.
package storage

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/crypto/argon2"
	"tunvexa/internal/domain"
)

const (
	magic    = "Tunvexa\x01"
	filename = "profiles.vault"
	maxVault = 32 << 20
)

var (
	ErrPrivate = domain.Fail(domain.Permission, "Private storage required. Use an owned directory (0700) and regular files (0600) without symlinks.")
	errUnlock  = domain.Fail(domain.Permission, "Cannot unlock the vault. Check the passphrase and file integrity.")
	errWrite   = domain.Fail(domain.Policy, "Cannot commit the encrypted snapshot. Check disk space and permissions.")
)

// ReadPrivate refuses links, shared files, pipes and ambiguous filesystem permissions.
func ReadPrivate(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || !private(info) {
		return nil, ErrPrivate
	}
	f, err := os.OpenFile(path, os.O_RDONLY|safeOpen, 0)
	if err != nil {
		return nil, ErrPrivate
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) || !private(opened) {
		return nil, ErrPrivate
	}
	return read(f, limit)
}

func read(r io.Reader, limit int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || int64(len(b)) > limit {
		return nil, domain.Fail(domain.Invalid, "Cannot read input within the size limit.")
	}
	return b, nil
}

type Lock struct {
	root *os.Root
	file *os.File
}

func (l *Lock) Close() { l.file.Close(); l.root.Close() }

// os.Root resolves symlinks within the root. Reject even an internal alias.
func openPrivate(root *os.Root, name string, flags int) (*os.File, error) {
	info, err := root.Lstat(name)
	if err == nil && (!info.Mode().IsRegular() || !private(info)) {
		return nil, ErrPrivate
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, ErrPrivate
	}
	if info == nil && flags&os.O_CREATE != 0 {
		flags |= os.O_EXCL
	}
	f, err := root.OpenFile(name, flags|safeOpen, 0600)
	if err != nil {
		return nil, err
	}
	now, err := f.Stat()
	if err != nil || !now.Mode().IsRegular() || !private(now) || (info != nil && !os.SameFile(info, now)) {
		f.Close()
		return nil, ErrPrivate
	}
	return f, nil
}

func Acquire(path string, session bool) (*Lock, error) {
	if session {
		return acquire(path, "session.lock")
	}
	return acquire(path, "vault.lock")
}
func acquire(path, name string) (*Lock, error) {
	if path == "" || !filepath.IsAbs(path) {
		return nil, ErrPrivate
	}
	// Inspect the existing prefix before creating children. MkdirAll alone
	// would follow an existing symlink and modify an unrelated directory.
	prefix := filepath.Clean(path)
	for {
		_, err := os.Lstat(prefix)
		if err == nil {
			break
		}
		if !errors.Is(err, os.ErrNotExist) || prefix == filepath.Dir(prefix) {
			return nil, ErrPrivate
		}
		prefix = filepath.Dir(prefix)
	}
	canonical, err := filepath.EvalSymlinks(prefix)
	if err != nil || canonical != prefix {
		return nil, ErrPrivate
	}
	if err := os.MkdirAll(filepath.Clean(path), 0700); err != nil {
		return nil, ErrPrivate
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != filepath.Clean(path) {
		return nil, ErrPrivate
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, ErrPrivate
	}
	info, err := root.Stat(".")
	if err != nil || !private(info) {
		root.Close()
		return nil, ErrPrivate
	}
	f, err := openPrivate(root, name, os.O_CREATE|os.O_RDWR)
	if err != nil {
		root.Close()
		return nil, ErrPrivate
	}
	l := &Lock{root, f}
	if lock(f) != nil {
		l.Close()
		return nil, domain.Fail(domain.Policy, "Workspace is busy. Retry after the current operation finishes.")
	}
	return l, nil
}

func derive(pass, salt []byte) cipher.AEAD {
	key := argon2.IDKey(pass, salt, 3, 64*1024, 4, 32)
	defer clear(key)
	block, _ := aes.NewCipher(key)
	aead, _ := cipher.NewGCM(block)
	return aead
}
func seal(pass, plain []byte) []byte {
	header := make([]byte, len(magic)+16)
	copy(header, magic)
	salt := header[len(magic):]
	rand.Read(salt)
	aead := derive(pass, salt)
	nonce := make([]byte, aead.NonceSize())
	rand.Read(nonce)
	return aead.Seal(append(header, nonce...), nonce, plain, header)
}
func unseal(pass, data []byte) ([]byte, error) {
	n := len(magic) + 16
	if len(data) < n+12+16 || !bytes.HasPrefix(data, []byte(magic)) {
		return nil, errUnlock
	}
	aead := derive(pass, data[len(magic):n])
	i := n + aead.NonceSize()
	plain, err := aead.Open(nil, data[n:i], data[i:], data[:n])
	if err != nil {
		return nil, errUnlock
	}
	return plain, nil
}

// WithVault serializes mutations. A nil replacement leaves the original bytes intact.
func WithVault(dir string, pass []byte, fn func([]byte) ([]byte, error)) error {
	if len(pass) < 12 || len(pass) > 4096 {
		return domain.Fail(domain.Permission, "Provide a vault passphrase of 12 to 4096 bytes on a terminal or with --passphrase-file.")
	}
	l, err := Acquire(dir, false)
	if err != nil {
		return err
	}
	defer l.Close()
	var plain []byte
	f, err := openPrivate(l.root, filename, os.O_RDONLY)
	if err == nil {
		defer f.Close()
		data, e := read(f, maxVault)
		if e != nil {
			return e
		}
		plain, e = unseal(pass, data)
		if e != nil {
			return e
		}
		defer clear(plain)
	} else if !errors.Is(err, os.ErrNotExist) {
		return ErrPrivate
	}
	next, err := fn(plain)
	if err != nil || next == nil {
		return err
	}
	defer clear(next)
	if len(next) > maxVault-64 {
		return errWrite
	}
	tmp := ".vault-" + rand.Text()
	out, err := l.root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return errWrite
	}
	defer l.root.Remove(tmp)
	if _, err = out.Write(seal(pass, next)); err == nil {
		err = out.Sync()
	}
	closeErr := out.Close()
	if err != nil || closeErr != nil || l.root.Rename(tmp, filename) != nil {
		return errWrite
	}
	d, err := l.root.Open(".")
	if err != nil {
		return errWrite
	}
	defer d.Close()
	if d.Sync() != nil {
		return domain.Fail(domain.Policy, "Snapshot replaced. Directory sync failed. Check storage before retrying.")
	}
	return nil
}
