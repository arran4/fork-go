// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package filepath

import (
	"internal/filepathlite/plan9"
	"internal/filepathlite/unix"
	"internal/filepathlite/win"
)

// Windows provides filepath operations for Windows paths.
type Windows struct{}

// Unix provides filepath operations for Unix paths.
type Unix struct{}

// Plan9 provides filepath operations for Plan 9 paths.
type Plan9 struct{}

// Windows implementation

func (Windows) Clean(path string) string             { return win.Clean(path) }
func (Windows) ToSlash(path string) string           { return win.ToSlash(path) }
func (Windows) FromSlash(path string) string         { return win.FromSlash(path) }
func (Windows) Split(path string) (dir, file string) { return win.Split(path) }
func (Windows) Ext(path string) string               { return win.Ext(path) }
func (Windows) Base(path string) string              { return win.Base(path) }
func (Windows) Dir(path string) string               { return win.Dir(path) }
func (Windows) VolumeName(path string) string        { return win.VolumeName(path) }
func (Windows) IsAbs(path string) bool               { return win.IsAbs(path) }
func (Windows) Join(elem ...string) string           { return win.Join(elem) }
func (Windows) SplitList(path string) []string       { return win.SplitList(path) }
func (Windows) Rel(basepath, targpath string) (string, error) {
	return win.Rel(basepath, targpath)
}

// IsLocal calls win.IsLocal.
// If running on Windows, it uses the syscall-based check for reserved names.
// Otherwise, it uses a static check.
func (Windows) IsLocal(path string) bool {
	return win.IsLocal(path, isWindowsReserved)
}

// Localize calls win.Localize.
// If running on Windows, it uses the syscall-based check for reserved names.
// Otherwise, it uses a static check.
func (Windows) Localize(path string) (string, error) {
	return win.Localize(path, isWindowsReserved)
}

// Unix implementation

func (Unix) Clean(path string) string             { return unix.Clean(path) }
func (Unix) ToSlash(path string) string           { return unix.ToSlash(path) }
func (Unix) FromSlash(path string) string         { return unix.FromSlash(path) }
func (Unix) Split(path string) (dir, file string) { return unix.Split(path) }
func (Unix) Ext(path string) string               { return unix.Ext(path) }
func (Unix) Base(path string) string              { return unix.Base(path) }
func (Unix) Dir(path string) string               { return unix.Dir(path) }
func (Unix) VolumeName(path string) string        { return unix.VolumeName(path) }
func (Unix) IsAbs(path string) bool               { return unix.IsAbs(path) }
func (Unix) Join(elem ...string) string           { return unix.Join(elem) }
func (Unix) SplitList(path string) []string       { return unix.SplitList(path) }
func (Unix) Rel(basepath, targpath string) (string, error) {
	return unix.Rel(basepath, targpath)
}
func (Unix) IsLocal(path string) bool               { return unix.IsLocal(path) }
func (Unix) Localize(path string) (string, error)   { return unix.Localize(path) }

// Plan9 implementation

func (Plan9) Clean(path string) string             { return plan9.Clean(path) }
func (Plan9) ToSlash(path string) string           { return plan9.ToSlash(path) }
func (Plan9) FromSlash(path string) string         { return plan9.FromSlash(path) }
func (Plan9) Split(path string) (dir, file string) { return plan9.Split(path) }
func (Plan9) Ext(path string) string               { return plan9.Ext(path) }
func (Plan9) Base(path string) string              { return plan9.Base(path) }
func (Plan9) Dir(path string) string               { return plan9.Dir(path) }
func (Plan9) VolumeName(path string) string        { return plan9.VolumeName(path) }
func (Plan9) IsAbs(path string) bool               { return plan9.IsAbs(path) }
func (Plan9) Join(elem ...string) string           { return plan9.Join(elem) }
func (Plan9) SplitList(path string) []string       { return plan9.SplitList(path) }
func (Plan9) Rel(basepath, targpath string) (string, error) {
	return plan9.Rel(basepath, targpath)
}
func (Plan9) IsLocal(path string) bool               { return plan9.IsLocal(path) }
func (Plan9) Localize(path string) (string, error)   { return plan9.Localize(path) }

// isWindowsReserved is set by path_windows.go to use syscalls.
var isWindowsReserved func(string) bool
