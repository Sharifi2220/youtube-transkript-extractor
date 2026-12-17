//go:build windows

// End-to-end check of the real programs: it starts TestLab or its setup, uses
// the windows like a person would (checkboxes, buttons, dialogs) and reads the
// results from a throwaway exchange folder.
//
//	e2e run   <testlab.exe> <workdir> [diagnosis.ps1]   citest build, elevated host
//	e2e user  <testlab.exe> <workdir>                   release build, not elevated
//	e2e setup <setup.exe> <version> <payload.exe>       installer
//	e2e refuse <testlab.exe>                            release build, elevated host
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")
	gdi32  = syscall.NewLazyDLL("gdi32.dll")
	exe    string
	work   string
	dir    string
	app    *exec.Cmd
	failed int
)

func check(ok bool, format string, a ...any) {
	state := "PASS"
	if !ok {
		state = "FAIL"
		failed++
	}
	fmt.Printf("%s  %s\n", state, fmt.Sprintf(format, a...))
}
func must(e error) {
	if e != nil {
		fmt.Println("FAIL  setup:", e)
		os.Exit(1)
	}
}
func find(class, title string) uintptr {
	var c, t *uint16
	if class != "" {
		c, _ = syscall.UTF16PtrFromString(class)
	}
	if title != "" {
		t, _ = syscall.UTF16PtrFromString(title)
	}
	h, _, _ := user32.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(t)))
	return h
}
func mainWindow() uintptr { return find("GraetzlTestLabDesktop030", "") }
func dialog() uintptr     { return find("#32770", "Grätzl Software TestLab") }
func wait(limit time.Duration, what func() bool) bool {
	end := time.Now().Add(limit)
	for time.Now().Before(end) {
		if what() {
			return true
		}
		time.Sleep(200 * time.Millisecond)
	}
	return false
}
func post(h uintptr, msg, w, l uintptr) { user32.NewProc("PostMessageW").Call(h, msg, w, l) }

// command presses a button or checkbox of the main window, like a person:
// only once the control is enabled.
func command(id uintptr) {
	wait(20*time.Second, func() bool {
		h, _, _ := user32.NewProc("GetDlgItem").Call(mainWindow(), id)
		r, _, _ := user32.NewProc("IsWindowEnabled").Call(h)
		return h != 0 && r != 0
	})
	post(mainWindow(), 0x111, id, 0)
	time.Sleep(300 * time.Millisecond)
}

// answer presses a button in the open message box.
func answer(id uintptr) bool {
	if !wait(20*time.Second, func() bool { return dialog() != 0 }) {
		return false
	}
	time.Sleep(300 * time.Millisecond)
	h := dialog()
	post(h, 0x111, id, 0)
	return wait(10*time.Second, func() bool { return dialog() != h })
}
func checked(id uintptr) bool {
	h, _, _ := user32.NewProc("GetDlgItem").Call(mainWindow(), id)
	r, _, _ := user32.NewProc("SendMessageW").Call(h, 0xf0, 0, 0)
	return r == 1
}

