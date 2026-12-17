package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

type toolSpec struct {
	ID, Package, Display, Exe, VersionArg string
	paths                                 []string
}

var toolCatalog = []toolSpec{
	{"git", "Git.Git", "Git", "git.exe", "--version", []string{`%ProgramFiles%\Git\cmd\git.exe`, `%LOCALAPPDATA%\Programs\Git\cmd\git.exe`}},
	{"python", "Python.Python.3.13", "Python 3.13", "python.exe", "--version", []string{`%LOCALAPPDATA%\Programs\Python\Python313\python.exe`, `%ProgramFiles%\Python313\python.exe`, `C:\Python313\python.exe`}},
	{"go", "GoLang.Go", "Go", "go.exe", "version", []string{`%ProgramFiles%\Go\bin\go.exe`, `%LOCALAPPDATA%\Programs\Go\bin\go.exe`, `C:\Go\bin\go.exe`}},
	{"node", "OpenJS.NodeJS.LTS", "Node.js LTS", "node.exe", "--version", []string{`%ProgramFiles%\nodejs\node.exe`, `%LOCALAPPDATA%\Programs\nodejs\node.exe`}},
	{"dotnet", "Microsoft.DotNet.SDK.10", ".NET SDK", "dotnet.exe", "--version", []string{`%ProgramFiles%\dotnet\dotnet.exe`, `%LOCALAPPDATA%\Microsoft\dotnet\dotnet.exe`}},
	{"ffmpeg", "Gyan.FFmpeg", "FFmpeg", "ffmpeg.exe", "-version", []string{`C:\ffmpeg\bin\ffmpeg.exe`, `%ProgramFiles%\ffmpeg\bin\ffmpeg.exe`}},
}
var versionRE = regexp.MustCompile(`^[0-9][0-9A-Za-z.\-]{0,39}$`)

