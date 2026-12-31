package atomicfile

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// Replace atomically moves a previously synced and closed temporary file over
// the destination. Windows disallows syncing directory handles using File.Sync;
// request the documented write-through move instead. Do not allow cross-volume
// copy/delete fallback. The caller must use paths in the same directory.
func Replace(temp, target string) error {
	from, err := extendedPath(temp)
	if err != nil {
		return err
	}
	to, err := extendedPath(target)
	if err != nil {
		return err
	}
	if err := windows.MoveFileEx(from, to, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH); err != nil {
		return &os.LinkError{Op: "rename", Old: temp, New: target, Err: err}
	}
	return nil
}

// extendedPath preserves long absolute Windows paths and UNC shares for the
// Win32 API, which does not apply os.Rename's internal long-path conversion.
func extendedPath(path string) (*uint16, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	switch {
	case strings.HasPrefix(path, `\\?\`), strings.HasPrefix(path, `\\.\`):
		// Already using the extended or device namespace.
	case strings.HasPrefix(path, `\\`):
		path = `\\?\UNC\` + strings.TrimPrefix(path, `\\`)
	default:
		path = `\\?\` + path
	}
	return windows.UTF16PtrFromString(path)
}