// limited makes a copy of the own token without administrator rights (deny-only
// admin group, medium integrity), so the release program can run on a test host
// where every process is elevated. It only takes rights away.
func limited() syscall.Token {
	adv := syscall.NewLazyDLL("advapi32.dll")
	self, e := syscall.GetCurrentProcess()
	must(e)
	var own, low syscall.Token
	must(syscall.OpenProcessToken(self, 0x0001|0x0002|0x0008|0x0080, &own))
	ok, _, e := adv.NewProc("CreateRestrictedToken").Call(uintptr(own), 4, 0, 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(&low)))
	if ok == 0 {
		must(e)
	}
	medium, e := syscall.StringToSid("S-1-16-8192")
	must(e)
	label := struct {
		sid        *syscall.SID
		attributes uint32
	}{medium, 0x20}
	ok, _, e = adv.NewProc("SetTokenInformation").Call(uintptr(low), 25, uintptr(unsafe.Pointer(&label)), unsafe.Sizeof(label)+uintptr(medium.Len()))
	if ok == 0 {
		must(e)
	}
	// A normal user's token also owns what it creates and may open it again. An
	// elevated host token names the Administrators group for both, which the
	// limited copy no longer has.
	user, e := own.GetTokenUser()
	must(e)
	set := func(class uintptr, p unsafe.Pointer, n uintptr) {
		ok, _, e := adv.NewProc("SetTokenInformation").Call(uintptr(low), class, uintptr(p), n)
		if ok == 0 {
			must(e)
		}
	}
	owner := user.User.Sid
	set(4, unsafe.Pointer(&owner), unsafe.Sizeof(owner))
	name, e := user.User.Sid.String()
	must(e)
	sddl, e := syscall.UTF16PtrFromString("D:(A;;GA;;;" + name + ")(A;;GA;;;SY)")
	must(e)
	var descriptor, dacl uintptr
	var present, defaulted uint32
	ok, _, e = adv.NewProc("ConvertStringSecurityDescriptorToSecurityDescriptorW").Call(uintptr(unsafe.Pointer(sddl)), 1, uintptr(unsafe.Pointer(&descriptor)), 0)
	if ok == 0 {
		must(e)
	}
	ok, _, e = adv.NewProc("GetSecurityDescriptorDacl").Call(descriptor, uintptr(unsafe.Pointer(&present)), uintptr(unsafe.Pointer(&dacl)), uintptr(unsafe.Pointer(&defaulted)))
	if ok == 0 || present == 0 {
		must(e)
	}
	set(6, unsafe.Pointer(&dacl), unsafe.Sizeof(dacl))
	return low
}

var standard, controlDone bool

// control starts Windows PowerShell with the same limited token but without
// TestLab. If that already fails, the test host is the limit, not TestLab.
func control() {
	controlDone = true
	c := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", "'control-ok'")
	c.SysProcAttr = &syscall.SysProcAttr{Token: limited()}
	out, e := c.CombinedOutput()
	fmt.Printf("      control without TestLab: %q %v\n", strings.TrimSpace(string(out)), e)
	if !strings.Contains(string(out), "control-ok") {
		fmt.Println("OPEN  PowerShell does not start with a limited token on this test host")
		finish()
	}
}

func start() {
	app = exec.Command(exe)
	if standard {
		app.SysProcAttr = &syscall.SysProcAttr{Token: limited()}
	}
	if standard && !controlDone {
		control()
	}
	must(app.Start())
	ok := wait(30*time.Second, func() bool { return mainWindow() != 0 || dialog() != 0 })
	if ok && standard && mainWindow() == 0 {
		fmt.Println("OPEN  release program not testable here:", dialogText(dialog()))
		answer(1)
		_ = app.Process.Kill()
		finish()
	}
	must(okErr(ok && mainWindow() != 0, "window did not appear"))
	time.Sleep(4 * time.Second)
}
func okErr(ok bool, text string) error {
	if ok {
		return nil
	}
	return fmt.Errorf("%s", text)
}
func quit() {
	// Close is refused while a job runs, so retry until the window is gone.
	wait(60*time.Second, func() bool {
		if h := mainWindow(); h != 0 {
			post(h, 0x10, 0, 0)
			time.Sleep(time.Second)
			if d := dialog(); d != 0 {
				post(d, 0x111, 2, 0)
			}
		}
		return mainWindow() == 0
	})
	done := make(chan struct{})
	go func() { _, _ = app.Process.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		_ = app.Process.Kill()
		<-done
	}
}

type result struct {
	Status  string            `json:"status"`
	Code    int               `json:"exit_code"`
	Details map[string]string `json:"details"`
}