func lookupTool(id string) (toolSpec, bool) {
	for _, t := range toolCatalog {
		if t.ID == id {
			return t, true
		}
	}
	return toolSpec{}, false
}
func validToolJob(j Job, fields map[string]bool) bool {
	switch j.Operation {
	case "INVENTORY", "APP_INVENTORY", "PATHMAP", "PRINTWERK_LOG":
		return !fields["tool_id"] && !fields["tool_version"] && !fields["app_sha256"]
	case "APP_SELFTEST":
		return !fields["tool_id"] && !fields["tool_version"] && fields["app_sha256"] && nonceRE.MatchString(j.AppSHA)
	case "TOOL_VERSION":
		_, ok := lookupTool(j.ToolID)
		return ok && fields["tool_id"] && !fields["tool_version"] && !fields["app_sha256"]
	case "INSTALL_REQUEST":
		_, ok := lookupTool(j.ToolID)
		return ok && fields["tool_id"] && fields["tool_version"] && !fields["app_sha256"] && versionRE.MatchString(j.ToolVersion)
	}
	return false
}
func expandWin(s string) string {
	for _, k := range []string{"ProgramFiles", "LOCALAPPDATA"} {
		if strings.Contains(s, "%"+k+"%") {
			v := os.Getenv(k)
			if v == "" {
				return ""
			}
			s = strings.ReplaceAll(s, "%"+k+"%", v)
		}
	}
	return s
}
func candidates(t toolSpec) []string {
	if runtime.GOOS != "windows" {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, p := range t.paths {
		p = expandWin(p)
		if p == "" || !filepath.IsAbs(p) {
			continue
		}
		st, e := os.Lstat(p)
		if e == nil && st.Mode().IsRegular() && !unsafeLink(st) && !seen[strings.ToLower(p)] {
			out = append(out, p)
			seen[strings.ToLower(p)] = true
		}
	}
	// PATH is inventory only; execution requires local explicit confirmation of file path and digest.
	if p, e := exec.LookPath(t.Exe); e == nil && filepath.IsAbs(p) {
		st, e := os.Lstat(p)
		if e == nil && st.Mode().IsRegular() && !unsafeLink(st) && !seen[strings.ToLower(p)] {
			out = append(out, p)
		}
	}
	return out
}
func wingetPath() string {
	if runtime.GOOS != "windows" {
		return ""
	}
	root := os.Getenv("LOCALAPPDATA")
	if root == "" {
		return ""
	}
	p := filepath.Join(root, "Microsoft", "WindowsApps", "winget.exe")
	if verifiedWingetAlias(p) {
		return p
	}
	return ""
}
func inventoryResult(j Job, raw []byte) Result {
	r := execute(j, raw)
	r.Schema = 3
	r.Details = map[string]string{}
	r.Note = "Fixed development-tool discovery; not a full inventory; candidate files only, not executed. No private paths exported."
	for _, t := range toolCatalog {
		s := "NOT_DETECTED"
		if len(candidates(t)) > 0 {
			s = "CANDIDATE_FOUND"
		}
		r.Details[t.ID] = s
	}
	s := "NOT_DETECTED"
	if wingetPath() != "" {
		s = "CANDIDATE_FOUND"
	}
	r.Details["winget"] = s
	if c, e := loadDesktop(); e == nil && nonceRE.MatchString(c.App.SHA) && c.App.Path != "" {
		if h, e := fileDigest(c.App.Path); e == nil && h == c.App.SHA {
			r.Details["registered_app_sha256"] = h
		}
	}
	return r
}
func fileDigest(p string) (string, error) {
	if !filepath.IsAbs(p) {
		return "", errors.New("Executable path must be absolute")
	}
	p = filepath.Clean(p)
	for parent := filepath.Dir(p); ; parent = filepath.Dir(parent) {
		st, e := os.Lstat(parent)
		if e != nil || !st.IsDir() || unsafeLink(st) {
			return "", errors.New("Executable parent directory unavailable or unsafe")
		}
		if filepath.Dir(parent) == parent {
			break
		}
	}
	b, e := readRegular(p, 256*1024*1024)
	if e != nil {
		return "", e
	}
	return digest(b), nil
}

// Only Go's published machine-scope package is enabled for machine installs.
// Scope is local policy, never a remote job field.
func installScope(t toolSpec) string {
	if t.ID == "go" && t.Package == "GoLang.Go" {
		return "machine"
	}
	return "user"
}
func installArgs(t toolSpec, v string) ([]string, error) {
	known, ok := lookupTool(t.ID)
	if !ok || known.Package != t.Package || !versionRE.MatchString(v) {
		return nil, errors.New("Nicht erlaubtes Paket/Version")
	}
	return []string{"install", "--id", known.Package, "--exact", "--version", v, "--source", "winget", "--scope", installScope(known), "--interactive", "--disable-interactivity", "--no-upgrade", "--dependency-source", "winget"}, nil
}
func resultStatus(r *Result, status string, code int, start time.Time) {
	r.Status = status
	r.ExitCode = code
	r.Ended = time.Now().UTC()
	r.Duration = time.Since(start).Milliseconds()
}

// Fixed error categories and numeric exit code only; never export raw error text.
func probeFailure(r *Result, err error, timedOut bool) {
	if r.Details == nil {
		r.Details = map[string]string{}
	}
	if timedOut {
		r.Details["reason"] = "PROCESS_TIMEOUT"
	} else {
		r.Details["reason"] = "PROCESS_START_OR_WAIT_FAILED"
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		r.Details["process_exit_code"] = fmt.Sprint(exit.ExitCode())
		if !timedOut {
			r.Details["reason"] = "PROCESS_EXIT_NONZERO"
		}
	}
}

func toolResult(j Job, b []byte, path, hash string) Result {
	start := time.Now()
	r := execute(j, b)
	r.Schema = 3
	r.Details = map[string]string{"tool_id": j.ToolID}
	r.Note = "Locally approved fixed version probe; bounded recognized version only, no application logs or private paths. Not functional acceptance."
	r.Checks = map[string]bool{"approved_binary_unchanged": false, "version_command_exit_zero": false}
	t, ok := lookupTool(j.ToolID)
	if !ok || runtime.GOOS != "windows" || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Base(path), t.Exe) {
		resultStatus(&r, "BLOCKED", 3, start)
		return r
	}
	fresh, e := fileDigest(path)
	if e != nil || fresh != hash {
		resultStatus(&r, "BLOCKED", 3, start)
		return r
	}
	r.Checks["approved_binary_unchanged"] = true
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(j.Timeout)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, t.VersionArg)
	cmd.Dir = filepath.Dir(path)
	configureProbe(cmd)
	var output cappedOutput
	cmd.Stdout = &output
	cmd.Stderr = &output
	cmd.WaitDelay = 2 * time.Second
	e = cmd.Run()
	if ctx.Err() != nil {
		probeFailure(&r, e, true)
		resultStatus(&r, "TIMEOUT", 2, start)
	} else if e != nil {
		probeFailure(&r, e, false)
		resultStatus(&r, "FAILED", 1, start)
	} else {
		r.Checks["version_command_exit_zero"] = true
		if v := parseToolVersion(t.ID, output.b.String()); v != "" {
			r.Details["observed_version"] = v
			resultStatus(&r, "PASSED", 0, start)
		} else {
			r.Details["reason"] = "VERSION_OUTPUT_UNRECOGNIZED"
			resultStatus(&r, "OBSERVED", 0, start)
		}
	}
	return r
}
func installResult(j Job, b []byte) Result {
	start := time.Now()
	r := execute(j, b)
	r.Schema = 3
	r.Details = map[string]string{"tool_id": j.ToolID, "requested_version": j.ToolVersion}
	r.Checks = map[string]bool{"package_manager_exit_zero": false}
	r.Note = "Locally confirmed exact WinGet request with fixed package scope. No silent agreement acceptance, upgrade, forced installation or arbitrary installer. Exit success is not functional acceptance. Child installer may outlive timeout."
	t, ok := lookupTool(j.ToolID)
	if !ok || wingetPath() == "" || len(candidates(t)) > 0 {
		r.Details["reason"] = "Tool detected or WinGet unavailable; no install attempted"
		resultStatus(&r, "BLOCKED", 3, start)
		return r
	}
	r.Details["scope"] = installScope(t)
	a, e := installArgs(t, j.ToolVersion)
	if e != nil {
		resultStatus(&r, "BLOCKED", 3, start)
		return r
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(j.Timeout)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, wingetPath(), a...)
	cmd.Dir = filepath.Dir(wingetPath())
	configureInstall(cmd)
	resetLocalLog()
	cmd.Stdout = localInstallWriter{}
	cmd.Stderr = localInstallWriter{}
	e = cmd.Run()
	if ctx.Err() != nil {
		resultStatus(&r, "TIMEOUT", 2, start)
	} else if e != nil {
		if x, ok := e.(*exec.ExitError); ok {
			r.Details["package_manager_exit_code"] = fmt.Sprint(x.ExitCode())
		}
		resultStatus(&r, "FAILED", 1, start)
	} else {
		r.Checks["package_manager_exit_zero"] = true
		resultStatus(&r, "OBSERVED", 0, start)
	}
	return r
}

