//go:build windows

package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The admin helper test starts this test binary again with --ps-helper.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "--ps-helper" {
		psHelperMain()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func psRun(t *testing.T, ctx context.Context, script string, timeout int) (Result, string) {
	t.Helper()
	j := psTestJob(time.Now())
	*j.ReturnOutput = true
	j.Script = script
	j.Timeout = timeout
	raw, _ := json.Marshal(j)
	r := runPS(ctx, j, raw, t.TempDir())
	b, e := base64.StdEncoding.DecodeString(r.Details["output_base64"])
	if e != nil {
		t.Fatal(e)
	}
	return r, string(b)
}

func TestPowerShellExecution(t *testing.T) {
	bg := context.Background()
	r, out := psRun(t, bg, "Write-Output 'TestLab-CI-OK'; exit 0", 60)
	if r.Status != "PASSED" || !strings.Contains(out, "TestLab-CI-OK") {
		t.Fatalf("execution: %+v %q", r, out)
	}
	if r, _ = psRun(t, bg, "Start-Sleep -Seconds 30", 1); r.Status != "TIMEOUT" {
		t.Fatalf("timeout: %+v", r)
	}
	if r, _ = psRun(t, bg, "exit 7", 60); r.Status != "FAILED" || r.ExitCode != 7 {
		t.Fatalf("exit: %+v", r)
	}
	ctx, cancel := context.WithCancel(bg)
	cancel()
	if r, _ = psRun(t, ctx, "exit 0", 60); r.Status != "CANCELLED" {
		t.Fatalf("cancel: %+v", r)
	}
	j := psTestJob(time.Now())
	raw, _ := json.Marshal(j)
	r = runPS(bg, j, raw, t.TempDir())
	if r.Status != "PASSED" || r.Details["output_base64"] != "" {
		t.Fatalf("unapproved export: %+v", r)
	}
}

func TestPowerShellReadableOutput(t *testing.T) {
	bg := context.Background()
	// Umlauts from PowerShell itself and from a native program; progress and errors.
	script := "Write-Output 'Grätzl Öl Übung ß'\ncmd.exe /c echo Ärger\nWrite-Progress -Activity 'x' -Status 'y'\nGet-Item C:\\does-not-exist-testlab\nWrite-Output 'done'"
	r, out := psRun(t, bg, script, 60)
	t.Log(out)
	for _, want := range []string{"Grätzl Öl Übung ß", "Ärger", "does-not-exist-testlab", "done"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %q (%+v)", want, out, r)
		}
	}
	if strings.Contains(out, "CLIXML") || strings.Contains(out, "<Objs") {
		t.Fatalf("XML noise: %q", out)
	}
	if r.Details["output_encoding"] != "utf-8" {
		t.Fatal(r.Details)
	}
	// Errors are readable, keep their place in the output and their line number.
	if strings.Index(out, "does-not-exist-testlab") > strings.LastIndex(out, "done") || !strings.Contains(out, ":4 ") {
		t.Fatalf("error order or line number: %q", out)
	}
	// Scripts that must start with param still work, with umlauts.
	r, out = psRun(t, bg, "param($name='Grätzl')\nWrite-Output \"Hallo $name\"", 60)
	if r.Status != "PASSED" || !strings.Contains(out, "Hallo Grätzl") {
		t.Fatalf("param script: %+v %q", r, out)
	}
}

func TestPowerShellLongOutputKeepsEnd(t *testing.T) {
	r, out := psRun(t, context.Background(), "'BEGIN'; 1..40000 | ForEach-Object { 'line ' + $_ + (' ' + 'x' * 40) }; 'ERROR-AT-END'", 300)
	if r.Status != "PASSED" || r.Details["export_truncated"] != "true" || !strings.HasPrefix(out, "BEGIN") || !strings.Contains(out, "ERROR-AT-END") {
		t.Fatalf("%+v %d", r, len(out))
	}
}