func job(script string, admin bool) string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	h := hex.EncodeToString(b[:])
	id := h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
	nonce := strings.Repeat("e", 64)
	sum := sha256.Sum256([]byte(nonce))
	now := time.Now().UTC()
	data, _ := json.Marshal(map[string]any{
		"schema_version": 4, "project_id": "GRAETZL_TESTLAB", "job_id": id, "operation": "POWERSHELL",
		"nonce": nonce, "input_sha256": hex.EncodeToString(sum[:]),
		"created_at_utc": now.Format(time.RFC3339Nano), "expires_at_utc": now.Add(30 * time.Minute).Format(time.RFC3339Nano),
		"timeout_seconds": 140, "script": script, "administrator": admin, "return_output": true,
	})
	tmp := filepath.Join(dir, "tmp")
	must(os.WriteFile(tmp, data, 0600))
	must(os.Rename(tmp, filepath.Join(dir, "JOB_"+id+".json")))
	return id
}
func read(id string) (result, bool) {
	var r result
	b, e := os.ReadFile(filepath.Join(dir, "RESULT_"+id+".json"))
	if e != nil || json.Unmarshal(b, &r) != nil {
		return r, false
	}
	return r, true
}
func await(id string, limit time.Duration) (result, bool) {
	var r result
	ok := wait(limit, func() bool {
		var found bool
		r, found = read(id)
		return found
	})
	return r, ok
}
func output(id string) string {
	b, _ := os.ReadFile(filepath.Join(dir, "OUTPUT_"+id+".txt"))
	return string(b)
}
func text(r result) string {
	b, _ := base64.StdEncoding.DecodeString(r.Details["output_base64"])
	return string(b)
}
func silent(id string, d time.Duration) bool {
	time.Sleep(d)
	_, found := read(id)
	return !found && dialog() == 0
}

const isAdmin = "([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)"

func finish() {
	if failed > 0 {
		fmt.Println("RESULT: FAIL", failed)
		os.Exit(1)
	}
	fmt.Println("RESULT: all checks passed")
	os.Exit(0)
}

// dialogText reads the message of an open message box.
func dialogText(h uintptr) string {
	c, _, _ := user32.NewProc("GetDlgItem").Call(h, 0xffff)
	var b [4096]uint16
	user32.NewProc("SendMessageW").Call(c, 0x0d, uintptr(len(b)), uintptr(unsafe.Pointer(&b[0])))
	return strings.ReplaceAll(syscall.UTF16ToString(b[:]), "\n", " ")
}

// setup runs the installer: confirm, decline "open now", close.
func setup(setupExe, version, payloadPath string) {
	title := "Grätzl Software TestLab Setup " + version
	full, e := filepath.Abs(setupExe)
	must(e)
	c := exec.Command(full)
	must(c.Start())
	step := func(want string, button uintptr) {
		var h uintptr
		ok := wait(40*time.Second, func() bool { h = find("#32770", title); return h != 0 && strings.Contains(dialogText(h), want) })
		text := ""
		if h != 0 {
			text = dialogText(h)
		}
		check(ok, "setup %s shows %q: %s", version, want, text)
		if !ok {
			_ = c.Process.Kill()
			finish()
		}
		post(h, 0x111, button, 0)
		if !wait(10*time.Second, func() bool { return find("#32770", title) != h }) {
			post(h, 0x111, 2, 0)
		}
	}
	step("Installieren?", 6)
	step("Datei installiert und SHA-256", 7)
	step("Neue Datei installiert", 1)
	check(c.Wait() == nil, "setup %s ends normally", version)
	payload, e := os.ReadFile(payloadPath)
	must(e)
	installed, e := os.ReadFile(filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "GraetzlTestLab", version, "GraetzlTestLab.exe"))
	check(e == nil && sha256.Sum256(installed) == sha256.Sum256(payload), "installed %s is byte-identical to the built program", version)
	link := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "Grätzl Software TestLab "+version+".lnk")
	_, e = os.Stat(link)
	check(e == nil, "start menu shortcut for %s exists", version)
	finish()
}

