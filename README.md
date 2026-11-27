# fspath

[![Go Reference](https://pkg.go.dev/badge/github.com/artem-rusakov/fspath.svg)](https://pkg.go.dev/github.com/artem-rusakov/fspath)
[![Test](https://github.com/artem-rusakov/fspath/actions/workflows/test.yml/badge.svg)](https://github.com/artem-rusakov/fspath/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`fspath` provides lightweight, strongly typed wrappers (`FilePath` and `DirPath`) over Go's `path/filepath` and `os` packages.

## Why `fspath`?

In standard Go code, both file paths and directory paths are passed as plain `string` values, making it easy to accidentally pass a directory path where a file path is expected (or vice versa).

`fspath` separates them at compile time while keeping zero runtime overhead—methods delegate directly to `os` and `path/filepath` and inline cleanly.

## Features

- **Compile-time separation:** Distinct `FilePath` and `DirPath` types with type-safe joins (`JoinFilePath`, `JoinDirPath`, `DirPath.JoinFile`, `DirPath.JoinDir`, `FilePath.Dir`, `DirPath.Parent`) and relative path helpers (`DirPath.RelFile`, `DirPath.RelDir`).
- **Lexical helpers:** `Clean`, `Abs`, `Base`, `HasPrefix`, `HasSuffix`, `IsAbs`, traversal-safe `IsLocal`, and `FilePath.Ext`.
- **Filesystem operations:**
  - **Shared:** `Stat`, `Lstat`, `EvalSymlinks`, `Exists` (type-aware), `Rename`, `Chmod`, `Chtimes`, and `Remove`.
  - **Files (`FilePath`):** `SameFile`, `Open`, `OpenFile`, `Create`, `ReadFile`, and `WriteFile`.
  - **Directories (`DirPath`):** `SameDir`, `OpenRoot`, `DirFS`, `ReadDir`, `WalkDir`, `Mkdir`, `MkdirAll`, and `RemoveAll`.
- **Standard roots:** `WorkingDir`, `UserHomeDir`, and `TempDir`.

## Installation

```bash
go get github.com/artem-rusakov/fspath
```

## Usage

```go
package main

import (
	"fmt"
    "io/fs"

	"github.com/artem-rusakov/fspath"
)

func saveConfig(cfg fspath.FilePath, data []byte) error {
	if err := cfg.Dir().MkdirAll(0755); err != nil {
		return err
	}
	return cfg.WriteFile(data, 0644)
}

func listFiles(dir fspath.DirPath) error {
	return dir.WalkDir(func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			fmt.Println(path)
		}
		return nil
	})
}

func main() {
	root, err := fspath.WorkingDir()
	if err != nil {
		panic(err)
	}

	cfg := root.JoinFile("config", "app.json")
	if err := saveConfig(cfg, []byte(`{"debug": true}`)); err != nil {
		panic(err)
	}

	if err := listFiles(cfg.Dir()); err != nil {
		panic(err)
	}
}
```

## Documentation

Full API reference and runnable examples are available via `go doc` or on [pkg.go.dev](https://pkg.go.dev/github.com/artem-rusakov/fspath).
