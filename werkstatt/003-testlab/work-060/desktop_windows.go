//go:build windows

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var user32 = syscall.NewLazyDLL("user32.dll")
var kernel32 = syscall.NewLazyDLL("kernel32.dll")
var gdi32 = syscall.NewLazyDLL("gdi32.dll")
var shell32 = syscall.NewLazyDLL("shell32.dll")

func msg(owner uintptr, s string, flags uintptr) uintptr {
	p, _ := syscall.UTF16PtrFromString(s)
	t, _ := syscall.UTF16PtrFromString("Grätzl Software TestLab")
	r, _, _ := user32.NewProc("MessageBoxW").Call(owner, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(t)), flags)
	runtime.KeepAlive(p)
	runtime.KeepAlive(t)
	return r
}
func ask(owner uintptr, s string) bool { return msg(owner, s, 0x24|0x100|0x10000) == 6 }
func info(owner uintptr, s string)     { msg(owner, s, 0x40) }
func setText(h uintptr, s string) {
	p, _ := syscall.UTF16PtrFromString(s)
	user32.NewProc("SetWindowTextW").Call(h, uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
}
func pickFolder(owner uintptr) string {
	type browse struct {
		owner, root      uintptr
		display          *uint16
		title            *uint16
		flags            uint32
		callback, lparam uintptr
		image            int32
	}
	var d [260]uint16
	t, _ := syscall.UTF16PtrFromString("TestLab-Austauschordner wählen")
	b := browse{owner: owner, display: &d[0], title: t, flags: 0x41}
	pidl, _, _ := shell32.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&b)))
	if pidl == 0 {
		return ""
	}
	defer syscall.NewLazyDLL("ole32.dll").NewProc("CoTaskMemFree").Call(pidl)
	var path [260]uint16
	ok, _, _ := shell32.NewProc("SHGetPathFromIDListW").Call(pidl, uintptr(unsafe.Pointer(&path[0])))
	if ok == 0 {
		return ""
	}
	return syscall.UTF16ToString(path[:])
}

type wndClass struct {
	size, style                        uint32
	wndProc                            uintptr
	clsExtra, wndExtra                 int32
	instance, icon, cursor, background uintptr
	menu, class                        *uint16
	iconSmall                          uintptr
}
type point struct{ x, y int32 }
type winMsg struct {
	hwnd           uintptr
	message        uint32
	wparam, lparam uintptr
	time           uint32
	pt             point
	private        uint32
}

var hwnd, statusLabel, detailLabel, buttonPause, buttonReview uintptr
var paused, busy, reviewRequested, clearRequested, appRequested atomic.Bool
var policyState, policyRequest atomic.Uint32
var statusText, detailText atomic.Value
var lastAction string
var stop context.CancelFunc
var config desktopConfig
var exchangeDir string

