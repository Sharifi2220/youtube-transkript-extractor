package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Only bounded local diagnostic output. It is not part of the Drive result.
var installLog struct {
	sync.Mutex
	text string
}

type localInstallWriter struct{}

func (localInstallWriter) Write(p []byte) (int, error) {
	installLog.Lock()
	defer installLog.Unlock()
	installLog.text = boundedLog(installLog.text + string(p))
	return len(p), nil
}

var terminalEscape = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]`)

func boundedLog(s string) string {
	s = terminalEscape.ReplaceAllString(s, "")
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' || !unicode.IsControl(r) {
			return r
		}
		return -1
	}, s)
	rr := []rune(s)
	if len(rr) > 12000 {
		rr = rr[len(rr)-12000:]
	}
	return string(rr)
}
func resetLocalLog()   { installLog.Lock(); installLog.text = ""; installLog.Unlock() }
func localLog() string { installLog.Lock(); defer installLog.Unlock(); return installLog.text }

func latestReport(outbox string) string {
	entries, e := os.ReadDir(outbox)
	if e != nil {
		return "Noch kein lokaler Bericht verfügbar."
	}
	var last time.Time
	var result string
	for _, entry := range entries {
		if !resultRE(entry.Name()) {
			continue
		}
		b, e := readRegular(filepath.Join(outbox, entry.Name()), 65536)
		if e != nil {
			continue
		}
		var r Result
		if json.Unmarshal(b, &r) != nil || entry.Name() != "RESULT_"+r.ID+".json" || r.Ended.IsZero() {
			continue
		}
		if r.Ended.After(last) {
			last = r.Ended
			result = string(b)
		}
	}
	if result == "" {
		return "Noch kein lokaler Bericht verfügbar."
	}
	return result
}

var setupNameRE = regexp.MustCompile(`^Graetzl_TestLab_Setup_(0|[1-9][0-9]{0,3})\.(0|[1-9][0-9]{0,3})\.(0|[1-9][0-9]{0,3})_Windows_x64\.exe$`)

func releaseVersion(name string) ([3]int, bool) {
	var v [3]int
	m := setupNameRE.FindStringSubmatch(name)
	if m == nil {
		return v, false
	}
	for i := range v {
		v[i], _ = strconv.Atoi(m[i+1])
	}
	return v, true
}
func newer(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}
func currentRelease() [3]int {
	v, _ := releaseVersion("Graetzl_TestLab_Setup_" + strings.TrimSuffix(version, "-work") + "_Windows_x64.exe")
	return v
}
func availableUpdate(dir string) (string, error) { return selectUpdate(dir, nil) }
func selectUpdate(dir string, accept func(string) bool) (string, error) {
	if _, e := checkedDir(dir); e != nil {
		return "", e
	}
	f, e := os.Open(dir)
	if e != nil {
		return "", e
	}
	defer f.Close()
	entries, e := f.ReadDir(4097)
	if e != nil && e != io.EOF {
		return "", e
	}
	if len(entries) > 4096 {
		return "", fmt.Errorf("Austauschordner: Wartung erforderlich")
	}
	best := currentRelease()
	name := ""
	for _, en := range entries {
		v, ok := releaseVersion(en.Name())
		if !ok || !newer(v, best) {
			continue
		}
		st, e := os.Lstat(filepath.Join(dir, en.Name()))
		if e != nil || !st.Mode().IsRegular() || unsafeLink(st) || st.Size() < 64 || st.Size() > 32*1024*1024 {
			continue
		}
		if accept != nil && !accept(en.Name()) {
			continue
		}
		best = v
		name = en.Name()
	}
	return name, nil
}

// Trust is local, independent of the Drive filename. Never use a cloud-provided
// checksum as authorization. This verifies bytes, not publisher identity.
func verifiedUpdate(dir, name, expected string) ([]byte, error) {
	if _, e := checkedDir(dir); e != nil {
		return nil, e
	}
	v, ok := releaseVersion(name)
	if !ok || !newer(v, currentRelease()) || !nonceRE.MatchString(expected) {
		return nil, fmt.Errorf("Ungültiger Update-Name, Version oder SHA-256")
	}
	b, e := readRegular(filepath.Join(dir, name), 32*1024*1024)
	if e != nil {
		return nil, e
	}
	if digest(b) != expected {
		return nil, fmt.Errorf("SHA-256 stimmt nicht; Update blockiert")
	}
	_, pe, amd := peHeader(b)
	if !pe || !amd {
		return nil, fmt.Errorf("Kein Windows-x64-Setup")
	}
	return b, nil
}
