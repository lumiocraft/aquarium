// Package migrate holds the copy-once helpers used when a name changes.
// Nothing here overwrites existing data or deletes the old copy.
package migrate

import (
	"io"
	"os"
	"path/filepath"
)

// CopyOnce copies oldPath to newPath only when oldPath exists and newPath
// does not. It reports whether a copy was made. It never overwrites newPath
// and never touches oldPath.
func CopyOnce(oldPath, newPath string) (bool, error) {
	if _, err := os.Stat(newPath); err == nil {
		return false, nil
	}
	in, err := os.Open(oldPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(newPath), 0o755); err != nil {
		return false, err
	}
	out, err := os.OpenFile(newPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if os.IsExist(err) {
			return false, nil
		}
		return false, err
	}
	_, err = io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(newPath)
		return false, err
	}
	return true, nil
}

// CopyValueOnce copies a named string value (for example a startup entry)
// from oldName to newName when oldName is set and newName is not. It never
// overwrites newName and never removes oldName.
func CopyValueOnce(get func(string) (string, bool), set func(string, string) error, oldName, newName string) (bool, error) {
	if _, ok := get(newName); ok {
		return false, nil
	}
	v, ok := get(oldName)
	if !ok {
		return false, nil
	}
	if err := set(newName, v); err != nil {
		return false, err
	}
	return true, nil
}
