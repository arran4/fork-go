// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package filepath_test

import (
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestSplitListSeq(t *testing.T) {
	tests := []struct {
		list   string
		result []string
	}{
		{"", nil},
		{string([]byte{'a', filepath.ListSeparator, 'b'}), []string{"a", "b"}},
		{string([]byte{filepath.ListSeparator, 'a', filepath.ListSeparator, 'b'}), []string{"", "a", "b"}},
	}
	if runtime.GOOS == "windows" {
		tests = append(tests, []struct {
			list   string
			result []string
		}{
			{`"a"`, []string{`a`}},
			{`";"`, []string{`;`}},
			{`"a;b"`, []string{`a;b`}},
			{`";";`, []string{`;`, ``}},
			{`;";"`, []string{``, `;`}},
			{`a";"b`, []string{`a;b`}},
			{`a; ""b`, []string{`a`, ` b`}},
			{`"a;b`, []string{`a;b`}},
			{`""a;b`, []string{`a`, `b`}},
			{`"""a;b`, []string{`a;b`}},
			{`""""a;b`, []string{`a`, `b`}},
			{`a";b`, []string{`a;b`}},
			{`a;b";c`, []string{`a`, `b;c`}},
			{`"a";b";c`, []string{`a`, `b;c`}},
		}...)
	}

	for _, test := range tests {
		got := slices.Collect(filepath.SplitListSeq(test.list))
		if !slices.Equal(got, test.result) {
			t.Errorf("SplitListSeq(%#q) = %#q, want %#q", test.list, got, test.result)
		}
	}
}

func TestSplitNames(t *testing.T) {
	tests := []struct {
		path   string
		result []string
	}{
		{"", []string{""}},
		{"/", []string{"", ""}},
		{"a", []string{"a"}},
		{"a/b", []string{"a", "b"}},
		{"a/b/c", []string{"a", "b", "c"}},
		{"/a/b", []string{"", "a", "b"}},
		{"a//b", []string{"a", "", "b"}},
	}

	for _, test := range tests {
		path := filepath.FromSlash(test.path)
		got := slices.Collect(filepath.SplitNames(path))
		if !slices.Equal(got, test.result) {
			t.Errorf("SplitNames(%#q) = %#q, want %#q", path, got, test.result)
		}
	}
}
