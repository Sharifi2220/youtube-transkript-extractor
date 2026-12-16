package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

//go:embed guest_windows.exe
var guestBinary []byte

type sandboxFolder struct {
	Host     string `xml:"HostFolder"`
	Guest    string `xml:"SandboxFolder"`
	ReadOnly bool   `xml:"ReadOnly"`
}
type sandboxConfig struct {
	XMLName    xml.Name        `xml:"Configuration"`
	Networking string          `xml:"Networking"`
	VGPU       string          `xml:"vGPU"`
	Clipboard  string          `xml:"ClipboardRedirection"`
	Audio      string          `xml:"AudioInput"`
	Video      string          `xml:"VideoInput"`
	Printer    string          `xml:"PrinterRedirection"`
	Protected  string          `xml:"ProtectedClient"`
	Folders    []sandboxFolder `xml:"MappedFolders>MappedFolder"`
	Command    string          `xml:"LogonCommand>Command"`
}

func sandboxXML(input, output string) ([]byte, error) {
	return xml.MarshalIndent(sandboxConfig{Networking: "Disable", VGPU: "Disable", Clipboard: "Disable", Audio: "Disable", Video: "Disable", Printer: "Disable", Protected: "Enable", Folders: []sandboxFolder{{input, `C:\TestLabInput`, true}, {output, `C:\TestLabOutput`, false}}, Command: `C:\TestLabInput\observer.exe`}, "", "  ")
}

type observation struct {
	State      string `json:"state"`
	ExitCode   int    `json:"exit_code"`
	DurationMS int64  `json:"duration_ms"`
}

func parseObservation(b []byte) (observation, error) {
	var o observation
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if e := d.Decode(&o); e != nil {
		return o, e
	}
	if !json.Valid(b) || o.DurationMS < 0 || o.DurationMS > 120000 {
		return o, errors.New("Invalid sandbox observation")
	}
	switch o.State {
	case "EXITED":
	case "RUNNING_AT_10S", "START_FAILED":
		if o.ExitCode != -1 {
			return o, errors.New("Invalid exit code")
		}
	default:
		return o, errors.New("Unknown observation")
	}
	return o, nil
}
func sandboxExecutable(dir string, j Job, raw []byte) Result {
	return sandboxExecutableCtx(context.Background(), dir, j, raw)
}
func sandboxExecutableCtx(ctx context.Context, dir string, j Job, raw []byte) (r Result) {
	r = inspectExecutable(dir, j, raw)
	started := time.Now()
	r.Started = started.UTC()
	defer func() { r.Ended = time.Now().UTC(); r.Duration = time.Since(started).Milliseconds() }()
	r.Note = "Sandbox startup observation only; guest report is untrusted, not functional or installation acceptance."
	r.Status, r.ExitCode = "BLOCKED", 3
	if !r.Checks["artifact_sha256"] || !r.Checks["pe_executable"] || !r.Checks["windows_amd64"] {
		r.Status, r.ExitCode = "FAILED", 1
		return r
	}
	if runtime.GOOS != "windows" {
		r.Details["reason"] = "Windows Sandbox requires Windows"
		return r
	}
	_, outbox, e := stateDirs()
	if e != nil {
		r.Details["reason"] = "Local workspace unavailable"
		return r
	}
	stage, e := os.MkdirTemp(filepath.Dir(outbox), "sandbox-")
	if e != nil {
		r.Details["reason"] = "Cannot create disposable workspace"
		return r
	}
	input, output := filepath.Join(stage, "input"), filepath.Join(stage, "output")
	for _, p := range []string{input, output} {
		if e = os.Mkdir(p, 0700); e != nil {
			r.Details["reason"] = "Cannot create mapped folders"
			return r
		}
	}
	b, e := readRegular(filepath.Join(dir, "ARTIFACT_"+j.ArtifactSHA+".exe"), 128*1024*1024)
	if e != nil || digest(b) != j.ArtifactSHA {
		r.Status, r.ExitCode = "FAILED", 1
		r.Details["reason"] = "Artifact changed"
		return r
	}
	for n, data := range map[string][]byte{"app.exe": b, "observer.exe": guestBinary} {
		if e = os.WriteFile(filepath.Join(input, n), data, 0600); e != nil {
			r.Details["reason"] = "Staging failed"
			return r
		}
	}
	cfg, e := sandboxXML(input, output)
	if e != nil {
		return r
	}
	wsb := filepath.Join(stage, "TestLab.wsb")
	if e = os.WriteFile(wsb, cfg, 0600); e != nil {
		return r
	}
	exe := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsSandbox.exe")
	if !filepath.IsAbs(exe) {
		r.Details["reason"] = "Windows directory unavailable"
		return r
	}
	if st, e := os.Lstat(exe); e != nil || !st.Mode().IsRegular() || unsafeLink(st) {
		r.Details["reason"] = "Windows Sandbox not detected; no host fallback"
		fmt.Println("Windows Sandbox nicht gefunden. Lokale Konfiguration:", wsb)
		return r
	}
	if ctx.Err() != nil {
		r.Status, r.ExitCode = "CANCELLED", 4
		return r
	}
	c := exec.Command(exe, wsb)
	if e = c.Start(); e != nil {
		r.Details["reason"] = "Sandbox launch failed; no host fallback"
		fmt.Println("Sandbox konnte nicht starten:", e)
		return r
	}
	go func() { _ = c.Wait() }()
	fmt.Println("Sandbox gestartet (Startanforderung). Bitte Sandbox nach Test schliessen.")
	start := time.Now()
	r.Started = start.UTC()
	deadline := start.Add(time.Duration(j.Timeout) * time.Second)
	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			r.Status, r.ExitCode = "CANCELLED", 4
			r.Details["reason"] = "Observation cancelled; close Sandbox locally"
			return r
		}
		if st, e := os.Lstat(output); e != nil || !st.IsDir() || unsafeLink(st) {
			r.Status, r.ExitCode = "FAILED", 1
			r.Details["reason"] = "Output path changed"
			return r
		}
		if b, e := readRegular(filepath.Join(output, "observation.json"), 4096); e == nil {
			if o, e := parseObservation(b); e == nil {
				r.Checks["guest_observation_received"] = true
				r.Details["observation"] = o.State
				r.Details["guest_exit_code"] = fmt.Sprint(o.ExitCode)
				r.Details["guest_duration_ms"] = fmt.Sprint(o.DurationMS)
				switch o.State {
				case "RUNNING_AT_10S":
					r.Status, r.ExitCode = "OBSERVED", 0
				case "EXITED":
					if o.ExitCode == 0 {
						r.Status, r.ExitCode = "OBSERVED", 0
					} else {
						r.Status, r.ExitCode = "FAILED", 1
					}
				default:
					r.Status, r.ExitCode = "FAILED", 1
				}
				r.Ended = time.Now().UTC()
				r.Duration = time.Since(start).Milliseconds()
				return r
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	r.Status, r.ExitCode = "TIMEOUT", 2
	r.Details["reason"] = "No valid observation; close Sandbox locally"
	r.Ended = time.Now().UTC()
	r.Duration = time.Since(start).Milliseconds()
	return r
}
