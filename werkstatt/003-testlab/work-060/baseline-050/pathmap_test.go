package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPathmapFixedTargets(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, relativeProject, "07_BETRIEB", folderName)
	if e := os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	t.Setenv("HOME", filepath.Join(root, "privateuser"))
	t.Setenv("USERPROFILE", filepath.Join(root, "privateuser"))
	j := fixture()
	j.Schema = 3
	j.Operation = "PATHMAP"
	b := raw(j)
	if _, e := validate(b, time.Now()); e != nil {
		t.Fatal(e)
	}
	r := pathmapResult(dir, j, b)
	if r.Status != "OBSERVED" || r.Details["bpo.status"] != "PRESENT" || r.Details["printwerk.status"] != "NOT_FOUND" || r.Details["root_alias"] != "CONFIGURED_EXCHANGE_ANCESTOR" {
		t.Fatal(r)
	}
	out, _ := json.Marshal(r)
	if strings.Contains(string(out), root) || strings.Contains(string(out), "privateuser") {
		t.Fatal("absolute path leaked")
	}
}
func TestPathmapRejectsWrongRoot(t *testing.T) {
	d, _, _ := env(t)
	j := fixture()
	j.Schema = 3
	j.Operation = "PATHMAP"
	if r := pathmapResult(d, j, raw(j)); r.Status != "BLOCKED" {
		t.Fatal(r)
	}
}
func TestPathmapHashAndMutation(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "sample")
	b := []byte("data")
	if e := os.WriteFile(p, b, 0600); e != nil {
		t.Fatal(e)
	}
	target := mapTarget{"test", "sample", "id", digest(b)}
	if s, _ := inspectMapTarget(root, target); s != "HASH_OK" {
		t.Fatal(s)
	}
	os.WriteFile(p, []byte("other"), 0600)
	if s, _ := inspectMapTarget(root, target); s != "HASH_MISMATCH" {
		t.Fatal(s)
	}
}
func TestPathmapNoArbitraryCommand(t *testing.T) {
	j := fixture()
	j.Schema = 3
	j.Operation = "PATHMAP"
	b := raw(j)
	b = append(b[:len(b)-1], []byte(`,"script":"x"}`)...)
	if _, e := validate(b, time.Now()); e == nil {
		t.Fatal("accepted script")
	}
	j.Operation = "POWERSHELL"
	if _, e := validate(raw(j), time.Now()); e == nil {
		t.Fatal("accepted arbitrary operation")
	}
}
func TestPathmapRequiresLocalApproval(t *testing.T) {
	d, c, o := env(t)
	j := fixture()
	j.Schema = 3
	j.Operation = "PATHMAP"
	p := put(t, d, j)
	if e := processPending(d, c, o, p); e == nil {
		t.Fatal("unapproved")
	}
	l, e := pendingJobsMode(d, c, time.Now(), "local")
	if e != nil || len(l) != 1 {
		t.Fatal(l, e)
	}
}
func TestPathmapRejectsLink(t *testing.T) {
	root := t.TempDir()
	if e := os.Symlink(t.TempDir(), filepath.Join(root, "link")); e != nil {
		t.Skip(e)
	}
	if s, _ := inspectMapTarget(root, mapTarget{"test", "link", "id", ""}); s != "LINK_OR_UNVERIFIED" {
		t.Fatal(s)
	}
}

func TestPathmapJobRoundtrip(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, relativeProject, "07_BETRIEB", folderName)
	if e := os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "state"))
	t.Setenv("APPDATA", filepath.Join(root, "state"))
	c, o, e := stateDirs()
	if e != nil {
		t.Fatal(e)
	}
	j := fixture()
	j.Schema = 3
	j.Operation = "PATHMAP"
	p := put(t, dir, j)
	if e = processWithLocal(context.Background(), dir, c, o, p, false, func(j Job, b []byte) Result { return pathmapResult(dir, j, b) }); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(resultPath(dir, j))
	if e != nil {
		t.Fatal(e)
	}
	var r Result
	if e = json.Unmarshal(b, &r); e != nil || r.JobSHA != digest(p.raw) || r.Nonce != j.Nonce || r.Details["exchange.status"] != "PRESENT" || r.Status != "OBSERVED" {
		t.Fatal(r, e)
	}
	if e = processWithLocal(context.Background(), dir, c, o, p, false, func(j Job, b []byte) Result { return pathmapResult(dir, j, b) }); e == nil {
		t.Fatal("duplicate accepted")
	}
}
