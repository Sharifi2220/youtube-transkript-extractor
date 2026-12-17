package main

import (
	"encoding/json"
	"testing"
)

func TestPolicyBitsIsolateAndDefaultDenyAdmin(t *testing.T) {
	var c desktopConfig
	if e := json.Unmarshal([]byte(`{"exchange":"old","pathmap_approved":true}`), &c); e != nil {
		t.Fatal(e)
	}
	if policyBits(c) != policyPathmap {
		t.Fatal("migration")
	}
	g, _ := lookupTool("go")
	git, _ := lookupTool("git")
	if allowInstallRequest(c, g) || !allowInstallRequest(c, git) {
		t.Fatal("default policy")
	}
	if !applyPolicy(&c, policyAdminRequest|policyInventory) || !allowInstallRequest(c, g) || !diagnosticApproved(c, "APP_INVENTORY") || diagnosticApproved(c, "PATHMAP") {
		t.Fatal("toggle isolation")
	}
	if applyPolicy(&c, 1<<30) {
		t.Fatal("unknown bits")
	}
	if !applyPolicy(&c, 0) || policyBits(c) != 0 {
		t.Fatal("revoke")
	}
}

func TestPowerShellAutomaticIsOffByDefaultAndSeparate(t *testing.T) {
	var c desktopConfig
	if e := json.Unmarshal([]byte(`{"exchange":"old","admin_install_requests_v1":true}`), &c); e != nil {
		t.Fatal(e)
	}
	if c.PSAutoUser || c.PSAutoAdmin {
		t.Fatal("automatic on after upgrade")
	}
	if !applyPolicy(&c, policyPSUser) || !c.PSAutoUser || c.PSAutoAdmin || c.AdminInstallRequests {
		t.Fatal("user box")
	}
	if !applyPolicy(&c, policyPSAdmin) || c.PSAutoUser || !c.PSAutoAdmin || policyBits(c) != policyPSAdmin {
		t.Fatal("admin box")
	}
	b, _ := json.Marshal(c)
	var again desktopConfig
	if json.Unmarshal(b, &again) != nil || !again.PSAutoAdmin {
		t.Fatal("not kept over restart")
	}
}
