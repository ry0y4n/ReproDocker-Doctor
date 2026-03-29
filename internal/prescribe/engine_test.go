package prescribe

import (
	"testing"

	"github.com/momosuke/reprodoctor/internal/types"
)

func TestPrescribe_Empty(t *testing.T) {
	e := NewDBEngine()
	result := &types.ClassificationResult{
		Categories: make(map[types.Category][]types.ClassifiedDiff),
	}

	list, err := e.Prescribe(result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if list.TotalCount != 0 {
		t.Errorf("expected 0 prescriptions, got %d", list.TotalCount)
	}
}

func TestPrescribe_TimestampDiffs(t *testing.T) {
	e := NewDBEngine()
	result := &types.ClassificationResult{
		Categories: map[types.Category][]types.ClassifiedDiff{
			types.CategoryTimestamp: {
				{
					File:     types.FileDiff{Path: "/var/log/dpkg.log"},
					Category: types.CategoryTimestamp,
					RuleID:   "TS-003",
				},
				{
					File:     types.FileDiff{Path: "/var/cache/apt/pkgcache.bin"},
					Category: types.CategoryTimestamp,
					RuleID:   "TS-003",
				},
			},
		},
	}

	list, err := e.Prescribe(result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if list.TotalCount == 0 {
		t.Fatal("expected at least 1 prescription")
	}

	// RX-TS-001 should match (it applies to TS-003)
	found := false
	for _, mp := range list.Prescriptions {
		if mp.Prescription.ID == "RX-TS-001" {
			found = true
			if len(mp.MatchedDiffs) != 2 {
				t.Errorf("RX-TS-001 matched %d diffs, want 2", len(mp.MatchedDiffs))
			}
		}
	}
	if !found {
		t.Error("expected to find RX-TS-001")
	}
}

func TestPrescribe_PackageDiffs(t *testing.T) {
	e := NewDBEngine()
	result := &types.ClassificationResult{
		Categories: map[types.Category][]types.ClassifiedDiff{
			types.CategoryPackage: {
				{
					File:     types.FileDiff{Path: "/var/lib/dpkg/status"},
					Category: types.CategoryPackage,
					RuleID:   "PKG-001",
				},
			},
		},
	}

	list, err := e.Prescribe(result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	found := false
	for _, mp := range list.Prescriptions {
		if mp.Prescription.ID == "RX-PKG-001" {
			found = true
		}
	}
	if !found {
		t.Error("expected to find RX-PKG-001")
	}
}

func TestPrescribe_PipDiffs(t *testing.T) {
	e := NewDBEngine()
	result := &types.ClassificationResult{
		Categories: map[types.Category][]types.ClassifiedDiff{
			types.CategoryPackage: {
				{
					File:     types.FileDiff{Path: "/usr/lib/python3.11/site-packages/requests/api.py"},
					Category: types.CategoryPackage,
					RuleID:   "PKG-002",
				},
			},
		},
	}

	list, err := e.Prescribe(result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	found := false
	for _, mp := range list.Prescriptions {
		if mp.Prescription.ID == "RX-PKG-002" {
			found = true
		}
	}
	if !found {
		t.Error("expected to find RX-PKG-002")
	}
}

func TestPrescribe_ArchiveDiffs(t *testing.T) {
	e := NewDBEngine()
	result := &types.ClassificationResult{
		Categories: map[types.Category][]types.ClassifiedDiff{
			types.CategoryArchive: {
				{
					File:     types.FileDiff{Path: "/data/archive.tar"},
					Category: types.CategoryArchive,
					RuleID:   "ARC-001",
				},
			},
		},
	}

	list, err := e.Prescribe(result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	found := false
	for _, mp := range list.Prescriptions {
		if mp.Prescription.ID == "RX-ARC-001" {
			found = true
		}
	}
	if !found {
		t.Error("expected to find RX-ARC-001")
	}
}

func TestPrescribe_SortBySeverity(t *testing.T) {
	e := NewDBEngine()
	result := &types.ClassificationResult{
		Categories: map[types.Category][]types.ClassifiedDiff{
			types.CategoryTimestamp: {
				{RuleID: "TS-004", Category: types.CategoryTimestamp,
					File: types.FileDiff{Path: "/app/__pycache__/main.pyc"}},
			},
			types.CategoryPackage: {
				{RuleID: "PKG-001", Category: types.CategoryPackage,
					File: types.FileDiff{Path: "/var/lib/dpkg/status"}},
			},
		},
	}

	list, err := e.Prescribe(result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if list.TotalCount < 2 {
		t.Fatalf("expected at least 2 prescriptions, got %d", list.TotalCount)
	}

	// High severity should come first
	firstSev := list.Prescriptions[0].Prescription.Severity
	if firstSev != "high" {
		t.Errorf("expected first prescription to be high severity, got %s", firstSev)
	}
}

func TestPrescribe_PycacheMatches(t *testing.T) {
	e := NewDBEngine()
	result := &types.ClassificationResult{
		Categories: map[types.Category][]types.ClassifiedDiff{
			types.CategoryTimestamp: {
				{RuleID: "TS-004", Category: types.CategoryTimestamp,
					File: types.FileDiff{Path: "/app/__pycache__/main.pyc"}},
			},
		},
	}

	list, err := e.Prescribe(result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	found := false
	for _, mp := range list.Prescriptions {
		if mp.Prescription.ID == "RX-TS-004" {
			found = true
		}
	}
	if !found {
		t.Error("expected to find RX-TS-004 for pycache diffs")
	}
}

func TestMatchPath(t *testing.T) {
	tests := []struct {
		pattern string
		path    string
		want    bool
	}{
		{"**/__pycache__/**", "/app/__pycache__/main.pyc", true},
		{"/var/log/", "/var/log/dpkg.log", true},
		{"/etc/ssl/certs/", "/etc/ssl/certs/ca-certificates.crt", true},
		{"/nonexistent/", "/var/log/dpkg.log", false},
		{"**.pyc", "/app/__pycache__/main.pyc", true},
	}

	for _, tt := range tests {
		got := matchPath(tt.pattern, tt.path)
		if got != tt.want {
			t.Errorf("matchPath(%q, %q) = %v, want %v", tt.pattern, tt.path, got, tt.want)
		}
	}
}

func TestEstimateImpact(t *testing.T) {
	rx := types.Prescription{}

	tests := []struct {
		count int
		want  string
	}{
		{1, "low — affects few files"},
		{5, "medium — affects several files"},
		{25, "high — affects many files"},
	}

	for _, tt := range tests {
		diffs := make([]types.ClassifiedDiff, tt.count)
		got := estimateImpact(rx, diffs)
		if got != tt.want {
			t.Errorf("estimateImpact(n=%d) = %q, want %q", tt.count, got, tt.want)
		}
	}
}

func TestBuiltinPrescriptions(t *testing.T) {
	rxs := builtinPrescriptions()
	if len(rxs) < 10 {
		t.Errorf("expected at least 10 built-in prescriptions, got %d", len(rxs))
	}

	// All prescriptions should have required fields
	for _, rx := range rxs {
		if rx.ID == "" {
			t.Error("prescription has empty ID")
		}
		if rx.Category == "" {
			t.Errorf("prescription %s has empty category", rx.ID)
		}
		if rx.Title == "" {
			t.Errorf("prescription %s has empty title", rx.ID)
		}
		if rx.Fix.Before == "" || rx.Fix.After == "" {
			t.Errorf("prescription %s has empty fix before/after", rx.ID)
		}
		if len(rx.References) == 0 {
			t.Errorf("prescription %s has no references", rx.ID)
		}
	}
}
