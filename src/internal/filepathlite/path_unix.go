// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build unix || (js && wasm) || wasip1

package filepathlite

import (
	"internal/filepathlite/unix"
)

const (
	Separator     = unix.Separator
	ListSeparator = unix.ListSeparator
)

func IsPathSeparator(c uint8) bool {
	return unix.IsPathSeparator(c)
}

func Clean(path string) string {
	return unix.Clean(path)
}

func IsLocal(path string) bool {
	return unix.IsLocal(path)
}

func Localize(path string) (string, error) {
	return unix.Localize(path)
}

func ToSlash(path string) string {
	return unix.ToSlash(path)
}

func FromSlash(path string) string {
	return unix.FromSlash(path)
}

func Split(path string) (dir, file string) {
	return unix.Split(path)
}

func Ext(path string) string {
	return unix.Ext(path)
}

func Base(path string) string {
	return unix.Base(path)
}

func Dir(path string) string {
	return unix.Dir(path)
}

func VolumeName(path string) string {
	return unix.VolumeName(path)
}

func VolumeNameLen(path string) int {
	return unix.VolumeNameLen(path)
}

func IsAbs(path string) bool {
	return unix.IsAbs(path)
}
