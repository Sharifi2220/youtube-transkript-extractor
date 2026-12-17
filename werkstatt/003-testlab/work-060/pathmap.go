package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Fixed project-relative targets only. No path, script or hash from the job.
type mapTarget struct{ key, relative, cloudID, sha string }

var mapTargets = []mapTarget{
	{"bpo", "10_Graetzl_Haustechnik", "1k-IzhM3tnzQarwDD1-f_m5rCpNOwEkXm", ""},
	{"exchange", "10_Graetzl_Haustechnik/07_BETRIEB/GRAETZL_TESTLAB_EXCHANGE", "1psur68BIBxYWDLMWPnGiXI3WAHD9XjoG", ""},
	{"printwerk", "15_GRAETZL_PRINT_COMMONS", "1r7KNxBe4lhVyKelVS5HoT_dnB2wGsgM8", ""},
	{"diagnostic", "15_GRAETZL_PRINT_COMMONS/QA_017_PrintWerk_014_Logdiagnose/PrintWerk_LogDiagnose_014_x64.exe", "16C71nfyPkC58F7CPhTy_JJWYXXf5mKi_", "26b46a79c4d7cc59cf281ee1391f642c05e9580b2d38d2f744c0060201853a48"},
}

func plainAncestors(p string) bool {
	if !filepath.IsAbs(p) {
		return false
	}
	for {
		st, e := os.Lstat(p)
		if e != nil || !st.IsDir() || unsafeLink(st) {
			return false
		}
		q := filepath.Dir(p)
		if q == p {
			return true
		}
		p = q
	}
}
func projectRoot(exchange string) (string, bool) {
	d, e := checkedDir(exchange)
	if e != nil {
		return "", false
	}
	business := filepath.Dir(d)
	bpo := filepath.Dir(business)
	if !strings.EqualFold(filepath.Base(business), "07_BETRIEB") || !strings.EqualFold(filepath.Base(bpo), relativeProject) {
		return "", false
	}
	return filepath.Dir(bpo), true
}
func inspectMapTarget(root string, t mapTarget) (string, string) {
	p := filepath.Join(root, filepath.FromSlash(t.relative))
	if !plainAncestors(filepath.Dir(p)) {
		return "PARENT_UNAVAILABLE_OR_UNSAFE", ""
	}
	st, e := os.Lstat(p)
	if os.IsNotExist(e) {
		return "NOT_FOUND", ""
	}
	if e != nil {
		return "ACCESS_ERROR", ""
	}
	if unsafeLink(st) {
		return "LINK_OR_UNVERIFIED", ""
	}
	if t.sha == "" {
		if !st.IsDir() {
			return "WRONG_TYPE", ""
		}
		return "PRESENT", ""
	}
	b, e := readRegular(p, 16*1024*1024)
	if e != nil {
		return "UNREADABLE_OR_UNSAFE", ""
	}
	h := digest(b)
	if h != t.sha {
		return "HASH_MISMATCH", h
	}
	return "HASH_OK", h
}
func pathmapResult(dir string, j Job, b []byte) Result {
	start := time.Now()
	r := execute(j, b)
	r.Schema = 3
	r.Checks = map[string]bool{"configured_root_verified": false}
	r.Details = map[string]string{}
	r.Note = "Fixed project path map, no recursive inventory, no private paths, no code executed. Presence is not proof of sync; cloud readback separate."
	root, ok := projectRoot(dir)
	if !ok {
		resultStatus(&r, "BLOCKED", 3, start)
		return r
	}
	r.Checks["configured_root_verified"] = true
	// Only export a known, user-relative root alias; other roots remain local.
	if home, e := os.UserHomeDir(); e == nil && strings.EqualFold(filepath.Clean(root), filepath.Join(home, "Google Drive")) {
		r.Details["root_alias"] = "%USERPROFILE%/Google Drive"
	} else {
		r.Details["root_alias"] = "CONFIGURED_EXCHANGE_ANCESTOR"
	}
	for _, t := range mapTargets {
		status, h := inspectMapTarget(root, t)
		r.Details[t.key+".status"] = status
		r.Details[t.key+".relative"] = t.relative
		r.Details[t.key+".drive_id"] = t.cloudID
		if h != "" {
			r.Details[t.key+".sha256"] = h
		}
	}
	resultStatus(&r, "OBSERVED", 0, start)
	return r
}
