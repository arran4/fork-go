// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package filepath_test

import (
	"path/filepath"
	"testing"
)

func TestWindows(t *testing.T) {
	win := filepath.Windows{}

	cleanTests := []struct {
		path string
		want string
	}{
		{`C:\foo\bar`, `C:\foo\bar`},
		{`foo/bar`, `foo\bar`},
		{`C:\foo\..\bar`, `C:\bar`},
		{`\`, `\`},
		{`.`, `.`},
		{`..`, `..`},
		{`C:`, `C:.`},
	}

	for _, tt := range cleanTests {
		got := win.Clean(tt.path)
		if got != tt.want {
			t.Errorf("Windows.Clean(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}

	if got := win.Join("C:", "foo", "bar"); got != `C:foo\bar` {
		t.Errorf("Windows.Join = %q, want %q", got, `C:foo\bar`)
	}

	dir, file := win.Split(`C:\foo\bar`)
	if dir != `C:\foo\` || file != `bar` {
		t.Errorf("Windows.Split = %q, %q, want %q, %q", dir, file, `C:\foo\`, `bar`)
	}

	if !win.IsAbs(`C:\foo`) {
		t.Errorf("Windows.IsAbs(`C:\\foo`) = false, want true")
	}
	if win.IsAbs(`foo\bar`) {
		t.Errorf("Windows.IsAbs(`foo\\bar`) = true, want false")
	}

	vol := win.VolumeName(`C:\foo`)
	if vol != `C:` {
		t.Errorf("Windows.VolumeName = %q, want %q", vol, `C:`)
	}
}

func TestUnix(t *testing.T) {
	unix := filepath.Unix{}

	cleanTests := []struct {
		path string
		want string
	}{
		{`/foo/bar`, `/foo/bar`},
		{`foo\bar`, `foo\bar`},
		{`/foo/../bar`, `/bar`},
		{`/`, `/`},
		{`.`, `.`},
		{`..`, `..`},
	}

	for _, tt := range cleanTests {
		got := unix.Clean(tt.path)
		if got != tt.want {
			t.Errorf("Unix.Clean(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}

	if got := unix.Join("/foo", "bar"); got != `/foo/bar` {
		t.Errorf("Unix.Join = %q, want %q", got, `/foo/bar`)
	}

	dir, file := unix.Split(`/foo/bar`)
	if dir != `/foo/` || file != `bar` {
		t.Errorf("Unix.Split = %q, %q, want %q, %q", dir, file, `/foo/`, `bar`)
	}

	if !unix.IsAbs(`/foo`) {
		t.Errorf("Unix.IsAbs(`/foo`) = false, want true")
	}
	if unix.IsAbs(`foo/bar`) {
		t.Errorf("Unix.IsAbs(`foo/bar`) = true, want false")
	}

	vol := unix.VolumeName(`/foo`)
	if vol != `` {
		t.Errorf("Unix.VolumeName = %q, want %q", vol, ``)
	}
}

func TestPlan9(t *testing.T) {
	plan9 := filepath.Plan9{}

	if got := plan9.Clean("/foo/bar"); got != `/foo/bar` {
		t.Errorf("Plan9.Clean = %q, want %q", got, `/foo/bar`)
	}
	if got := plan9.Clean("#c/foo"); got != `#c/foo` {
		t.Errorf("Plan9.Clean = %q, want %q", got, `#c/foo`)
	}
}
