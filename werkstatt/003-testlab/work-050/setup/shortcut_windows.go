//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

type guid struct {
	A    uint32
	B, C uint16
	D    [8]byte
}

var tail = [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}
var clsid = guid{0x00021401, 0, 0, tail}
var iidLink = guid{0x000214f9, 0, 0, tail}
var iidPersist = guid{0x0000010b, 0, 0, tail}
var folderPrograms = guid{0xa77f5d77, 0x2e2b, 0x44c3, [8]byte{0xa6, 0xa2, 0xab, 0xa6, 0x01, 0x05, 0x4a, 0x51}}

type comObject struct{ vtable *[21]uintptr }

func comMethod(obj *comObject, n int, args ...uintptr) uintptr {
	fn := obj.vtable[n]
	a := append([]uintptr{uintptr(unsafe.Pointer(obj))}, args...)
	r, _, _ := syscall.SyscallN(fn, a...)
	runtime.KeepAlive(obj)
	return r
}
func comString(obj *comObject, n int, s string) error {
	p, e := syscall.UTF16PtrFromString(s)
	if e != nil {
		return e
	}
	r := comMethod(obj, n, uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
	if int32(r) < 0 {
		return fmt.Errorf("COM %08x", uint32(r))
	}
	return nil
}
func shortcutDir() (string, error) {
	ole := syscall.NewLazyDLL("ole32.dll")
	var folder *uint16
	hr, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("SHGetKnownFolderPath").Call(uintptr(unsafe.Pointer(&folderPrograms)), 0, 0, uintptr(unsafe.Pointer(&folder)))
	if int32(hr) < 0 || folder == nil {
		return "", errors.New("Start menu unavailable")
	}
	dir := syscall.UTF16ToString((*[32768]uint16)(unsafe.Pointer(folder))[:])
	ole.NewProc("CoTaskMemFree").Call(uintptr(unsafe.Pointer(folder)))
	if e := ensureExisting(dir); e != nil {
		return "", e
	}
	return dir, nil
}
func verifyShortcut(dest, target string) error {
	st, e := os.Lstat(dest)
	if e != nil {
		return e
	}
	if !st.Mode().IsRegular() || unsafeFile(st) || st.Size() > 1024*1024 {
		return errors.New("Unsichere Verknüpfung")
	}
	ole := syscall.NewLazyDLL("ole32.dll")
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if int32(hr) < 0 {
		return errors.New("COM unavailable")
	}
	defer ole.NewProc("CoUninitialize").Call()
	var link *comObject
	hr, _, _ = ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&clsid)), 0, 1, uintptr(unsafe.Pointer(&iidLink)), uintptr(unsafe.Pointer(&link)))
	if int32(hr) < 0 || link == nil {
		return errors.New("ShellLink unavailable")
	}
	defer comMethod(link, 2)
	var persist *comObject
	hr = comMethod(link, 0, uintptr(unsafe.Pointer(&iidPersist)), uintptr(unsafe.Pointer(&persist)))
	if int32(hr) < 0 || persist == nil {
		return errors.New("IPersistFile unavailable")
	}
	defer comMethod(persist, 2)
	p, e := syscall.UTF16PtrFromString(dest)
	if e != nil {
		return e
	}
	hr = comMethod(persist, 5, uintptr(unsafe.Pointer(p)), 0)
	runtime.KeepAlive(p)
	if int32(hr) < 0 {
		return errors.New("Verknüpfung nicht lesbar")
	}
	buf := make([]uint16, 32768)
	hr = comMethod(link, 3, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, 4)
	runtime.KeepAlive(buf)
	if int32(hr) < 0 {
		return errors.New("Verknüpfungsziel nicht lesbar")
	}
	actual := syscall.UTF16ToString(buf)
	if !strings.EqualFold(filepath.Clean(actual), filepath.Clean(target)) {
		return errors.New("Unbekanntes Verknüpfungsziel; bleibt erhalten")
	}
	return nil
}
func removeOldShortcut(target, v string) error {
	dir, e := shortcutDir()
	if e != nil {
		return e
	}
	dest := filepath.Join(dir, "Grätzl Software TestLab "+v+".lnk")
	if e = verifyShortcut(dest, target); os.IsNotExist(e) {
		return nil
	} else if e != nil {
		return e
	}
	return os.Remove(dest)
}
func makeShortcut(target string) error {
	ole := syscall.NewLazyDLL("ole32.dll")
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if int32(hr) < 0 {
		return errors.New("COM unavailable")
	}
	defer ole.NewProc("CoUninitialize").Call()
	var folder *uint16
	hr, _, _ = syscall.NewLazyDLL("shell32.dll").NewProc("SHGetKnownFolderPath").Call(uintptr(unsafe.Pointer(&folderPrograms)), 0, 0, uintptr(unsafe.Pointer(&folder)))
	if int32(hr) < 0 || folder == nil {
		return errors.New("Start menu unavailable")
	}
	dir := syscall.UTF16ToString((*[32768]uint16)(unsafe.Pointer(folder))[:])
	ole.NewProc("CoTaskMemFree").Call(uintptr(unsafe.Pointer(folder)))
	if e := ensureExisting(dir); e != nil {
		return e
	}
	dest := filepath.Join(dir, "Grätzl Software TestLab "+version+".lnk")
	if _, e := os.Lstat(dest); !os.IsNotExist(e) {
		return verifyShortcut(dest, target)
	}
	var link *comObject
	hr, _, _ = ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&clsid)), 0, 1, uintptr(unsafe.Pointer(&iidLink)), uintptr(unsafe.Pointer(&link)))
	if int32(hr) < 0 || link == nil {
		return errors.New("ShellLink unavailable")
	}
	defer comMethod(link, 2)
	if e := comString(link, 20, target); e != nil {
		return e
	}
	if e := comString(link, 9, filepath.Dir(target)); e != nil {
		return e
	}
	if e := comString(link, 7, "Grätzl Software TestLab 0.5.0 – privater Testkandidat"); e != nil {
		return e
	}
	var persist *comObject
	hr = comMethod(link, 0, uintptr(unsafe.Pointer(&iidPersist)), uintptr(unsafe.Pointer(&persist)))
	if int32(hr) < 0 || persist == nil {
		return errors.New("IPersistFile unavailable")
	}
	defer comMethod(persist, 2)
	f, e := os.CreateTemp(dir, ".testlab-link-*.lnk")
	if e != nil {
		return e
	}
	tmp := f.Name()
	f.Close()
	defer os.Remove(tmp)
	p, _ := syscall.UTF16PtrFromString(tmp)
	hr = comMethod(persist, 6, uintptr(unsafe.Pointer(p)), 1)
	runtime.KeepAlive(p)
	if int32(hr) < 0 {
		return fmt.Errorf("Shortcut save %08x", uint32(hr))
	}
	if e := publishNew(tmp, dest); e != nil {
		return e
	}
	return verifyShortcut(dest, target)
}
