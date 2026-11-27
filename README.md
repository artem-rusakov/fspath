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

	"github.com/artem-rusakov/fspath"
)

func main() {
	root, err := fspath.WorkingDir()
	if err != nil {
		panic(err)
	}

	relCfg := fspath.JoinFilePath("config", "app.json")
	if !relCfg.IsLocal() {
		panic("unexpected path traversal")
	}

	cfg := root.JoinFile(relCfg.String())
	if err := cfg.Dir().MkdirAll(0755); err != nil {
		panic(err)
	}

	if err := cfg.WriteFile([]byte(`{"debug": true}`), 0644); err != nil {
		panic(err)
	}

	exists, err := cfg.Exists()
	fmt.Println(exists, err)
}
```

## Documentation

Full API reference and runnable examples are available via `go doc` or on [pkg.go.dev](https://pkg.go.dev/github.com/artem-rusakov/fspath).
