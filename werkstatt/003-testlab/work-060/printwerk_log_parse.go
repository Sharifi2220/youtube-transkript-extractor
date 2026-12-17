// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"regexp"
	"strconv"
	"strings"
)

type finding struct {
	Test      string `json:"test"`
	Kind      string `json:"kind"`
	Exception string `json:"exception,omitempty"`
	Category  string `json:"category,omitempty"`
}
type analysis struct {
	Status            string    `json:"status"`
	RuntimeContractOK bool      `json:"runtime_contract_ok"`
	Tests             int       `json:"tests_run"`
	Failures          []finding `json:"findings"`
	Errors            int       `json:"errors"`
	Failed            int       `json:"failures"`
	Skipped           int       `json:"skipped"`
	SummarySeen       bool      `json:"summary_seen"`
}

var allowedTests = map[string]bool{"test_alpha_white_and_exif": true, "test_api_untrusted_and_missing_front": true, "test_art_worker_current_dependency_gate": true, "test_artwork": true, "test_back_two_files_and_invalid_count": true, "test_bad_art": true, "test_bad_device": true, "test_bad_dimensions": true, "test_blank_art_is_error_not_synthetic": true, "test_browser_failure_keeps_server": true, "test_cal_and_plan": true, "test_catalog": true, "test_crop_and_rotation_pdf": true, "test_determinism": true, "test_device_change": true, "test_existing_strict_import_rejected_wrong_size": true, "test_failure_report": true, "test_fit_never_distorts": true, "test_formats_and_preflight": true, "test_grid_bounds_partition": true, "test_import_never_unmarked": true, "test_impossible_margins": true, "test_invalid_host_token_origin": true, "test_invalid_inputs": true, "test_invalid_mem": true, "test_loopback_only": true, "test_missing_asset_http_503": true, "test_missing_asset_is_visible_before_binding": true, "test_mock_local_chat": true, "test_model_guard": true, "test_no_cut_ignores_irrelevant_cutter": true, "test_no_cut_profile_has_sheet_printable_area": true, "test_no_cutter": true, "test_no_gap": true, "test_non_object_message": true, "test_non_object_provider_response": true, "test_numeric_string_resource_bound": true, "test_oversize_and_truncated": true, "test_pdf_api": true, "test_pdf_sizes": true, "test_pdf_timeout_does_not_block_plan": true, "test_raster_a4_a3_with_dimensions_and_marks": true, "test_ready_file_exclusive": true, "test_real_loopback": true, "test_report_and_invalid": true, "test_rotation_single_a6": true, "test_target_worker_import_contract": true, "test_uncut": true, "test_uncut_full_sheet_never_silent_unmarked": true, "test_untrusted_art_not_dispatched": true, "test_v3": true, "test_vector_arbitrary_sizes_and_repeated_text": true, "test_writer_ownership_before_all_merges": true}
var testLine = regexp.MustCompile(`^(ERROR|FAIL): (test_[A-Za-z0-9_]{1,80}) \(`)
var totalLine = regexp.MustCompile(`^Ran ([0-9]{1,5}) tests? in `)
var counts = regexp.MustCompile(`(errors|failures|skipped)=([0-9]{1,5})`)
var knownExceptions = []string{"DeprecationError", "AssertionError", "ModuleNotFoundError", "ImportError", "AttributeError", "ValueError", "TypeError", "FileNotFoundError", "PermissionError", "OSError", "UnicodeDecodeError", "UnicodeEncodeError", "TimeoutExpired", "PlanError", "PdfReadError", "UnidentifiedImageError", "MemoryError", "RuntimeError", "KeyError", "IndexError", "OverflowError", "NotImplementedError", "ConnectionError", "HTTPException"}

// Only fixed categories and identifier-shaped test method names leave this machine; never exception messages, paths or source lines.
func parseLog(s string) analysis {
	a := analysis{Status: "NO_TEST_SUMMARY", Failures: []finding{}}
	for _, raw := range strings.Split(s, "\n") {
		l := strings.TrimSpace(raw)
		if strings.Contains(l, "Laufzeitvertrag OK") {
			a.RuntimeContractOK = true
		}
		if m := testLine.FindStringSubmatch(l); m != nil {
			if len(a.Failures) < 100 {
				name := m[2]
				if !allowedTests[name] {
					name = "UNKNOWN_TEST"
				}
				a.Failures = append(a.Failures, finding{Test: name, Kind: m[1]})
			}
			continue
		}
		if m := totalLine.FindStringSubmatch(l); m != nil {
			a.Tests, _ = strconv.Atoi(m[1])
			continue
		}
		if a.Tests > 0 && (l == "OK" || strings.HasPrefix(l, "OK (") || strings.HasPrefix(l, "FAILED (")) {
			a.SummarySeen = true
			a.Status = "SELFTEST_PASSED"
			if strings.HasPrefix(l, "FAILED") {
				a.Status = "SELFTEST_FAILED"
			}
			for _, m := range counts.FindAllStringSubmatch(l, -1) {
				n, _ := strconv.Atoi(m[2])
				switch m[1] {
				case "errors":
					a.Errors = n
				case "failures":
					a.Failed = n
				case "skipped":
					a.Skipped = n
				}
			}
			continue
		}
		if len(a.Failures) == 0 {
			continue
		}
		f := &a.Failures[len(a.Failures)-1]
		for _, e := range knownExceptions {
			if strings.HasPrefix(l, e+":") || strings.HasPrefix(l, "pypdf.errors."+e+":") || strings.HasPrefix(l, "core."+e+":") || strings.HasPrefix(l, "PIL."+e+":") || strings.HasPrefix(l, "subprocess."+e+":") || l == e {
				f.Exception = e
				switch {
				case strings.Contains(l, "replace_contents") || strings.Contains(l, "PdfWriter"):
					f.Category = "PDF_WRITER_OWNERSHIP"
				case e == "PlanError" && strings.Contains(l, "PDF konnte nicht gelesen werden"):
					f.Category = "PDF_PARSE"
				case strings.Contains(l, "Installationsvorgabe"):
					f.Category = "DEPENDENCY_CONTRACT"
				case e == "ImportError" || e == "ModuleNotFoundError":
					f.Category = "IMPORT"
				case e == "AssertionError":
					f.Category = "ASSERTION"
				case e == "PermissionError" || e == "FileNotFoundError":
					f.Category = "FILE_ACCESS"
				default:
					f.Category = "OTHER"
				}
				break
			}
		}
	}
	if !a.SummarySeen && len(a.Failures) > 0 {
		a.Status = "FAILURE_DETAILS_NO_SUMMARY"
	}
	return a
}
