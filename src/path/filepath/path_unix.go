// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build unix || (js && wasm) || wasip1

package filepath

import (
	"internal/filepathlite/unix"
	"strings"
)

// HasPrefix exists for historical compatibility and should not be used.
//
// Deprecated: HasPrefix does not respect path boundaries and
// does not ignore case when required.
func HasPrefix(p, prefix string) bool {
	return strings.HasPrefix(p, prefix)
}

func splitList(path string) []string {
	return unix.SplitList(path)
}

func abs(path string) (string, error) {
	return unixAbs(path)
}

func join(elem []string) string {
	return unix.Join(elem)
}

func sameWord(a, b string) bool {
	return a == b
}
