package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func fixture() Job {
	n := strings.Repeat("a", 64)
	now := time.Now().UTC()
	return Job{1, "GRAETZL_TESTLAB", "12345678-1234-1234-1234-123456789abc", "SMOKE_TEST", n, digest([]byte(n)), now.Add(-time.Minute), now.Add(time.Hour), 10, "", "", "", "", "", nil, nil, ""}
}
func raw(j Job) []byte { b, _ := json.Marshal(j); return b }
func TestValidate(t *testing.T) {
	j := fixture()
	if _, e := validate(raw(j), time.Now()); e != nil {
		t.Fatal(e)
	}
	for _, c := range []struct {
		name   string
		change func(*Job)
	}{{"hash", func(j *Job) { j.InputSHA = "bad" }}, {"expired", func(j *Job) { j.Expires = time.Now().Add(-time.Hour) }}, {"operation", func(j *Job) { j.Operation = "SHELL" }}, {"traversal", func(j *Job) { j.ID = "../evil" }}, {"timeout", func(j *Job) { j.Timeout = 100 }}, {"nonce", func(j *Job) { j.Nonce = "x" }}, {"future", func(j *Job) { j.Created = time.Now().Add(time.Hour) }}, {"schema", func(j *Job) { j.Schema = 2 }}, {"project", func(j *Job) { j.Project = "OTHER" }}} {
		t.Run(c.name, func(t *testing.T) {
			j := fixture()
			c.change(&j)
			if _, e := validate(raw(j), time.Now()); e == nil {
				t.Fatal("accepted invalid job")
			}
		})
	}
}
func TestUnknownAndTrailing(t *testing.T) {
	b := raw(fixture())
	for _, v := range [][]byte{append(append([]byte{}, b[:len(b)-1]...), []byte(`,"command":"bad"}`)...), append(append([]byte{}, b...), []byte(`{}`)...), make([]byte, 8193)} {
		if _, e := validate(v, time.Now()); e == nil {
			t.Fatal("accepted invalid input")
		}
	}
}
func TestSmokeAndPing(t *testing.T) {
	for _, op := range []string{"SMOKE_TEST", "PING"} {
		j := fixture()
		j.Operation = op
		r := execute(j, raw(j))
		if r.Status != "PASSED" || r.ExitCode != 0 || r.JobSHA != digest(raw(j)) {
			t.Fatalf("bad result %+v", r)
		}
		for k, v := range r.Checks {
			if !v {
				t.Fatal(k)
			}
		}
		if op == "SMOKE_TEST" && len(r.Checks) != 3 {
			t.Fatal("missing checks")
		}
	}
}
func TestNoOverwrite(t *testing.T) {
	j := fixture()
	dir := t.TempDir()
	r := execute(j, raw(j))
	if e := saveResult(dir, j, r); e != nil {
		t.Fatal(e)
	}
	before, _ := os.ReadFile(resultPath(dir, j))
	if e := saveResult(dir, j, r); e == nil {
		t.Fatal("overwrote result")
	}
	after, _ := os.ReadFile(resultPath(dir, j))
	if string(before) != string(after) {
		t.Fatal("changed result")
	}
}
func TestReadJob(t *testing.T) {
	dir := t.TempDir()
	if _, e := readJob(dir); e == nil {
		t.Fatal("missing accepted")
	}
	if e := os.WriteFile(filepath.Join(dir, jobName), make([]byte, 9000), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := readJob(dir); e == nil {
		t.Fatal("oversize accepted")
	}
}
func TestDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), folderName)
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	if _, e := checkedDir(dir); e != nil {
		t.Fatal(e)
	}
	if _, e := checkedDir(filepath.Dir(dir)); e == nil {
		t.Fatal("wrong dir accepted")
	}
}

