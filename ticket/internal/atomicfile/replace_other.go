//go:build !windows

// Package atomicfile provides a platform-specific durable replacement operation
// for a temporary file in the same directory as the destination.
package atomicfile

import (
	"fmt"
	"os"
	"path/filepath"
)

// Replace renames a previously synced and closed temporary file and syncs its
// parent directory. The caller must put both paths in the same directory.
func Replace(temp, target string) error {
	if err := os.Rename(temp, target); err != nil {
		return fmt.Errorf("rename temp file: %w", err)
	}
	dir, err := os.Open(filepath.Dir(target))
	if err != nil {
		return fmt.Errorf("open parent dir: %w", err)
	}
	defer func() { _ = dir.Close() }()
	if err := dir.Sync(); err != nil {
		return fmt.Errorf("fsync parent dir: %w", err)
	}
	return nil
}
