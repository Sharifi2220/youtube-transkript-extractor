package main

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestAppInventoryFixedSchema(t *testing.T) {
	j := toolJob("APP_INVENTORY", "", "")
	if _, e := validate(raw(j), time.Now()); e != nil {
		t.Fatal(e)
	}
	for _, bad := range []Job{toolJob("APP_INVENTORY", "go", ""), toolJob("APP_INVENTORY", "", "1.0"), toolJob("POWERSHELL", "", "")} {
		if _, e := validate(raw(bad), time.Now()); e == nil {
			t.Fatal("unexpected operation accepted")
		}
	}
	x := raw(j)
	x = append(append([]byte{}, x[:len(x)-1]...), []byte(`,"command":"anything"}`)...)
	if _, e := validate(x, time.Now()); e == nil {
		t.Fatal("arbitrary command accepted")
	}
}
func TestAppInventoryRequiresLocal(t *testing.T) {
	d, c, o := env(t)
	p := put(t, d, toolJob("APP_INVENTORY", "", ""))
	if l, e := pendingJobs(d, c, time.Now()); e != nil || len(l) != 0 {
		t.Fatal(l, e)
	}
	if e := processPending(d, c, o, p); e == nil {
		t.Fatal("automatic inventory accepted")
	}
	if l, e := pendingJobsMode(d, c, time.Now(), "local"); e != nil || len(l) != 1 {
		t.Fatal(l, e)
	}
	if e := processWithLocal(context.Background(), d, c, o, p, false, func(j Job, b []byte) Result { return blockedLocal(j, b, "REJECTED", "test") }); e != nil {
		t.Fatal(e)
	}
}
func TestAppInventoryReport(t *testing.T) {
	good := `{"scope":"project candidates only; not a complete PC inventory","limit_reached":false,"records":[{"source":"LOCALAPPDATA/Programs","name":"GraetzlTestLab.exe","version":"0.3.2","location":"GraetzlTestLab/0.3.2","kind":"executable_candidate"}],"warnings":[]}`
	if r, e := parseInventoryReport([]byte(good)); e != nil || len(r.Records) != 1 {
		t.Fatal(r, e)
	}
	for _, bad := range []string{good + `{}`, strings.Replace(good, "LOCALAPPDATA/Programs", "other", 1), strings.Replace(good, "GraetzlTestLab/0.3.2", "../private", 1), strings.Replace(good, `"warnings":[]`, `"warnings":null`, 1)} {
		if _, e := parseInventoryReport([]byte(bad)); e == nil {
			t.Fatal("bad report accepted")
		}
	}
}
func TestAppInventoryOutputBound(t *testing.T) {
	var w inventoryOutput
	v := []byte(strings.Repeat("x", 33000))
	n, e := w.Write(v)
	if n != len(v) || e != nil || !w.overflow || w.b.Len() != 32000 {
		t.Fatal(n, e, w.overflow, w.b.Len())
	}
}
