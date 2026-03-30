//go:build windows

package store

func lockFile(fd uintptr) error {
	// File locking on Windows is not supported; no-op.
	return nil
}

func unlockFile(fd uintptr) error {
	return nil
}