// Never upload arbitrary process output. Only a fixed version pattern is returned.
type cappedOutput struct{ b bytes.Buffer }

func (c *cappedOutput) Write(p []byte) (int, error) {
	n := len(p)
	remaining := 4096 - c.b.Len()
	if remaining > 0 {
		if len(p) > remaining {
			p = p[:remaining]
		}
		_, _ = c.b.Write(p)
	}
	return n, nil
}

var versionPatterns = map[string]*regexp.Regexp{
	"git":    regexp.MustCompile(`(?m)^git version ([0-9][0-9A-Za-z.\-]{0,39})\s*$`),
	"python": regexp.MustCompile(`(?m)^Python ([0-9][0-9A-Za-z.\-]{0,39})\s*$`),
	"go":     regexp.MustCompile(`(?m)^go version go([0-9][0-9A-Za-z.\-]{0,39}) (?:windows|linux)/[a-z0-9]+\s*$`),
	"node":   regexp.MustCompile(`(?m)^v([0-9][0-9A-Za-z.\-]{0,39})\s*$`),
	"dotnet": regexp.MustCompile(`(?m)^([0-9][0-9A-Za-z.\-]{0,39})\s*$`),
	"ffmpeg": regexp.MustCompile(`(?m)^ffmpeg version ([0-9][0-9A-Za-z.\-]{0,39})(?: |\r?$)`),
}

func parseToolVersion(id, output string) string {
	p := versionPatterns[id]
	if p == nil {
		return ""
	}
	m := p.FindStringSubmatch(output)
	if len(m) == 2 {
		return m[1]
	}
	return ""
}
func blockedLocal(j Job, b []byte, status, reason string) Result {
	r := execute(j, b)
	r.Schema = 3
	r.Checks = map[string]bool{}
	r.Details = map[string]string{"reason": reason}
	r.Note = "No host program executed."
	resultStatus(&r, status, 3, time.Now())
	return r
}
func selftestResult(j Job, b []byte, a approval) Result {
	start := time.Now()
	r := execute(j, b)
	r.Schema = 3
	r.Note = "Locally enrolled own application, fixed --self-test, normal user privileges; no stdout uploaded. Exit zero is observation, not full acceptance; child processes may outlive timeout."
	r.Checks = map[string]bool{"approved_binary_unchanged": false, "selftest_exit_zero": false}
	r.Details = map[string]string{"approved_sha256": a.SHA}
	if a.SHA != j.AppSHA || runtime.GOOS != "windows" || !filepath.IsAbs(a.Path) || !strings.EqualFold(filepath.Ext(a.Path), ".exe") {
		return blockedLocal(j, b, "BLOCKED", "No enrolled local application")
	}
	h, e := fileDigest(a.Path)
	if e != nil || h != a.SHA {
		return blockedLocal(j, b, "BLOCKED", "Enrolled binary changed or unreadable")
	}
	r.Checks["approved_binary_unchanged"] = true
	work, e := os.MkdirTemp("", "GraetzlTestLab-selftest-")
	if e != nil {
		return blockedLocal(j, b, "BLOCKED", "Temporary test directory unavailable")
	}
	defer os.RemoveAll(work)
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(j.Timeout)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.Path, "--self-test")
	cmd.Dir = work
	configureProbe(cmd)
	e = cmd.Run()
	if ctx.Err() != nil {
		probeFailure(&r, e, true)
		resultStatus(&r, "TIMEOUT", 2, start)
	} else if e != nil {
		probeFailure(&r, e, false)
		resultStatus(&r, "FAILED", 1, start)
	} else {
		r.Checks["selftest_exit_zero"] = true
		resultStatus(&r, "OBSERVED", 0, start)
	}
	return r
}
