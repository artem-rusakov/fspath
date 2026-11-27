package fspath_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/artem-rusakov/fspath"
)

func TestFilePath_Lexical(t *testing.T) {
	f := fspath.JoinFilePath("a", "b", "config.json")
	if got, want := f.String(), filepath.Join("a", "b", "config.json"); got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if got, want := f.Base(), "config.json"; got != want {
		t.Errorf("Base() = %q, want %q", got, want)
	}
	if got, want := f.Ext(), ".json"; got != want {
		t.Errorf("Ext() = %q, want %q", got, want)
	}
	if got, want := f.Dir(), fspath.JoinDirPath("a", "b"); got != want {
		t.Errorf("Dir() = %q, want %q", got, want)
	}

	dirty := fspath.FilePath("a//b/../c/notes.txt")
	if got, want := dirty.Clean(), fspath.JoinFilePath("a", "c", "notes.txt"); got != want {
		t.Errorf("Clean() = %q, want %q", got, want)
	}

	abs, err := f.Abs()
	if err != nil || !abs.IsAbs() {
		t.Errorf("Abs() = (%q, %v), want absolute path", abs, err)
	}

	if !f.IsLocal() || f.IsAbs() {
		t.Errorf("expected %q to be local and relative", f)
	}
	if fspath.FilePath("../secret.txt").IsLocal() {
		t.Errorf("expected parent traversal path not to be local")
	}

	if !f.HasSuffix(".json") || f.HasSuffix(".txt") {
		t.Errorf("HasSuffix() unexpected result for %q", f)
	}
	if !f.HasPrefix("a") || f.HasPrefix("z") {
		t.Errorf("HasPrefix() unexpected result for %q", f)
	}
}

func TestFilePath_FileSystem(t *testing.T) {
	root := fspath.DirPath(t.TempDir())
	file := root.JoinFile("data.txt")

	// Non-existent file checks
	if ok, err := file.Exists(); err != nil || ok {
		t.Fatalf("Exists() before create = (%v, %v), want (false, nil)", ok, err)
	}
	if _, err := file.Open(); err == nil {
		t.Fatalf("Open() on missing file succeeded, want error")
	}

	// Create & close
	created, err := file.Create()
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if _, err := created.WriteString("initial\n"); err != nil {
		t.Fatalf("WriteString() error: %v", err)
	}
	created.Close()

	// OpenFile (append)
	appended, err := file.OpenFile(os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatalf("OpenFile() error: %v", err)
	}
	if _, err := appended.WriteString("appended\n"); err != nil {
		t.Fatalf("append WriteString() error: %v", err)
	}
	appended.Close()

	// Open (read)
	opened, err := file.Open()
	if err != nil {
		t.Fatalf("Open() error: %v", err)
	}
	opened.Close()

	// WriteFile & ReadFile
	content := []byte("hello, world\n")
	if err := file.WriteFile(content, 0644); err != nil {
		t.Fatalf("WriteFile() error: %v", err)
	}
	got, err := file.ReadFile()
	if err != nil || string(got) != string(content) {
		t.Fatalf("ReadFile() = (%q, %v), want (%q, nil)", got, err, content)
	}

	// Exists (true on file, false on directory)
	if ok, err := file.Exists(); err != nil || !ok {
		t.Fatalf("Exists() on file = (%v, %v), want (true, nil)", ok, err)
	}
	if ok, err := fspath.FilePath(root).Exists(); err != nil || ok {
		t.Fatalf("Exists() on dir = (%v, %v), want (false, nil)", ok, err)
	}

	// Stat & SameFile
	info, err := file.Stat()
	if err != nil || info.Size() != int64(len(content)) {
		t.Fatalf("Stat() = (%v, %v), want size %d", info, err, len(content))
	}

	uncleaned := fspath.FilePath(string(root) + "/./data.txt")
	if same, err := file.SameFile(uncleaned); err != nil || !same {
		t.Errorf("SameFile() = (%v, %v), want (true, nil)", same, err)
	}
	if _, err := file.SameFile(root.JoinFile("missing.txt")); err == nil {
		t.Errorf("SameFile() with missing file succeeded, want error")
	}

	// Lstat & EvalSymlinks (regular file + symlink)
	linfo, err := file.Lstat()
	if err != nil || linfo.Mode()&os.ModeSymlink != 0 {
		t.Fatalf("Lstat() on regular file = (%v, %v), want non-symlink", linfo, err)
	}

	link := root.JoinFile("link.txt")
	if err := os.Symlink(file.String(), link.String()); err == nil {
		sinfo, err := link.Lstat()
		if err != nil || sinfo.Mode()&os.ModeSymlink == 0 {
			t.Errorf("Lstat() on symlink = (%v, %v), want ModeSymlink", sinfo, err)
		}

		wantResolved, err := file.EvalSymlinks()
		if err != nil {
			t.Fatalf("file.EvalSymlinks() error: %v", err)
		}
		gotResolved, err := link.EvalSymlinks()
		if err != nil || gotResolved != wantResolved {
			t.Errorf("link.EvalSymlinks() = (%q, %v), want (%q, nil)", gotResolved, err, wantResolved)
		}
	}

	if _, err := root.JoinFile("missing-symlink.txt").EvalSymlinks(); err == nil {
		t.Errorf("EvalSymlinks() on missing file succeeded, want error")
	}

	// Chtimes & Chmod
	past := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	if err := file.Chtimes(past, past); err != nil {
		t.Fatalf("Chtimes() error: %v", err)
	}
	if info, _ := file.Stat(); !info.ModTime().Equal(past) {
		t.Errorf("ModTime() = %v, want %v", info.ModTime(), past)
	}

	if runtime.GOOS != "windows" {
		if err := file.Chmod(0600); err != nil {
			t.Fatalf("Chmod() error: %v", err)
		}
		if info, _ := file.Stat(); info.Mode().Perm() != 0600 {
			t.Errorf("Perm() = %o, want %o", info.Mode().Perm(), 0600)
		}
	}

	// Rename & Remove
	renamed := root.JoinFile("renamed.txt")
	if err := file.Rename(renamed); err != nil {
		t.Fatalf("Rename() error: %v", err)
	}
	if ok, _ := renamed.Exists(); !ok {
		t.Errorf("renamed file missing after Rename")
	}
	if err := renamed.Remove(); err != nil {
		t.Fatalf("Remove() error: %v", err)
	}
	if ok, _ := renamed.Exists(); ok {
		t.Errorf("renamed file still exists after Remove")
	}
}
