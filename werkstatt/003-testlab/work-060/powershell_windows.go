//go:build windows

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var psCancel, psRunning atomic.Bool
var psPreview atomicString
var psAutoBox, psAutoAdminBox, psStopButton, psTerminalButton, psAdminTerminalButton uintptr

// Fail closed if privilege state cannot be determined. Ordinary desktop must not be elevated.
func psElevated() (bool, error) {
	adv := syscall.NewLazyDLL("advapi32.dll")
	self, _, _ := kernel32.NewProc("GetCurrentProcess").Call()
	var token syscall.Handle
	ok, _, e := adv.NewProc("OpenProcessToken").Call(self, 0x0008, uintptr(unsafe.Pointer(&token)))
	if ok == 0 {
		return false, e
	}
	defer syscall.CloseHandle(token)
	var elevation, returned uint32
	ok, _, e = adv.NewProc("GetTokenInformation").Call(uintptr(token), 20, uintptr(unsafe.Pointer(&elevation)), 4, uintptr(unsafe.Pointer(&returned)))
	if ok == 0 || returned != 4 {
		return false, fmt.Errorf("cannot verify token elevation: %v", e)
	}
	return elevation != 0, nil
}
func psPath() (string, error) {
	var p [32768]uint16
	n, _, e := kernel32.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&p[0])), uintptr(len(p)))
	if n == 0 || n >= uintptr(len(p)) {
		return "", e
	}
	return filepath.Join(syscall.UTF16ToString(p[:n]), "WindowsPowerShell", "v1.0", "powershell.exe"), nil
}
func psLocalDir() (string, error) {
	c, _, e := stateDirs()
	if e != nil {
		return "", e
	}
	p := filepath.Join(filepath.Dir(c), "powershell")
	if e = os.MkdirAll(p, 0700); e != nil {
		return "", e
	}
	st, e := os.Lstat(p)
	if e != nil || !st.IsDir() || unsafeLink(st) {
		return "", fmt.Errorf("unsafe PowerShell log directory")
	}
	return p, nil
}

// oemToUTF8 converts console code page output (umlauts) to UTF-8.
func oemToUTF8(b []byte) []byte {
	if len(b) == 0 {
		return b
	}
	conv := kernel32.NewProc("MultiByteToWideChar")
	n, _, _ := conv.Call(1, 0, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), 0, 0)
	if n == 0 {
		return b
	}
	w := make([]uint16, n)
	n, _, _ = conv.Call(1, 0, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), uintptr(unsafe.Pointer(&w[0])), n)
	if n == 0 {
		return b
	}
	return []byte(string(utf16.Decode(w[:n])))
}

