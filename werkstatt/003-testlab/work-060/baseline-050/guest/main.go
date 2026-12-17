// A fixed-purpose observer, only delivered into the disposable Windows Sandbox.
package main

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type Observation struct {
	State      string `json:"state"`
	ExitCode   int    `json:"exit_code"`
	DurationMS int64  `json:"duration_ms"`
}

func main() {
	if runtime.GOOS != "windows" || !strings.EqualFold(os.Getenv("USERNAME"), "WDAGUtilityAccount") {
		return
	}
	const input = `C:\TestLabInput\app.exe`
	const out = `C:\TestLabOutput`
	start := time.Now()
	r := Observation{State: "START_FAILED", ExitCode: -1}
	work, e := os.MkdirTemp("", "TestLabApp-")
	if e == nil {
		var src *os.File
		src, e = os.Open(input)
		if e == nil {
			var dst *os.File
			dst, e = os.OpenFile(filepath.Join(work, "app.exe"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if e == nil {
				_, e = io.Copy(dst, src)
				ce := dst.Close()
				if e == nil {
					e = ce
				}
			}
			_ = src.Close()
		}
		if e == nil {
			c := exec.Command(filepath.Join(work, "app.exe"))
			c.Dir = work
			if c.Start() == nil {
				ch := make(chan error, 1)
				go func() { ch <- c.Wait() }()
				select {
				case e := <-ch:
					r.State = "EXITED"
					r.ExitCode = c.ProcessState.ExitCode()
					if e != nil && r.ExitCode == 0 {
						r.ExitCode = -1
					}
				case <-time.After(10 * time.Second):
					r.State = "RUNNING_AT_10S"
					r.ExitCode = -1
				}
			}
		}
	}
	r.DurationMS = time.Since(start).Milliseconds()
	b, e := json.Marshal(r)
	if e == nil {
		f, e := os.OpenFile(filepath.Join(out, "observation.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e == nil {
			_, _ = f.Write(b)
			_ = f.Close()
		}
	}
	// Leave sandbox available for local visual inspection; user closes it.
}

