package main

import (
	"fmt"
	"path/filepath"
)

func main() {
	path := "a/b/c"
	dir, file := filepath.Split(path)
	fmt.Printf("Path: %q\nDir: %q, File: %q\n", path, dir, file)

	path = "/a/b/c"
	dir, file = filepath.Split(path)
	fmt.Printf("Path: %q\nDir: %q, File: %q\n", path, dir, file)

    list := "a:b:c"
    parts := filepath.SplitList(list)
    fmt.Printf("List: %q\nParts: %q\n", list, parts)
}
