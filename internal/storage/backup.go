package storage

import (
	"os"
	"tunvexa/internal/domain"
)

// WriteNew creates an export without replacing an existing entry, including
// a symlink. Refuse filesystems which cannot enforce private file permissions.
func WriteNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return domain.Fail(domain.Policy, "Cannot create backup. Choose a new writable file path.")
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(path)
		}
	}()
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() || !private(info) {
		f.Close()
		return ErrPrivate
	}
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if e = f.Close(); err != nil || e != nil {
		return errWrite
	}
	ok = true
	return nil
}

func Backup(dir string, pass []byte, path string) error {
	return WithVault(dir, pass, func(plain []byte) ([]byte, error) {
		if len(plain) == 0 {
			return nil, domain.Fail(domain.Invalid, "No saved vault to back up.")
		}
		return nil, WriteNew(path, seal(pass, plain))
	})
}

// Restore is intentionally limited to an empty destination. An existing
// installation can be retained intact while the restored copy is inspected.
func Restore(dir string, pass []byte, path string, validate func([]byte) error) error {
	if len(pass) < 12 || len(pass) > 4096 {
		return errUnlock
	}
	data, err := ReadPrivate(path, maxVault)
	if err != nil {
		return err
	}
	plain, err := unseal(pass, data)
	if err != nil {
		return err
	}
	defer clear(plain)
	if err = validate(plain); err != nil {
		return err
	}
	lock, err := Acquire(dir, true)
	if err != nil {
		return err
	}
	defer lock.Close()
	return WithVault(dir, pass, func(current []byte) ([]byte, error) {
		if current != nil {
			return nil, domain.Fail(domain.Policy, "A vault already exists. Restore into an empty private workspace.")
		}
		return plain, nil
	})
}

// WriteEncrypted creates a standalone vault export with a fresh salt and nonce.
func WriteEncrypted(path string, pass, plain []byte) error {
	if len(pass) < 12 || len(pass) > 4096 || len(plain) == 0 || len(plain) > maxVault-64 {
		return errWrite
	}
	return WriteNew(path, seal(pass, plain))
}
