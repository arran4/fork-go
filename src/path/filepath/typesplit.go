// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package filepath

import (
	"os"
	"strings"
)

// SplitType represents a component of a file path.
// It is implemented by Volume, Root, Relative, Directory, and LastElement.
type SplitType interface {
	String() string
	isSplitType()
}

// Volume represents a volume component (e.g., "C:").
type Volume string

func (v Volume) String() string { return string(v) }
func (v Volume) isSplitType()   {}

// Root represents the root of the path (e.g., "/" on Unix, "\" on Windows).
type Root string

func (r Root) String() string { return string(r) }
func (r Root) isSplitType()   {}

// Relative represents a relative path component ("." or "..").
type Relative string

func (r Relative) String() string { return string(r) }
func (r Relative) isSplitType()   {}

// Directory represents a directory component in the path.
type Directory string

func (d Directory) String() string { return string(d) }
func (d Directory) isSplitType()   {}

// LastElement represents the last element of the path.
type LastElement string

func (l LastElement) String() string { return string(l) }
func (l LastElement) isSplitType()   {}

// TypeSplit splits path into typed components.
func TypeSplit(path string) []SplitType {
	var parts []SplitType

	vol := VolumeName(path)
	if vol != "" {
		parts = append(parts, Volume(vol))
		path = path[len(vol):]
	}

	// Check for root separator
	if len(path) > 0 && os.IsPathSeparator(path[0]) {
		parts = append(parts, Root(string(Separator)))
	}

	// Split by separator
	// Note: Separator is a constant rune in this package.
	rawParts := strings.Split(path, string(Separator))

	// We need to filter empty strings and process elements
	var filtered []string
	for _, p := range rawParts {
		if p != "" {
			filtered = append(filtered, p)
		}
	}

	for i, part := range filtered {
		isLast := i == len(filtered)-1

		if part == "." || part == ".." {
			parts = append(parts, Relative(part))
		} else if isLast {
			parts = append(parts, LastElement(part))
		} else {
			parts = append(parts, Directory(part))
		}
	}

	return parts
}