// refuse checks that the release build does not run with administrator rights.
func refuse(testlab string) {
	full, e := filepath.Abs(testlab)
	must(e)
	c := exec.Command(full)
	must(c.Start())
	ok := wait(30*time.Second, func() bool { return dialog() != 0 && strings.Contains(dialogText(dialog()), "nicht als Administrator") })
	check(ok, "release build refuses an elevated start")
	if ok {
		answer(1)
		if dialog() != 0 {
			answer(2)
		}
	}
	done := make(chan error, 1)
	go func() { done <- c.Wait() }()
	select {
	case <-done:
		check(mainWindow() == 0, "and opens no window")
	case <-time.After(20 * time.Second):
		_ = c.Process.Kill()
		check(false, "release build did not exit")
	}
	finish()
}

func main() {
	if len(os.Args) == 3 && os.Args[1] == "refuse" {
		refuse(os.Args[2])
	}
	if len(os.Args) == 5 && os.Args[1] == "setup" {
		setup(os.Args[2], os.Args[3], os.Args[4])
	}
	if len(os.Args) < 4 || os.Args[1] != "run" && os.Args[1] != "user" {
		fmt.Println("usage: e2e run|user <testlab.exe> <workdir> [diagnosis.ps1] | e2e setup <setup.exe> <version> <payload.exe>")
		os.Exit(2)
	}
	standard = os.Args[1] == "user"
	var e error
	exe, e = filepath.Abs(os.Args[2])
	must(e)
	work, e = filepath.Abs(os.Args[3])
	must(e)
	dir = filepath.Join(work, "GRAETZL_TESTLAB_EXCHANGE")
	must(os.MkdirAll(dir, 0700))
	config, e := os.UserConfigDir()
	must(e)
	state := filepath.Join(config, "GraetzlTestLab")
	if os.Getenv("E2E_FRESH_HOST") == "1" {
		// Only on a throwaway test host: the unit tests leave state behind.
		must(os.RemoveAll(state))
	}
	if _, e = os.Stat(state); e == nil {
		fmt.Println("FAIL  setup: existing TestLab state; run only on a clean test host")
		os.Exit(1)
	}
	must(os.MkdirAll(state, 0700))
	settings := filepath.Join(state, "desktop-v3.json")
	// Settings as version 0.5.0 wrote them; they must survive the update.
	data, _ := json.Marshal(map[string]any{"exchange": dir, "tools": map[string]any{}, "pathmap_approved": true})
	must(os.WriteFile(settings, data, 0600))
	saved := func() string { b, _ := os.ReadFile(settings); return string(b) }

	start()
	check(!checked(125) && !checked(126), "both automatic boxes are off after installation")
	first := job("'Grätzl-E2E erster Auftrag'", false)
	check(silent(first, 8*time.Second), "without a tick nothing runs by itself")

	command(125)
	check(answer(7), "ticking asks once; answer No")
	time.Sleep(time.Second)
	check(!checked(125) && !strings.Contains(saved(), "ps_auto_user_v1"), "No leaves the box off")
	command(125)
	check(answer(6), "ticking asks once; answer Yes")
	r, ok := await(first, 40*time.Second)
	check(ok && r.Status == "PASSED" && strings.Contains(text(r), "Grätzl-E2E erster Auftrag"), "waiting job runs without further click: %s %q", r.Status, text(r))
	check(strings.Contains(output(first), "Grätzl-E2E erster Auftrag"), "OUTPUT file holds readable text")
	second := job("'zweiter Auftrag'", false)
	r, ok = await(second, 30*time.Second)
	check(ok && r.Status == "PASSED" && dialog() == 0, "new job runs without any dialog: %s", r.Status)

	check(strings.Contains(saved(), `"pathmap_approved": true`), "settings from 0.5.0 are kept")

	if standard {
		if !(ok && r.Status == "PASSED") {
			fmt.Println("      first job:", r.Code, r.Details["reason"], r.Details["output_bytes"])
		}
		r, ok = await(job(isAdmin, false), 30*time.Second)
		check(ok && r.Status == "PASSED" && strings.Contains(text(r), "False"), "release build runs without administrator rights: %s %q", r.Status, text(r))
		quit()
		start()
		check(checked(125) && !checked(126), "tick is still set after restart")
		r, ok = await(job("'nach Neustart'", false), 30*time.Second)
		check(ok && r.Status == "PASSED", "runs after restart without click: %s", r.Status)
		quit()
		finish()
	}

	adminJob := job(isAdmin+"\n'Admin-Auftrag'", true)
	check(silent(adminJob, 8*time.Second), "administrator job waits while its box is off")
	command(126)
	check(answer(6), "ticking the administrator box asks once")
	r, ok = await(adminJob, 90*time.Second)
	check(ok && r.Status == "PASSED" && strings.Contains(text(r), "True") && strings.Contains(output(adminJob), "Admin-Auftrag"), "administrator job runs through the helper: %s %q %v", r.Status, text(r), r.Details["reason"])
	again := job("'Admin zwei'", true)
	r, ok = await(again, 30*time.Second)
	check(ok && r.Status == "PASSED" && dialog() == 0, "second administrator job without any dialog: %s", r.Status)
	screenshot(filepath.Join(work, "window.png"))

	quit()
	check(strings.Contains(saved(), `"ps_auto_user_v1": true`) && strings.Contains(saved(), `"ps_auto_admin_v1": true`), "ticks are saved")
	start()
	check(checked(125) && checked(126), "ticks are still set after restart")
	third := job("'nach Neustart'", false)
	r, ok = await(third, 30*time.Second)
	check(ok && r.Status == "PASSED", "runs after restart without click: %s", r.Status)
	third = job("'Admin nach Neustart'", true)
	r, ok = await(third, 90*time.Second)
	check(ok && r.Status == "PASSED", "administrator runs after restart without click: %s %v", r.Status, r.Details["reason"])

	// Kill TestLab in the middle of a job, as a crash or reboot would.
	long := job("'Schritt 1 erledigt'\nStart-Sleep -Seconds 90", false)
	logFile := filepath.Join(state, "powershell", "PS_"+long+".log")
	check(wait(30*time.Second, func() bool { b, _ := os.ReadFile(logFile); return strings.Contains(string(b), "Schritt 1") }), "local log is written while the job runs")
	_ = app.Process.Kill()
	_, _ = app.Process.Wait()
	time.Sleep(3 * time.Second)
	start()
	r, ok = await(long, 40*time.Second)
	check(ok && r.Status == "FAILED" && strings.HasPrefix(r.Details["reason"], "INTERRUPTED") && strings.Contains(output(long), "Schritt 1 erledigt"), "interrupted job is reported with what it had printed: %s %v", r.Status, r.Details)

	// Boxes off again: ask, and "No" rejects without blocking the next job.
	command(125)
	command(126)
	time.Sleep(5 * time.Second)
	check(!checked(125) && !checked(126) && dialog() == 0, "unticking needs no question")
	no := job("'darf nicht laufen'", false)
	time.Sleep(time.Second)
	later := job("'kommt danach'", false)
	check(silent(no, 8*time.Second), "with the box off the job waits")
	command(102)
	time.Sleep(5 * time.Second)
	command(102)
	check(answer(7), "manual review offers No = reject")
	r, ok = await(no, 20*time.Second)
	check(ok && r.Status == "REJECTED" && output(no) == "", "rejected job reports REJECTED: %s", r.Status)
	command(102)
	time.Sleep(5 * time.Second)
	command(102)
	check(answer(6), "the next job is not blocked; answer Yes")
	r, ok = await(later, 30*time.Second)
	check(ok && r.Status == "PASSED", "manually confirmed job runs: %s", r.Status)

	command(125)
	check(answer(6), "tick again")
	command(103)
	check(answer(6), "revoke all approvals")
	time.Sleep(5 * time.Second)
	check(!checked(125) && !checked(126) && !strings.Contains(saved(), "ps_auto_"), "revoke removes both ticks")
	if len(os.Args) == 5 {
		diagnose(os.Args[4])
	}
	quit()
	finish()
}

