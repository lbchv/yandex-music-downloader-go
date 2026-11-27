package pathpattern

import (
	"path/filepath"
)

// IsAbs reports whether path is absolute. The input may use either
// slash style.
func IsAbs(path string) bool {
	root, _ := splitNormalized(filepath.ToSlash(path))
	return root != "" || filepath.IsAbs(filepath.FromSlash(path))
}

// JoinWithDir joins --dir and a prepared pattern. It deliberately does
// not call filepath.Join/Clean: Python's Path(dir) / Path(pattern)
// preserves ".." components, and an absolute pattern ignores --dir.
func JoinWithDir(dir, prepared string) string {
	prepared = Normalize(prepared)
	if IsAbs(prepared) {
		return prepared
	}

	dirRoot, dirParts := splitNormalized(filepath.ToSlash(Normalize(dir)))
	prepRoot, prepParts := splitNormalized(filepath.ToSlash(prepared))
	if prepRoot != "" {
		return prepared
	}
	if len(prepParts) == 0 {
		return filepath.FromSlash(joinNormalized(dirRoot, dirParts))
	}

	all := make([]string, 0, len(dirParts)+len(prepParts))
	all = append(all, dirParts...)
	all = append(all, prepParts...)
	return filepath.FromSlash(joinNormalized(dirRoot, all))
}

// Parent returns the parent component without resolving "..", like
// pathlib.Path.parent.
func Parent(path string) string {
	root, parts := splitNormalized(filepath.ToSlash(path))
	if len(parts) == 0 {
		return filepath.FromSlash(joinNormalized(root, nil))
	}
	return filepath.FromSlash(joinNormalized(root, parts[:len(parts)-1]))
}

// Base returns the final component of path, like pathlib.Path.name.
func Base(path string) string {
	_, parts := splitNormalized(filepath.ToSlash(path))
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}
