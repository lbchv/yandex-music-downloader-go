package fsutil

import (
	"crypto/sha256"
	"fmt"
	"os"

	"github.com/llistochek/yandex-music-downloader/internal/pathpattern"
)

const tempTemplate = ".yandex-music-downloader.%x.tmp"

// TempPath returns the deterministic temporary path used by the
// Python version: sha256 of the target's base name only, placed next
// to the target.
func TempPath(target string) string {
	sum := sha256.Sum256([]byte(pathpattern.Base(target)))
	name := fmt.Sprintf(tempTemplate, sum)
	return pathpattern.JoinWithDir(pathpattern.Parent(target), name)
}

// WriteAtomic writes data to a temporary file, optionally invokes hook
// on that temporary file (used for tagging), and renames it over the
// target. The temporary file is removed on any error, including
// cancellation propagated through the hook.
func WriteAtomic(target string, data []byte, hook func(tmpPath string) error) (err error) {
	tmpPath := TempPath(target)
	defer func() {
		if err != nil {
			_ = os.Remove(tmpPath)
		}
	}()

	if err = os.WriteFile(tmpPath, data, 0o666); err != nil {
		return err
	}
	mode := os.FileMode(0)
	if info, statErr := os.Stat(tmpPath); statErr == nil {
		mode = info.Mode().Perm()
	}
	if hook != nil {
		if err = hook(tmpPath); err != nil {
			return err
		}
	}
	if mode != 0 {
		// Tag libraries may rewrite the temporary file and lose its
		// original permissions (tunetag uses 0600 temp files).
		_ = os.Chmod(tmpPath, mode)
	}
	if err = os.Rename(tmpPath, target); err != nil {
		return err
	}
	return nil
}

// IsFile reports whether path exists and is a regular file.
func IsFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
