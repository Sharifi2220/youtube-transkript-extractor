// MIT; TranscriptFlow contributors. See LICENSE in payload and GO-LICENSE.txt.
package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed payload.zip
var payload []byte

//go:embed GO-LICENSE.txt
var goLicense string

const payloadHash = "6c581ab835c0988e27d2e6e8f8f0b2fbdb445bbf35b84bb48478e50ebee2efb0"

const appVersion = "0.4.6"

var files = []string{"setup_windows.py", "modern_app.py", "worker.py", "transcript_core.py", "local_asr.py", "local_translate.py", "speech_setup.py", "local_documents.py", "requirements.txt", "LICENSE", "THIRD_PARTY_NOTICES.md", "README.md", "WINDOWS_SETUP.md", "beispiel_OFFLINE_SYNTHETISCH.vtt", "index.html", "ui.js", "i18n.js", "locales.json", "ui_preferences.py", "style.css", "transcriptflow.ico", "graetzl-logo.svg", "graetzl-signet.svg", "graetzl-logo-print.svg"}

// Only the explicitly required flat files are extracted. No archive-supplied path is used.
func unpack(data []byte, target string) error {
	if fmt.Sprintf("%x", sha256.Sum256(data)) != payloadHash {
		return fmt.Errorf("payload checksum mismatch")
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	for _, name := range files {
		var match *zip.File
		for _, f := range z.File {
			if f.Name == name {
				if match != nil {
					return fmt.Errorf("duplicate %s", name)
				}
				match = f
			}
		}
		if match == nil || !match.Mode().IsRegular() || match.UncompressedSize64 > 2*1024*1024 {
			return fmt.Errorf("invalid file %s", name)
		}
		in, e := match.Open()
		if e != nil {
			return e
		}
		out, e := os.OpenFile(filepath.Join(target, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			in.Close()
			return e
		}
		n, e := io.Copy(out, io.LimitReader(in, 2*1024*1024+1))
		ce := out.Close()
		ie := in.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
		if ie != nil {
			return ie
		}
		if uint64(n) != match.UncompressedSize64 {
			return fmt.Errorf("length mismatch: %s", name)
		}
	}
	return nil
}

func run(path string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Minute)
	defer cancel()
	c := exec.CommandContext(ctx, path, args...)
	hideCommand(c)
	c.Stdout = reporter
	c.Stderr = reporter
	return c.Run()
}
func findPython() string {
	var candidates [][]string
	if base := os.Getenv("LOCALAPPDATA"); base != "" {
		for _, ver := range []string{"313", "314", "312", "311", "315"} {
			candidates = append(candidates, []string{filepath.Join(base, "Programs", "Python", "Python"+ver, "python.exe")})
		}
	}
	if p, e := exec.LookPath("py.exe"); e == nil {
		candidates = append(candidates, []string{p, "-3"})
	}
	if p, e := exec.LookPath("python.exe"); e == nil && !strings.Contains(strings.ToLower(p), `\windowsapps\`) {
		candidates = append(candidates, []string{p})
	}
	for _, v := range candidates {
		if _, e := os.Stat(v[0]); e != nil {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		a := append(append([]string{}, v[1:]...), "-I", "-X", "utf8", "-c", "import sys,tkinter; assert sys.version_info >= (3,11); print(sys.executable)")
		c := exec.CommandContext(ctx, v[0], a...)
		hideCommand(c)
		c.Env = append(os.Environ(), "PYTHON_MANAGER_AUTOMATIC_INSTALL=false")
		out, e := c.Output()
		cancel()
		p := strings.TrimSpace(string(out))
		if e == nil && filepath.IsAbs(p) {
			if info, e := os.Stat(p); e == nil && info.Mode().IsRegular() {
				return p
			}
		}
	}
	return ""
}
func install(desktop, removeOld bool) error {
	if runtime.GOOS != "windows" {
		return fmt.Errorf("Windows 10/11 erforderlich")
	}
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		return fmt.Errorf("LOCALAPPDATA fehlt")
	}
	reporter.openLog(base)
	reporter.set(0, "Python und Installationsvoraussetzungen werden geprüft …")
	p := findPython()
	if p == "" {
		winget, e := exec.LookPath("winget.exe")
		if e != nil {
			return fmt.Errorf("WinGet fehlt. Python 3.11+ mit Tk von https://www.python.org/downloads/windows/ installieren")
		}
		if e = run(winget, "install", "--id", "Python.Python.3.13", "--exact", "--scope", "user", "--source", "winget", "--silent", "--disable-interactivity"); e != nil {
			return fmt.Errorf("Python-Installation: %w", e)
		}
		p = findPython()
		if p == "" {
			return fmt.Errorf("Python noch nicht erreichbar. Setup nach Abschluss der Python-Installation erneut starten")
		}
	}
	reporter.set(1, "Python bereit. Programmdateien werden vorbereitet …")
	tmp, e := os.MkdirTemp("", "TranscriptFlow-setup-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	if e = unpack(payload, tmp); e != nil {
		return e
	}
	if e = os.WriteFile(filepath.Join(tmp, "GO-SETUP-LICENSE.txt"), []byte(goLicense), 0600); e != nil {
		return e
	}
	args := []string{"-I", "-u", "-X", "utf8", filepath.Join(tmp, "setup_windows.py"), "--approved"}
	if !desktop {
		args = append(args, "--no-desktop")
	}
	if removeOld {
		args = append(args, "--remove-old")
	}
	if e = run(p, args...); e != nil {
		return e
	}
	_, e = verifiedLaunchPath(base, reporter.target())
	return e
}
func main() {
	if len(os.Args) == 2 && os.Args[1] == "--license" {
		fmt.Print(goLicense)
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--verify-payload" {
		tmp, e := os.MkdirTemp("", "tf-verify-")
		if e == nil {
			defer os.RemoveAll(tmp)
			e = unpack(payload, tmp)
		}
		if e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		fmt.Println("Payload verified:", payloadHash)
		return
	}
	guiMain()
}

// Completed milestones, not estimated download progress. Success only after install returns nil.
type progressReport struct {
	mu                                                                        sync.Mutex
	stage                                                                     int
	message, log, pending, warning, desktopPath, startMenuPath, installedPath string
	done                                                                      bool
	err                                                                       string
	logFile                                                                   *os.File
	logPath                                                                   string
}

var reporter = &progressReport{message: "Bereit zur Installation."}

func (r *progressReport) openLog(base string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	f, e := os.CreateTemp(base, "TranscriptFlow-Setup-*.log")
	if e != nil {
		r.log += "Lokales Protokoll nicht verfügbar: " + e.Error() + "\r\n"
		return
	}
	r.logFile = f
	r.logPath = f.Name()
	fmt.Fprintln(f, "TranscriptFlow "+appVersion+"-dev - Installationsprotokoll (lokal)")
}

func (r *progressReport) set(n int, msg string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if n >= r.stage && n <= 8 {
		r.stage = n
		r.message = msg
	}
}
func (r *progressReport) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.logFile != nil {
		_, _ = r.logFile.Write(p)
	}
	r.pending += string(p)
	scanner := bufio.NewScanner(strings.NewReader(r.pending))
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	last := strings.LastIndex(r.pending, "\n")
	if last < 0 {
		if len(r.pending) > 65536 {
			r.pending = r.pending[len(r.pending)-65536:]
		}
		return len(p), nil
	}
	complete := r.pending[:last+1]
	r.pending = r.pending[last+1:]
	scanner = bufio.NewScanner(strings.NewReader(complete))
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "TF_PROGRESS:") {
			bits := strings.SplitN(line, ":", 3)
			if len(bits) == 3 {
				n, e := strconv.Atoi(bits[1])
				if e == nil && n > r.stage && n <= 7 {
					r.stage = n
					r.message = bits[2]
				}
			}
		} else if strings.HasPrefix(line, "TF_WARNING:") {
			if r.warning != "" {
				r.warning += " · "
			}
			r.warning += strings.TrimPrefix(line, "TF_WARNING:")
			r.log += line + "\r\n"
		} else if strings.HasPrefix(line, "TF_INSTALLED:") {
			r.installedPath = strings.TrimPrefix(line, "TF_INSTALLED:")
		} else if strings.HasPrefix(line, "TF_STARTMENU:") {
			r.startMenuPath = strings.TrimPrefix(line, "TF_STARTMENU:")
			r.log += "Startmenü: " + r.startMenuPath + "\r\n"
		} else if strings.HasPrefix(line, "TF_DESKTOP:") {
			r.desktopPath = strings.TrimPrefix(line, "TF_DESKTOP:")
			r.log += "Desktop: " + r.desktopPath + "\r\n"
		} else {
			r.log += line + "\r\n"
			if len(r.log) > 28000 {
				r.log = string([]rune(r.log)[len([]rune(r.log))/2:])
			}
		}
	}
	return len(p), nil
}
func (r *progressReport) finish(e error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.done = true
	if e != nil {
		r.err = e.Error()
		r.message = "Installation konnte nicht abgeschlossen werden. Details öffnen und Fehler prüfen."
	} else {
		r.stage = 8
		r.message = "Startbereit."
		if r.startMenuPath != "" {
			r.message += " Startmenü-Verknüpfung geprüft."
		}
		if r.desktopPath != "" {
			r.message += " Desktop-Verknüpfung geprüft."
		}
	}
	if r.logFile != nil {
		fmt.Fprintln(r.logFile, "\nAbschluss:", r.message, r.err, r.warning)
		_ = r.logFile.Close()
		r.logFile = nil
	}
	if r.logPath != "" {
		r.log += "\r\nProtokolldatei: " + r.logPath + "\r\n"
	}
}
func (r *progressReport) snapshot() (int, string, string, string, bool, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.stage, r.message, r.log + r.pending, r.warning, r.done, r.err
}

func (r *progressReport) target() string { r.mu.Lock(); defer r.mu.Unlock(); return r.installedPath }
func verifiedLaunchPath(base, target string) (string, error) {
	if base == "" || target == "" || !filepath.IsAbs(target) {
		return "", fmt.Errorf("Installationsziel nicht bestätigt")
	}
	root := filepath.Join(base, "Programs", "TranscriptFlow")
	if !strings.EqualFold(filepath.Clean(filepath.Dir(target)), filepath.Clean(root)) || !regexp.MustCompile(`^`+regexp.QuoteMeta(appVersion+"-dev")+`(-reinstall-[0-9a-f]{12})?$`).MatchString(filepath.Base(target)) {
		return "", fmt.Errorf("Installationsziel ungültig")
	}
	for _, path := range []string{root, target, filepath.Join(target, ".venv"), filepath.Join(target, ".venv", "Scripts")} {
		info, e := os.Lstat(path)
		if e != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("Installationsordner nicht bestätigt")
		}
	}
	marker, e := os.ReadFile(filepath.Join(target, "INSTALL_OK.txt"))
	if e != nil || strings.TrimSpace(string(marker)) != appVersion+"-dev" {
		return "", fmt.Errorf("Installationsprüfung fehlt")
	}
	for _, name := range []string{"modern_app.py", filepath.Join(".venv", "Scripts", "pythonw.exe")} {
		info, e := os.Lstat(filepath.Join(target, name))
		if e != nil || !info.Mode().IsRegular() {
			return "", fmt.Errorf("Programmdatei fehlt: %s", name)
		}
	}
	return filepath.Join(target, ".venv", "Scripts", "pythonw.exe"), nil
}
func launchInstalled() error {
	reporter.mu.Lock()
	ok := reporter.done && reporter.err == ""
	target := reporter.installedPath
	reporter.mu.Unlock()
	if !ok {
		return fmt.Errorf("Installation nicht abgeschlossen")
	}
	p, e := verifiedLaunchPath(os.Getenv("LOCALAPPDATA"), target)
	if e != nil {
		return e
	}
	c := exec.Command(p, filepath.Join(target, "modern_app.py"))
	c.Dir = target
	hideCommand(c)
	if e = c.Start(); e != nil {
		return e
	}
	_ = c.Process.Release()
	return nil
}
