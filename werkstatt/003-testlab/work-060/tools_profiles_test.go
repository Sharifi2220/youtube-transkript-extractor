package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func toolJob(op, id, v string) Job {
	j := fixture()
	j.Schema = 3
	j.Operation = op
	j.ToolID = id
	j.ToolVersion = v
	return j
}
func TestToolSchema(t *testing.T) {
	for _, j := range []Job{toolJob("INVENTORY", "", ""), toolJob("TOOL_VERSION", "git", ""), toolJob("INSTALL_REQUEST", "git", "2.50.0"), appTestJob()} {
		if _, e := validate(raw(j), time.Now()); e != nil {
			t.Fatal(j.Operation, e)
		}
	}
	for _, j := range []Job{toolJob("INSTALL_REQUEST", "git", "--force"), toolJob("INSTALL_REQUEST", "unlisted", "1.0"), toolJob("TOOL_VERSION", "../evil", ""), toolJob("TOOL_VERSION", "git", "2.0"), toolJob("INVENTORY", "git", ""), toolJob("APP_SELFTEST", "git", ""), toolJob("SHELL", "", "")} {
		if _, e := validate(raw(j), time.Now()); e == nil {
			t.Fatal("accepted", j)
		}
	}
}
func TestToolVersionCannotAutoWithoutLocalApproval(t *testing.T) {
	d, c, o := env(t)
	p := put(t, d, toolJob("TOOL_VERSION", "git", ""))
	if list, e := pendingJobs(d, c, time.Now()); e != nil || len(list) != 0 {
		t.Fatal(list, e)
	}
	if e := processPending(d, c, o, p); e == nil {
		t.Fatal("unapproved tool")
	}
	if _, e := os.Stat(filepath.Join(c, p.j.ID+".claim")); !os.IsNotExist(e) {
		t.Fatal("claim created")
	}
	if list, e := pendingJobsMode(d, c, time.Now(), "local"); e != nil || len(list) != 1 {
		t.Fatal(list, e)
	}
}
func TestInstallNeverAuto(t *testing.T) {
	d, c, o := env(t)
	p := put(t, d, toolJob("INSTALL_REQUEST", "git", "2.50.0"))
	if e := processPending(d, c, o, p); e == nil {
		t.Fatal("install auto")
	}
	if _, e := os.Stat(filepath.Join(c, p.j.ID+".claim")); !os.IsNotExist(e) {
		t.Fatal("claim created")
	}
}
func TestInstallFixedArgs(t *testing.T) {
	x, _ := lookupTool("git")
	a, e := installArgs(x, "2.50.0")
	if e != nil || !strings.Contains(strings.Join(a, " "), "--id Git.Git --exact --version 2.50.0 --source winget --scope user") {
		t.Fatal(a, e)
	}
	for _, bad := range []string{"--force", "--silent", "--accept-package-agreements", "--ignore-security-hash", "--override", "--allow-reboot"} {
		for _, v := range a {
			if v == bad {
				t.Fatal(bad)
			}
		}
	}
	x.Package = "Other.Package"
	if _, e := installArgs(x, "1.0"); e == nil {
		t.Fatal("wrong package accepted")
	}
}
func TestInventoryRoundtrip(t *testing.T) {
	d, c, o := env(t)
	p := put(t, d, toolJob("INVENTORY", "", ""))
	if e := processPending(d, c, o, p); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(resultPath(d, p.j))
	if e != nil {
		t.Fatal(e)
	}
	var r Result
	if e = json.Unmarshal(b, &r); e != nil || r.Schema != 3 || r.JobSHA != digest(p.raw) || len(r.Details) != 7 {
		t.Fatal(r, e)
	}
	for _, v := range r.Details {
		if v != "CANDIDATE_FOUND" && v != "NOT_DETECTED" {
			t.Fatal("unexpected private data", v)
		}
	}
}
func TestApprovalBindsJobBytes(t *testing.T) {
	d, c, o := env(t)
	p := put(t, d, toolJob("INSTALL_REQUEST", "git", "2.50.0"))
	q := p.j
	q.ToolVersion = "2.51.0"
	if e := os.WriteFile(filepath.Join(d, p.name), raw(q), 0600); e != nil {
		t.Fatal(e)
	}
	called := false
	e := processWithLocal(context.Background(), d, c, o, p, false, func(j Job, b []byte) Result { called = true; return blockedLocal(j, b, "BLOCKED", "test") })
	if e == nil || called {
		t.Fatal("changed job invoked")
	}
}
func TestDeclineResultNoRetry(t *testing.T) {
	d, c, o := env(t)
	p := put(t, d, toolJob("INSTALL_REQUEST", "git", "2.50.0"))
	called := 0
	fn := func(j Job, b []byte) Result { called++; return blockedLocal(j, b, "REJECTED", "test") }
	if e := processWithLocal(context.Background(), d, c, o, p, false, fn); e != nil {
		t.Fatal(e)
	}
	if e := processWithLocal(context.Background(), d, c, o, p, false, fn); e == nil || called != 1 {
		t.Fatal("duplicate", e, called)
	}
}
func TestConfigLocalRoundtrip(t *testing.T) {
	d, _, _ := env(t)
	c := desktopConfig{Dir: d, Tools: map[string]approval{}}
	if e := saveDesktop(c); e != nil {
		t.Fatal(e)
	}
	c.Tools["git"] = approval{"local-only", strings.Repeat("a", 64)}
	if e := saveDesktop(c); e != nil {
		t.Fatal(e)
	}
	x, e := loadDesktop()
	if e != nil || x.Dir != d || x.Tools["git"].Path != "local-only" {
		t.Fatal(x, e)
	}
	entries, _ := os.ReadDir(d)
	if len(entries) != 0 {
		t.Fatal("config leaked into sync")
	}
}
func TestVersionParsingAndBound(t *testing.T) {
	for _, c := range []struct{ id, text, expected string }{{"git", "git version 2.50.0.windows.1\r\n", "2.50.0.windows.1"}, {"python", "Python 3.13.4\n", "3.13.4"}, {"go", "go version go1.23.2 windows/amd64\n", "1.23.2"}, {"node", "v22.1.0\n", "22.1.0"}, {"python", "C:\\Users\\private\n", ""}} {
		if x := parseToolVersion(c.id, c.text); x != c.expected {
			t.Fatalf("%q != %q", x, c.expected)
		}
	}
	var w cappedOutput
	p := bytes.Repeat([]byte("x"), 10000)
	if n, e := w.Write(p); n != len(p) || e != nil || w.b.Len() != 4096 {
		t.Fatal(n, e, w.b.Len())
	}
}
func TestAppSelftestRequiresLocalProfile(t *testing.T) {
	d, c, o := env(t)
	p := put(t, d, appTestJob())
	if e := processPending(d, c, o, p); e == nil {
		t.Fatal("auto without profile")
	}
	r := selftestResult(p.j, p.raw, approval{})
	if r.Status != "BLOCKED" {
		t.Fatal(r)
	}
}

func appTestJob() Job {
	j := toolJob("APP_SELFTEST", "", "")
	j.AppSHA = strings.Repeat("a", 64)
	return j
}
func TestAppHashMustBeBound(t *testing.T) {
	j := appTestJob()
	j.AppSHA = ""
	if _, e := validate(raw(j), time.Now()); e == nil {
		t.Fatal("missing app hash accepted")
	}
	j = appTestJob()
	j.AppSHA = "bad"
	if _, e := validate(raw(j), time.Now()); e == nil {
		t.Fatal("bad app hash accepted")
	}
	j = appTestJob()
	j.Operation = "INVENTORY"
	if _, e := validate(raw(j), time.Now()); e == nil {
		t.Fatal("extra app hash accepted")
	}
}

func TestGoMachineScopeOnly(t *testing.T) {
	for _, spec := range toolCatalog {
		args, err := installArgs(spec, "1.27.5")
		if err != nil {
			t.Fatal(err)
		}
		want := "user"
		if spec.ID == "go" {
			want = "machine"
		}
		if !strings.Contains(strings.Join(args, " "), "--scope "+want+" ") {
			t.Fatal(spec.ID, args)
		}
	}
}