func TestPowerShellOutputFile(t *testing.T) {
	d, local := t.TempDir(), t.TempDir()
	j := psTestJob(time.Now())
	*j.ReturnOutput = true
	j.Script = "1..3000 | ForEach-Object { 'Zeile ' + $_ + ' äöü' }"
	j.Timeout = 120
	raw, _ := json.Marshal(j)
	r := runPS(context.Background(), j, raw, local)
	publishOutput(d, local, j, &r)
	b, e := os.ReadFile(filepath.Join(d, "OUTPUT_"+j.ID+".txt"))
	if e != nil || r.Details["output_file"] == "" {
		t.Fatal(e, r.Details)
	}
	if !strings.Contains(string(b), "Zeile 1 äöü") || !strings.Contains(string(b), "Zeile 3000 äöü") {
		t.Fatal("output file incomplete", len(b))
	}
}

// Hosted runners are elevated, so "runas" starts the helper without a prompt.
// This covers the pipe, identity checks, execution, cancel and shutdown; it
// does not cover the UAC prompt itself.
func TestAdminHelper(t *testing.T) {
	if elevated, e := psElevated(); e != nil || !elevated {
		t.Skip("needs an elevated test host")
	}
	root, e := psLocalDir()
	if e != nil {
		t.Fatal(e)
	}
	if e = startHelper(); e != nil {
		t.Fatal(e)
	}
	defer stopHelper()
	job := func(script string) (Job, []byte) {
		j := psTestJob(time.Now())
		a, o := true, true
		j.Administrator, j.ReturnOutput, j.Script, j.Timeout = &a, &o, script, 60
		raw, _ := json.Marshal(j)
		return j, raw
	}
	// Two jobs over the same helper, without a new start.
	for _, word := range []string{"erste Prüfung", "zweite Prüfung"} {
		j, raw := job("([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator); '" + word + "'")
		r := runViaHelper(context.Background(), j, raw, root)
		b, _ := base64.StdEncoding.DecodeString(r.Details["output_base64"])
		if r.Status != "PASSED" || !strings.Contains(string(b), "True") || !strings.Contains(string(b), word) {
			t.Fatalf("%+v %q", r, b)
		}
		d := t.TempDir()
		publishOutput(d, root, j, &r)
		if out, e := os.ReadFile(filepath.Join(d, r.Details["output_file"])); e != nil || !strings.Contains(string(out), word) {
			t.Fatal(e, r.Details)
		}
	}
	j, raw := job("Start-Sleep -Seconds 40")
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(2*time.Second, cancel)
	start := time.Now()
	if r := runViaHelper(ctx, j, raw, root); r.Status != "CANCELLED" || time.Since(start) > 30*time.Second {
		t.Fatalf("cancel: %+v", r)
	}
	// A job that does not ask for administrator rights is refused by the helper.
	plain := psTestJob(time.Now())
	rawPlain, _ := json.Marshal(plain)
	if r := runViaHelper(context.Background(), plain, rawPlain, root); r.Status == "PASSED" {
		t.Fatalf("helper ran a normal job: %+v", r)
	}
	stopHelper()
	if helperAlive() {
		t.Fatal("helper still reported")
	}
}

func TestPowerShellScriptForms(t *testing.T) {
	bg := context.Background()
	for _, c := range []struct {
		script, want, status string
		code                 int
	}{
		{"Write-Output 'a'\nGet-Item C:\\does-not-exist-testlab", "does-not-exist-testlab", "FAILED", 1},
		{"Get-Item C:\\does-not-exist-testlab\nWrite-Output 'weiter'", "weiter", "PASSED", 0},
		{"cmd.exe /c exit 3", "", "FAILED", 1},
		{"throw 'Stopp Übung'", "Stopp Übung", "FAILED", 1},
		{"Write-Output 'vor'\nif ( {", "ParseException", "FAILED", 1},
		{"using namespace System.Text\n[StringBuilder]::new('using-ok').ToString()", "using-ok", "PASSED", 0},
		{"begin { 'anfang' }\nend { 'ende' }", "ende", "PASSED", 0},
		{"Write-Output 'x' # comment at the end", "x", "PASSED", 0},
		{"function f { exit 5 }\n'vor-exit'\nf", "vor-exit", "FAILED", 5},
		{"$n = \"zwei`nZeilen\"; \"\"\"$n\"\"\"", "Zeilen\"", "PASSED", 0},
	} {
		r, out := psRun(t, bg, c.script, 60)
		if r.Status != c.status || r.ExitCode != c.code || !strings.Contains(out, c.want) || strings.Contains(out, "CLIXML") {
			t.Errorf("%q: %s %d %q", c.script, r.Status, r.ExitCode, out)
		}
	}
}
