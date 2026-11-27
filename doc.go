// Package fspath provides lightweight, strongly typed wrappers ([FilePath] and [DirPath])
// over Go's [path/filepath] and [os] packages.
//
// Separating file paths from directory paths at compile time prevents common mistakes
// such as passing a directory path to a function expecting a file path, while adding
// zero runtime overhead through direct delegation to standard library functions.
//
// # Path Construction and Manipulation
//
// Paths can be created via direct string conversion ([FilePath], [DirPath]),
// joined from segments ([JoinFilePath], [JoinDirPath], [DirPath.JoinFile], [DirPath.JoinDir]),
// computed relative to a base directory ([DirPath.RelFile], [DirPath.RelDir]),
// or obtained from standard system locations ([WorkingDir], [UserHomeDir], [TempDir]).
//
// Lexical operations such as [FilePath.Clean], [FilePath.Base], [FilePath.Ext],
// [FilePath.IsAbs], and [FilePath.IsLocal] operate purely on path strings without
// accessing the filesystem.
//
// # Filesystem Operations
//
// Methods that interact with the operating system—such as [FilePath.Open],
// [FilePath.Create], [FilePath.ReadFile], [FilePath.WriteFile], [DirPath.OpenRoot],
// [DirPath.MkdirAll], [DirPath.ReadDir], [DirPath.WalkDir], and [FilePath.Exists]—delegate
// directly to the corresponding [os] and [path/filepath] functions.
package fspath
