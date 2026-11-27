package fspath_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/artem-rusakov/fspath"
)

func TestDirPath_Lexical(t *testing.T) {
	d := fspath.JoinDirPath("a", "b", "c")

	if got, want := d.String(), filepath.Join("a", "b", "c"); got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}

	if got, want := d.Base(), "c"; got != want {
		t.Errorf("Base() = %q, want %q", got, want)
	}

	if got, want := d.Parent(), fspath.JoinDirPath("a", "b"); got != want {
		t.Errorf("Parent() = %q, want %q", got, want)
	}

	if got, want := d.JoinDir("sub"), fspath.JoinDirPath("a", "b", "c", "sub"); got != want {
		t.Errorf("JoinDir() = %q, want %q", got, want)
	}

	if got, want := d.JoinFile("app.log"), fspath.JoinFilePath("a", "b", "c", "app.log"); got != want {
		t.Errorf("JoinFile() = %q, want %q", got, want)
	}

	dirty := fspath.DirPath("a//b/../c/")
	if got, want := dirty.Clean(), fspath.JoinDirPath("a", "c"); got != want {
		t.Errorf("Clean() = %q, want %q", got, want)
	}

	abs, err := d.Abs()
	if err != nil || !abs.IsAbs() {
		t.Errorf("Abs() = (%q, %v), want absolute path", abs, err)
	}

	if !d.IsLocal() || d.IsAbs() {
		t.Errorf("expected %q to be local and relative", d)
	}
	if !d.HasSuffix("c") || d.HasSuffix("z") {
		t.Errorf("HasSuffix() unexpected result for %q", d)
	}
	if !d.HasPrefix("a") || d.HasPrefix("z") {
		t.Errorf("HasPrefix() unexpected result for %q", d)
	}

	relDir, err := abs.RelDir(abs.JoinDir("nested"))
	if err != nil || relDir != "nested" {
		t.Errorf("RelDir() = (%q, %v), want %q", relDir, err, "nested")
	}

	relFile, err := abs.RelFile(abs.JoinFile("nested", "app.log"))
	if err != nil || relFile != fspath.JoinFilePath("nested", "app.log") {
		t.Errorf("RelFile() = (%q, %v), want %q", relFile, err, fspath.JoinFilePath("nested", "app.log"))
	}

	// Also cover the error branches of RelDir and RelFile (relative base vs. absolute target):
	if _, err := d.RelDir(abs); err == nil {
		t.Errorf("RelDir() mixing relative and absolute paths succeeded, want error")
	}
	if _, err := d.RelFile(abs.JoinFile("app.log")); err == nil {
		t.Errorf("RelFile() mixing relative and absolute paths succeeded, want error")
	}
}