// Launch suspended, assign to kill-on-close Job Object, then resume. No shell wrapper.
// The local log is written while the script runs, so an interrupted job keeps
// what it had already printed.
func runPS(ctx context.Context, j Job, raw []byte, outputDir string) Result {
	start := time.Now()
	r := psBaseResult(j, raw)
	fail := func(reason string) Result {
		r.Details["reason"] = "PROCESS_START_OR_WAIT_FAILED: " + reason
		resultStatus(&r, "FAILED", 3, start)
		return r
	}
	if ctx.Err() != nil {
		return psRejected(j, raw, "CANCELLED", "Cancelled before launch")
	}
	exe, e := psPath()
	if e != nil {
		return fail(e.Error())
	}
	job, _, e := kernel32.NewProc("CreateJobObjectW").Call(0, 0)
	if job == 0 {
		return fail(e.Error())
	}
	defer syscall.CloseHandle(syscall.Handle(job))
	// JOBOBJECT_EXTENDED_LIMIT_INFORMATION, x64, flags at offset 16.
	var limits [144]byte
	limits[17] = 0x20 // JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE = 0x2000
	ok, _, e := kernel32.NewProc("SetInformationJobObject").Call(job, 9, uintptr(unsafe.Pointer(&limits[0])), uintptr(len(limits)))
	if ok == 0 {
		return fail(e.Error())
	}
	sa := syscall.SecurityAttributes{Length: uint32(unsafe.Sizeof(syscall.SecurityAttributes{})), InheritHandle: 1}
	var read, write syscall.Handle
	if e = syscall.CreatePipe(&read, &write, &sa, 0); e != nil {
		return fail(e.Error())
	}
	defer func() {
		if read != 0 {
			syscall.CloseHandle(read)
		}
	}()
	defer func() {
		if write != 0 {
			syscall.CloseHandle(write)
		}
	}()
	if e = syscall.SetHandleInformation(read, 1, 0); e != nil {
		return fail(e.Error())
	}
	nulName, _ := syscall.UTF16PtrFromString("NUL")
	stdin, e := syscall.CreateFile(nulName, syscall.GENERIC_READ, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, &sa, syscall.OPEN_EXISTING, 0, 0)
	if e != nil {
		return fail(e.Error())
	}
	defer syscall.CloseHandle(stdin)
	si := syscall.StartupInfo{Cb: uint32(unsafe.Sizeof(syscall.StartupInfo{})), Flags: 0x100, StdInput: stdin, StdOutput: write, StdErr: write}
	var pi syscall.ProcessInformation
	script, utf := psWrap(j.Script)
	app, _ := syscall.UTF16PtrFromString(exe)
	command, _ := syscall.UTF16PtrFromString(syscall.EscapeArg(exe) + " -NoProfile -NonInteractive -OutputFormat Text -EncodedCommand " + psEncoded(script))
	if e = syscall.CreateProcess(app, command, nil, nil, true, 0x08000004, nil, nil, &si, &pi); e != nil {
		return fail(e.Error())
	}
	defer syscall.CloseHandle(pi.Process)
	defer syscall.CloseHandle(pi.Thread)
	ok, _, e = kernel32.NewProc("AssignProcessToJobObject").Call(job, uintptr(pi.Process))
	if ok == 0 {
		syscall.TerminateProcess(pi.Process, 3)
		return fail("Cannot contain process tree: " + e.Error())
	}
	syscall.CloseHandle(write)
	write = 0
	f := os.NewFile(uintptr(read), "PowerShell pipe")
	read = 0
	defer f.Close()

	name := "PS_" + j.ID + ".log"
	var logFile *os.File
	var logErr error
	if outputDir != "" {
		logFile, logErr = os.OpenFile(filepath.Join(outputDir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if logErr != nil {
			logFile = nil
		}
	}
	writeLog := func(p []byte) {
		if logFile != nil && logErr == nil {
			_, logErr = logFile.Write(p)
		}
	}
	capture := newPSCapture(writeLog)
	done := make(chan struct{})
	go func() { defer close(done); _, _ = io.Copy(capture, f) }()
	v, _, e := kernel32.NewProc("ResumeThread").Call(uintptr(pi.Thread))
	if uint32(v) == 0xffffffff {
		kernel32.NewProc("TerminateJobObject").Call(job, 3)
		<-done
		if logFile != nil {
			logFile.Close()
		}
		return fail(e.Error())
	}
	status := "PASSED"
	var code uint32
	deadline := start.Add(time.Duration(j.Timeout) * time.Second)
	for {
		wait, er := syscall.WaitForSingleObject(pi.Process, 100)
		if er != nil {
			status = "FAILED"
			code = 3
			break
		}
		if wait == 0 {
			if syscall.GetExitCodeProcess(pi.Process, &code) != nil {
				status = "FAILED"
				code = 3
			} else if code != 0 {
				status = "FAILED"
			}
			break
		}
		if ctx.Err() != nil {
			status = "CANCELLED"
			code = 3
			break
		}
		if !time.Now().Before(deadline) {
			status = "TIMEOUT"
			code = 2
			break
		}
	}
	kernel32.NewProc("TerminateJobObject").Call(job, uintptr(code))
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		f.Close()
		<-done
	}
	r.Checks["process_started"] = true
	r.Details["output_bytes"] = fmt.Sprint(capture.total)
	r.Details["output_truncated"] = fmt.Sprint(capture.truncated())
	r.Details["output_encoding"] = "utf-8"
	if !utf {
		r.Details["output_encoding"] = "oem"
	}
	writeLog(capture.overflow())
	if logFile != nil {
		if ce := logFile.Close(); logErr == nil {
			logErr = ce
		}
		if logErr == nil {
			r.Details["local_log"] = name
		}
	}
	if outputDir != "" && r.Details["local_log"] == "" {
		r.Details["local_log_error"] = "LOCAL_LOG_WRITE_FAILED"
	}
	// Only explicitly authorized output goes into synchronization.
	if j.ReturnOutput != nil && *j.ReturnOutput {
		text := capture.bytes()
		if !utf {
			text = oemToUTF8(text)
		}
		b, cut := psExport(text)
		r.Details["output_base64"] = base64.StdEncoding.EncodeToString(b)
		r.Details["export_truncated"] = fmt.Sprint(cut || capture.truncated())
	}
	resultStatus(&r, status, int(code), start)
	return r
}

// publishOutput puts the whole output as a readable text file next to the
// result, so an agent does not have to decode base64 or miss the end.
func publishOutput(dir, local string, j Job, r *Result) {
	if j.ReturnOutput == nil || !*j.ReturnOutput || r.Details == nil || r.Details["local_log"] == "" {
		return
	}
	b, e := readRegular(filepath.Join(local, filepath.FromSlash(r.Details["local_log"])), 2<<20)
	if e != nil {
		r.Details["output_file_error"] = "LOCAL_LOG_READ_FAILED"
		return
	}
	if r.Details["output_encoding"] == "oem" {
		b = oemToUTF8(b)
	}
	name := "OUTPUT_" + j.ID + ".txt"
	if publish(dir, name, bytes.ToValidUTF8(b, []byte("?"))) != nil {
		r.Details["output_file_error"] = "DRIVE_WRITE_FAILED"
		return
	}
	r.Details["output_file"] = name
}

func psPreviewText(j Job, raw []byte) string {
	return fmt.Sprintf("BITTE PRÜFEN, dann noch einmal »Auftrag prüfen« klicken.\n\nPOWERSHELL – Auftrag %s\nSHA-256: %s\nAdministrator: %t\nAusgabe an Drive: %t\nZeitlimit: %d s\n\n%s", j.ID, digest(raw), *j.Administrator, *j.ReturnOutput, j.Timeout, j.Script)
}
func revokePS() { psPreview.set("") }

// psToggleAuto handles the two checkboxes. Turning one on asks once; after that
// matching jobs run without any question, also after a restart.
func psToggleAuto(bit uint32) {
	if policyRequest.Load() != 0 {
		psRefresh()
		return
	}
	state := policyState.Load()
	if state&bit == 0 {
		text := "PowerShell-Aufträge aus dem Google-Drive-Ordner ab jetzt ohne Nachfrage ausführen?\n\nDas gilt auch für bereits wartende Aufträge und nach einem Neustart, bis Sie das Häkchen entfernen."
		if bit == policyPSAdmin {
			text = "Auch Administrator-Aufträge ohne Nachfrage ausführen?\n\nWindows fragt dafür jetzt und nach jedem Programmstart genau einmal nach. Das gilt auch für bereits wartende Aufträge, bis Sie das Häkchen entfernen."
		}
		if !ask(hwnd, text) {
			psRefresh()
			return
		}
	}
	policyRequest.CompareAndSwap(0, 0x80000000|(state^bit))
	psRefresh()
}
func psRefresh() {
	state := policyState.Load()
	if q := policyRequest.Load(); q != 0 {
		state = q & policyMask
	}
	send := user32.NewProc("SendMessageW")
	enable := user32.NewProc("EnableWindow")
	for _, a := range []struct {
		h   uintptr
		bit uint32
	}{{psAutoBox, policyPSUser}, {psAutoAdminBox, policyPSAdmin}} {
		send.Call(a.h, 0xf1, boolNum(state&a.bit != 0), 0)
		enable.Call(a.h, boolNum(policyRequest.Load() == 0))
	}
	enable.Call(psStopButton, boolNum(psRunning.Load()))
	enable.Call(psAdminTerminalButton, boolNum(!busy.Load()))
	enable.Call(psTerminalButton, boolNum(!busy.Load()))
}

// psAskRun returns 6 (run), 7 (reject) or 2 (later).
func psAskRun(j Job, raw []byte) uintptr {
	return msg(hwnd, fmt.Sprintf("Den angezeigten PowerShell-Auftrag ausführen?\n\nJa = ausführen\nNein = ablehnen (der nächste Auftrag rückt nach)\nAbbrechen = später entscheiden\n\nSHA-256: %s\nAdministrator: %t\nAusgabe an Drive: %t", digest(raw), *j.Administrator, *j.ReturnOutput), 0x3|0x20|0x200|0x10000)
}

// psAuto says whether this job may start without a question. config belongs to
// the desktop loop, which is also the only caller.
func psAuto(j Job) bool {
	if *j.Administrator {
		return config.PSAutoAdmin && helperAlive()
	}
	return config.PSAutoUser
}

func psReview(dir, claims, outbox string, p pending, manual bool) bool {
	j := p.j
	auto := psAuto(j)
	if !auto {
		if !manual {
			return false
		}
		preview := psPreviewText(j, p.raw)
		if psPreview.get() != digest(p.raw) || reportText.get() != preview || strings.ReplaceAll(getText(reportBox), "\r\n", "\n") != strings.ReplaceAll(preview, "\r\n", "\n") {
			psPreview.set(digest(p.raw))
			reportText.set(preview)
			return false
		}
		switch psAskRun(j, p.raw) {
		case 6:
		case 7:
			psPreview.set("")
			e := processWithLocal(context.Background(), dir, claims, outbox, p, false, func(j Job, b []byte) Result {
				return psRejected(j, b, "REJECTED", "Declined locally by the user")
			})
			recordLast(p, outbox, e)
			return true
		default:
			return false
		}
	}
	psPreview.set("")
	psCancel.Store(false)
	psRunning.Store(true)
	defer psRunning.Store(false)
	mode := ""
	if auto {
		mode = " (automatisch)"
	}
	setStatus("PowerShell läuft"+mode, "Auftrag "+j.ID)
	e := processWithLocal(context.Background(), dir, claims, outbox, p, false, func(j Job, b []byte) Result {
		if paused.Load() || psCancel.Load() {
			return psRejected(j, b, "CANCELLED", "Paused before execution")
		}
		local, e := psLocalDir()
		if e != nil {
			return psRejected(j, b, "FAILED", e.Error())
		}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go func() {
			t := time.NewTicker(100 * time.Millisecond)
			defer t.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-t.C:
					if psCancel.Load() || paused.Load() {
						cancel()
						return
					}
				}
			}
		}()
		var r Result
		switch {
		case !*j.Administrator:
			r = runPS(ctx, j, b, local)
		case auto:
			r = runViaHelper(ctx, j, b, local)
		default:
			r = runAdminPS(ctx, j, b, local)
		}
		publishOutput(dir, local, j, &r)
		return r
	})
	recordLast(p, outbox, e)
	return true
}