func setStatus(s, d string) { statusText.Store(s); detailText.Store(d) }
func recordLast(p pending, outbox string, e error) {
	if e != nil {
		lastAction = p.j.Operation + ": Übertragung/Ausführung offen"
		return
	}
	b, x := readRegular(resultPath(outbox, p.j), 65536)
	var r Result
	if x != nil || json.Unmarshal(b, &r) != nil || r.JobSHA != digest(p.raw) {
		lastAction = p.j.Operation + ": Ergebnis nicht lesbar"
		return
	}
	lastAction = p.j.Operation + ": " + r.Status
	reportText.set(string(b))
}
func makeControl(class, text string, style uintptr, x, y, w, h, id uintptr) uintptr {
	a, _ := syscall.UTF16PtrFromString(class)
	b, _ := syscall.UTF16PtrFromString(text)
	p, _, _ := user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)), style|0x50000000, x, y, w, h, hwnd, id, 0, 0)
	runtime.KeepAlive(a)
	runtime.KeepAlive(b)
	font, _, _ := gdi32.NewProc("GetStockObject").Call(17)
	user32.NewProc("SendMessageW").Call(p, 0x30, font, 1)
	return p
}
func wndProc(h uintptr, m uint32, w, l uintptr) uintptr {
	switch m {
	case 0x111:
		switch w & 0xffff {
		case 101:
			paused.Store(!paused.Load())
		case 102:
			if !paused.Load() && !busy.Load() {
				reviewRequested.Store(true)
			}
		case 103:
			if !busy.Load() && ask(h, "Alle gespeicherten Werkzeug-, App- und Diagnosefreigaben widerrufen? Laufende Aufträge bleiben unverändert.") {
				revokePS(); clearRequested.Store(true)
			}
		case 120, 121, 122, 123:
			queuePolicyToggle(uint32(w&0xffff) - 120)
		case 125:
				psToggleAuto(policyPSUser)
			case 126:
				psToggleAuto(policyPSAdmin)
			case 128:
				psCancel.Store(true)
  case 129: openPSTerminal(false)
  case 130: openPSTerminal(true)
  case 124:
			if !busy.Load() {
				enrollPublisherFromUI()
			}
		case 106:
			copyDashboard()
		case 107:
			reviewUpdate()
		case 110:
			cycleTheme()
		case 105:
			if !busy.Load() {
				appRequested.Store(true)
			}
		case 104:
			if !busy.Load() {
				user32.NewProc("PostMessageW").Call(h, 0x10, 0, 0)
			}
		}
		return 0
	case 0x113:
		s, _ := statusText.Load().(string)
		d, _ := detailText.Load().(string)
		if paused.Load() {
			s = "PAUSIERT – keine neuen Aufträge"
			setText(buttonPause, "Fortsetzen")
		} else {
			setText(buttonPause, "Pause")
		}
		tickDashboard(s, d)
		user32.NewProc("EnableWindow").Call(buttonReview, boolNum(!paused.Load() && !busy.Load()))
		return 0
	case 0x2b: // WM_DRAWITEM
		if drawDashboardButton(l) {
			return 1
		}
	case 0x5: // WM_SIZE
		layoutDashboard()
		return 0
	case 0x14: // WM_ERASEBKGND
		if bgBrush != 0 {
			var r uiRect
			user32.NewProc("GetClientRect").Call(h, uintptr(unsafe.Pointer(&r)))
			user32.NewProc("FillRect").Call(w, uintptr(unsafe.Pointer(&r)), bgBrush)
			return 1
		}
	case 0x138, 0x133: // static/read-only edit and editable text
		if bgBrush != 0 {
			gdi32.NewProc("SetTextColor").Call(w, colors[2])
			if l == detailLabel || l == reportBox || l == logBox || l == hashBox {
				gdi32.NewProc("SetBkColor").Call(w, colors[1])
				return surfaceBrush
			}
			gdi32.NewProc("SetBkColor").Call(w, colors[0])
			return bgBrush
		}
	case 0x1a, 0x15: // settings / system color changed
		if headerLabel != 0 {
			applyTheme()
		}
	case 0x24: // WM_GETMINMAXINFO
		if l != 0 {
			var p [10]int32
			move := syscall.NewLazyDLL("ntdll.dll").NewProc("RtlMoveMemory")
			move.Call(uintptr(unsafe.Pointer(&p)), l, unsafe.Sizeof(p))
			p[6] = int32(scale(810))
			p[7] = int32(scale(895))
			move.Call(l, uintptr(unsafe.Pointer(&p)), unsafe.Sizeof(p))
		}
		return 0
	case 0x10:
		paused.Store(true)
		if busy.Load() {
			info(h, "Ein Auftrag läuft noch. Bitte zuerst abschließen lassen. Pause verhindert neue Aufträge.")
			return 0
		}
		if stop != nil {
			stop()
		}
		user32.NewProc("DestroyWindow").Call(h)
		return 0
	case 2:
		user32.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	r, _, _ := user32.NewProc("DefWindowProcW").Call(h, uintptr(m), w, l)
	return r
}
func boolNum(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}
func localReview(dir, claims, outbox string, p pending, manual bool) bool {
 if p.j.Schema == 4 {return psReview(dir,claims,outbox,p,manual)}
	if scope, ok := diagnosticScope(p.j.Operation); ok {
		if !diagnosticApproved(config, p.j.Operation) {
			if !manual {
				return false
			}
			if !ask(hwnd, "Festes Diagnoseprofil: "+p.j.Operation+"\n\n"+scope+"\n\nNur lesend, keine Installation, keine Adminrechte, keine beliebigen Skripte. Bereinigter Bericht an Google Drive.\nDieses Profil künftig automatisch erlauben? Widerruf jederzeit über Freigaben widerrufen.\n\nAuftrag: "+p.j.ID) {
				return finishBlocked(dir, claims, outbox, p, "REJECTED", "Local diagnostic approval declined")
			}
			next := config
			if !approveDiagnostic(&next, p.j.Operation) {
				return false
			}
			if e := saveDesktop(next); e != nil {
				info(hwnd, "Freigabe nicht gespeichert; kein Auftrag ausgeführt.")
				return false
			}
			config = next
			policyState.Store(policyBits(config))
		}
		var action func(Job, []byte) Result
		switch p.j.Operation {
		case "PATHMAP":
			action = func(j Job, b []byte) Result { return pathmapResult(dir, j, b) }
		case "PRINTWERK_LOG":
			action = printwerkLogResult
		case "APP_INVENTORY":
			action = appInventoryResult
		default:
			return false
		}
		setStatus("Diagnose läuft", p.j.Operation)
		e := processWithLocal(context.Background(), dir, claims, outbox, p, false, action)
		recordLast(p, outbox, e)
		if e != nil {
			setStatus("Diagnose/Transfer offen", e.Error())
		}
		return true
	}
	if p.j.Operation == "APP_SELFTEST" {
		if config.App.Path == "" {
			if manual {
				info(hwnd, "Zuerst eigenes Testprogramm wählen.")
			}
			return false
		}
		a := config.App
		if a.SHA != p.j.AppSHA {
			return finishBlocked(dir, claims, outbox, p, "BLOCKED", "Job does not match enrolled application hash")
		}
		setStatus("App-Selbsttest läuft", "Festes Profil --self-test")
		e := processWithLocal(context.Background(), dir, claims, outbox, p, false, func(j Job, b []byte) Result { return selftestResult(j, b, a) })
		recordLast(p, outbox, e)
		if e != nil {
			setStatus("Auftrag offen", e.Error())
		}
		return true
	}
	t, ok := lookupTool(p.j.ToolID)
	if !ok {
		return false
	}
	var action func(Job, []byte) Result
	if p.j.Operation == "TOOL_VERSION" {
		a, approved := approvedTool(config, t)
		if !approved {
			if !manual {
				return false
			}
			c := candidates(t)
			if len(c) != 1 {
				info(hwnd, "Kein eindeutiger Kandidat. Bitte das bekannte lokale Werkzeug auswählen: "+t.Exe)
				chosen := pickExe(hwnd)
				if !strings.EqualFold(filepath.Base(chosen), t.Exe) {
					return finishBlocked(dir, claims, outbox, p, "BLOCKED", "No unambiguous local tool selected")
				}
				c = []string{chosen}
			}
			h, e := fileDigest(c[0])
			if e != nil {
				info(hwnd, "Werkzeugdatei kann nicht geprüft werden.")
				return false
			}
			if !ask(hwnd, "Vertrauenswürdiges lokales Werkzeug freigeben?\n\n"+t.Display+"\n"+c[0]+"\nSHA-256: "+h+"\n\nNur festes Versionskommando, ohne Shell. Diese Dateiversion darf künftig automatisch geprüft werden. Keine Installation.") {
				return finishBlocked(dir, claims, outbox, p, "REJECTED", "Local tool approval declined")
			}
			a = approval{c[0], h}
			config.Tools[t.ID] = a
			if e = saveDesktop(config); e != nil {
				delete(config.Tools, t.ID)
				info(hwnd, "Freigabe konnte nicht gespeichert werden.")
				return false
			}
		}
		action = func(j Job, b []byte) Result { return toolResult(j, b, a.Path, a.SHA) }
	} else if p.j.Operation == "INSTALL_REQUEST" {
		if !manual {
			return false
		}
		if !allowInstallRequest(config, t) {
			return finishBlocked(dir, claims, outbox, p, "BLOCKED", "System-wide installation requests disabled locally")
		}
		if len(candidates(t)) > 0 {
			return finishBlocked(dir, claims, outbox, p, "BLOCKED", "Existing tool candidate; run version check first")
		}
		if wingetPath() == "" {
			return finishBlocked(dir, claims, outbox, p, "BLOCKED", "WinGet unavailable")
		}
		scopeText := "Nur Benutzerbereich."
		if installScope(t) == "machine" {
			scopeText = "Systemweite Installation (Administratorrechte können durch Windows/UAC angefragt werden). TestLab selbst bleibt ohne erhöhte Rechte."
		}
		if !ask(hwnd, "Installation jetzt zulassen?\n\nPaket: "+t.Package+"\nVersion: "+p.j.ToolVersion+"\nQuelle: WinGet\n"+scopeText+" Kein Upgrade, keine automatische Lizenzannahme.\n\nJob: "+p.j.ID+"\nAuftrags-Hash: "+digest(p.raw)+"\n\nWindows-Installer kann Abhängigkeiten installieren und weitere Bestätigungen verlangen. Nur fortfahren, wenn Quelle und Version geprüft sind.") {
			return finishBlocked(dir, claims, outbox, p, "REJECTED", "Local installation approval declined")
		}
		action = installResult
	} else {
		return false
	}
	setStatus("Auftrag läuft", p.j.Operation+" / "+t.Display)
	e := processWithLocal(context.Background(), dir, claims, outbox, p, false, action)
	recordLast(p, outbox, e)
	if e != nil {
		setStatus("Auftrag/Transfer nicht abgeschlossen", e.Error())
	} else {
		setStatus("Auftrag bearbeitet", p.j.ID)
	}
	return true
}
func loopDesktop(ctx context.Context, dir string) {
	claims, outbox, e := stateDirs()
	if e != nil {
		setStatus("Statusordner nicht verfügbar", e.Error())
		return
	}
	reportText.set(latestReport(outbox))
	recovered, helperRefused := false, false
	defer stopHelper()
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		if request := policyRequest.Load(); request != 0 {
			next := config
			if applyPolicy(&next, request&policyMask) {
				if e := saveDesktop(next); e != nil {
					paused.Store(true)
					info(hwnd, "Freigabe konnte nicht gespeichert werden. TestLab pausiert.")
				} else {
					config = next
					policyState.Store(policyBits(config))
				}
			}
			policyRequest.Store(0)
		}
		if clearRequested.Swap(false) {
			config.Tools = map[string]approval{}
			config.App = approval{}
			revokeDiagnostics(&config)
			config.AdminInstallRequests = false
			config.PSAutoUser, config.PSAutoAdmin = false, false
			policyState.Store(policyBits(config))
			if e := saveDesktop(config); e != nil {
				paused.Store(true)
				setStatus("Freigaben nicht gespeichert – pausiert", e.Error())
				info(hwnd, "Widerruf konnte nicht dauerhaft gespeichert werden. TestLab bleibt pausiert. Bitte nicht neu starten, bis Einstellungen repariert sind.")
			}
		}
		if appRequested.Swap(false) {
			busy.Store(true)
			enrollApp()
			busy.Store(false)
		}
		// One administrator helper per program start, only while its box is set.
		if !config.PSAutoAdmin {
			stopHelper()
			helperRefused = false
		} else if !helperRefused && !paused.Load() && policyRequest.Load() == 0 && !clearRequested.Load() && !helperAlive() {
			busy.Store(true)
			setStatus("Warte auf Windows-Freigabe", "Bitte die Windows-Abfrage für die Administrator-Automatik bestätigen.")
			helperRefused = startHelper() != nil
			busy.Store(false)
		}
		if !paused.Load() && policyRequest.Load() == 0 && !clearRequested.Load() {
			busy.Store(true)
			if _, e = checkedDir(dir); e != nil {
				setStatus("Austauschordner nicht verfügbar", "Warte auf Google Drive; keine neuen Aufträge")
			} else {
				retryOutbox(dir, outbox)
				if !recovered {
					if n := recoverInterrupted(dir, claims, outbox); n > 0 {
						lastAction = fmt.Sprintf("%d unterbrochene Aufträge gemeldet", n)
					}
					recovered = true
				}
				if n, e := availableTrustedUpdate(dir); e == nil {
					updateName.set(n)
				} else {
					updateName.set("")
				}
				jobs, e := pendingJobs(dir, claims, time.Now())
				if e != nil {
					setStatus("Auftragsordner nicht lesbar", e.Error())
				} else {
					for _, p := range jobs {
						if paused.Load() || ctx.Err() != nil || policyRequest.Load() != 0 || clearRequested.Load() {
							break
						}
						setStatus("Auftrag läuft", p.j.Operation)
						e = processPending(dir, claims, outbox, p)
						recordLast(p, outbox, e)
						if e != nil {
							setStatus("Auftrag/Transfer offen", e.Error())
						}
					}
					local, _ := pendingJobsMode(dir, claims, time.Now(), "local")
					manual := reviewRequested.Swap(false)
					for _, p := range local {
						if paused.Load() || ctx.Err() != nil || policyRequest.Load() != 0 || clearRequested.Load() {
							break
						}
						if localReview(dir, claims, outbox, p, manual) {
							break
						}
						if manual {
							break
						}
					}
					local, _ = pendingJobsMode(dir, claims, time.Now(), "local")
					user, admin := "AUS (fragt nach)", "AUS (fragt nach)"
					if config.PSAutoUser {
						user = "AN"
					}
					if config.PSAutoAdmin {
						admin = "AN"
						if !helperAlive() {
							admin = "wartet auf Windows-Freigabe – Häkchen aus- und wieder einschalten"
						}
					}
					setStatus("BEREIT – automatische Prüfungen aktiv", fmt.Sprintf("PowerShell-Automatik: %s · Administrator: %s\nAufträge offen: %d. Ordner lokal erreichbar; Cloud-Sync nicht garantiert.\nLetzter Auftrag: %s", user, admin, len(local), lastAction))
				}
			}
			busy.Store(false)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
func main() {
	if len(os.Args) > 1 && os.Args[1] == "--ps-admin" {
		adminPSMain()
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--ps-helper" {
		psHelperMain()
		return
	}
	runtime.LockOSThread()
	if !allowElevatedHost {
		if elevated, e := psElevated(); e != nil || elevated {
			info(0, "TestLab normal (nicht als Administrator) starten. Administratorrechte bekommen nur PowerShell-Aufträge, über die Windows-Abfrage.")
			return
		}
	}
 user32.NewProc("SetProcessDPIAware").Call()
	if v, _, _ := user32.NewProc("GetDpiForSystem").Call(); v >= 96 && v <= 384 {
		dpi = uint32(v)
	}
	ole := syscall.NewLazyDLL("ole32.dll")
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if int32(hr) >= 0 {
		defer ole.NewProc("CoUninitialize").Call()
	}
	if len(os.Args) > 1 && os.Args[1] == "--console" {
		consoleMain()
		return
	}
	mutexName, _ := syscall.UTF16PtrFromString(`Local\GraetzlTestLab_0_3`)
	m, _, err := kernel32.NewProc("CreateMutexW").Call(0, 1, uintptr(unsafe.Pointer(mutexName)))
	runtime.KeepAlive(mutexName)
	if m == 0 || err == syscall.Errno(183) {
		info(0, "TestLab läuft bereits oder konnte nicht gestartet werden.")
		return
	}
	defer func() {
		if m != 0 {
			kernel32.NewProc("ReleaseMutex").Call(m)
			kernel32.NewProc("CloseHandle").Call(m)
		}
	}()
	var e error
	config, e = loadDesktop()
	if e != nil {
		if !os.IsNotExist(e) {
			info(0, "Gespeicherte Einstellungen konnten nicht gelesen werden; keine automatische Ausführung.")
			return
		}
		found := discoverDesktop()
		dir := ""
		if len(found) == 1 {
			dir = found[0]
		} else {
			dir = pickFolder(0)
		}
		if _, e = checkedDir(dir); e != nil {
			info(0, "Kein gültiger TestLab-Austauschordner. Google Drive prüfen.")
			return
		}
		if !ask(0, "Einmalige Einrichtung\n\nOrdner: "+dir+"\n\nKünftige Starts: automatische Inventar-/Dateiprüfungen im gewählten Ordner. Nur lokal freigegebene Werkzeugversionen dürfen gestartet werden. Installationen erfordern immer Einzel-Freigabe.\n\nEinstellungen speichern und starten?") {
			return
		}
		config = desktopConfig{Dir: dir, Tools: map[string]approval{}}
		if e = saveDesktop(config); e != nil {
			info(0, "Einstellungen nicht gespeichert: "+e.Error())
			return
		}
	}
	if !strings.EqualFold(filepath.Base(config.Dir), folderName) || !filepath.IsAbs(config.Dir) {
		info(0, "Gespeicherter Austauschordner ungültig.")
		return
	}
	setStatus("STARTET", "Warte auf lokalen Austauschordner")
	instance, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	cls, _ := syscall.UTF16PtrFromString("GraetzlTestLabDesktop030")
	cursor, _, _ := user32.NewProc("LoadCursorW").Call(0, 32512)
	wc := wndClass{size: uint32(unsafe.Sizeof(wndClass{})), wndProc: syscall.NewCallback(wndProc), instance: instance, cursor: cursor, background: 6, class: cls}
	r, _, _ := user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	if r == 0 {
		info(0, "Fenster konnte nicht registriert werden.")
		return
	}
	title, _ := syscall.UTF16PtrFromString("Grätzl Software TestLab – 0.6.0 WORK")
	hwnd, _, _ = user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), 0x10CF0000, 60, 60, scale(960), scale(950), 0, 0, instance, 0)
	if hwnd == 0 {
		info(0, "Fenster konnte nicht geöffnet werden.")
		return
	}
	exchangeDir = config.Dir
	policyState.Store(policyBits(config))
	makeDashboard()
	user32.NewProc("SetTimer").Call(hwnd, 1, 500, 0)
	ctx, cancel := context.WithCancel(context.Background())
	stop = cancel
	defer cancel()
	done := make(chan struct{})
	go func() { defer close(done); loopDesktop(ctx, exchangeDir) }()
	var message winMsg
	for {
		res, _, _ := user32.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
		if int32(res) <= 0 {
			break
		}
		if handled, _, _ := user32.NewProc("IsDialogMessageW").Call(hwnd, uintptr(unsafe.Pointer(&message))); handled != 0 {
			continue
		}
		user32.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&message)))
		user32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&message)))
	}
	cancel()
	if updateHandoff.path != "" {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			info(0, "TestLab-Auftrag noch aktiv; Update nicht gestartet.")
			return
		}
		kernel32.NewProc("ReleaseMutex").Call(m)
		kernel32.NewProc("CloseHandle").Call(m)
		m = 0
		launchVerifiedHandoff()
	}
}

