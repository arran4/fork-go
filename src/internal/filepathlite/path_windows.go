// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package filepathlite

import (
	"internal/filepathlite/win"
	"internal/syscall/windows"
	"syscall"
)

const (
	Separator     = win.Separator
	ListSeparator = win.ListSeparator
)

func IsPathSeparator(c uint8) bool {
	return win.IsPathSeparator(c)
}

func Clean(path string) string {
	return win.Clean(path)
}

func IsLocal(path string) bool {
	return win.IsLocal(path, func(name string) bool {
		p, err := syscall.UTF16PtrFromString(name)
		if err != nil {
			return false
		}
		return windows.RtlIsDosDeviceName_U(p) > 0
	})
}

func Localize(path string) (string, error) {
	// Localize logic in win package needs error handling translation if needed?
	// win.Localize returns (string, error). errInvalidPath is defined in win package.
	// We want to return generic errInvalidPath if possible, or just the error.
	// But errInvalidPath is unexported in win.
	// I should export ErrInvalidPath from win/unix/plan9?
	// Or just compare error strings?
	// Or define ErrInvalid in filepathlite and win/unix/plan9 just returns generic error.
	// win.Localize returns errInvalidPath (local to win).
	// If I return it, it's fine.
	return win.Localize(path, func(name string) bool {
		p, err := syscall.UTF16PtrFromString(name)
		if err != nil {
			return false
		}
		return windows.RtlIsDosDeviceName_U(p) > 0
	})
}

func ToSlash(path string) string {
	return win.ToSlash(path)
}

func FromSlash(path string) string {
	return win.FromSlash(path)
}

func Split(path string) (dir, file string) {
	return win.Split(path)
}

func Ext(path string) string {
	return win.Ext(path)
}

func Base(path string) string {
	return win.Base(path)
}

func Dir(path string) string {
	return win.Dir(path)
}

func VolumeName(path string) string {
	return win.VolumeName(path)
}

func VolumeNameLen(path string) int {
	return win.VolumeNameLen(path)
}

func IsAbs(path string) bool {
	return win.IsAbs(path)
}
