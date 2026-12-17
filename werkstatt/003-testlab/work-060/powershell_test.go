package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func psTestJob(now time.Time) Job {
	a, o := false, false
	n := strings.Repeat("a", 64)
	return Job{Schema: 4, Project: "GRAETZL_TESTLAB", ID: "12345678-1234-1234-1234-123456789abc", Operation: "POWERSHELL", Nonce: n, InputSHA: digest([]byte(n)), Created: now, Expires: now.Add(time.Minute), Timeout: 20, Script: "Write-Output 'TestLab'", Administrator: &a, ReturnOutput: &o}
}
func accepted(j Job) bool {
	b, _ := json.Marshal(j)
	_, e := validate(b, time.Now())
	return e == nil
}
func TestPowerShellValidation(t *testing.T) {
	j := psTestJob(time.Now())
	if !accepted(j) {
		t.Fatal("plain job rejected")
	}
	old := j
	old.Session = strings.Repeat("b", 64)
	if !accepted(old) {
		t.Fatal("0.5.0 job with session rejected")
	}
	j.Script = "Get-Date\r\nGet-Host"
	if !accepted(j) {
		t.Fatal("CRLF rejected")
	}
	for _, hidden := range []string{"# comment\rRemove-Item x", "Get-Date\r", "a\r\r\nb"} {
		j.Script = hidden
		if accepted(j) {
			t.Fatalf("lone CR accepted: %q", hidden)
		}
	}
	j.Script = "Get-Date"
	j.Timeout = 3600
	if !accepted(j) {
		t.Fatal("one hour rejected")
	}
	j.Timeout = 3601
	if accepted(j) {
		t.Fatal("over one hour accepted")
	}
	j.Timeout = 20
	j.Administrator = nil
	if accepted(j) {
		t.Fatal("missing explicit privilege mode")
	}
}

func TestPowerShellCommandCarriesScriptUnchanged(t *testing.T) {
	script := "param($a)\r\nWrite-Output 'Grätzl \"x\"'"
	c := psCommand(script)
	_, rest, ok := strings.Cut(c, "FromBase64String('")
	b64, _, _ := strings.Cut(rest, "'")
	b, e := base64.StdEncoding.DecodeString(b64)
	if !ok || e != nil || string(b) != script {
		t.Fatalf("script changed: %q", b)
	}
	if strings.ContainsAny(c, "\n\"") {
		t.Fatal("command must be one line without double quotes")
	}
	// The longest allowed script still fits a Windows command line.
	if n := len(psCommand(strings.Repeat("x", 6000))); n > 30000 {
		t.Fatal("command line too long", n)
	}
}

func TestPowerShellCaptureKeepsBeginningAndEnd(t *testing.T) {
	var log []byte
	c := newPSCapture(func(p []byte) { log = append(log, p...) })
	c.headMax, c.tailMax = 10, 6
	for _, part := range []string{"START12", "345", "middle-middle-middle", "THE-END"} {
		if n, e := c.Write([]byte(part)); e != nil || n != len(part) {
			t.Fatal(n, e)
		}
	}
	out := string(c.bytes())
	if !c.truncated() || !strings.HasPrefix(out, "START12345") || !strings.HasSuffix(out, "HE-END") || !strings.Contains(out, "gekürzt") {
		t.Fatalf("%q", out)
	}
	if string(log) != "START12345" {
		t.Fatalf("log while running: %q", log)
	}
	short := newPSCapture(nil)
	short.headMax, short.tailMax = 4, 8
	short.Write([]byte("abcdefgh"))
	if short.truncated() || string(short.bytes()) != "abcdefgh" {
		t.Fatalf("short output changed: %q", short.bytes())
	}
}

func TestPowerShellExportKeepsEnd(t *testing.T) {
	long := []byte("BEGIN" + strings.Repeat("x", 100000) + "ERROR-AT-END")
	b, cut := psExport(long)
	if !cut || len(b) != psExportMax || !strings.HasPrefix(string(b), "BEGIN") || !strings.HasSuffix(string(b), "ERROR-AT-END") {
		t.Fatal(cut, len(b))
	}
	if b, cut = psExport([]byte("ok")); cut || string(b) != "ok" {
		t.Fatal("short export")
	}
}

func TestPowerShellAlwaysRoutesToLocalApproval(t *testing.T) {
	d, c, o := env(t)
	p := put(t, d, psTestJob(time.Now()))
	auto, e := pendingJobs(d, c, time.Now())
	if e != nil || len(auto) != 0 {
		t.Fatal("PowerShell appeared in automatic built-in queue", e)
	}
	local, e := pendingJobsMode(d, c, time.Now(), "local")
	if e != nil || len(local) != 1 {
		t.Fatal("PowerShell missing from local queue", e)
	}
	if processPending(d, c, o, p) == nil {
		t.Fatal("PowerShell accepted without local authorization")
	}
	if e = processWithLocal(context.Background(), d, c, o, p, false, func(j Job, b []byte) Result { return psRejected(j, b, "REJECTED", "Synthetic test") }); e != nil {
		t.Fatal(e)
	}
	if e = processWithLocal(context.Background(), d, c, o, p, false, func(j Job, b []byte) Result { t.Fatal("Replay executed"); return Result{} }); e == nil {
		t.Fatal("Replay accepted")
	}
	// A rejected job no longer blocks the queue.
	left, _ := pendingJobsMode(d, c, time.Now(), "local")
	if len(left) != 0 {
		t.Fatal("rejected job still pending")
	}
}

func TestPowerShellInterruptedJobIsReportedOnce(t *testing.T) {
	d, c, o := env(t)
	j := psTestJob(time.Now().Add(-2 * time.Hour)) // long expired
	*j.ReturnOutput = true
	p := put(t, d, j)
	// What a power loss leaves behind: claim and partial log, no result.
	if e := os.WriteFile(filepath.Join(c, j.ID+".claim"), []byte(digest(p.raw)), 0600); e != nil {
		t.Fatal(e)
	}
	logs := filepath.Join(filepath.Dir(c), "powershell", "admin-123")
	if e := os.MkdirAll(logs, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(logs, "PS_"+j.ID+".log"), []byte("step 3 of 9"), 0600); e != nil {
		t.Fatal(e)
	}
	if n := recoverInterrupted(d, c, o); n != 1 {
		t.Fatal("recovered", n)
	}
	b, e := os.ReadFile(resultPath(d, j))
	if e != nil {
		t.Fatal(e)
	}
	var r Result
	if json.Unmarshal(b, &r) != nil || r.Status != "FAILED" || !strings.HasPrefix(r.Details["reason"], "INTERRUPTED") || r.JobSHA != digest(p.raw) || r.Details["output_file"] != "OUTPUT_"+j.ID+".txt" {
		t.Fatalf("%s", b)
	}
	out, e := os.ReadFile(filepath.Join(d, "OUTPUT_"+j.ID+".txt"))
	if e != nil || string(out) != "step 3 of 9" {
		t.Fatal(string(out), e)
	}
	if n := recoverInterrupted(d, c, o); n != 0 {
		t.Fatal("reported twice")
	}
}

func TestPowerShellForeignClaimIsNotReported(t *testing.T) {
	d, c, o := env(t)
	j := psTestJob(time.Now())
	put(t, d, j)
	if e := os.WriteFile(filepath.Join(c, j.ID+".claim"), []byte(strings.Repeat("0", 64)), 0600); e != nil {
		t.Fatal(e)
	}
	if n := recoverInterrupted(d, c, o); n != 0 {
		t.Fatal("changed job reported as interrupted")
	}
}