// diagnose runs the delivered installation diagnosis through TestLab, once for
// a program that exists on the test host and once for everything.
func diagnose(path string) {
	b, e := os.ReadFile(path)
	must(e)
	script := string(b)
	must(okErr(strings.Contains(script, "$Name = ''"), "diagnosis script has no $Name line"))
	command(125)
	check(answer(6), "tick for the diagnosis")
	command(126)
	check(answer(6), "administrator tick for the diagnosis")
	for _, c := range []struct {
		name, label string
		admin       bool
	}{{"Git", "diagnosis-git", false}, {"", "diagnosis-all", false}, {"Git", "diagnosis-git-admin", true}} {
		id := job(strings.Replace(script, "$Name = ''", "$Name = '"+c.name+"'", 1), c.admin)
		r, ok := await(id, 150*time.Second)
		out := output(id)
		_ = os.WriteFile(filepath.Join(work, c.label+".txt"), []byte(out), 0600)
		sections := []string{"=== SYSTEM", "=== INSTALLED", "=== INSTALLER EVENTS", "=== CRASHES", "=== INSTALLER LOG FILES", "=== WINGET", "=== END"}
		missing := ""
		for _, s := range sections {
			if !strings.Contains(out, s) {
				missing += s + " "
			}
		}
		check(ok && r.Status == "PASSED" && missing == "", "%s: %s, %d bytes, missing: %s %v", c.label, r.Status, len(out), missing, r.Details["reason"])
		if c.name == "Git" {
			check(strings.Contains(out, "* Git ") || strings.Contains(out, "* Git|") || strings.Contains(out, "* Git |"), "%s lists the installed Git", c.label)
		}
	}
}

