package main

import (
	"encoding/base64"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Schema 4 has no command allowlist. Whether a job runs with or without a
// question is decided only by the local checkboxes, never by the job itself.
// "session" is accepted for compatibility with 0.5.0 jobs and ignored.
func validPowerShellJob(j Job, fields map[string]bool) bool {
	if j.Operation != "POWERSHELL" || !fields["script"] || j.Administrator == nil || j.ReturnOutput == nil ||
		len(j.Script) == 0 || len(j.Script) > 6000 || !utf8.ValidString(j.Script) {
		return false
	}
	for _, r := range j.Script {
		if unicode.IsControl(r) && r != '\r' && r != '\n' && r != '\t' || unicode.Is(unicode.Cf, r) {
			return false
		}
	}
	// A lone CR ends a PowerShell line but is not shown as a line break in the
	// review box, so a command could hide behind a comment.
	if strings.Contains(strings.ReplaceAll(j.Script, "\r\n", "\n"), "\r") {
		return false
	}
	return !fields["session"] || nonceRE.MatchString(j.Session)
}

// psPreamble makes Windows PowerShell write readable UTF-8 text: no progress
// records and no OEM code page for umlauts.
const psPreamble = "$ProgressPreference='SilentlyContinue';[Console]::OutputEncoding=New-Object Text.UTF8Encoding $false;$OutputEncoding=[Console]::OutputEncoding;"

// psCommand builds the text for "-Command". The script travels unchanged as
// base64 and runs as a script block in the session scope, so line numbers,
// param and using keep working. (-EncodedCommand is not used: with redirected
// output it turns error messages into unreadable CLIXML.)
// The appended check keeps the usual meaning of the exit code: a failing last
// statement gives 1. Scripts with begin/process/end blocks cannot take it and
// run as they are.
func psCommand(script string) string {
	return psPreamble + "$__tl=[Text.Encoding]::UTF8.GetString([Convert]::FromBase64String('" +
		base64.StdEncoding.EncodeToString([]byte(script)) + "'));" +
		"try{$__tlb=[ScriptBlock]::Create($__tl+[char]10+'if(-not $?){exit 1}')}catch{$__tlb=$null};" +
		"if(-not $__tlb){$__tlb=[ScriptBlock]::Create($__tl)};" +
		"if($__tlb){. $__tlb}else{exit 1}"
}

// psCapture keeps the beginning and the end of long output. Installation
// errors are usually at the end, so dropping the tail hides the cause.
type psCapture struct {
	head, tail []byte
	total      int64
	headMax    int
	tailMax    int
	sink       func([]byte)
}

func newPSCapture(sink func([]byte)) *psCapture {
	return &psCapture{headMax: 768 * 1024, tailMax: 256 * 1024, sink: sink}
}
func (w *psCapture) Write(p []byte) (int, error) {
	w.total += int64(len(p))
	rest := p
	if n := w.headMax - len(w.head); n > 0 {
		if n > len(rest) {
			n = len(rest)
		}
		w.head = append(w.head, rest[:n]...)
		if w.sink != nil {
			w.sink(rest[:n])
		}
		rest = rest[n:]
	}
	if len(rest) > 0 {
		w.tail = append(w.tail, rest...)
		if len(w.tail) > w.tailMax {
			w.tail = append(w.tail[:0], w.tail[len(w.tail)-w.tailMax:]...)
		}
	}
	return len(p), nil
}
func (w *psCapture) truncated() bool { return w.total > int64(len(w.head)+len(w.tail)) }

// overflow is what still has to follow the head in the local log.
func (w *psCapture) overflow() []byte {
	if !w.truncated() {
		return w.tail
	}
	return append([]byte("\n\n[... TestLab: Mitte der Ausgabe gekürzt ...]\n\n"), w.tail...)
}
func (w *psCapture) bytes() []byte {
	return append(append([]byte(nil), w.head...), w.overflow()...)
}

const psExportMax = 24000

// psExport is the part that travels inside the result JSON.
func psExport(b []byte) ([]byte, bool) {
	if len(b) <= psExportMax {
		return b, false
	}
	mark := []byte("\n\n[... TestLab: gekürzt, vollständig in der OUTPUT-Datei ...]\n\n")
	head := 8000
	tail := psExportMax - head - len(mark)
	out := append(append([]byte(nil), b[:head]...), mark...)
	return append(out, b[len(b)-tail:]...), true
}

func psBaseResult(j Job, raw []byte) Result {
	r := execute(j, raw)
	r.Schema = 4
	r.Checks = map[string]bool{"job_validated": true}
	r.Details = map[string]string{"script_sha256": digest([]byte(j.Script))}
	r.Note = "PowerShell exit status is an observation, not proof of correctness."
	return r
}
func psRejected(j Job, raw []byte, status, reason string) Result {
	r := psBaseResult(j, raw)
	r.Details["reason"] = reason
	resultStatus(&r, status, 3, time.Now())
	return r
}
