package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// Only the two exact log names of the reported failures. No raw text exported.
var knownPrintLogs = []string{"PrintWerk-2039810322.log", "PrintWerk-4050360392.log"}

func printwerkLogResult(j Job, b []byte) Result {
	start := time.Now()
	r := execute(j, b)
	r.Schema = 3
	r.Checks = map[string]bool{"log_observed": false}
	r.Details = map[string]string{}
	r.Note = "Locally approved read-only analysis of known PrintWerk logs, not a new self-test. No raw logs or paths exported."
	if runtime.GOOS != "windows" {
		resultStatus(&r, "BLOCKED", 3, start)
		return r
	}
	root := filepath.Join(os.Getenv("LOCALAPPDATA"), "Graetzl", "PrintWerk", "logs")
	if !plainAncestors(root) {
		resultStatus(&r, "BLOCKED", 3, start)
		return r
	}
	for _, n := range knownPrintLogs {
		raw, e := readRegular(filepath.Join(root, n), 2*1024*1024)
		if e != nil {
			r.Details[n] = "LOG_UNAVAILABLE"
			continue
		}
		a := parseLog(string(raw))
		v, _ := json.Marshal(a)
		r.Details[n] = string(v)
		r.Checks["log_observed"] = true
	}
	if r.Checks["log_observed"] {
		resultStatus(&r, "OBSERVED", 0, start)
	} else {
		resultStatus(&r, "BLOCKED", 3, start)
	}
	return r
}