// screenshot saves the program window as PNG (best effort, not a check).
func screenshot(path string) {
	h := mainWindow()
	var r struct{ left, top, right, bottom int32 }
	user32.NewProc("GetWindowRect").Call(h, uintptr(unsafe.Pointer(&r)))
	w, ht := int(r.right-r.left), int(r.bottom-r.top)
	if h == 0 || w <= 0 || ht <= 0 || w > 4000 || ht > 4000 {
		return
	}
	screen, _, _ := user32.NewProc("GetDC").Call(0)
	defer user32.NewProc("ReleaseDC").Call(0, screen)
	mem, _, _ := gdi32.NewProc("CreateCompatibleDC").Call(screen)
	defer gdi32.NewProc("DeleteDC").Call(mem)
	bmp, _, _ := gdi32.NewProc("CreateCompatibleBitmap").Call(screen, uintptr(w), uintptr(ht))
	defer gdi32.NewProc("DeleteObject").Call(bmp)
	old, _, _ := gdi32.NewProc("SelectObject").Call(mem, bmp)
	if ok, _, _ := user32.NewProc("PrintWindow").Call(h, mem, 2); ok == 0 {
		return
	}
	gdi32.NewProc("SelectObject").Call(mem, old)
	info := struct {
		size             uint32
		width, height    int32
		planes, bits     uint16
		compression, img uint32
		xp, yp           int32
		used, important  uint32
	}{size: 40, width: int32(w), height: -int32(ht), planes: 1, bits: 32}
	pix := make([]byte, w*ht*4)
	if n, _, _ := gdi32.NewProc("GetDIBits").Call(mem, bmp, 0, uintptr(ht), uintptr(unsafe.Pointer(&pix[0])), uintptr(unsafe.Pointer(&info)), 0); n == 0 {
		return
	}
	img := image.NewRGBA(image.Rect(0, 0, w, ht))
	for i := 0; i < len(pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = pix[i+2], pix[i+1], pix[i], 255
	}
	f, e := os.Create(path)
	if e != nil {
		return
	}
	defer f.Close()
	_ = png.Encode(f, img)
}
