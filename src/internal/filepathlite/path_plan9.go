// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package filepathlite

import (
	"internal/filepathlite/plan9"
)

const (
	Separator     = plan9.Separator
	ListSeparator = plan9.ListSeparator
)

func IsPathSeparator(c uint8) bool {
	return plan9.IsPathSeparator(c)
}

func Clean(path string) string {
	return plan9.Clean(path)
}

func IsLocal(path string) bool {
	return plan9.IsLocal(path)
}

func Localize(path string) (string, error) {
	return plan9.Localize(path)
}

func ToSlash(path string) string {
	return plan9.ToSlash(path)
}

func FromSlash(path string) string {
	return plan9.FromSlash(path)
}

func Split(path string) (dir, file string) {
	return plan9.Split(path)
}

func Ext(path string) string {
	return plan9.Ext(path)
}

func Base(path string) string {
	return plan9.Base(path)
}

func Dir(path string) string {
	return plan9.Dir(path)
}

func VolumeName(path string) string {
	return plan9.VolumeName(path)
}

func VolumeNameLen(path string) int {
	return plan9.VolumeNameLen(path)
}

func IsAbs(path string) bool {
	return plan9.IsAbs(path)
}
