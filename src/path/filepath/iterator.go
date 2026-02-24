// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package filepath

import (
	"iter"
	"strings"
)

// SplitListSeq returns an iterator over the components of the path list,
// joined by the OS-specific [ListSeparator], usually found in PATH or GOPATH
// environment variables.
// The iterator yields the same strings that would be returned by [SplitList](path),
// but without constructing the slice.
func SplitListSeq(path string) iter.Seq[string] {
	return splitListSeq(path)
}

// SplitNames returns an iterator over the path components,
// separated by the OS-specific [Separator].
// The iterator yields the same strings that would be returned by [strings.Split](path, string([Separator])),
// but without constructing the slice.
func SplitNames(path string) iter.Seq[string] {
	return strings.SplitSeq(path, string(Separator))
}