// Elevated helper for a manually confirmed job: one-shot invocation of this
// binary. The exact job bytes travel in the argument vector, not through an
// editable cloud file.
type psShellExecuteInfo struct {
	Size, Mask                        uint32
	Hwnd                              uintptr
	Verb, File, Parameters, Directory *uint16
	Show                              int32
	Instance, IDList, Class, ClassKey uintptr
	HotKey                            uint32
	Icon, Process                     uintptr
}

// runElevated starts this program again through Windows "runas" (UAC).
func runElevated(args string, show int32) (syscall.Handle, error) {
	exe, e := os.Executable()
	if e != nil {
		return 0, e
	}
	verb, _ := syscall.UTF16PtrFromString("runas")
	file, _ := syscall.UTF16PtrFromString(exe)
	params, _ := syscall.UTF16PtrFromString(args)
	x := psShellExecuteInfo{Mask: 0x40 | 0x100 | 0x400, Verb: verb, File: file, Parameters: params, Show: show}
	x.Size = uint32(unsafe.Sizeof(x))
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole := syscall.NewLazyDLL("ole32.dll")
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if int32(hr) >= 0 {
		defer ole.NewProc("CoUninitialize").Call()
	}
	ok, _, err := shell32.NewProc("ShellExecuteExW").Call(uintptr(unsafe.Pointer(&x)))
	if ok == 0 || x.Process == 0 {
		return 0, fmt.Errorf("Elevation not granted: %v", err)
	}
	return syscall.Handle(x.Process), nil
}
func runAdminPS(ctx context.Context, j Job, raw []byte, root string) Result {
	stage, e := os.MkdirTemp(root, "admin-")
	if e != nil {
		return psRejected(j, raw, "FAILED", e.Error())
	}
	process, e := runElevated("--ps-admin "+base64.StdEncoding.EncodeToString(raw)+" "+digest(raw)+" "+syscall.EscapeArg(stage), 1)
	if e != nil {
		return psRejected(j, raw, "REJECTED", e.Error())
	}
	defer syscall.CloseHandle(process)
	cancelSent := false
	for {
		wait, e := syscall.WaitForSingleObject(process, 100)
		if e != nil {
			return psRejected(j, raw, "FAILED", e.Error())
		}
		if wait == 0 {
			break
		}
		if ctx.Err() != nil && !cancelSent {
			_ = publish(stage, "cancel", []byte("cancel"))
			cancelSent = true
		}
	}
	b, e := readRegular(filepath.Join(stage, "result.json"), 65536)
	if e != nil {
		return psRejected(j, raw, "FAILED", "Elevated helper did not return a result")
	}
	return elevatedResult(j, raw, stage, b)
}

