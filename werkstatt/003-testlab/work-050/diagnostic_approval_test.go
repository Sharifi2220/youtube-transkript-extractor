package main

import (
	"encoding/json"
	"testing"
)

func TestDiagnosticApprovalIsolated(t *testing.T) {
	var c desktopConfig
	ops := []string{"PATHMAP", "PRINTWERK_LOG", "APP_INVENTORY"}
	for _, op := range ops {
		if diagnosticApproved(c, op) {
			t.Fatal("default allow", op)
		}
		var x desktopConfig
		if !approveDiagnostic(&x, op) {
			t.Fatal(op)
		}
		for _, other := range ops {
			if diagnosticApproved(x, other) != (op == other) {
				t.Fatal("cross-profile authorization", op, other)
			}
		}
	}
	for _, op := range []string{"INSTALL_REQUEST", "TOOL_VERSION", "APP_SELFTEST", "SANDBOX_EXE", "POWERSHELL", "SHELL", "ADMIN", ""} {
		if _, ok := diagnosticScope(op); ok {
			t.Fatal("unexpected scope", op)
		}
		if approveDiagnostic(&c, op) || diagnosticApproved(c, op) {
			t.Fatal("unapproved operation", op)
		}
	}
}
func TestDiagnosticApprovalPersistenceAndRevoke(t *testing.T) {
	d, _, _ := env(t)
	var c desktopConfig
	if err := json.Unmarshal([]byte(`{"exchange":"old","pathmap_approved":true}`), &c); err != nil {
		t.Fatal(err)
	}
	if !diagnosticApproved(c, "PATHMAP") || diagnosticApproved(c, "PRINTWERK_LOG") || diagnosticApproved(c, "APP_INVENTORY") {
		t.Fatal("unsafe migration")
	}
	c.Dir = d
	approveDiagnostic(&c, "PRINTWERK_LOG")
	approveDiagnostic(&c, "APP_INVENTORY")
	if err := saveDesktop(c); err != nil {
		t.Fatal(err)
	}
	got, err := loadDesktop()
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{"PATHMAP", "PRINTWERK_LOG", "APP_INVENTORY"} {
		if !diagnosticApproved(got, op) {
			t.Fatal("lost approval", op)
		}
	}
	revokeDiagnostics(&got)
	if err := saveDesktop(got); err != nil {
		t.Fatal(err)
	}
	got, err = loadDesktop()
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{"PATHMAP", "PRINTWERK_LOG", "APP_INVENTORY"} {
		if diagnosticApproved(got, op) {
			t.Fatal("revoke failed", op)
		}
	}
}
