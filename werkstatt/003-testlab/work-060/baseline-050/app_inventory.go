package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode"
)

// Fixed, embedded script only. No script, path, command or argument supplied by a Drive job.
//
//go:embed app_inventory.ps1
var inventoryScript string

type inventoryRecord struct {
	Source   string `json:"source"`
	Name     string `json:"name"`
	Version  string `json:"version"`
	Location string `json:"location"`
	Kind     string `json:"kind"`
}
type inventoryReport struct {
	Scope    string            `json:"scope"`
	Limit    bool              `json:"limit_reached"`
	Records  []inventoryRecord `json:"records"`
	Warnings []string          `json:"warnings"`
}

const inventoryScope = "project candidates only; not a complete PC inventory"

func parseInventoryReport(raw []byte) (inventoryReport, error) {
	var r inventoryReport
	if len(raw) > 32000 {
		return r, errors.New("Inventory output too large")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if e := dec.Decode(&r); e != nil {
		return r, e
	}
	var extra any
	if dec.Decode(&extra) != io.EOF {
		return r, errors.New("Extra output")
	}
	if r.Scope != inventoryScope || r.Records == nil || r.Warnings == nil || len(r.Records) > 120 || len(r.Warnings) > 20 {
		return r, errors.New("Invalid inventory contract")
	}
	validText := func(s string, max int) bool {
		if len(s) > max {
			return false
		}
		for _, c := range s {
			if unicode.IsControl(c) {
				return false
			}
		}
		return true
	}
	for _, rec := range r.Records {
		switch rec.Source {
		case "HKCU", "HKLM64", "HKLM32", "HKCU32", "LOCALAPPDATA/Programs", "LOCALAPPDATA", "ProgramFiles", "ProgramFiles(x86)":
		default:
			return r, errors.New("Unknown scope")
		}
		switch rec.Kind {
		case "registry_entry", "executable_candidate", "version_folder_unconfirmed":
		default:
			return r, errors.New("Unknown evidence kind")
		}
		if rec.Name == "" || !validText(rec.Name, 160) || !validText(rec.Version, 80) || !validText(rec.Location, 220) || strings.ContainsAny(rec.Location, ":\\") || strings.HasPrefix(rec.Location, "/") || strings.Contains(rec.Location, "..") {
			return r, errors.New("Invalid record")
		}
	}
	for _, s := range r.Warnings {
		if !validText(s, 140) {
			return r, errors.New("Invalid warning")
		}
	}
	return r, nil
}

// Limit retained output and consume remaining bytes without blocking the child.
type inventoryOutput struct {
	b        bytes.Buffer
	overflow bool
}

func (w *inventoryOutput) Write(p []byte) (int, error) {
	n := len(p)
	remaining := 32000 - w.b.Len()
	if len(p) > remaining {
		w.overflow = true
		p = p[:remaining]
	}
	_, _ = w.b.Write(p)
	return n, nil
}
func appInventoryResult(j Job, b []byte) Result {
	start := time.Now()
	r := execute(j, b)
	r.Schema = 3
	r.Checks = map[string]bool{"readonly_inventory_completed": false}
	r.Details = map[string]string{}
	r.Note = "Locally approved fixed read-only project-candidate inventory. Registry entries and candidate files are not proof of working installations or safe deletion. Not a complete PC inventory."
	if runtime.GOOS != "windows" {
		r.Details["reason"] = "Windows required"
		resultStatus(&r, "BLOCKED", 3, start)
		return r
	}
	// Use the OS PowerShell at its fixed path, not PATH lookup, a profile, or cloud script.
	root := os.Getenv("SystemRoot")
	p := filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	if !filepath.IsAbs(root) {
		r.Details["reason"] = "Windows directory unavailable"
		resultStatus(&r, "BLOCKED", 3, start)
		return r
	}
	st, e := os.Lstat(p)
	if e != nil || !st.Mode().IsRegular() || unsafeLink(st) {
		r.Details["reason"] = "Windows PowerShell unavailable"
		resultStatus(&r, "BLOCKED", 3, start)
		return r
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(j.Timeout)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, p, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", inventoryScript)
	cmd.Dir = filepath.Dir(p)
	configureProbe(cmd)
	var out inventoryOutput
	cmd.Stdout = &out
	cmd.Stderr = io.Discard
	cmd.WaitDelay = 2 * time.Second
	e = cmd.Run()
	if ctx.Err() != nil {
		resultStatus(&r, "TIMEOUT", 2, start)
		return r
	}
	if e != nil || out.overflow {
		r.Details["reason"] = "Inventory command failed or output exceeded limit"
		resultStatus(&r, "FAILED", 1, start)
		return r
	}
	report, e := parseInventoryReport(out.b.Bytes())
	if e != nil {
		r.Details["reason"] = "Invalid bounded inventory report"
		resultStatus(&r, "FAILED", 1, start)
		return r
	}
	// Individual JSON rows, fixed keys; no paths outside the checked program roots or raw command logs.
	r.Details["candidate_count"] = fmt.Sprint(len(report.Records))
	r.Details["limit_reached"] = fmt.Sprint(report.Limit)
	warnings, _ := json.Marshal(report.Warnings)
	r.Details["warnings"] = string(warnings)
	for i, rec := range report.Records {
		row, _ := json.Marshal(rec)
		r.Details[fmt.Sprintf("candidate_%03d", i+1)] = string(row)
	}
	// The sync protocol accepts at most 64 KiB; leave space for envelope.
	encoded, _ := json.MarshalIndent(r, "", "  ")
	if len(encoded) > 60000 {
		return blockedLocal(j, b, "BLOCKED", "Inventory result exceeds sync budget")
	}
	r.Checks["readonly_inventory_completed"] = true
	resultStatus(&r, "OBSERVED", 0, start)
	return r
}