func TestDirPath_FileSystem(t *testing.T) {
	root := fspath.DirPath(t.TempDir())

	// Mkdir (single level) & Remove (empty)
	single := root.JoinDir("single")
	if err := single.Mkdir(0755); err != nil {
		t.Fatalf("Mkdir() error: %v", err)
	}
	if err := single.Remove(); err != nil {
		t.Fatalf("Remove() error: %v", err)
	}

	// MkdirAll (nested) & Exists
	nested := root.JoinDir("parent", "child")
	if ok, err := nested.Exists(); err != nil || ok {
		t.Fatalf("Exists() before MkdirAll = (%v, %v), want (false, nil)", ok, err)
	}
	if err := nested.MkdirAll(0755); err != nil {
		t.Fatalf("MkdirAll() error: %v", err)
	}
	if ok, err := nested.Exists(); err != nil || !ok {
		t.Fatalf("Exists() after MkdirAll = (%v, %v), want (true, nil)", ok, err)
	}

	// Stat
	info, err := nested.Stat()
	if err != nil || !info.IsDir() {
		t.Fatalf("Stat() = (%v, %v), want directory FileInfo", info, err)
	}

	uncleanedDir := fspath.DirPath(string(nested) + "/./")
	if same, err := nested.SameDir(uncleanedDir); err != nil || !same {
		t.Errorf("SameDir() = (%v, %v), want (true, nil)", same, err)
	}
	if _, err := nested.SameDir(root.JoinDir("missing-dir")); err == nil {
		t.Errorf("SameDir() with missing directory succeeded, want error")
	}
	if _, err := root.JoinDir("missing-dir").SameDir(nested); err == nil {
		t.Errorf("SameDir() from missing directory succeeded, want error")
	}

	// OpenRoot (Go 1.24+ os.Root)
	osRoot, err := nested.OpenRoot()
	if err != nil {
		t.Fatalf("OpenRoot() error: %v", err)
	}
	osRoot.Close()

	// Lstat & EvalSymlinks (directory + symlink)
	linfo, err := nested.Lstat()
	if err != nil || !linfo.IsDir() || linfo.Mode()&os.ModeSymlink != 0 {
		t.Fatalf("Lstat() on directory = (%v, %v), want real directory", linfo, err)
	}

	dirLink := root.JoinDir("parent", "child-link")
	if err := os.Symlink(nested.String(), dirLink.String()); err == nil {
		sinfo, err := dirLink.Lstat()
		if err != nil || sinfo.Mode()&os.ModeSymlink == 0 {
			t.Errorf("Lstat() on dir symlink = (%v, %v), want ModeSymlink", sinfo, err)
		}

		wantResolved, err := nested.EvalSymlinks()
		if err != nil {
			t.Fatalf("nested.EvalSymlinks() error: %v", err)
		}
		gotResolved, err := dirLink.EvalSymlinks()
		if err != nil || gotResolved != wantResolved {
			t.Errorf("dirLink.EvalSymlinks() = (%q, %v), want (%q, nil)", gotResolved, err, wantResolved)
		}

		os.Remove(dirLink.String())
	}

	if _, err := root.JoinDir("missing-dir-link").EvalSymlinks(); err == nil {
		t.Errorf("EvalSymlinks() on missing dir succeeded, want error")
	}

	// DirFS & ReadDir
	fsys := nested.DirFS()
	if fsys == nil {
		t.Fatalf("DirFS() returned nil")
	}

	// Exists on a file path must return false
	file := nested.JoinFile("item.txt")
	if err := file.WriteFile([]byte("ok"), 0644); err != nil {
		t.Fatalf("WriteFile() error: %v", err)
	}
	if ok, err := fspath.DirPath(file).Exists(); err != nil || ok {
		t.Fatalf("DirPath(file).Exists() = (%v, %v), want (false, nil)", ok, err)
	}

	entries, err := nested.ReadDir()
	if err != nil || len(entries) != 1 || entries[0].Name() != "item.txt" {
		t.Errorf("ReadDir() = (%v, %v), want [item.txt]", entries, err)
	}

	if data, err := fs.ReadFile(fsys, "item.txt"); err != nil || string(data) != "ok" {
		t.Errorf("fs.ReadFile(DirFS(), \"item.txt\") = (%q, %v), want (\"ok\", nil)", data, err)
	}

	// Chtimes & Chmod
	past := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	if err := nested.Chtimes(past, past); err != nil {
		t.Fatalf("Chtimes() error: %v", err)
	}
	if info, _ := nested.Stat(); !info.ModTime().Equal(past) {
		t.Errorf("ModTime() = %v, want %v", info.ModTime(), past)
	}

	if runtime.GOOS != "windows" {
		if err := nested.Chmod(0750); err != nil {
			t.Fatalf("Chmod() error: %v", err)
		}
		if info, _ := nested.Stat(); info.Mode().Perm() != 0750 {
			t.Errorf("Perm() = %o, want %o", info.Mode().Perm(), 0750)
		}
	}

	// Rename
	renamed := root.JoinDir("parent", "renamed-child")
	if err := nested.Rename(renamed); err != nil {
		t.Fatalf("Rename() error: %v", err)
	}
	if ok, _ := renamed.Exists(); !ok {
		t.Errorf("renamed dir missing after Rename")
	}

	// WalkDir
	var files int
	err = root.WalkDir(func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files++
		}
		return nil
	})
	if err != nil || files != 1 {
		t.Errorf("WalkDir() visited %d files (err=%v), want 1", files, err)
	}

	// RemoveAll
	if err := root.JoinDir("parent").RemoveAll(); err != nil {
		t.Fatalf("RemoveAll() error: %v", err)
	}
	if ok, _ := renamed.Exists(); ok {
		t.Errorf("renamed dir still exists after RemoveAll")
	}
}

func TestStandardDirs(t *testing.T) {
	if cwd, err := fspath.WorkingDir(); err != nil || cwd == "" {
		t.Errorf("WorkingDir() = (%q, %v), want non-empty", cwd, err)
	}
	if home, err := fspath.UserHomeDir(); err != nil || home == "" {
		t.Errorf("UserHomeDir() = (%q, %v), want non-empty", home, err)
	}
	if tmp := fspath.TempDir(); tmp == "" {
		t.Errorf("TempDir() = empty, want non-empty")
	}
}
