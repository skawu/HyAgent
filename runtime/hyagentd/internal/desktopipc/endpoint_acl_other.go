//go:build !windows

package desktopipc

import (
	"fmt"
	"os"
)

// On POSIX filesystems the owner-only equivalent of the protected Windows DACL
// is mode 0700 for the runtime directory and 0600 for the bearer-token file.
func secureEndpointPath(path string, directory bool) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || info.IsDir() != directory {
		return fmt.Errorf("endpoint path is a symlink or has unexpected type: %s", path)
	}
	mode := os.FileMode(0o600)
	if directory {
		mode = 0o700
	}
	if err := os.Chmod(path, mode); err != nil {
		return err
	}
	return verifyEndpointPath(path, directory)
}

func verifyEndpointPath(path string, directory bool) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || info.IsDir() != directory {
		return fmt.Errorf("endpoint path is a symlink or has unexpected type: %s", path)
	}
	expected := os.FileMode(0o600)
	if directory {
		expected = 0o700
	}
	if info.Mode().Perm() != expected {
		return fmt.Errorf("endpoint permissions %o are not private %o", info.Mode().Perm(), expected)
	}
	return nil
}
