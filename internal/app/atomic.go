package app

import (
	"crypto/rand"
	"os"
	"path/filepath"
)

// writeFileAtomic writes b to path through a file beside it, renamed over
// path once it is whole, so a crash or a power cut halfway through leaves
// the old file, never half of the new one.
func writeFileAtomic(path string, b []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	// Each writer owns its temporary file. Never truncate or remove an
	// existing entry, even when another save is in progress.
	part := filepath.Join(filepath.Dir(path), ".cloudy-"+rand.Text()+".part")
	f, err := os.OpenFile(part, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
	if err != nil {
		return err
	}
	defer os.Remove(part)
	_, err = f.Write(b)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(part, path)
}
