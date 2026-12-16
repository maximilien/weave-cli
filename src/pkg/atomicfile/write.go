// SPDX-License-Identifier: MIT
package atomicfile

import (
	"fmt"
	"os"
	"path/filepath"
)

// Write replaces path with a complete, synced file using a temporary file in
// the same directory. Failures before rename preserve the previous destination.
// Parent directories must exist. Concurrent writers use last-rename-wins semantics.
func Write(path string, data []byte, mode os.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return fmt.Errorf("create temporary state: %w", err)
	}
	temp := f.Name()
	defer func() { _ = f.Close(); _ = os.Remove(temp) }()
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("stat state: %w", err)
	}
	if err := f.Chmod(mode); err != nil {
		return fmt.Errorf("set state permissions: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		return fmt.Errorf("write temporary state: %w", err)
	}
	if err := f.Sync(); err != nil {
		return fmt.Errorf("sync temporary state: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close temporary state: %w", err)
	}
	if err := os.Rename(temp, path); err != nil {
		return fmt.Errorf("replace state: %w", err)
	}
	return nil
}
