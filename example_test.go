package fspath_test

import (
	"fmt"
	"os"

	"github.com/artem-rusakov/fspath"
)

func Example() {
	dir := fspath.JoinDirPath("var", "log", "app")
	logFile := dir.JoinFile("server.log")

	fmt.Println(logFile.Base())
	fmt.Println(logFile.Ext())
	fmt.Println(logFile.Dir().Base())
	// Output:
	// server.log
	// .log
	// app
}

func ExampleDirPath_JoinFile() {
	base := fspath.JoinDirPath("etc", "app")
	cfg := base.JoinFile("config.json")

	fmt.Println(cfg.Ext())
	// Output:
	// .json
}

func ExampleFilePath_IsLocal() {
	safe := fspath.FilePath("docs/readme.md")
	unsafe := fspath.FilePath("../secrets.env")

	fmt.Println(safe.IsLocal())
	fmt.Println(unsafe.IsLocal())
	// Output:
	// true
	// false
}

func ExampleDirPath_MkdirAll() {
	tmp, err := os.MkdirTemp("", "fspath-example-*")
	if err != nil {
		panic(err)
	}
	root := fspath.DirPath(tmp)
	defer root.RemoveAll()

	outFile := root.JoinDir("build", "output").JoinFile("app.bin")
	if err := outFile.Dir().MkdirAll(0755); err != nil {
		panic(err)
	}
	if err := outFile.WriteFile([]byte("binary-data"), 0644); err != nil {
		panic(err)
	}

	exists, _ := outFile.Exists()
	fmt.Println(exists)
	// Output:
	// true
}

func ExampleDirPath_OpenRoot() {
	tmp, err := os.MkdirTemp("", "fspath-root-*")
	if err != nil {
		panic(err)
	}
	dir := fspath.DirPath(tmp)
	defer dir.RemoveAll()

	if err := dir.JoinFile("hello.txt").WriteFile([]byte("safe"), 0644); err != nil {
		panic(err)
	}

	root, err := dir.OpenRoot()
	if err != nil {
		panic(err)
	}
	defer root.Close()

	_, escapeErr := root.Open("../outside.txt")
	fmt.Println(escapeErr != nil)
	// Output:
	// true
}
