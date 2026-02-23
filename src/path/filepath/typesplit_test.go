// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package filepath_test

import (
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestTypeSplit(t *testing.T) {
	tests := []struct {
		name string
		path string
		want []filepath.SplitType
	}{
		{
			name: "relative complex",
			path: filepath.FromSlash("./../dir1/file1.ext1"),
			want: []filepath.SplitType{
				filepath.Relative("."),
				filepath.Relative(".."),
				filepath.Directory("dir1"),
				filepath.LastElement("file1.ext1"),
			},
		},
		{
			name: "relative simple",
			path: filepath.FromSlash("foo/bar"),
			want: []filepath.SplitType{
				filepath.Directory("foo"),
				filepath.LastElement("bar"),
			},
		},
		{
			name: "dot",
			path: ".",
			want: []filepath.SplitType{
				filepath.Relative("."),
			},
		},
		{
			name: "dotdot",
			path: "..",
			want: []filepath.SplitType{
				filepath.Relative(".."),
			},
		},
		{
			name: "empty",
			path: "",
			want: nil,
		},
		{
			name: "absolute rooted",
			path: filepath.FromSlash("/foo/bar"),
			want: []filepath.SplitType{
				filepath.Root(string(filepath.Separator)),
				filepath.Directory("foo"),
				filepath.LastElement("bar"),
			},
		},
		{
			name: "root only",
			path: string(filepath.Separator),
			want: []filepath.SplitType{
				filepath.Root(string(filepath.Separator)),
			},
		},
	}

	if runtime.GOOS == "windows" {
		tests = append(tests, struct {
			name string
			path string
			want []filepath.SplitType
		}{
			name: "windows volume",
			path: `C:\foo\bar`,
			want: []filepath.SplitType{
				filepath.Volume("C:"),
				filepath.Root(string(filepath.Separator)),
				filepath.Directory("foo"),
				filepath.LastElement("bar"),
			},
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filepath.TypeSplit(tt.path)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("TypeSplit(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}
