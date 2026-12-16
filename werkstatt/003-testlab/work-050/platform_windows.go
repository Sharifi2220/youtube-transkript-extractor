//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

func unsafeLink(st os.FileInfo) bool {
	if st.Mode()&os.ModeSymlink != 0 {
		return true
	}
	a, ok := st.Sys().(*syscall.Win32FileAttributeData)
	return !ok || a.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
}
func driveRoots() []string {
	k := syscall.NewLazyDLL("kernel32.dll")
	mask, _, _ := k.NewProc("GetLogicalDrives").Call()
	kind := k.NewProc("GetDriveTypeW")
	var roots []string
	for i := 0; i < 26; i++ {
		if mask&(1<<i) == 0 {
			continue
		}
		root := fmt.Sprintf("%c:\\", 'A'+i)
		ptr, e := syscall.UTF16PtrFromString(root)
		if e != nil {
			continue
		}
		typ, _, _ := kind.Call(uintptr(unsafe.Pointer(ptr)))
		if typ == 3 {
			roots = append(roots, root, filepath.Join(root, "Google Drive"))
		}
	}
	return roots
}
func moveNoReplace(src, dst string) error {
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

func configureProbe(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
func configureInstall(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000010} }

// Only the Windows App Execution Alias at its expected user path, not an arbitrary EXE.
func verifiedWingetAlias(p string) bool {
	w, e := syscall.UTF16PtrFromString(p)
	if e != nil {
		return false
	}
	var d syscall.Win32finddata
	h, e := syscall.FindFirstFile(w, &d)
	if e != nil {
		return false
	}
	defer syscall.FindClose(h)
	return d.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 && d.Reserved0 == 0x8000001B
}
