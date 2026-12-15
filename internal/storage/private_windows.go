package storage

import "os"

// Fail closed until restrictive ACL creation and verification pass native tests.
const safeOpen = 0

func private(os.FileInfo) bool { return false }
func lock(*os.File) error      { return ErrPrivate }
