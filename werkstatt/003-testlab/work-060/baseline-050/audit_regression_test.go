package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A final regular file must not make an unsafe ancestor link acceptable.
func TestApprovedBinaryRejectsAncestorLink(t *testing.T) {
	root := t.TempDir()
	real := filepath.Join(root, "actual")
	if err := os.Mkdir(real, 0700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(real, "fixture.exe")
	if err := os.WriteFile(target, []byte("synthetic bytes"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := fileDigest(target); err != nil {
		t.Fatalf("ordinary path rejected: %v", err)
	}
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(real, alias); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	if _, err := fileDigest(filepath.Join(alias, "fixture.exe")); err == nil {
		t.Fatal("approved-file hashing accepted a linked ancestor")
	}
}

func TestProbeFailureChild(t *testing.T) {
	if os.Getenv("TESTLAB_SYNTHETIC_PROBE_CHILD") == "1" {
		os.Exit(17)
	}
}

func TestProbeFailureDetails(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestProbeFailureChild$")
	cmd.Env = append(os.Environ(), "TESTLAB_SYNTHETIC_PROBE_CHILD=1")
	err := cmd.Run()
	if err == nil {
		t.Fatal("fixture did not fail")
	}
	r := Result{}
	probeFailure(&r, err, false)
	if r.Details["process_exit_code"] != "17" || r.Details["reason"] != "PROCESS_EXIT_NONZERO" {
		t.Fatalf("wrong details: %v", r.Details)
	}
	probeFailure(&r, err, true)
	if r.Details["reason"] != "PROCESS_TIMEOUT" {
		t.Fatal(r.Details)
	}
	r = Result{}
	probeFailure(&r, errors.New("private path should not leave host"), false)
	if len(r.Details) != 1 || r.Details["reason"] != "PROCESS_START_OR_WAIT_FAILED" {
		t.Fatal(r.Details)
	}
}
