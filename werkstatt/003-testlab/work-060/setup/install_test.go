package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstallAndRepeat(t *testing.T) {
	root := t.TempDir()
	b := []byte("test payload")
	p, e := installPayload(root, b, sha(b))
	if e != nil {
		t.Fatal(e)
	}
	x, e := installPayload(root, b, sha(b))
	if e != nil || x != p {
		t.Fatal(x, e)
	}
	if data, e := os.ReadFile(p); e != nil || string(data) != string(b) {
		t.Fatal(e)
	}
}
func TestInstallConflictPreserved(t *testing.T) {
	root := t.TempDir()
	p, e := installPayload(root, []byte("a"), sha([]byte("a")))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = installPayload(root, []byte("b"), sha([]byte("b"))); e == nil {
		t.Fatal("overwrote")
	}
	if data, _ := os.ReadFile(p); string(data) != "a" {
		t.Fatal("changed")
	}
}
func TestInstallHashBeforeWrite(t *testing.T) {
	root := t.TempDir()
	if _, e := installPayload(root, []byte("a"), sha([]byte("b"))); e == nil {
		t.Fatal("bad hash accepted")
	}
	if _, e := os.Stat(filepath.Join(root, "Programs")); !os.IsNotExist(e) {
		t.Fatal("wrote before validation")
	}
}
func TestInstallUnsafeAncestor(t *testing.T) {
	root := t.TempDir()
	other := t.TempDir()
	if e := os.Symlink(other, filepath.Join(root, "Programs")); e != nil {
		t.Skip(e)
	}
	if _, e := installPayload(root, []byte("a"), sha([]byte("a"))); e == nil {
		t.Fatal("symlink accepted")
	}
	if x, _ := os.ReadDir(other); len(x) != 0 {
		t.Fatal("wrote redirected directory")
	}
}

func TestUpgradeRemovesOnlyKnownOldExe(t *testing.T) {
	root := t.TempDir()
	p := predecessorPath(root, "0.3.0")
	if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		t.Fatal(e)
	}
	old := []byte("old executable")
	if e := os.WriteFile(p, old, 0600); e != nil {
		t.Fatal(e)
	}
	keep := filepath.Join(filepath.Dir(p), "report.txt")
	if e := os.WriteFile(keep, []byte("keep"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := removePredecessor(root, "0.3.0", sha([]byte("wrong"))); e == nil {
		t.Fatal("wrong digest accepted")
	}
	if _, e := os.Stat(p); e != nil {
		t.Fatal(e)
	}
	if _, e := installPayload(root, []byte("new"), sha([]byte("new"))); e != nil {
		t.Fatal(e)
	}
	if e := removePredecessor(root, "0.3.0", sha(old)); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("old file remains")
	}
	if b, e := os.ReadFile(keep); e != nil || string(b) != "keep" {
		t.Fatal("data lost", e)
	}
	if e := removePredecessor(root, "0.3.0", sha(old)); e != nil {
		t.Fatal(e)
	}
}
