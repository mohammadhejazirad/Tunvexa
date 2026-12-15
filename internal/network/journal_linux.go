package network

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"tunvexa/internal/storage"
)

// The key belongs to the watchdog workspace. The controller and worker
// must not have access to this directory in an installed deployment.
const keyFile = "network.key"

func (l lease) journalMAC(dir string, create bool) (string, error) {
	keyPath := filepath.Join(dir, keyFile)
	if _, err := os.Lstat(keyPath); create && errors.Is(err, os.ErrNotExist) {
		// Lost keys cannot be regenerated for a pending transaction.
		if _, e := os.Lstat(filepath.Join(dir, journal)); !errors.Is(e, os.ErrNotExist) {
			return "", conflict
		}
		key := make([]byte, 32)
		defer clear(key)
		rand.Read(key)
		if storage.WriteNew(keyPath, key) != nil {
			return "", conflict
		}
	}
	key, e := storage.ReadPrivate(keyPath, 32)
	defer clear(key)
	if e != nil || len(key) != 32 {
		return "", conflict
	}
	l.MAC = ""
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("tunvexa/network/lease/v1\x00"))
	if json.NewEncoder(mac).Encode(l) != nil {
		return "", conflict
	}
	return hex.EncodeToString(mac.Sum(nil)), nil
}

func (l lease) authentic(dir string) bool {
	if len(l.MAC) != 64 {
		return false
	}
	expected, e := l.journalMAC(dir, false)
	return e == nil && hmac.Equal([]byte(expected), []byte(l.MAC))
}