func finishBlocked(dir, claims, outbox string, p pending, status, reason string) bool {
	e := processWithLocal(context.Background(), dir, claims, outbox, p, false, func(j Job, b []byte) Result { return blockedLocal(j, b, status, reason) })
	recordLast(p, outbox, e)
	if e != nil {
		setStatus("Auftrag offen", e.Error())
	}
	return true
}
func pickExe(owner uintptr) string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole := syscall.NewLazyDLL("ole32.dll")
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if int32(hr) >= 0 {
		defer ole.NewProc("CoUninitialize").Call()
	}
	type ofn struct {
		size                      uint32
		owner, instance           uintptr
		filter, custom            *uint16
		maxCustom, filterIndex    uint32
		file                      *uint16
		maxFile                   uint32
		fileTitle                 *uint16
		maxFileTitle              uint32
		initial, title            *uint16
		flags                     uint32
		fileOffset, fileExtension uint16
		defExt                    *uint16
		customData, hook          uintptr
		template                  *uint16
		reserved                  uintptr
		reserved2, flagsEx        uint32
	}
	var f [32768]uint16
	filter := syscall.StringToUTF16("Programme (*.exe)")
	filter = append(filter, syscall.StringToUTF16("*.exe")...)
	filter = append(filter, 0)
	title, _ := syscall.UTF16PtrFromString("Vertrauenswürdiges lokales Programm wählen")
	o := ofn{size: uint32(unsafe.Sizeof(ofn{})), owner: owner, filter: &filter[0], file: &f[0], maxFile: uint32(len(f)), title: title, flags: 0x00001000 | 0x00000800 | 0x00080000 | 0x00000008}
	ok, _, _ := syscall.NewLazyDLL("comdlg32.dll").NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&o)))
	runtime.KeepAlive(filter)
	if ok == 0 {
		return ""
	}
	return syscall.UTF16ToString(f[:])
}
func enrollApp() {
	p := pickExe(hwnd)
	if p == "" {
		return
	}
	if !filepath.IsAbs(p) || !strings.EqualFold(filepath.Ext(p), ".exe") {
		info(hwnd, "Ungültige EXE")
		return
	}
	rel, e := filepath.Rel(config.Dir, p)
	if e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		info(hwnd, "Nicht direkt aus dem Austauschordner ausführen.")
		return
	}
	h, e := fileDigest(p)
	if e != nil {
		info(hwnd, "Datei nicht prüfbar.")
		return
	}
	if !ask(hwnd, "Eigenes, vertrauenswürdiges Testprogramm dauerhaft für --self-test freigeben?\n\n"+p+"\nSHA-256: "+h+"\n\nNur wenn diese Anwendung einen nicht-destruktiven Selbsttest unterstützt. Ausführung erfolgt auf diesem PC mit Ihren normalen Benutzerrechten, ohne Sandbox. Kein Installer. Keine beliebigen Parameter. Bei Änderung der Datei muss neu freigegeben werden.") {
		return
	}
	before := config.App
	config.App = approval{p, h}
	if e = saveDesktop(config); e != nil {
		config.App = before
		info(hwnd, "Freigabe nicht gespeichert.")
		return
	}
	info(hwnd, "Testprofil gespeichert. Ein APP_SELFTEST-Auftrag kann nun ohne erneute Texteingabe verarbeitet werden.")
}
