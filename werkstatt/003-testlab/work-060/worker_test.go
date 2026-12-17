package main

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func env(t *testing.T) (string, string, string) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "state"))
	t.Setenv("APPDATA", filepath.Join(root, "state"))
	dir := filepath.Join(root, folderName)
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	c, o, e := stateDirs()
	if e != nil {
		t.Fatal(e)
	}
	return dir, c, o
}
func put(t *testing.T, dir string, j Job) pending {
	n := "JOB_" + j.ID + ".json"
	b := raw(j)
	if e := os.WriteFile(filepath.Join(dir, n), b, 0600); e != nil {
		t.Fatal(e)
	}
	return pending{n, j, b}
}
func appJob(op string, b []byte) Job {
	j := fixture()
	j.Schema = 2
	j.Operation = op
	j.ArtifactSHA = digest(b)
	return j
}
func artifact(t *testing.T, dir string, b []byte) {
	if e := os.WriteFile(filepath.Join(dir, "ARTIFACT_"+digest(b)+".exe"), b, 0600); e != nil {
		t.Fatal(e)
	}
}
func TestRealPEHeader(t *testing.T) {
	dir, _, _ := env(t)
	j := appJob("INSPECT_EXE", guestBinary)
	artifact(t, dir, guestBinary)
	r := inspectExecutable(dir, j, raw(j))
	if r.Status != "PASSED" || r.Schema != 2 || !r.Checks["windows_amd64"] {
		t.Fatalf("%+v", r)
	}
	for _, b := range [][]byte{[]byte("not a PE"), guestBinary[:50], append([]byte("MZ"), make([]byte, 70)...)} {
		_, v, _ := peHeader(b)
		if v {
			t.Fatal("bad PE accepted")
		}
	}
}
func TestArtifactMismatch(t *testing.T) {
	dir, _, _ := env(t)
	j := appJob("INSPECT_EXE", guestBinary)
	if e := os.WriteFile(filepath.Join(dir, "ARTIFACT_"+j.ArtifactSHA+".exe"), []byte("changed"), 0600); e != nil {
		t.Fatal(e)
	}
	r := inspectExecutable(dir, j, raw(j))
	if r.Status != "FAILED" || r.Checks["artifact_sha256"] {
		t.Fatal(r)
	}
}
func TestQueueAndMissingArtifact(t *testing.T) {
	d, c, o := env(t)
	a := appJob("INSPECT_EXE", guestBinary)
	put(t, d, a)
	b := fixture()
	b.ID = "12345678-1234-1234-1234-123456789ab1"
	put(t, d, b)
	l, e := pendingJobs(d, c, time.Now())
	if e != nil || len(l) != 1 || l[0].j.ID != b.ID {
		t.Fatal(l, e)
	}
	if e = processPending(d, c, o, l[0]); e != nil {
		t.Fatal(e)
	}
	artifact(t, d, guestBinary)
	l, e = pendingJobs(d, c, time.Now())
	if e != nil || len(l) != 1 || l[0].j.ID != a.ID {
		t.Fatal(l, e)
	}
	if e = processPending(d, c, o, l[0]); e != nil {
		t.Fatal(e)
	}
	l, e = pendingJobs(d, c, time.Now())
	if e != nil || len(l) != 0 {
		t.Fatal(l, e)
	}
}
func TestAutoNeverSandbox(t *testing.T) {
	d, c, o := env(t)
	j := appJob("SANDBOX_EXE", guestBinary)
	artifact(t, d, guestBinary)
	p := put(t, d, j)
	l, e := pendingJobs(d, c, time.Now())
	if e != nil || len(l) != 0 {
		t.Fatal(l, e)
	}
	if processPending(d, c, o, p) == nil {
		t.Fatal("auto sandbox accepted")
	}
	if _, e = os.Stat(filepath.Join(c, j.ID+".claim")); !os.IsNotExist(e) {
		t.Fatal(e)
	}
}
func TestOutboxBoundToJob(t *testing.T) {
	d, c, o := env(t)
	j := fixture()
	p := put(t, d, j)
	if e := processPending(d, c, o, p); e != nil {
		t.Fatal(e)
	}
	if e := os.Remove(resultPath(d, j)); e != nil {
		t.Fatal(e)
	}
	retryOutbox(d, o)
	b, e := os.ReadFile(resultPath(d, j))
	a, _ := os.ReadFile(resultPath(o, j))
	if e != nil || !bytes.Equal(a, b) {
		t.Fatal(e)
	}
	_ = os.Remove(resultPath(d, j))
	_ = os.Remove(filepath.Join(d, p.name))
	retryOutbox(d, o)
	if _, e = os.Stat(resultPath(d, j)); !os.IsNotExist(e) {
		t.Fatal("unbound retry")
	}
}
func TestAutoStops(t *testing.T) {
	d, _, _ := env(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if e := runAuto(ctx, d, time.Millisecond); e != nil {
		t.Fatal(e)
	}
}
func TestSandboxConfig(t *testing.T) {
	b, e := sandboxXML(`C:\A&B\in`, `C:\A&B\out`)
	if e != nil {
		t.Fatal(e)
	}
	var c sandboxConfig
	if e = xml.Unmarshal(b, &c); e != nil {
		t.Fatal(e)
	}
	if c.Networking != "Disable" || c.Clipboard != "Disable" || c.Protected != "Enable" || len(c.Folders) != 2 || !c.Folders[0].ReadOnly || c.Folders[1].ReadOnly || !strings.Contains(string(b), "A&amp;B") {
		t.Fatal(string(b))
	}
}
func TestObservation(t *testing.T) {
	for _, s := range []string{`{"state":"EXITED","exit_code":0,"duration_ms":1}`, `{"state":"RUNNING_AT_10S","exit_code":-1,"duration_ms":10000}`} {
		if _, e := parseObservation([]byte(s)); e != nil {
			t.Fatal(e)
		}
	}
	for _, s := range []string{`{"state":"RUNNING_AT_10S","exit_code":0,"duration_ms":1}`, `{"state":"PASSED","exit_code":0,"duration_ms":1}`, `{"state":"EXITED","exit_code":0,"duration_ms":-1}`} {
		if _, e := parseObservation([]byte(s)); e == nil {
			t.Fatal(s)
		}
	}
}
func TestSchema2RejectArbitrary(t *testing.T) {
	j := appJob("INSPECT_EXE", guestBinary)
	if _, e := validate(raw(j), time.Now()); e != nil {
		t.Fatal(e)
	}
	j.Operation = "INSTALL"
	if _, e := validate(raw(j), time.Now()); e == nil {
		t.Fatal("installation accepted")
	}
	j.Operation = "INSPECT_EXE"
	b, _ := json.Marshal(j)
	b = append(append([]byte{}, b[:len(b)-1]...), []byte(`,"command":"anything"}`)...)
	if _, e := validate(b, time.Now()); e == nil {
		t.Fatal("arbitrary command accepted")
	}
}
func TestSandboxQueueRequiresCallback(t *testing.T) {
	d, c, _ := env(t)
	j := appJob("SANDBOX_EXE", guestBinary)
	artifact(t, d, guestBinary)
	put(t, d, j)
	l, e := pendingJobsFor(d, c, time.Now(), true)
	if e != nil || len(l) != 1 {
		t.Fatal(l, e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	if e = runAuto(ctx, d, time.Millisecond, func(ctx context.Context, p pending) bool { calls++; cancel(); return false }); e != nil || calls != 1 {
		t.Fatal(calls, e)
	}
	if _, e = os.Stat(resultPath(d, j)); !os.IsNotExist(e) {
		t.Fatal("ran without approval", e)
	}
}
func TestIncompleteArtifactNotConsumed(t *testing.T) {
	d, c, o := env(t)
	j := appJob("INSPECT_EXE", guestBinary)
	p := put(t, d, j)
	name := filepath.Join(d, "ARTIFACT_"+j.ArtifactSHA+".exe")
	if e := os.WriteFile(name, guestBinary[:50], 0600); e != nil {
		t.Fatal(e)
	}
	l, e := pendingJobs(d, c, time.Now())
	if e != nil || len(l) != 0 {
		t.Fatal(l, e)
	}
	if processPending(d, c, o, p) == nil {
		t.Fatal("partial artifact consumed")
	}
	if _, e = os.Stat(filepath.Join(c, j.ID+".claim")); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	if e = os.WriteFile(name, guestBinary, 0600); e != nil {
		t.Fatal(e)
	}
	l, e = pendingJobs(d, c, time.Now())
	if e != nil || len(l) != 1 {
		t.Fatal(l, e)
	}
	if e = processPending(d, c, o, l[0]); e != nil {
		t.Fatal(e)
	}
}