// elevatedResult checks that the answer belongs to exactly this job.
func elevatedResult(j Job, raw []byte, stage string, b []byte) Result {
	var r Result
	if json.Unmarshal(b, &r) != nil || r.JobSHA != digest(raw) || r.ID != j.ID || r.Schema != 4 {
		return psRejected(j, raw, "FAILED", "Elevated helper did not return a verifiable result")
	}
	if r.Details["local_log"] != "" {
		r.Details["local_log"] = filepath.Base(stage) + "/" + r.Details["local_log"]
	}
	return r
}

// runStaged is the elevated side of both helpers. Only the same profile's
// existing local stage may receive elevated output.
func runStaged(j Job, raw []byte, stage string) (Result, bool) {
	root, e := psLocalDir()
	if e != nil {
		return Result{}, false
	}
	stage = filepath.Clean(stage)
	if !strings.EqualFold(filepath.Dir(stage), root) || !strings.HasPrefix(filepath.Base(stage), "admin-") {
		return Result{}, false
	}
	st, e := os.Lstat(stage)
	if e != nil || !st.IsDir() || unsafeLink(st) {
		return Result{}, false
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if _, e = os.Lstat(filepath.Join(stage, "cancel")); e == nil {
		cancel()
	}
	go func() {
		t := time.NewTicker(100 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if _, e := os.Lstat(filepath.Join(stage, "cancel")); e == nil {
					cancel()
					return
				}
			}
		}
	}()
	return runPS(ctx, j, raw, stage), true
}
func adminPSMain() {
	if len(os.Args) != 5 {
		return
	}
	if elevated, e := psElevated(); e != nil || !elevated {
		return
	}
	raw, e := base64.StdEncoding.DecodeString(os.Args[2])
	if e != nil || digest(raw) != os.Args[3] {
		return
	}
	j, e := validate(raw, time.Now())
	if e != nil || j.Schema != 4 || !*j.Administrator {
		return
	}
	// The ordinary UI approved the exact hash; repeat the confirmation after UAC.
	if !ask(0, "Erhöhter PowerShell-Einzelauftrag.\n\nSHA-256: "+digest(raw)+"\n\nDiesen bereits lokal geprüften Auftrag jetzt mit Administratorrechten starten?") {
		return
	}
	stage := filepath.Clean(os.Args[4])
	if r, ok := runStaged(j, raw, stage); ok {
		if b, e := json.Marshal(r); e == nil {
			_ = publish(stage, "result.json", b)
		}
	}
}

// A consciously opened native interactive shell, with its normal profile and Windows policy.
// Unlike synchronized jobs, local interactive use has no TestLab command or size limit.
func openPSTerminal(admin bool) {
	if busy.Load() {
		return
	}
	path, e := psPath()
	if e != nil {
		info(hwnd, "PowerShell nicht verfügbar.")
		return
	}
	verb := "open"
	if admin {
		if !ask(hwnd, "Interaktive PowerShell als Administrator öffnen? Windows-UAC folgt. Das Fenster selbst schließen, wenn die Admin-Arbeit beendet ist.") {
			return
		}
		verb = "runas"
	}
	v, _ := syscall.UTF16PtrFromString(verb)
	f, _ := syscall.UTF16PtrFromString(path)
	r, _, _ := shell32.NewProc("ShellExecuteW").Call(hwnd, uintptr(unsafe.Pointer(v)), uintptr(unsafe.Pointer(f)), 0, 0, 1)
	runtime.KeepAlive(v)
	runtime.KeepAlive(f)
	if r <= 32 {
		info(hwnd, "PowerShell wurde nicht geöffnet.")
	}
}
