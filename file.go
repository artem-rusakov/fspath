package fspath

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// FilePath represents a filesystem path pointing to a file.
type FilePath string

// --- Constructors ---

// JoinFilePath joins any number of path elements into a single [FilePath],
// separating them with an OS-specific separator using [filepath.Join].
func JoinFilePath(elem ...string) FilePath {
	return FilePath(filepath.Join(elem...))
}

// JoinDirPath joins any number of path elements into a single [DirPath],
// separating them with an OS-specific separator using [filepath.Join].
func JoinDirPath(elem ...string) DirPath {
	return DirPath(filepath.Join(elem...))
}

// --- Lexical and path inspection operations ---

// String returns f as an unmodified string.
func (f FilePath) String() string { return string(f) }

// Clean returns the shortest path name equivalent to f using [filepath.Clean].
func (f FilePath) Clean() FilePath {
	return FilePath(filepath.Clean(string(f)))
}

// Abs returns an absolute representation of f using [filepath.Abs].
func (f FilePath) Abs() (FilePath, error) {
	abs, err := filepath.Abs(string(f))
	return FilePath(abs), err
}

// Dir returns the parent directory of the file using [filepath.Dir].
func (f FilePath) Dir() DirPath {
	return DirPath(filepath.Dir(string(f)))
}

// Base returns the last element of path using [filepath.Base].
func (f FilePath) Base() string {
	return filepath.Base(string(f))
}

// Ext returns the file name extension using [filepath.Ext].
func (f FilePath) Ext() string {
	return filepath.Ext(string(f))
}

// HasPrefix reports whether the file path f starts with prefix using [strings.HasPrefix].
func (f FilePath) HasPrefix(prefix string) bool {
	return strings.HasPrefix(string(f), prefix)
}

// HasSuffix reports whether the file path f ends with suffix using [strings.HasSuffix].
func (f FilePath) HasSuffix(suffix string) bool {
	return strings.HasSuffix(string(f), suffix)
}

// IsAbs reports whether the path is absolute using [filepath.IsAbs].
func (f FilePath) IsAbs() bool {
	return filepath.IsAbs(string(f))
}

// IsLocal reports whether f, using lexical analysis only, has all of these properties:
//   - is within the subtree rooted at the directory in which f is evaluated
//   - is not empty
//   - on Windows, is not a reserved name such as "NUL"
//
// See [filepath.IsLocal] for full details.
func (f FilePath) IsLocal() bool {
	return filepath.IsLocal(string(f))
}

// --- Filesystem operations ---

// Stat returns the [fs.FileInfo] describing the file using [os.Stat].
func (f FilePath) Stat() (fs.FileInfo, error) {
	return os.Stat(string(f))
}

// Lstat returns a [fs.FileInfo] describing the file without following symbolic links,
// using [os.Lstat].
func (f FilePath) Lstat() (fs.FileInfo, error) {
	return os.Lstat(string(f))
}

// EvalSymlinks returns the file path after evaluating any symbolic links,
// using [filepath.EvalSymlinks].
func (f FilePath) EvalSymlinks() (FilePath, error) {
	resolved, err := filepath.EvalSymlinks(string(f))
	if err != nil {
		return "", err
	}
	return FilePath(resolved), nil
}

// Exists reports whether f exists as a non-directory file using [os.Stat].
// It returns a non-nil error if the status cannot be determined.
func (f FilePath) Exists() (bool, error) {
	info, err := f.Stat()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return !info.IsDir(), nil
}

// SameFile reports whether f and other describe the same file on disk
// using [os.Stat] and [os.SameFile].
func (f FilePath) SameFile(other FilePath) (bool, error) {
	fi1, err := f.Stat()
	if err != nil {
		return false, err
	}
	fi2, err := other.Stat()
	if err != nil {
		return false, err
	}
	return os.SameFile(fi1, fi2), nil
}

// Open opens the named file for reading using [os.Open].
func (f FilePath) Open() (*os.File, error) {
	return os.Open(string(f))
}

// OpenFile opens the named file with specified flag and perm using [os.OpenFile].
func (f FilePath) OpenFile(flag int, perm os.FileMode) (*os.File, error) {
	return os.OpenFile(string(f), flag, perm)
}

// Create creates or truncates the named file using [os.Create].
func (f FilePath) Create() (*os.File, error) {
	return os.Create(string(f))
}

// ReadFile reads the entire file and returns its contents using [os.ReadFile].
func (f FilePath) ReadFile() ([]byte, error) {
	return os.ReadFile(string(f))
}

// WriteFile writes data to the named file, creating it if necessary
// using [os.WriteFile].
func (f FilePath) WriteFile(data []byte, perm os.FileMode) error {
	return os.WriteFile(string(f), data, perm)
}

// Rename renames (moves) f to newpath using [os.Rename].
func (f FilePath) Rename(newpath FilePath) error {
	return os.Rename(string(f), string(newpath))
}

// Chmod changes the mode of the named file to mode using [os.Chmod].
func (f FilePath) Chmod(mode os.FileMode) error {
	return os.Chmod(string(f), mode)
}

// Chtimes changes the access and modification times of the named file using [os.Chtimes].
func (f FilePath) Chtimes(atime, mtime time.Time) error {
	return os.Chtimes(string(f), atime, mtime)
}

// Remove removes the named file using [os.Remove].
func (f FilePath) Remove() error {
	return os.Remove(string(f))
}
