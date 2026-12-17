//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"unsafe"
)

var reportBox, logBox, copyButton, updateButton, themeButton, headerLabel, reportLabel, logLabel, hashBox, hashLabel, revokeButton, closeButton, appButton uintptr
var policyBoxes [4]uintptr
var updateHandoff struct{ path, sha string }
var keyButton uintptr
var uiFont, headingFont, bgBrush, surfaceBrush uintptr
var themeMode int
var lastStatus, lastDetail, lastReport, lastLog string
var colors [5]uintptr
var dpi uint32 = 96
var reportText, updateName atomicString

// A small thread-safe string holder (UI reads, worker writes).
type atomicString struct{ v atomic.Value }

func (a *atomicString) set(s string) { a.v.Store(s) }
func (a *atomicString) get() string  { s, _ := a.v.Load().(string); return s }

type uiRect struct{ left, top, right, bottom int32 }

func rgb(r, g, b uintptr) uintptr { return r | g<<8 | b<<16 }
func themePalette(mode int) [5]uintptr {
	switch mode {
	case 2:
		return [5]uintptr{rgb(216, 210, 199), rgb(233, 228, 219), rgb(30, 35, 40), rgb(79, 89, 98), rgb(36, 90, 145)}
	case 3:
		return [5]uintptr{rgb(23, 33, 45), rgb(38, 51, 63), rgb(233, 228, 219), rgb(180, 192, 202), rgb(135, 189, 245)}
	default:
		return [5]uintptr{rgb(250, 250, 248), rgb(233, 228, 219), rgb(30, 35, 40), rgb(79, 89, 98), rgb(36, 90, 145)}
	}
}
func highContrast() bool {
	var x struct {
		size, flags uint32
		scheme      uintptr
	}
	x.size = uint32(unsafe.Sizeof(x))
	r, _, _ := user32.NewProc("SystemParametersInfoW").Call(0x42, uintptr(x.size), uintptr(unsafe.Pointer(&x)), 0)
	return r != 0 && x.flags&1 != 0
}
func systemDark() bool {
	k := syscall.NewLazyDLL("advapi32.dll")
	key, _ := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`)
	name, _ := syscall.UTF16PtrFromString("AppsUseLightTheme")
	var data uint32
	size := uint32(4)
	r, _, _ := k.NewProc("RegGetValueW").Call(0x80000001, uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(name)), 0x10, 0, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&size)))
	runtime.KeepAlive(key)
	runtime.KeepAlive(name)
	return r == 0 && data == 0
}
func applyTheme() {
	mode := themeMode
	if mode == 0 {
		if systemDark() {
			mode = 3
		} else {
			mode = 1
		}
	}
	if highContrast() {
		colors = [5]uintptr{}
		for i, k := range []uintptr{5, 5, 8, 8, 13} {
			colors[i], _, _ = user32.NewProc("GetSysColor").Call(k)
		}
	} else {
		colors = themePalette(mode)
	}
	if bgBrush != 0 {
		gdi32.NewProc("DeleteObject").Call(bgBrush)
	}
	if surfaceBrush != 0 {
		gdi32.NewProc("DeleteObject").Call(surfaceBrush)
	}
	bgBrush, _, _ = gdi32.NewProc("CreateSolidBrush").Call(colors[0])
	surfaceBrush, _, _ = gdi32.NewProc("CreateSolidBrush").Call(colors[1])
	user32.NewProc("InvalidateRect").Call(hwnd, 0, 1)
	for _, h := range []uintptr{headerLabel, statusLabel, detailLabel, reportLabel, reportBox, logLabel, logBox, hashLabel, hashBox, themeButton, buttonReview, buttonPause, appButton, copyButton, updateButton, revokeButton, closeButton} {
		if h != 0 {
			user32.NewProc("InvalidateRect").Call(h, 0, 1)
		}
	}
}
func newFont(px int, weight uintptr) uintptr {
	face, _ := syscall.UTF16PtrFromString("Segoe UI")
	h, _, _ := gdi32.NewProc("CreateFontW").Call(uintptr(int64(-int(px*int(dpi)/96))), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(face)))
	runtime.KeepAlive(face)
	return h
}
func font(h, f uintptr)   { user32.NewProc("SendMessageW").Call(h, 0x30, f, 1) }
func scale(i int) uintptr { return uintptr(i * int(dpi) / 96) }
func position(h uintptr, x, y, w, z int) {
	if w < 1 {
		w = 1
	}
	if z < 1 {
		z = 1
	}
	user32.NewProc("MoveWindow").Call(h, scale(x), scale(y), scale(w), scale(z), 1)
}
func layoutDashboard() {
	if headerLabel == 0 {
		return
	}
	var r uiRect
	user32.NewProc("GetClientRect").Call(hwnd, uintptr(unsafe.Pointer(&r)))
	w := int(r.right) * 96 / int(dpi)
	h := int(r.bottom) * 96 / int(dpi)
	inner := w - 48
	third := (inner - 24) / 3
	position(headerLabel, 24, 16, inner-142, 39)
	position(themeButton, w-154, 19, 130, 38)
	position(statusLabel, 24, 67, inner, 29)
	position(detailLabel, 24, 101, inner, 90)
	position(buttonReview, 24, 204, third, 44)
	position(buttonPause, 36+third, 204, third, 44)
	position(appButton, 48+2*third, 204, third, 44)
	for i, ctl := range policyBoxes {
		position(ctl, 24+(i%2)*(inner/2), 256+(i/2)*28, inner/2-8, 27)
	}
	position(psAskBox,24,316,inner/2-8,27)
 position(psAdminBox,24+inner/2,316,inner/2-8,27)
 position(psSessionButton,24,346,inner/2-8,32)
 position(psStopButton,24+inner/2,346,inner/2-8,32)
 position(psTerminalButton,24,382,inner/2-8,32)
 position(psAdminTerminalButton,24+inner/2,382,inner/2-8,32)
 position(reportLabel, 24, 426, inner-180, 26)
	position(copyButton, w-200, 419, 176, 40)
	bottom := h - 122
	available := bottom - 468
	if available < 130 {
		available = 130
	}
	reportHeight := available * 3 / 5
	logHeight := available - reportHeight - 30
	position(reportBox, 24, 468, inner, reportHeight)
	position(logLabel, 24, 474+reportHeight, inner, 24)
	position(logBox, 24, 500+reportHeight, inner, logHeight)
	position(hashLabel, 24, h-112, inner, 24)
	position(hashBox, 24, h-85, inner-184, 34)
	position(updateButton, w-200, h-85, 176, 34)
	position(revokeButton, 24, h-44, third, 32)
	position(keyButton, 36+third, h-44, third, 32)
	position(closeButton, w-154, h-44, 130, 32)
}
func makeDashboard() {
	v, _, _ := user32.NewProc("GetDpiForWindow").Call(hwnd)
	if v >= 96 && v <= 384 {
		dpi = uint32(v)
	}
	uiFont = newFont(17, 400)
	headingFont = newFont(26, 600)
	const editable = 0x10000 | 0x800000 | 0x80
	const readOnlyMulti = 0x10000 | 0x800000 | 0x200000 | 0x4 | 0x40 | 0x800 | 0x1000
	for i, label := range []string{"Pfadprüfung automatisch", "Programminventur automatisch", "PrintWerk-Diagnose automatisch", "Systeminstallation anfragen (UAC)"} {
		policyBoxes[i] = makeControl("BUTTON", label, 0x10003, 0, 0, 0, 0, uintptr(120+i))
		font(policyBoxes[i], uiFont)
	}
	psAskBox=makeControl("BUTTON","PowerShell: vorher nachfragen",0x10003,0,0,0,0,125)
 psAdminBox=makeControl("BUTTON","PowerShell: Administrator erlauben",0x10003,0,0,0,0,126)
 psSessionButton=makeControl("BUTTON","PS-Sitzungskennung kopieren",0x10000,0,0,0,0,127)
 psStopButton=makeControl("BUTTON","PowerShell abbrechen",0x10000,0,0,0,0,128)
 psTerminalButton=makeControl("BUTTON","PowerShell lokal öffnen",0x10000,0,0,0,0,129)
 psAdminTerminalButton=makeControl("BUTTON","PowerShell lokal als Admin öffnen",0x10000,0,0,0,0,130)
 for _,h:=range []uintptr{psAskBox,psAdminBox,psSessionButton,psStopButton,psTerminalButton,psAdminTerminalButton}{font(h,uiFont)}
 psRefresh()
 keyButton = makeControl("BUTTON", "Update-Schlüssel setzen", 0x1000b, 0, 0, 0, 0, 124)
	font(keyButton, uiFont)
	headerLabel = makeControl("STATIC", "Grätzl  ·  Software TestLab 0.5.0", 0, 0, 0, 0, 0, 0)
	themeButton = makeControl("BUTTON", "Design: System", 0x1000b, 0, 0, 0, 0, 110)
	statusLabel = makeControl("STATIC", "", 0, 0, 0, 0, 0, 0)
	detailLabel = makeControl("EDIT", "", readOnlyMulti, 0, 0, 0, 0, 201)
	buttonReview = makeControl("BUTTON", "Auftrag prüfen", 0x1000b, 0, 0, 0, 0, 102)
	buttonPause = makeControl("BUTTON", "Pause", 0x1000b, 0, 0, 0, 0, 101)
	appButton = makeControl("BUTTON", "Testprogramm wählen", 0x1000b, 0, 0, 0, 0, 105)
	reportLabel = makeControl("STATIC", "Auftrag / Ergebnisbericht · schreibgeschützt", 0, 0, 0, 0, 0, 0)
	reportBox = makeControl("EDIT", "", readOnlyMulti, 0, 0, 0, 0, 202)
	copyButton = makeControl("BUTTON", "Alles kopieren", 0x1000b, 0, 0, 0, 0, 106)
	logLabel = makeControl("STATIC", "Lokales Installationsprotokoll · bleibt auf diesem PC", 0, 0, 0, 0, 0, 0)
	logBox = makeControl("EDIT", "", readOnlyMulti, 0, 0, 0, 0, 203)
	hashLabel = makeControl("STATIC", "Update / PowerShell: unabhängiger SHA-256 oder öffentlicher Schlüssel", 0, 0, 0, 0, 0, 0)
	hashBox = makeControl("EDIT", "", editable, 0, 0, 0, 0, 204)
	user32.NewProc("SendMessageW").Call(hashBox, 0xc5, 64, 0)
	updateButton = makeControl("BUTTON", "Update prüfen", 0x1000b, 0, 0, 0, 0, 107)
	revokeButton = makeControl("BUTTON", "Freigaben widerrufen", 0x1000b, 0, 0, 0, 0, 103)
	closeButton = makeControl("BUTTON", "Beenden", 0x1000b, 0, 0, 0, 0, 104)
	for _, h := range []uintptr{themeButton, statusLabel, detailLabel, buttonReview, buttonPause, appButton, reportLabel, reportBox, copyButton, logLabel, logBox, hashLabel, hashBox, updateButton, revokeButton, closeButton} {
		font(h, uiFont)
	}
	font(headerLabel, headingFont)
	if c, _, e := stateDirs(); e == nil {
		if b, e := readRegular(filepath.Join(filepath.Dir(c), "theme.txt"), 16); e == nil {
			for i, n := range []string{"System", "Day", "Comfort", "Night"} {
				if string(b) == n {
					themeMode = i
				}
			}
		}
	}
	setText(themeButton, "Design: "+[]string{"System", "Day", "Comfort", "Night"}[themeMode])
	applyTheme()
	layoutDashboard()
}
func getText(h uintptr) string {
	n, _, _ := user32.NewProc("GetWindowTextLengthW").Call(h)
	if n > 65536 {
		return ""
	}
	b := make([]uint16, n+1)
	user32.NewProc("GetWindowTextW").Call(h, uintptr(unsafe.Pointer(&b[0])), n+1)
	return syscall.UTF16ToString(b)
}
func setEdit(h uintptr, v string, old *string) {
	if v == *old {
		return
	}
	focus, _, _ := user32.NewProc("GetFocus").Call()
	if focus == h && *old != "" {
		return
	}
	setText(h, strings.ReplaceAll(strings.ReplaceAll(v, "\r\n", "\n"), "\n", "\r\n"))
	*old = v
}
func copyUnicode(text string) bool {
	a, e := syscall.UTF16FromString(strings.ReplaceAll(text, "\x00", ""))
	if e != nil {
		return false
	}
	u := user32
	k := kernel32
	ok, _, _ := u.NewProc("OpenClipboard").Call(hwnd)
	if ok == 0 {
		return false
	}
	defer u.NewProc("CloseClipboard").Call()
	mem, _, _ := k.NewProc("GlobalAlloc").Call(0x2, uintptr(len(a)*2))
	if mem == 0 {
		return false
	}
	ptr, _, _ := k.NewProc("GlobalLock").Call(mem)
	if ptr == 0 {
		k.NewProc("GlobalFree").Call(mem)
		return false
	}
	k.NewProc("lstrcpyW").Call(ptr, uintptr(unsafe.Pointer(&a[0])))
	runtime.KeepAlive(a)
	k.NewProc("GlobalUnlock").Call(mem)
	if ok, _, _ := u.NewProc("EmptyClipboard").Call(); ok == 0 {
		k.NewProc("GlobalFree").Call(mem)
		return false
	}
	if ok, _, _ := u.NewProc("SetClipboardData").Call(13, mem); ok == 0 {
		k.NewProc("GlobalFree").Call(mem)
		return false
	}
	return true
}
func copyDashboard() {
	s, _ := statusText.Load().(string)
	d, _ := detailText.Load().(string)
	if paused.Load() {
		s = "PAUSIERT – keine neuen Aufträge"
	}
	if copyUnicode("Grätzl Software TestLab 0.5.0\r\n" + s + "\r\n" + d + "\r\n\r\nErgebnisbericht:\r\n" + reportText.get() + "\r\nLokales Protokoll:\r\n" + localLog()) {
		setText(copyButton, "Kopiert ✓")
	} else {
		info(hwnd, "Zwischenablage nicht verfügbar.")
	}
}
func cycleTheme() {
	themeMode = (themeMode + 1) % 4
	n := []string{"System", "Day", "Comfort", "Night"}[themeMode]
	setText(themeButton, "Design: "+n)
	applyTheme()
	if c, _, e := stateDirs(); e == nil {
		p := filepath.Join(filepath.Dir(c), "theme.txt")
		if st, e := os.Lstat(p); e == nil && (!st.Mode().IsRegular() || unsafeLink(st)) {
			return
		}
		_ = os.WriteFile(p, []byte(n), 0600)
	}
}
func tickDashboard(s, d string) {
	setEdit(detailLabel, d, &lastDetail)
	setEdit(reportBox, reportText.get(), &lastReport)
	setEdit(logBox, localLog(), &lastLog)
	if s != lastStatus {
		setText(statusLabel, s)
		lastStatus = s
	}
	refreshPolicyUI()
 psRefresh()
 n := updateName.get()
	if n != "" {
		setText(updateButton, "Update verfügbar")
	} else {
		setText(updateButton, "Update prüfen")
	}
	user32.NewProc("EnableWindow").Call(updateButton, boolNum(!busy.Load()))
}

// Deliberate user-mediated update: verify the exact locally entered independent
// SHA, stage a copy outside Drive, mark it as downloaded, show the file in Explorer.
// This never executes a cloud-delivered binary automatically; user starts the
// verified setup with normal Windows security prompts after TestLab closes.
func queuePolicyToggle(index uint32) {
	if index >= 4 || busy.Load() || policyRequest.Load() != 0 {
		refreshPolicyUI()
		return
	}
	b := policyState.Load() ^ (1 << index)
	policyRequest.CompareAndSwap(0, 0x80000000|b)
	refreshPolicyUI()
}
func refreshPolicyUI() {
	b := policyState.Load()
	if q := policyRequest.Load(); q != 0 {
		b = q & policyMask
	}
	for i, h := range policyBoxes {
		if h != 0 {
			user32.NewProc("SendMessageW").Call(h, 0xf1, boolNum(b&(1<<i) != 0), 0)
			user32.NewProc("EnableWindow").Call(h, boolNum(!busy.Load() && policyRequest.Load() == 0))
		}
	}
	user32.NewProc("EnableWindow").Call(keyButton, boolNum(!busy.Load()))
}
func enrollPublisherFromUI() {
	s := strings.ToLower(strings.TrimSpace(getText(hashBox)))
	if _, e := parseUpdateKey(s); e != nil {
		info(hwnd, "Öffentlichen Ed25519-Schlüssel (64 Hex-Zeichen) aus unabhängig bestätigter Quelle in das Update-Feld einfügen.")
		return
	}
	if !ask(hwnd, "Diesen öffentlichen Schlüssel dauerhaft als Update-Herausgeber vertrauen?\n\n"+s+"\n\nNur einen unabhängig bestätigten Schlüssel verwenden. Kein Schlüssel aus dem Austauschordner.") {
		return
	}
	if e := enrollUpdateKey(s); e != nil {
		info(hwnd, "Schlüssel nicht gespeichert. Vorhandenes Vertrauen wird nicht überschrieben.")
		return
	}
	setText(hashBox, "")
	info(hwnd, "Update-Schlüssel lokal gespeichert. Signierte Updates brauchen keinen manuellen Hash mehr.")
}
func reviewUpdate() {
	if busy.Load() || policyRequest.Load() != 0 || clearRequested.Load() {
		return
	}
	n, e := availableTrustedUpdate(exchangeDir)
	if e != nil {
		info(hwnd, e.Error())
		return
	}
	if n == "" {
		info(hwnd, "Keine neuere Setup-Datei im Austauschordner gefunden.")
		return
	}
	key, trustErr := loadUpdateKey()
	var b []byte
	var expected string
	if trustErr == nil {
		b, expected, e = signedUpdate(exchangeDir, n, key)
		if e != nil {
			info(hwnd, "Signiertes Update abgelehnt: "+e.Error())
			return
		}
	} else if os.IsNotExist(trustErr) {
		expected = strings.ToLower(strings.TrimSpace(getText(hashBox)))
		if !nonceRE.MatchString(expected) {
			info(hwnd, "Unabhängigen SHA-256 eingeben oder einmalig den öffentlichen Update-Schlüssel setzen.")
			return
		}
		b, e = verifiedUpdate(exchangeDir, n, expected)
		if e != nil {
			info(hwnd, e.Error())
			return
		}
		if !ask(hwnd, "Unsignierten privaten Testkandidaten vorbereiten?\n\n"+n+"\nSHA-256: "+expected+"\n\nSetup wird nur im Explorer angezeigt. Windows-Sicherheitswarnungen nicht umgehen.") {
			return
		}
	} else {
		info(hwnd, "Lokaler Update-Vertrauensanker ungültig; kein Rückfall auf ungesicherte Updates.")
		return
	}
	// Stop new work before staging; worker checks pause. If a job began meanwhile, abort.
	wasPaused := paused.Swap(true)
	prepared := false
	defer func() {
		if !prepared {
			paused.Store(wasPaused)
		}
	}()
	if busy.Load() {
		info(hwnd, "Auftrag läuft; Update nicht gestartet.")
		return
	}
	c, _, e := stateDirs()
	if e != nil {
		info(hwnd, e.Error())
		return
	}
	dir, e := os.MkdirTemp(filepath.Dir(c), "update-")
	if e != nil {
		info(hwnd, e.Error())
		return
	}
	p := filepath.Join(dir, n)
	if e = os.WriteFile(p, b, 0600); e == nil {
		e = os.WriteFile(p+":Zone.Identifier", []byte("[ZoneTransfer]\r\nZoneId=3\r\n"), 0600)
	}
	if e == nil {
		var check []byte
		check, e = readRegular(p, 32*1024*1024)
		if e == nil && digest(check) != expected {
			e = fmt.Errorf("Kopie verändert")
		}
	}
	if e != nil {
		_ = os.Remove(p)
		_ = os.Remove(dir)
		info(hwnd, "Update nicht vorbereitet: "+e.Error())
		return
	}
	// Signed packages are launched only from the user's Update click, after the
	// worker has stopped and the old instance has released its mutex. Legacy
	// unsigned candidates still require a manual launch in Explorer.
	if trustErr == nil {
		updateHandoff.path, updateHandoff.sha = p, expected
		prepared = true
		user32.NewProc("PostMessageW").Call(hwnd, 0x10, 0, 0)
		return
	}
	// Open directory only, no executable launch or shell command arguments.
	verb, _ := syscall.UTF16PtrFromString("open")
	target, _ := syscall.UTF16PtrFromString(dir)
	r, _, _ := shell32.NewProc("ShellExecuteW").Call(hwnd, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(target)), 0, 0, 1)
	runtime.KeepAlive(verb)
	runtime.KeepAlive(target)
	if r <= 32 {
		info(hwnd, "Explorer konnte nicht geöffnet werden. Geprüfte Datei: "+p)
		return
	}
	prepared = true
	info(hwnd, "Update vorbereitet. TestLab wird jetzt geschlossen. Öffnen Sie anschließend die geprüfte Setup-Datei im Explorer. Ihre Berichte und Einstellungen bleiben erhalten.")
	user32.NewProc("PostMessageW").Call(hwnd, 0x10, 0, 0)
}

// Owner-drawn buttons retain native BUTTON keyboard/focus/accessibility semantics.
type drawItem struct {
	ctlType, ctlID, itemID, action, state uint32
	item, dc                              uintptr
	rect                                  uiRect
	data                                  uintptr
}

func drawDashboardButton(l uintptr) bool {
	if l == 0 {
		return false
	}
	var d drawItem
	if bgBrush == 0 || uiFont == 0 {
		return false
	}
	syscall.NewLazyDLL("ntdll.dll").NewProc("RtlMoveMemory").Call(uintptr(unsafe.Pointer(&d)), l, unsafe.Sizeof(d))
	if d.ctlType != 4 {
		return false
	}
	g, u := gdi32, user32
	fg, fill := colors[2], colors[1]
	border := rgb(104, 111, 117)
	primary := d.ctlID == 102 || d.ctlID == 107
	if colors[0] == rgb(23, 33, 45) {
		border = rgb(113, 134, 150)
	}
	if primary {
		fill = colors[4]
		fg = rgb(250, 250, 248)
		if colors[0] == rgb(23, 33, 45) {
			fg = rgb(23, 33, 45)
		}
		border = fill
	}
	if highContrast() {
		fill, _, _ = u.NewProc("GetSysColor").Call(15)
		fg, _, _ = u.NewProc("GetSysColor").Call(18)
		border = fg
		if primary {
			fill, _, _ = u.NewProc("GetSysColor").Call(13)
			fg, _, _ = u.NewProc("GetSysColor").Call(14)
			border = fg
		}
	}
	if d.state&4 != 0 {
		fill = colors[1]
		fg = colors[3]
		border = colors[3]
	}
	u.NewProc("FillRect").Call(d.dc, uintptr(unsafe.Pointer(&d.rect)), bgBrush)
	brush, _, _ := g.NewProc("CreateSolidBrush").Call(fill)
	pen, _, _ := g.NewProc("CreatePen").Call(0, 1, border)
	oldB, _, _ := g.NewProc("SelectObject").Call(d.dc, brush)
	oldP, _, _ := g.NewProc("SelectObject").Call(d.dc, pen)
	g.NewProc("RoundRect").Call(d.dc, uintptr(d.rect.left), uintptr(d.rect.top), uintptr(d.rect.right), uintptr(d.rect.bottom), scale(10), scale(10))
	g.NewProc("SelectObject").Call(d.dc, oldP)
	g.NewProc("SelectObject").Call(d.dc, oldB)
	g.NewProc("DeleteObject").Call(pen)
	g.NewProc("DeleteObject").Call(brush)
	oldF, _, _ := g.NewProc("SelectObject").Call(d.dc, uiFont)
	g.NewProc("SetBkMode").Call(d.dc, 1)
	g.NewProc("SetTextColor").Call(d.dc, fg)
	text, _ := syscall.UTF16PtrFromString(getText(d.item))
	r := d.rect
	r.left += int32(scale(5))
	r.right -= int32(scale(5))
	if d.state&1 != 0 {
		r.top++
		r.bottom++
	}
	u.NewProc("DrawTextW").Call(d.dc, uintptr(unsafe.Pointer(text)), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x00000800|0x20|0x4|0x1|0x8000)
	runtime.KeepAlive(text)
	g.NewProc("SelectObject").Call(d.dc, oldF)
	if d.state&0x10 != 0 {
		r = d.rect
		r.left += 3
		r.top += 3
		r.right -= 3
		r.bottom -= 3
		u.NewProc("DrawFocusRect").Call(d.dc, uintptr(unsafe.Pointer(&r)))
	}
	return true
}

// Only invoked on the UI thread after shutdown of the current instance.
func launchVerifiedHandoff() {
	p, h := updateHandoff.path, updateHandoff.sha
	if p == "" {
		return
	}
	b, e := readRegular(p, 32*1024*1024)
	if e != nil || digest(b) != h {
		info(0, "Update-Kopie verändert; Setup nicht gestartet. Alte Version bleibt erhalten.")
		return
	}
	verb, _ := syscall.UTF16PtrFromString("open")
	target, _ := syscall.UTF16PtrFromString(p)
	dir, _ := syscall.UTF16PtrFromString(filepath.Dir(p))
	r, _, _ := shell32.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(target)), 0, uintptr(unsafe.Pointer(dir)), 1)
	runtime.KeepAlive(verb)
	runtime.KeepAlive(target)
	runtime.KeepAlive(dir)
	if r <= 32 {
		info(0, "Setup nicht gestartet. Alte Version bleibt über das Startmenü verfügbar.")
	}
}
