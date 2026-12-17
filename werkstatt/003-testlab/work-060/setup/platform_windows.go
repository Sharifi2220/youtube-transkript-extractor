//go:build windows

package main

import (
	"os"
	"syscall"
)

func unsafeFile(st os.FileInfo) bool {
	a, ok := st.Sys().(*syscall.Win32FileAttributeData)
	return !ok || st.Mode()&os.ModeSymlink != 0 || a.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
}
func publishNew(src, dst string) error {
	a, e := syscall.UTF16PtrFromString(src)
	if e != nil {
		return e
	}
	b, e := syscall.UTF16PtrFromString(dst)
	if e != nil {
		return e
	}
	return syscall.MoveFile(a, b)
}
