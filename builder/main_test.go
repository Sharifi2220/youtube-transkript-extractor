package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestPayload(t *testing.T) {
	d := t.TempDir()
	if e := unpack(payload, d); e != nil {
		t.Fatal(e)
	}
	z, e := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if e != nil {
		t.Fatal(e)
	}
	for _, n := range files {
		var want []byte
		for _, f := range z.File {
			if f.Name == n {
				r, e := f.Open()
				if e != nil {
					t.Fatal(e)
				}
				want, e = io.ReadAll(r)
				r.Close()
				if e != nil {
					t.Fatal(e)
				}
			}
		}
		got, e := os.ReadFile(filepath.Join(d, n))
		if e != nil || !bytes.Equal(got, want) {
			t.Fatalf("mismatch %s %v", n, e)
		}
	}
	if e := unpack(payload, d); e == nil {
		t.Fatal("overwrote files")
	}
}
func TestTamper(t *testing.T) {
	d := t.TempDir()
	bad := append([]byte{}, payload...)
	bad[30] ^= 1
	if e := unpack(bad, d); e == nil {
		t.Fatal("accepted altered archive")
	}
	f, e := os.ReadDir(d)
	if e != nil || len(f) != 0 {
		t.Fatal("wrote invalid payload")
	}
}

func TestProgress(t *testing.T) {
	r := &progressReport{}
	r.set(1, "Python ready")
	r.Write([]byte("TF_PROG"))
	r.Write([]byte("RESS:3:venv ready\nnormal log\nTF_WARNING:Deno missing\n"))
	stage, msg, log, warn, done, e := r.snapshot()
	if stage != 3 || msg != "venv ready" || log != "normal log\r\nTF_WARNING:Deno missing\r\n" || warn != "Deno missing" || done || e != "" {
		t.Fatalf("unexpected progress: %d %q %q %q %v %q", stage, msg, log, warn, done, e)
	}
	r.Write([]byte("TF_PROGRESS:2:backwards\nTF_PROGRESS:8:premature finish\n"))
	stage, _, _, _, _, _ = r.snapshot()
	if stage != 3 {
		t.Fatal("false or backward progress")
	}
	r.finish(nil)
	stage, _, _, _, done, e = r.snapshot()
	if stage != 8 || !done || e != "" {
		t.Fatal("finish missing")
	}
}

func TestFinishFailure(t *testing.T) {
	r := &progressReport{stage: 7}
	r.finish(os.ErrPermission)
	n, _, _, _, done, e := r.snapshot()
	if n != 7 || !done || e == "" {
		t.Fatal("false success")
	}
}
func TestLaunchPath(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, "Programs", "TranscriptFlow", "0.4.6-dev")
	if _, e := verifiedLaunchPath(base, target); e == nil {
		t.Fatal("accepted missing installation")
	}
	if e := os.MkdirAll(filepath.Join(target, ".venv", "Scripts"), 0700); e != nil {
		t.Fatal(e)
	}
	for n, v := range map[string]string{"INSTALL_OK.txt": "0.4.6-dev\n", "modern_app.py": "test", filepath.Join(".venv", "Scripts", "pythonw.exe"): "test"} {
		if e := os.WriteFile(filepath.Join(target, n), []byte(v), 0600); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := verifiedLaunchPath(base, target); e != nil {
		t.Fatal(e)
	}
	if _, e := verifiedLaunchPath(base, base); e == nil {
		t.Fatal("accepted wrong root")
	}
}

func TestOptionalShortcutFailureDoesNotClaimLink(t *testing.T) {
	r := &progressReport{stage: 7}
	r.Write([]byte("TF_WARNING:Desktop unavailable\nTF_INSTALLED:test\n"))
	r.finish(nil)
	n, m, log, w, done, e := r.snapshot()
	if n != 8 || !done || e != "" || m != "Startbereit." || w == "" || log == "" {
		t.Fatalf("bad result %d %q %q %q %v %q", n, m, log, w, done, e)
	}
}
func TestLocalLogPersistsErrors(t *testing.T) {
	r := &progressReport{stage: 6}
	r.openLog(t.TempDir())
	r.Write([]byte("PowerShell detail: test error\n"))
	r.finish(os.ErrPermission)
	data, e := os.ReadFile(r.logPath)
	if e != nil || !bytes.Contains(data, []byte("PowerShell detail: test error")) {
		t.Fatal("missing diagnostic log", e)
	}
	_, _, log, _, _, _ := r.snapshot()
	if !bytes.Contains([]byte(log), []byte(r.logPath)) {
		t.Fatal("missing log path")
	}
}
