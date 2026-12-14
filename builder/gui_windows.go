//go:build windows

package main

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")
var gdi = syscall.NewLazyDLL("gdi32.dll")
var common = syscall.NewLazyDLL("comctl32.dll")

func call(d *syscall.LazyDLL, n string, a ...uintptr) uintptr {
	r, _, _ := d.NewProc(n).Call(a...)
	return r
}
func w(s string) uintptr { p, _ := syscall.UTF16PtrFromString(s); return uintptr(unsafe.Pointer(p)) }
func hideCommand(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

type point struct{ x, y int32 }
type msg struct {
	hwnd           uintptr
	message        uint32
	wparam, lparam uintptr
	time           uint32
	pt             point
	private        uint32
}
type wc struct {
	size, style                                    uint32
	proc                                           uintptr
	cls, win                                       int32
	instance, icon, cursor, bg, menu, class, small uintptr
}

var hwnd, inst, normalFont, titleFont, progress, label, detail, action, details, warning, percent, desktopOption, cleanupOption, closeButton uintptr
var started, finished, opened, successful bool
var lastLog string
var scale uintptr = 96

func px(v int) uintptr            { return uintptr(v) * scale / 96 }
func setText(h uintptr, s string) { call(user, "SetWindowTextW", h, w(s)) }
func show(h uintptr, yes bool) {
	var x uintptr
	if yes {
		x = 5
	}
	call(user, "ShowWindow", h, x)
}
func send(h, m, a, b uintptr) uintptr { return call(user, "SendMessageW", h, m, a, b) }
func control(class, text string, x, y, width, height int, style, ex, id uintptr, font uintptr) uintptr {
	h := call(user, "CreateWindowExW", ex, w(class), w(text), 0x50000000|style, px(x), px(y), px(width), px(height), hwnd, id, inst, 0)
	if h != 0 && font != 0 {
		send(h, 0x30, font, 1)
	}
	return h
}
func refresh() {
	n, m, log, warn, done, e := reporter.snapshot()
	send(progress, 0x402, uintptr(n*100/8), 0)
	if done && e == "" {
		send(label, 0x30, titleFont, 1)
		if warn != "" {
			send(label, 0x30, normalFont, 1)
			setText(label, "Installation abgeschlossen – mit Hinweisen")
		} else {
			setText(label, "✓ Installation erfolgreich")
		}
		setText(percent, "100 % – Abgeschlossen")
	} else {
		setText(percent, fmt.Sprintf("%d %% der Installationsschritte abgeschlossen (%d von 8)", n*100/8, n))
		setText(label, m)
	}
	if opened && log != lastLog {
		setText(detail, log)
		send(detail, 0x00B1, ^uintptr(0), ^uintptr(0))
		send(detail, 0x00B7, 0, 0)
		lastLog = log
	}
	if done && e == "" {
		if warn != "" {
			setText(warning, "Startbereit. "+strings.SplitN(warn, " · ", 2)[0])
		} else {
			setText(warning, m)
		}
	} else if warn != "" {
		setText(warning, warn)
	}
	if done && !finished {
		finished = true
		call(user, "EnableWindow", action, 1)
		setText(action, "Schließen")
		if e == "" {
			successful = true
			setText(action, "TranscriptFlow öffnen")
			show(closeButton, true)
			show(desktopOption, false)
			show(cleanupOption, false)

		}
		if e != "" {
			send(progress, 0x410, 2, 0)
			setText(warning, "Installation fehlgeschlagen. Protokoll in technischen Details.")
			if !opened {
				opened = true
				show(detail, true)
				setText(details, "Details ausblenden")
			}
			setText(detail, log+"\r\n"+e)
			send(detail, 0x00B1, ^uintptr(0), ^uintptr(0))
			send(detail, 0x00B7, 0, 0)
		}
		call(user, "SetFocus", action)
	}
}
func windowProc(h, m, wp, lp uintptr) uintptr {
	switch m {
	case 0x0111:
		switch wp & 0xffff {
		case 101:
			if !started {
				started = true
				call(user, "EnableWindow", action, 0)
				setText(action, "Installation läuft …")
				desktop := send(desktopOption, 0x00F0, 0, 0) == 1
				cleanup := send(cleanupOption, 0x00F0, 0, 0) == 1
				call(user, "EnableWindow", desktopOption, 0)
				call(user, "EnableWindow", cleanupOption, 0)
				go func() { reporter.finish(install(desktop, cleanup)) }()
			} else if finished {
				if successful {
					if e := launchInstalled(); e != nil {
						call(user, "MessageBoxW", h, w("Programm konnte nicht geöffnet werden. Technische Details prüfen. "+e.Error()), w("TranscriptFlow"), 0x30)
						return 0
					}
				}
				call(user, "DestroyWindow", h, 0)
			}
			return 0
		case 106:
			if finished {
				call(user, "DestroyWindow", h, 0)
			}
			return 0
		case 102:
			opened = !opened
			show(detail, opened)
			if opened {
				setText(details, "Details ausblenden")
				lastLog = ""
				refresh()
			} else {
				setText(details, "Technische Details")
			}
			return 0
		}
	case 0x0113:
		if started {
			refresh()
		}
		return 0
	case 0x0010:
		if started && !finished {
			call(user, "MessageBoxW", h, w("Die Installation läuft noch. Du kannst das Fenster minimieren. Die gewählten Optionen werden nach der Installation geprüft."), w("TranscriptFlow"), 0x40)
			return 0
		}
		call(user, "DestroyWindow", h)
		return 0
	case 0x0002:
		call(user, "PostQuitMessage", 0)
		return 0
	}
	return call(user, "DefWindowProcW", h, m, wp, lp)
}
func guiMain() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	call(user, "SetProcessDPIAware")
	if p := user.NewProc("GetDpiForSystem"); p.Find() == nil {
		if d, _, _ := p.Call(); d > 0 {
			scale = d
		}
	}
	inst = call(kernel, "GetModuleHandleW", 0)
	ic := call(user, "LoadIconW", inst, 1)
	cursor := call(user, "LoadCursorW", 0, 32512)
	cc := struct{ size, flags uint32 }{8, 0x20}
	call(common, "InitCommonControlsEx", uintptr(unsafe.Pointer(&cc)))
	class := w("TranscriptFlowSetup042")
	c := wc{size: uint32(unsafe.Sizeof(wc{})), proc: syscall.NewCallback(windowProc), instance: inst, icon: ic, cursor: cursor, bg: 6, class: class, small: ic}
	if call(user, "RegisterClassExW", uintptr(unsafe.Pointer(&c))) == 0 {
		return
	}
	ww, hh := px(620), px(570)
	sw, sh := call(user, "GetSystemMetrics", 0), call(user, "GetSystemMetrics", 1)
	if ww > sw || hh > sh {
		scale = 96
		ww, hh = 620, 570
	}
	x, y := (sw-ww)/2, (sh-hh)/2
	hwnd = call(user, "CreateWindowExW", 0, class, w("TranscriptFlow – Installation"), 0x00CA0000, x, y, ww, hh, 0, 0, inst, 0)
	if hwnd == 0 {
		return
	}
	normalFont = call(gdi, "CreateFontW", uintptr(-int(px(15))), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, w("Segoe UI"))
	titleFont = call(gdi, "CreateFontW", uintptr(-int(px(26))), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 5, 0, w("Segoe UI"))
	icon := control("STATIC", "", 22, 18, 40, 40, 3, 0, 0, 0)
	send(icon, 0x0170, ic, 0)
	control("STATIC", "Technik, die hält.", 75, 16, 500, 40, 0, 0, 0, titleFont)
	control("STATIC", "TranscriptFlow "+appVersion+"  ·  Grätzl Haustechnik Wien", 75, 57, 515, 25, 0, 0, 0, normalFont)
	control("STATIC", "Testversion · Internet nötig · Ohne Administratorrechte", 22, 94, 565, 38, 0, 0, 0, normalFont)
	desktopOption = control("BUTTON", "Desktop-Verknüpfung erstellen / aktualisieren", 22, 133, 565, 31, 0x00010003, 0, 104, normalFont)
	send(desktopOption, 0x00F1, 1, 0)
	cleanupOption = control("BUTTON", "Alte Versionen bereinigen (eine Reserve bleibt)", 22, 168, 565, 31, 0x00010003, 0, 105, normalFont)
	label = control("STATIC", "Bereit zur Installation.", 22, 205, 565, 61, 0, 0, 0, normalFont)
	progress = control("msctls_progress32", "", 22, 268, 565, 23, 1, 0, 0, normalFont)
	send(progress, 0x406, 0, 100)
	send(progress, 0x409, 0, 0x005e6423)
	percent = control("STATIC", "0 % der Installationsschritte abgeschlossen (0 von 8)", 22, 298, 565, 25, 0, 0, 0, normalFont)
	warning = control("STATIC", "Fortschritt nach abgeschlossenen Schritten.", 22, 331, 565, 47, 0, 0, 0, normalFont)
	details = control("BUTTON", "Technische Details", 22, 384, 165, 40, 0x00010000, 0, 102, normalFont)
	action = control("BUTTON", "Installieren", 348, 384, 239, 40, 0x00010001, 0, 101, normalFont)
	closeButton = control("BUTTON", "Schließen", 200, 384, 135, 40, 0x00010000, 0, 106, normalFont)
	show(closeButton, false)
	detail = control("EDIT", "", 22, 434, 565, 86, 0x00210844, 0x200, 103, normalFont)
	show(detail, false)
	call(user, "SetTimer", hwnd, 1, 250, 0)
	show(hwnd, true)
	call(user, "UpdateWindow", hwnd)
	call(user, "SetFocus", action)
	var m msg
	for {
		r := call(user, "GetMessageW", uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if r == 0 || r == ^uintptr(0) {
			break
		}
		if call(user, "IsDialogMessageW", hwnd, uintptr(unsafe.Pointer(&m))) == 0 {
			call(user, "TranslateMessage", uintptr(unsafe.Pointer(&m)))
			call(user, "DispatchMessageW", uintptr(unsafe.Pointer(&m)))
		}
	}
	call(gdi, "DeleteObject", normalFont)
	call(gdi, "DeleteObject", titleFont)
}
