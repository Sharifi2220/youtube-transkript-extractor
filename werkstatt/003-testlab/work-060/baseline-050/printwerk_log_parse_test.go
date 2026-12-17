package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFailed(t *testing.T) {
	a := parseLog("Laufzeitvertrag OK\nERROR: test_artwork (test_printwerk.Pdf)\n File C:\\Users\\PRIVATE\\app.py\npypdf.errors.DeprecationError: replace_contents requires PdfWriter PRIVATE\nRan 53 tests in 1.5s\nFAILED (errors=1)\n")
	if a.Status != "SELFTEST_FAILED" || !a.RuntimeContractOK || a.Tests != 53 || a.Errors != 1 || len(a.Failures) != 1 || a.Failures[0].Category != "PDF_WRITER_OWNERSHIP" {
		t.Fatal(a)
	}
	b, _ := json.Marshal(a)
	if strings.Contains(string(b), "PRIVATE") {
		t.Fatal("privacy leak")
	}
}
func TestPass(t *testing.T) {
	a := parseLog("Ran 53 tests in 1s\nOK\n")
	if !a.SummarySeen || a.Status != "SELFTEST_PASSED" || a.Tests != 53 {
		t.Fatal(a)
	}
}
func TestMissing(t *testing.T) {
	a := parseLog("random text\n")
	if a.SummarySeen || a.Status != "NO_TEST_SUMMARY" {
		t.Fatal(a)
	}
}
func TestAssert(t *testing.T) {
	a := parseLog("FAIL: test_example (T)\nAssertionError: private\nRan 1 test in 1s\nFAILED (failures=1)\n")
	if a.Failed != 1 || a.Failures[0].Category != "ASSERTION" {
		t.Fatal(a)
	}
}

func TestKnownPDFParseFailure(t *testing.T) {
	a := parseLog("ERROR: test_crop_and_rotation_pdf (test_artwork.ArtworkTests)\ncore.PlanError: PDF konnte nicht gelesen werden. PRIVATE\nRan 53 tests in 2.501s\nFAILED (errors=1)\n")
	if len(a.Failures) != 1 || a.Failures[0].Category != "PDF_PARSE" || a.Tests != 53 || a.Errors != 1 {
		t.Fatal(a)
	}
	b, _ := json.Marshal(a)
	if strings.Contains(string(b), "PRIVATE") {
		t.Fatal("privacy leak")
	}
}
