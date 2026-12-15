package storage

import (
	"crypto/rand"
	"errors"
	"os"
	"strings"

	"tunvexa/internal/domain"
)

// WriteIntent records whether the next startup may restore a connection.
// "stop" is an explicit user disconnect. "allow" is an explicit connect.
func WriteIntent(dir, state string) error {
	if state != "stop" && state != "allow" {
		return domain.Fail(domain.Invalid, "Invalid connection intent.")
	}
	l, err := Acquire(dir, false)
	if err != nil {
		return err
	}
	defer l.Close()
	tmp := ".intent-" + rand.Text()
	f, err := openPrivate(l.root, tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY)
	if err != nil {
		return errWrite
	}
	_, err = f.Write([]byte(state + "\n"))
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil || closeErr != nil || l.root.Rename(tmp, "intent") != nil {
		_ = l.root.Remove(tmp)
		return errWrite
	}
	return nil
}

// ReadIntent returns stop when the file is missing or unreadable.
func ReadIntent(dir string) (string, error) {
	l, err := Acquire(dir, false)
	if err != nil {
		return "stop", err
	}
	defer l.Close()
	f, err := openPrivate(l.root, "intent", os.O_RDONLY)
	if errors.Is(err, os.ErrNotExist) {
		return "stop", nil
	}
	if err != nil {
		return "stop", err
	}
	defer f.Close()
	b, err := read(f, 16)
	if err != nil {
		return "stop", err
	}
	state := strings.TrimSpace(string(b))
	if state != "allow" && state != "stop" {
		return "stop", nil
	}
	return state, nil
}
