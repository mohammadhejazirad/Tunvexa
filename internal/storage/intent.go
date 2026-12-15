package storage

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"strings"

	"tunvexa/internal/domain"
)

// Intent binds permission to a vault-keyed digest of a profile and its full
// outbound. The daemon never receives the HMAC key or a vault passphrase.
type Intent struct {
	Allow   bool
	Binding string
}

func ValidBinding(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}

func ReadIntent(dir string) (Intent, error) {
	l, e := acquire(dir, "intent.lock")
	if e != nil {
		return Intent{}, e
	}
	defer l.Close()
	return readIntent(l)
}

func readIntent(l *Lock) (Intent, error) {
	f, e := openPrivate(l.root, "intent", os.O_RDONLY)
	if errors.Is(e, os.ErrNotExist) {
		return Intent{}, nil
	}
	if e != nil {
		return Intent{}, e
	}
	defer f.Close()
	b, e := read(f, 80)
	if e != nil {
		return Intent{}, e
	}
	state, token, found := strings.Cut(strings.TrimSuffix(string(b), "\n"), " ")
	// Legacy unbound permission is never evidence of a verified connection.
	if !found || (state != "allow" && state != "stop") || !ValidBinding(token) {
		return Intent{}, nil
	}
	return Intent{state == "allow", token}, nil
}

// An empty binding revokes restore while retaining the last verified identity.
func WriteIntent(dir, binding string) error {
	if binding != "" && !ValidBinding(binding) {
		return domain.Fail(domain.Invalid, "Invalid connection intent.")
	}
	l, e := acquire(dir, "intent.lock")
	if e != nil {
		return e
	}
	defer l.Close()
	old, e := readIntent(l)
	if e != nil {
		return e
	}
	line := "stop"
	if binding != "" {
		line = "allow " + binding
	} else if old.Binding != "" {
		line += " " + old.Binding
	}
	tmp := ".intent-" + rand.Text()
	f, e := openPrivate(l.root, tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY)
	if e != nil {
		return errWrite
	}
	defer l.root.Remove(tmp)
	_, e = f.WriteString(line + "\n")
	if e == nil {
		e = f.Sync()
	}
	if closeErr := f.Close(); e != nil || closeErr != nil || l.root.Rename(tmp, "intent") != nil {
		return errWrite
	}
	d, e := l.root.Open(".")
	if e != nil {
		return errWrite
	}
	defer d.Close()
	if d.Sync() != nil {
		return domain.Fail(domain.Policy, "Connection intent replaced. Directory sync failed. Check storage.")
	}
	return nil
}
