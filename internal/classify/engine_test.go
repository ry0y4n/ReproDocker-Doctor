package classify

import (
	"testing"

	"github.com/momosuke/reprodoctor/internal/types"
)

func TestClassify_EmptyDiff(t *testing.T) {
	e := NewRuleEngine()
	diff := &types.StructuredDiff{}

	result, err := e.Classify(diff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Summary.TotalDiffs != 0 {
		t.Errorf("expected 0 diffs, got %d", result.Summary.TotalDiffs)
	}
	if result.UnknownRate != 0 {
		t.Errorf("expected 0 unknown rate, got %f", result.UnknownRate)
	}
}

func TestClassify_Timestamp_LogCache(t *testing.T) {
	e := NewRuleEngine()
	diff := &types.StructuredDiff{
		Files: []types.FileDiff{
			{Path: "/var/log/dpkg.log", ChangeType: "modified"},
			{Path: "/var/cache/apt/pkgcache.bin", ChangeType: "modified"},
		},
	}

	result, err := e.Classify(diff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tsCount := len(result.Categories[types.CategoryTimestamp])
	if tsCount != 2 {
		t.Errorf("expected 2 TS diffs, got %d", tsCount)
	}

	for _, cd := range result.Categories[types.CategoryTimestamp] {
		if cd.RuleID != "TS-003" {
			t.Errorf("expected rule TS-003, got %s", cd.RuleID)
		}
		if cd.Severity != "low" {
			t.Errorf("expected severity low, got %s", cd.Severity)
		}
	}
}

func TestClassify_Timestamp_Pycache(t *testing.T) {
	e := NewRuleEngine()
	diff := &types.StructuredDiff{
		Files: []types.FileDiff{
			{Path: "/app/__pycache__/main.cpython-311.pyc", ChangeType: "modified"},
			{Path: "/usr/lib/python3.11/test.pyc", ChangeType: "modified"},
		},
	}

	result, err := e.Classify(diff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tsCount := len(result.Categories[types.CategoryTimestamp])
	if tsCount != 2 {
		t.Errorf("expected 2 TS diffs, got %d", tsCount)
	}

	for _, cd := range result.Categories[types.CategoryTimestamp] {
		if cd.RuleID != "TS-004" {
			t.Errorf("expected rule TS-004, got %s", cd.RuleID)
		}
	}
}

func TestClassify_Timestamp_MtimeOnly(t *testing.T) {
	e := NewRuleEngine()
	diff := &types.StructuredDiff{
		Files: []types.FileDiff{
			{
				Path: "/usr/lib/libfoo.so", ChangeType: "modified",
				HashA: "abc123", HashB: "abc123",
				MtimeA: "2026-01-01T00:00:00Z", MtimeB: "2026-01-01T00:00:01Z",
			},
		},
	}

	result, err := e.Classify(diff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tsCount := len(result.Categories[types.CategoryTimestamp])
	if tsCount != 1 {
		t.Errorf("expected 1 TS diff, got %d", tsCount)
	}
	if result.Categories[types.CategoryTimestamp][0].RuleID != "TS-001" {
		t.Errorf("expected TS-001, got %s", result.Categories[types.CategoryTimestamp][0].RuleID)
	}
}

func TestClassify_Package_Apt(t *testing.T) {
	e := NewRuleEngine()
	diff := &types.StructuredDiff{
		Files: []types.FileDiff{
			{Path: "/var/lib/dpkg/status", ChangeType: "modified"},
			{Path: "/var/lib/apt/extended_states", ChangeType: "modified"},
		},
	}

	result, err := e.Classify(diff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	pkgCount := len(result.Categories[types.CategoryPackage])
	if pkgCount != 2 {
		t.Errorf("expected 2 PKG diffs, got %d", pkgCount)
	}
}

func TestClassify_Package_Pip(t *testing.T) {
	e := NewRuleEngine()
	diff := &types.StructuredDiff{
		Files: []types.FileDiff{
			{Path: "/usr/lib/python3.11/site-packages/requests/api.py", ChangeType: "modified"},
		},
	}

	result, err := e.Classify(diff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	pkgCount := len(result.Categories[types.CategoryPackage])
	if pkgCount != 1 {
		t.Errorf("expected 1 PKG diff, got %d", pkgCount)
	}
	if result.Categories[types.CategoryPackage][0].RuleID != "PKG-002" {
		t.Errorf("expected PKG-002, got %s", result.Categories[types.CategoryPackage][0].RuleID)
	}
}

func TestClassify_Package_Npm(t *testing.T) {
	e := NewRuleEngine()
	diff := &types.StructuredDiff{
		Files: []types.FileDiff{
			{Path: "/app/node_modules/express/package.json", ChangeType: "modified"},
		},
	}

	result, err := e.Classify(diff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	pkgCount := len(result.Categories[types.CategoryPackage])
	if pkgCount != 1 {
		t.Errorf("expected 1 PKG diff, got %d", pkgCount)
	}
}

func TestClassify_Archive_Tar(t *testing.T) {
	e := NewRuleEngine()
	diff := &types.StructuredDiff{
		Files: []types.FileDiff{
			{Path: "/data/archive.tar", ChangeType: "modified"},
			{Path: "/data/backup.tar.gz", ChangeType: "modified"},
			{Path: "/data/bundle.tgz", ChangeType: "modified"},
		},
	}

	result, err := e.Classify(diff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	arcCount := len(result.Categories[types.CategoryArchive])
	if arcCount != 3 {
		t.Errorf("expected 3 ARC diffs, got %d", arcCount)
	}
}

func TestClassify_Archive_Gzip(t *testing.T) {
	e := NewRuleEngine()
	diff := &types.StructuredDiff{
		Files: []types.FileDiff{
			{Path: "/data/file.gz", ChangeType: "modified"},
		},
	}

	result, err := e.Classify(diff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	arcCount := len(result.Categories[types.CategoryArchive])
	if arcCount != 1 {
		t.Errorf("expected 1 ARC diff, got %d", arcCount)
	}
	if result.Categories[types.CategoryArchive][0].RuleID != "ARC-002" {
		t.Errorf("expected ARC-002, got %s", result.Categories[types.CategoryArchive][0].RuleID)
	}
}

func TestClassify_Network_Certs(t *testing.T) {
	e := NewRuleEngine()
	diff := &types.StructuredDiff{
		Files: []types.FileDiff{
			{Path: "/etc/ssl/certs/ca-certificates.crt", ChangeType: "modified"},
		},
	}

	result, err := e.Classify(diff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	netCount := len(result.Categories[types.CategoryNetwork])
	if netCount != 1 {
		t.Errorf("expected 1 NET diff, got %d", netCount)
	}
}

func TestClassify_Network_AptLists(t *testing.T) {
	e := NewRuleEngine()
	diff := &types.StructuredDiff{
		Files: []types.FileDiff{
			{Path: "/var/lib/apt/lists/deb.debian.org_debian_dists_bookworm_main_Packages", ChangeType: "modified"},
		},
	}

	result, err := e.Classify(diff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	netCount := len(result.Categories[types.CategoryNetwork])
	if netCount != 1 {
		t.Errorf("expected 1 NET diff, got %d", netCount)
	}
}

func TestClassify_Environment_Owner(t *testing.T) {
	e := NewRuleEngine()
	diff := &types.StructuredDiff{
		Files: []types.FileDiff{
			{Path: "/app/main.go", ChangeType: "modified", OwnerA: "1000:1000", OwnerB: "0:0"},
		},
	}

	result, err := e.Classify(diff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	envCount := len(result.Categories[types.CategoryEnvironment])
	if envCount != 1 {
		t.Errorf("expected 1 ENV diff, got %d", envCount)
	}
}

func TestClassify_Ordering_DpkgInfo(t *testing.T) {
	e := NewRuleEngine()
	diff := &types.StructuredDiff{
		Files: []types.FileDiff{
			{Path: "/var/lib/dpkg/info/curl.list", ChangeType: "added"},
		},
	}

	result, err := e.Classify(diff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ordCount := len(result.Categories[types.CategoryOrdering])
	if ordCount != 1 {
		t.Errorf("expected 1 ORD diff, got %d", ordCount)
	}
}

func TestClassify_Unknown(t *testing.T) {
	e := NewRuleEngine()
	diff := &types.StructuredDiff{
		Files: []types.FileDiff{
			{Path: "/some/random/file.txt", ChangeType: "modified"},
		},
	}

	result, err := e.Classify(diff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	unkCount := len(result.Categories[types.CategoryUnknown])
	if unkCount != 1 {
		t.Errorf("expected 1 UNK diff, got %d", unkCount)
	}
	if result.UnknownRate != 1.0 {
		t.Errorf("expected unknown rate 1.0, got %f", result.UnknownRate)
	}
}

func TestClassify_Summary(t *testing.T) {
	e := NewRuleEngine()
	diff := &types.StructuredDiff{
		Files: []types.FileDiff{
			{Path: "/var/log/dpkg.log", ChangeType: "modified"},
			{Path: "/var/log/apt/term.log", ChangeType: "modified"},
			{Path: "/var/lib/dpkg/status", ChangeType: "modified"},
			{Path: "/some/file.txt", ChangeType: "modified"},
		},
	}

	result, err := e.Classify(diff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Summary.TotalDiffs != 4 {
		t.Errorf("expected 4 total diffs, got %d", result.Summary.TotalDiffs)
	}
	if result.Summary.ClassifiedRate != 0.75 {
		t.Errorf("expected classified rate 0.75, got %f", result.Summary.ClassifiedRate)
	}
	if result.Summary.TopCategory != types.CategoryTimestamp {
		t.Errorf("expected top category TS, got %s", result.Summary.TopCategory)
	}
}

func TestClassify_HighConfidenceWins(t *testing.T) {
	// TS-001 (0.95) should win over TS-003 (0.90) for a log file with matching hashes
	e := NewRuleEngine()
	diff := &types.StructuredDiff{
		Files: []types.FileDiff{
			{
				Path: "/var/log/test.log", ChangeType: "modified",
				HashA: "same", HashB: "same",
				MtimeA: "2026-01-01", MtimeB: "2026-01-02",
			},
		},
	}

	result, err := e.Classify(diff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tsFiles := result.Categories[types.CategoryTimestamp]
	if len(tsFiles) != 1 {
		t.Fatalf("expected 1 TS diff, got %d", len(tsFiles))
	}
	// TS-001 has confidence 0.95, TS-003 has 0.90
	if tsFiles[0].RuleID != "TS-001" {
		t.Errorf("expected TS-001 (higher confidence), got %s", tsFiles[0].RuleID)
	}
}

func TestClassify_GoModVendor(t *testing.T) {
	e := NewRuleEngine()
	diff := &types.StructuredDiff{
		Files: []types.FileDiff{
			{Path: "vendor/github.com/pkg/errors/errors.go", ChangeType: "modified"},
		},
	}

	result, err := e.Classify(diff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	pkgCount := len(result.Categories[types.CategoryPackage])
	if pkgCount != 1 {
		t.Errorf("expected 1 PKG diff, got %d", pkgCount)
	}
}
