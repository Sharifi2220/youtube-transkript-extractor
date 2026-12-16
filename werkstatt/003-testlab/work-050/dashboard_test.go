package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestUpdateStrictNameAndVersion(t *testing.T) {
	d, _, _ := env(t)
	n := "Graetzl_TestLab_Setup_0.5.1_Windows_x64.exe"
	if e := os.WriteFile(filepath.Join(d, n), guestBinary, 0600); e != nil {
		t.Fatal(e)
	}
	old := "Graetzl_TestLab_Setup_0.3.1_Windows_x64.exe"
	_ = os.WriteFile(filepath.Join(d, old), guestBinary, 0600)
	if got, e := availableUpdate(d); e != nil || got != n {
		t.Fatal(got, e)
	}
	for _, bad := range []string{old, "../" + n, "Graetzl_TestLab_Setup_00.5.1_Windows_x64.exe", "OTHER.exe"} {
		if _, e := verifiedUpdate(d, bad, digest(guestBinary)); e == nil {
			t.Fatal(bad)
		}
	}
	if _, e := verifiedUpdate(d, n, strings.Repeat("a", 64)); e == nil {
		t.Fatal("wrong digest")
	}
	if _, e := verifiedUpdate(d, n, digest(guestBinary)); e != nil {
		t.Fatal(e)
	}
}
func TestUpdatePartialAndNonPE(t *testing.T) {
	d, _, _ := env(t)
	n := "Graetzl_TestLab_Setup_0.5.2_Windows_x64.exe"
	p := filepath.Join(d, n)
	_ = os.WriteFile(p, guestBinary[:50], 0600)
	if _, e := verifiedUpdate(d, n, digest(guestBinary)); e == nil {
		t.Fatal("partial")
	}
	b := []byte(strings.Repeat("x", 100))
	_ = os.WriteFile(p, b, 0600)
	if _, e := verifiedUpdate(d, n, digest(b)); e == nil {
		t.Fatal("non-PE")
	}
}
func TestLatestReportPersistent(t *testing.T) {
	d, _, o := env(t)
	j := fixture()
	r := execute(j, raw(j))
	r.Ended = time.Now().UTC()
	if e := saveResult(o, j, r); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(latestReport(o), j.ID) {
		t.Fatal("missing report")
	}
	if strings.Contains(latestReport(d), j.ID) {
		t.Fatal("wrong dir")
	}
}
func TestBoundedLog(t *testing.T) {
	s := boundedLog("\x1b[31mred\x1b[0m\x00\n" + strings.Repeat("ü", 13000))
	if len([]rune(s)) != 12000 || strings.ContainsRune(s, 0) {
		t.Fatal("log limit")
	}
	if boundedLog("\x1b[31mred\x1b[0m\x00\n") != "red\n" {
		t.Fatal("escape")
	}
}
