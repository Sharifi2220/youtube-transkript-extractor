//go:build windows

package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

//go:embed payload.exe
var payload []byte
var expected string
var user = syscall.NewLazyDLL("user32.dll")

func dialog(s string, f uintptr) uintptr {
	p, _ := syscall.UTF16PtrFromString(s)
	t, _ := syscall.UTF16PtrFromString("Grätzl Software TestLab Setup 0.6.0")
	r, _, _ := user.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(t)), f)
	runtime.KeepAlive(p)
	runtime.KeepAlive(t)
	return r
}
func main() {
	runtime.LockOSThread()
	root := os.Getenv("LOCALAPPDATA")
	if root == "" || !filepath.IsAbs(root) {
		dialog("Lokaler Anwendungsordner nicht gefunden.", 0x10)
		return
	}
	target := filepath.Join(root, "Programs", "GraetzlTestLab", version, "GraetzlTestLab.exe")
	if dialog("Privater Entwicklungskandidat für Windows x64.\n\nInstalliert nur TestLab im Benutzerbereich:\n"+target+"\n\nKeine Adminrechte, kein Autostart, keine Fremdsoftware. Vorversionen bleiben als Rückfall erhalten. Einstellungen und Berichte bleiben erhalten. Bitte TestLab vorher vollständig schließen.\n\nInstallieren?", 0x24|0x100) != 6 {
		return
	}
	// Same mutex as the existing GUI. Refuse to update while it runs.
	k := syscall.NewLazyDLL("kernel32.dll")
	setupName, _ := syscall.UTF16PtrFromString(`Local\GraetzlTestLab_Setup`)
	setupLock, _, setupErr := k.NewProc("CreateMutexW").Call(0, 1, uintptr(unsafe.Pointer(setupName)))
	runtime.KeepAlive(setupName)
	if setupLock == 0 || setupErr == syscall.Errno(183) {
		if setupLock != 0 {
			k.NewProc("CloseHandle").Call(setupLock)
		}
		dialog("Setup läuft bereits.", 0x10)
		return
	}
	defer k.NewProc("CloseHandle").Call(setupLock)
	mutexName, _ := syscall.UTF16PtrFromString(`Local\GraetzlTestLab_0_3`)
	m, _, me := k.NewProc("CreateMutexW").Call(0, 1, uintptr(unsafe.Pointer(mutexName)))
	runtime.KeepAlive(mutexName)
	if m == 0 || me == syscall.Errno(183) {
		if m != 0 {
			k.NewProc("CloseHandle").Call(m)
		}
		dialog("TestLab läuft noch. Bitte schließen und Setup erneut öffnen.", 0x10)
		return
	}
	defer func() {
		if m != 0 {
			k.NewProc("ReleaseMutex").Call(m)
			k.NewProc("CloseHandle").Call(m)
		}
	}()
	p, e := installPayload(root, payload, expected)
	if e != nil {
		dialog("Installation nicht abgeschlossen:\n"+e.Error(), 0x10)
		return
	}
	shortcut := makeShortcut(p)
	note := "Startmenü-Verknüpfung erstellt."
	if shortcut != nil {
		dialog("Neue Datei installiert; alte Version bleibt erhalten. Verknüpfung fehlgeschlagen:\n"+shortcut.Error()+"\n"+p, 0x10)
		return
	}
	if dialog("Datei installiert und SHA-256 geprüft.\n"+note+"\n\nTestLab jetzt öffnen und Programmstart prüfen?", 0x24|0x100) != 6 {
		dialog("Neue Datei installiert; Vorversion bleibt erhalten. TestLab kann über das Startmenü geöffnet werden.", 0x40)
		return
	}
	k.NewProc("ReleaseMutex").Call(m)
	k.NewProc("CloseHandle").Call(m)
	m = 0
	c := exec.Command(p)
	c.Dir = filepath.Dir(p)
	if e = c.Start(); e != nil {
		dialog(fmt.Sprintf("Installiert, Start nicht gelungen: %v", e), 0x10)
		return
	}
	if !waitForGUI(c.Process.Pid, 30*time.Second) {
		_ = c.Process.Release()
		dialog("Neuer Programmstart nicht bestätigt. Alte Version bleibt erhalten. Bitte TestLab schließen und Setup erneut öffnen.", 0x10)
		return
	}
	_ = c.Process.Release()
	dialog("Neue Version gestartet und Fenster antwortet. Vorversionen, Einstellungen und Berichte bleiben erhalten.", 0x40)
}

// Verify the actual new process, not another window or a cross-build. WM_NULL
// with a bounded timeout establishes that the window's message loop responds.
func waitForGUI(pid int, timeout time.Duration) bool {
	class, _ := syscall.UTF16PtrFromString("GraetzlTestLabDesktop030")
	title, _ := syscall.UTF16PtrFromString("Grätzl Software TestLab – " + version + " WORK")
	until := time.Now().Add(timeout)
	for time.Now().Before(until) {
		h, _, _ := user.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)))
		if h != 0 {
			var owner uint32
			user.NewProc("GetWindowThreadProcessId").Call(h, uintptr(unsafe.Pointer(&owner)))
			if owner == uint32(pid) {
				var result uintptr
				ok, _, _ := user.NewProc("SendMessageTimeoutW").Call(h, 0, 0, 0, 2, 500, uintptr(unsafe.Pointer(&result)))
				if ok != 0 {
					runtime.KeepAlive(class)
					runtime.KeepAlive(title)
					return true
				}
			}
		}
		time.Sleep(250 * time.Millisecond)
	}
	runtime.KeepAlive(class)
	runtime.KeepAlive(title)
	return false
}