func TestRetryAfterWrongPath(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "state"))
	t.Setenv("APPDATA", filepath.Join(root, "state"))
	good := filepath.Join(root, "10_Graetzl_Haustechnik", "07_BETRIEB", folderName)
	bad := filepath.Join(root, "Graetzl_Haustechnik", "07_BETRIEB", folderName)
	if e := os.MkdirAll(good, 0700); e != nil {
		t.Fatal(e)
	}
	j := fixture()
	if e := os.WriteFile(filepath.Join(good, jobName), raw(j), 0600); e != nil {
		t.Fatal(e)
	}
	input := bufio.NewReader(strings.NewReader(bad + "\n" + good + "\nJA\n"))
	if e := run(input); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(resultPath(good, j)); e != nil {
		t.Fatal(e)
	}
}

func TestDiscoverActualFolderAndRejectWrongName(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Google Drive")
	wrong := filepath.Join(root, "Graetzl_Haustechnik", "07_BETRIEB", folderName)
	right := filepath.Join(root, relativeProject, "07_BETRIEB", folderName)
	for _, d := range []string{wrong, right} {
		if e := os.MkdirAll(d, 0700); e != nil {
			t.Fatal(e)
		}
	}
	candidates := discover([]string{root, root})
	if len(candidates) != 1 || candidates[0] != right {
		t.Fatalf("unexpected candidates: %v", candidates)
	}
	dir, e := chooseDir(bufio.NewReader(strings.NewReader("\n")), candidates)
	if e != nil || dir != right {
		t.Fatalf("wrong default: %s %v", dir, e)
	}
}
func TestDiscoveryMultipleRoots(t *testing.T) {
	root := t.TempDir()
	a := filepath.Join(root, "My Drive", relativeProject, "07_BETRIEB", folderName)
	b := filepath.Join(root, "Meine Ablage", relativeProject, "07_BETRIEB", folderName)
	for _, d := range []string{a, b} {
		if e := os.MkdirAll(d, 0700); e != nil {
			t.Fatal(e)
		}
	}
	candidates := discover([]string{root})
	if len(candidates) != 2 {
		t.Fatal(candidates)
	}
	dir, e := chooseDir(bufio.NewReader(strings.NewReader("2\n")), candidates)
	if e != nil || dir != b {
		t.Fatal(dir, e)
	}
}
func TestDiscoveryRejectAncestorSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows junction/reparse real-device test pending")
	}
	root := t.TempDir()
	real := filepath.Join(root, "real")
	if e := os.MkdirAll(filepath.Join(real, "07_BETRIEB", folderName), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(real, filepath.Join(root, relativeProject)); e != nil {
		t.Fatal(e)
	}
	if len(discover([]string{root})) != 0 {
		t.Fatal("accepted linked parent")
	}
}
func TestExactJSONKeys(t *testing.T) {
	b := raw(fixture())
	dup := append(append([]byte{}, b[:len(b)-1]...), []byte(`,"operation":"PING"}`)...)
	for name, data := range map[string][]byte{"duplicate": dup, "case": bytes.Replace(b, []byte(`"operation"`), []byte(`"Operation"`), 1), "missing": bytes.Replace(b, []byte(`"schema_version":1,`), nil, 1)} {
		t.Run(name, func(t *testing.T) {
			if _, e := validate(data, time.Now()); e == nil {
				t.Fatal("invalid key accepted")
			}
		})
	}
}
func TestSelectNewJobAfterCompletedLegacy(t *testing.T) {
	dir := t.TempDir()
	old := fixture()
	if e := os.WriteFile(filepath.Join(dir, jobName), raw(old), 0600); e != nil {
		t.Fatal(e)
	}
	if e := saveResult(dir, old, execute(old, raw(old))); e != nil {
		t.Fatal(e)
	}
	next := old
	next.ID = "12345678-1234-1234-1234-123456789abd"
	name := "JOB_" + next.ID + ".json"
	if e := os.WriteFile(filepath.Join(dir, name), raw(next), 0600); e != nil {
		t.Fatal(e)
	}
	selected, j, b, e := selectJob(dir, time.Now())
	if e != nil || selected != name || j.ID != next.ID || !bytes.Equal(b, raw(next)) {
		t.Fatal(selected, j, e)
	}
}
func TestRejectMismatchedFilenameAndMultiple(t *testing.T) {
	dir := t.TempDir()
	j := fixture()
	bad := "JOB_12345678-1234-1234-1234-123456789abb.json"
	if e := os.WriteFile(filepath.Join(dir, bad), raw(j), 0600); e != nil {
		t.Fatal(e)
	}
	if _, _, _, e := selectJob(dir, time.Now()); e == nil {
		t.Fatal("name mismatch accepted")
	}
	if e := os.WriteFile(filepath.Join(dir, jobName), raw(j), 0600); e != nil {
		t.Fatal(e)
	}
	j.ID = "12345678-1234-1234-1234-123456789abe"
	if e := os.WriteFile(filepath.Join(dir, "JOB_"+j.ID+".json"), raw(j), 0600); e != nil {
		t.Fatal(e)
	}
	if _, _, _, e := selectJob(dir, time.Now()); e == nil {
		t.Fatal("ambiguity accepted")
	}
}
func TestPublishConcurrentNoOverwrite(t *testing.T) {
	dir := t.TempDir()
	const n = 12
	ch := make(chan error, n)
	for i := 0; i < n; i++ {
		go func() { ch <- publish(dir, "out.json", []byte(`{"complete":true}`)) }()
	}
	success := 0
	for i := 0; i < n; i++ {
		if <-ch == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatal("expected exactly one publish", success)
	}
	b, e := os.ReadFile(filepath.Join(dir, "out.json"))
	if e != nil || string(b) != `{"complete":true}` {
		t.Fatal(string(b), e)
	}
	entries, e := os.ReadDir(dir)
	if e != nil || len(entries) != 1 {
		t.Fatal(entries, e)
	}
}
func TestCancelDoesNotExecute(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "state"))
	t.Setenv("APPDATA", filepath.Join(root, "state"))
	dir := filepath.Join(root, folderName)
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	j := fixture()
	if e := os.WriteFile(filepath.Join(dir, jobName), raw(j), 0600); e != nil {
		t.Fatal(e)
	}
	if e := run(bufio.NewReader(strings.NewReader(dir + "\nNEIN\n"))); e == nil {
		t.Fatal("expected cancellation")
	}
	if _, e := os.Stat(resultPath(dir, j)); !os.IsNotExist(e) {
		t.Fatal("result on cancel", e)
	}
	if _, e := os.Stat(filepath.Join(root, "state", "GraetzlTestLab", "pilot-claims", j.ID+".claim")); !os.IsNotExist(e) {
		t.Fatal("claim on cancel", e)
	}
}
func TestLocalOutboxMatchesCloud(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "state"))
	t.Setenv("APPDATA", filepath.Join(root, "state"))
	dir := filepath.Join(root, folderName)
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	j := fixture()
	if e := os.WriteFile(filepath.Join(dir, jobName), raw(j), 0600); e != nil {
		t.Fatal(e)
	}
	if e := run(bufio.NewReader(strings.NewReader(dir + "\nJA\n"))); e != nil {
		t.Fatal(e)
	}
	cloud, e := os.ReadFile(resultPath(dir, j))
	if e != nil {
		t.Fatal(e)
	}
	local, e := os.ReadFile(resultPath(filepath.Join(root, "state", "GraetzlTestLab", "pilot-outbox"), j))
	if e != nil || !bytes.Equal(cloud, local) {
		t.Fatal("local copy mismatch", e)
	}
	// Removing the synthetic cloud copy must not allow the same job to run again.
	if e = os.Remove(resultPath(dir, j)); e != nil {
		t.Fatal(e)
	}
	if e = run(bufio.NewReader(strings.NewReader(dir + "\nJA\n"))); e == nil {
		t.Fatal("duplicate accepted")
	}
	if _, e = os.Stat(resultPath(dir, j)); !os.IsNotExist(e) {
		t.Fatal("duplicate output", e)
	}
}
