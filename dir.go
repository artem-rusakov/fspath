package fspath

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// DirPath represents a filesystem path pointing to a directory.
type DirPath string

// --- Standard directory constructors ---

// WorkingDir returns a rooted [DirPath] corresponding to the current directory
// using [os.Getwd].
func WorkingDir() (DirPath, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return DirPath(dir), nil
}

// UserHomeDir returns the current user's home directory as a [DirPath]
// using [os.UserHomeDir].
func UserHomeDir() (DirPath, error) {
	dir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return DirPath(dir), nil
}

// TempDir returns the default directory to use for temporary files as a [DirPath]
// using [os.TempDir].
func TempDir() DirPath {
	return DirPath(os.TempDir())
}

// --- Path joining and relative path operations ---

// JoinFile joins any number of path elements onto d, returning a [FilePath]
// using [filepath.Join].
func (d DirPath) JoinFile(elem ...string) FilePath {
	parts := append([]string{string(d)}, elem...)
	return FilePath(filepath.Join(parts...))
}

// JoinDir joins any number of path elements onto d, returning a [DirPath]
// using [filepath.Join].
func (d DirPath) JoinDir(elem ...string) DirPath {
	parts := append([]string{string(d)}, elem...)
	return DirPath(filepath.Join(parts...))
}

// File joins one or more path elements onto d, returning a [FilePath]
// using [filepath.Join].
func (d DirPath) File(elem ...string) FilePath {
	parts := append([]string{string(d)}, elem...)
	return FilePath(filepath.Join(parts...))
}

// Dir joins one or more path elements onto d, returning a sub-[DirPath]
// using [filepath.Join].
func (d DirPath) Dir(elem ...string) DirPath {
	parts := append([]string{string(d)}, elem...)
	return DirPath(filepath.Join(parts...))
}

// RelFile returns a relative [FilePath] that is lexically equivalent to targPath
// when joined to d, using [filepath.Rel].
func (d DirPath) RelFile(targPath FilePath) (FilePath, error) {
	rel, err := filepath.Rel(string(d), string(targPath))
	if err != nil {
		return "", err
	}
	return FilePath(rel), nil
}

// RelDir returns a relative [DirPath] that is lexically equivalent to targPath
// when joined to d, using [filepath.Rel].
func (d DirPath) RelDir(targPath DirPath) (DirPath, error) {
	rel, err := filepath.Rel(string(d), string(targPath))
	if err != nil {
		return "", err
	}
	return DirPath(rel), nil
}

// --- Lexical and path inspection operations ---

// String returns d as an unmodified string.
func (d DirPath) String() string { return string(d) }

// Clean returns the shortest path name equivalent to d using [filepath.Clean].
func (d DirPath) Clean() DirPath {
	return DirPath(filepath.Clean(string(d)))
}

// Abs returns an absolute representation of d using [filepath.Abs].
func (d DirPath) Abs() (DirPath, error) {
	abs, err := filepath.Abs(string(d))
	return DirPath(abs), err
}

// Parent returns the parent directory of d using [filepath.Dir].
func (d DirPath) Parent() DirPath {
	return DirPath(filepath.Dir(string(d)))
}

// Base returns the last directory element using [filepath.Base].
func (d DirPath) Base() string {
	return filepath.Base(string(d))
}

// HasPrefix reports whether the dir path d starts with prefix using [strings.HasPrefix].
func (d DirPath) HasPrefix(prefix string) bool {
	return strings.HasPrefix(string(d), prefix)
}

// HasSuffix reports whether the dir path d ends with suffix using [strings.HasSuffix].
func (d DirPath) HasSuffix(suffix string) bool {
	return strings.HasSuffix(string(d), suffix)
}

// IsAbs reports whether the path is absolute using [filepath.IsAbs].
func (d DirPath) IsAbs() bool {
	return filepath.IsAbs(string(d))
}

// IsLocal reports whether d, using lexical analysis only, is a valid local path
// that does not escape its root directory. See [filepath.IsLocal] for full details.
func (d DirPath) IsLocal() bool {
	return filepath.IsLocal(string(d))
}

// --- Filesystem operations ---

// Stat returns the [fs.FileInfo] describing the directory using [os.Stat].
func (d DirPath) Stat() (fs.FileInfo, error) {
	return os.Stat(string(d))
}

// Lstat returns a [fs.FileInfo] describing the directory without following symbolic links,
// using [os.Lstat].
func (d DirPath) Lstat() (fs.FileInfo, error) {
	return os.Lstat(string(d))
}

// EvalSymlinks returns the directory path after evaluating any symbolic links,
// using [filepath.EvalSymlinks].
func (d DirPath) EvalSymlinks() (DirPath, error) {
	resolved, err := filepath.EvalSymlinks(string(d))
	if err != nil {
		return "", err
	}
	return DirPath(resolved), nil
}

// Exists reports whether d exists as a directory using [os.Stat].
// It returns a non-nil error if the status cannot be determined.
func (d DirPath) Exists() (bool, error) {
	info, err := d.Stat()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return info.IsDir(), nil
}

// SameDir reports whether d and other describe the same directory on disk
// using [os.Stat] and [os.SameFile].
func (d DirPath) SameDir(other DirPath) (bool, error) {
	fi1, err := d.Stat()
	if err != nil {
		return false, err
	}
	fi2, err := other.Stat()
	if err != nil {
		return false, err
	}
	return os.SameFile(fi1, fi2), nil
}

// OpenRoot opens d as an [os.Root] using [os.OpenRoot], preventing path traversal outside d.
func (d DirPath) OpenRoot() (*os.Root, error) {
	return os.OpenRoot(string(d))
}

// DirFS returns a file system (an [fs.FS]) for the tree of files rooted at the directory d
// using [os.DirFS].
func (d DirPath) DirFS() fs.FS {
	return os.DirFS(string(d))
}

// ReadDir reads the named directory using [os.ReadDir], returning all its directory
// entries ([os.DirEntry]) sorted by filename.
func (d DirPath) ReadDir() ([]os.DirEntry, error) {
	return os.ReadDir(string(d))
}

// WalkDir walks the file tree rooted at d, calling fn for each file or
// directory in the tree, including d, using [filepath.WalkDir].
func (d DirPath) WalkDir(fn fs.WalkDirFunc) error {
	return filepath.WalkDir(string(d), fn)
}

// Mkdir creates a new directory with the specified name and permission bits
// (before umask) using [os.Mkdir].
func (d DirPath) Mkdir(perm os.FileMode) error {
	return os.Mkdir(string(d), perm)
}

// MkdirAll creates a directory named d, along with any necessary parents,
// using [os.MkdirAll].
func (d DirPath) MkdirAll(perm os.FileMode) error {
	return os.MkdirAll(string(d), perm)
}

// Rename renames (moves) d to newpath using [os.Rename].
func (d DirPath) Rename(newpath DirPath) error {
	return os.Rename(string(d), string(newpath))
}

// Chmod changes the mode of the directory to mode using [os.Chmod].
func (d DirPath) Chmod(mode os.FileMode) error {
	return os.Chmod(string(d), mode)
}

// Chtimes changes the access and modification times of the directory using [os.Chtimes].
func (d DirPath) Chtimes(atime, mtime time.Time) error {
	return os.Chtimes(string(d), atime, mtime)
}

// Remove removes the empty directory using [os.Remove].
func (d DirPath) Remove() error {
	return os.Remove(string(d))
}

// RemoveAll removes d and any children it contains using [os.RemoveAll].
func (d DirPath) RemoveAll() error {
	return os.RemoveAll(string(d))
}
