// Package classify implements the rule-based diff classification engine.
package classify

import (
	"path/filepath"
	"strings"

	"github.com/momosuke/reprodoctor/internal/types"
)

// Engine defines the interface for classification operations.
type Engine interface {
	Classify(diff *types.StructuredDiff) (*types.ClassificationResult, error)
}

// Rule defines a single classification rule.
type Rule struct {
	ID          string         `yaml:"id"          json:"id"`
	Name        string         `yaml:"name"        json:"name"`
	Description string         `yaml:"description" json:"description"`
	Category    types.Category `yaml:"category"    json:"category"`
	Severity    string         `yaml:"severity"    json:"severity"`
	Confidence  float64        `yaml:"confidence"  json:"confidence"`
}

// RuleEngine implements Engine with built-in rules.
type RuleEngine struct {
	rules []classifyFunc
}

// classifyFunc tries to classify a FileDiff. Returns nil if it doesn't match.
type classifyFunc func(f types.FileDiff) *types.ClassifiedDiff

// NewRuleEngine creates a RuleEngine with all built-in rules.
func NewRuleEngine() *RuleEngine {
	e := &RuleEngine{}
	e.rules = []classifyFunc{
		ruleTimestampMtimeOnly,
		ruleTimestampLayerCreated,
		ruleTimestampLogCache,
		ruleTimestampPycache,
		rulePackageApt,
		rulePackagePip,
		rulePackageNpm,
		rulePackageGoMod,
		ruleArchiveTar,
		ruleArchiveGzip,
		ruleNetworkCerts,
		ruleNetworkAptLists,
		ruleEnvironmentOwner,
		ruleOrderingDpkgInfo,
	}
	return e
}

// Classify classifies all file diffs in the StructuredDiff.
func (e *RuleEngine) Classify(diff *types.StructuredDiff) (*types.ClassificationResult, error) {
	result := &types.ClassificationResult{
		Categories: make(map[types.Category][]types.ClassifiedDiff),
	}

	for _, f := range diff.Files {
		cd := e.classifyFile(f)
		result.Categories[cd.Category] = append(result.Categories[cd.Category], cd)
	}

	result.Summary = computeSummary(result.Categories)
	if result.Summary.TotalDiffs > 0 {
		unkCount := result.Summary.ByCategory[types.CategoryUnknown]
		result.UnknownRate = float64(unkCount) / float64(result.Summary.TotalDiffs)
	}

	return result, nil
}

func (e *RuleEngine) classifyFile(f types.FileDiff) types.ClassifiedDiff {
	var best *types.ClassifiedDiff

	for _, rule := range e.rules {
		cd := rule(f)
		if cd == nil {
			continue
		}
		if best == nil || cd.Confidence > best.Confidence {
			best = cd
		}
	}

	if best != nil {
		return *best
	}

	return types.ClassifiedDiff{
		File:       f,
		Category:   types.CategoryUnknown,
		RuleID:     "UNK-000",
		RuleName:   "unclassified",
		Confidence: 0.0,
		Severity:   "low",
		Reason:     "No classification rule matched",
	}
}

func computeSummary(categories map[types.Category][]types.ClassifiedDiff) types.ClassificationSummary {
	s := types.ClassificationSummary{
		ByCategory: make(map[types.Category]int),
		BySeverity: make(map[string]int),
	}

	topCount := 0
	for cat, diffs := range categories {
		count := len(diffs)
		s.TotalDiffs += count
		s.ByCategory[cat] = count

		if cat != types.CategoryUnknown && count > topCount {
			topCount = count
			s.TopCategory = cat
		}

		for _, d := range diffs {
			s.BySeverity[d.Severity]++
		}
	}

	classified := s.TotalDiffs - s.ByCategory[types.CategoryUnknown]
	if s.TotalDiffs > 0 {
		s.ClassifiedRate = float64(classified) / float64(s.TotalDiffs)
	}

	return s
}

// --- Built-in Rules ---

// TS-001: File content identical but mtime differs.
func ruleTimestampMtimeOnly(f types.FileDiff) *types.ClassifiedDiff {
	if f.ChangeType != "modified" {
		return nil
	}
	if f.HashA != "" && f.HashB != "" && f.HashA == f.HashB &&
		f.MtimeA != "" && f.MtimeB != "" && f.MtimeA != f.MtimeB {
		return &types.ClassifiedDiff{
			File: f, Category: types.CategoryTimestamp,
			RuleID: "TS-001", RuleName: "file_mtime_only",
			Confidence: 0.95, Severity: "low",
			Reason: "File content identical (same hash) but mtime differs",
		}
	}
	return nil
}

// TS-002: Layer created timestamp differs (detected via layer metadata).
func ruleTimestampLayerCreated(f types.FileDiff) *types.ClassifiedDiff {
	// This is handled at the layer level, not file level in a real implementation.
	return nil
}

// TS-003: Log/cache files with timestamp differences.
func ruleTimestampLogCache(f types.FileDiff) *types.ClassifiedDiff {
	logPaths := []string{"/var/log/", "/var/cache/"}
	for _, p := range logPaths {
		if strings.HasPrefix(f.Path, p) {
			return &types.ClassifiedDiff{
				File: f, Category: types.CategoryTimestamp,
				RuleID: "TS-003", RuleName: "log_cache_timestamp",
				Confidence: 0.90, Severity: "low",
				Reason: "Log/cache file likely differs due to timestamp",
			}
		}
	}
	return nil
}

// TS-004: __pycache__ / .pyc files.
func ruleTimestampPycache(f types.FileDiff) *types.ClassifiedDiff {
	if strings.Contains(f.Path, "__pycache__/") || strings.HasSuffix(f.Path, ".pyc") {
		return &types.ClassifiedDiff{
			File: f, Category: types.CategoryTimestamp,
			RuleID: "TS-004", RuleName: "pycache_timestamp",
			Confidence: 0.92, Severity: "low",
			Reason: "Python bytecode files contain compilation timestamps",
		}
	}
	return nil
}

// PKG-001: apt/dpkg files.
func rulePackageApt(f types.FileDiff) *types.ClassifiedDiff {
	aptPaths := []string{"/var/lib/dpkg/", "/var/lib/apt/"}
	for _, p := range aptPaths {
		if strings.HasPrefix(f.Path, p) && f.ChangeType == "modified" {
			return &types.ClassifiedDiff{
				File: f, Category: types.CategoryPackage,
				RuleID: "PKG-001", RuleName: "apt_package_diff",
				Confidence: 0.90, Severity: "high",
				Reason: "apt/dpkg state file differs — package version may have changed",
			}
		}
	}
	return nil
}

// PKG-002: pip/site-packages files.
func rulePackagePip(f types.FileDiff) *types.ClassifiedDiff {
	if strings.Contains(f.Path, "site-packages/") && f.ChangeType == "modified" {
		return &types.ClassifiedDiff{
			File: f, Category: types.CategoryPackage,
			RuleID: "PKG-002", RuleName: "pip_package_diff",
			Confidence: 0.88, Severity: "high",
			Reason: "Python package file differs — pip resolved a different version",
		}
	}
	return nil
}

// PKG-003: npm/node_modules files.
func rulePackageNpm(f types.FileDiff) *types.ClassifiedDiff {
	if strings.Contains(f.Path, "node_modules/") && f.ChangeType == "modified" {
		return &types.ClassifiedDiff{
			File: f, Category: types.CategoryPackage,
			RuleID: "PKG-003", RuleName: "npm_package_diff",
			Confidence: 0.85, Severity: "high",
			Reason: "Node module differs — npm resolved a different version",
		}
	}
	return nil
}

// PKG-004: Go modules.
func rulePackageGoMod(f types.FileDiff) *types.ClassifiedDiff {
	if (strings.Contains(f.Path, "/go/pkg/mod/") || f.Path == "go.sum" || strings.HasPrefix(f.Path, "vendor/")) &&
		f.ChangeType == "modified" {
		return &types.ClassifiedDiff{
			File: f, Category: types.CategoryPackage,
			RuleID: "PKG-004", RuleName: "go_module_diff",
			Confidence: 0.87, Severity: "medium",
			Reason: "Go module file differs",
		}
	}
	return nil
}

// ARC-001: tar archives.
func ruleArchiveTar(f types.FileDiff) *types.ClassifiedDiff {
	ext := strings.ToLower(filepath.Ext(f.Path))
	if ext == ".tar" || ext == ".tgz" || strings.HasSuffix(f.Path, ".tar.gz") {
		if f.ChangeType == "modified" {
			return &types.ClassifiedDiff{
				File: f, Category: types.CategoryArchive,
				RuleID: "ARC-001", RuleName: "tar_archive_diff",
				Confidence: 0.80, Severity: "medium",
				Reason: "Tar archive metadata (timestamps, ordering) may differ",
			}
		}
	}
	return nil
}

// ARC-002: gzip files.
func ruleArchiveGzip(f types.FileDiff) *types.ClassifiedDiff {
	if strings.HasSuffix(f.Path, ".gz") && !strings.HasSuffix(f.Path, ".tar.gz") {
		if f.ChangeType == "modified" {
			return &types.ClassifiedDiff{
				File: f, Category: types.CategoryArchive,
				RuleID: "ARC-002", RuleName: "gzip_header_diff",
				Confidence: 0.85, Severity: "low",
				Reason: "Gzip header contains OS info and timestamp that may differ",
			}
		}
	}
	return nil
}

// NET-003: CA certificates.
func ruleNetworkCerts(f types.FileDiff) *types.ClassifiedDiff {
	if strings.HasPrefix(f.Path, "/etc/ssl/certs/") || strings.HasPrefix(f.Path, "/usr/share/ca-certificates/") {
		return &types.ClassifiedDiff{
			File: f, Category: types.CategoryNetwork,
			RuleID: "NET-003", RuleName: "ca_certificates_diff",
			Confidence: 0.88, Severity: "medium",
			Reason: "CA certificates updated between builds",
		}
	}
	return nil
}

// NET-004: apt repository lists.
func ruleNetworkAptLists(f types.FileDiff) *types.ClassifiedDiff {
	if strings.HasPrefix(f.Path, "/var/lib/apt/lists/") {
		return &types.ClassifiedDiff{
			File: f, Category: types.CategoryNetwork,
			RuleID: "NET-004", RuleName: "apt_lists_diff",
			Confidence: 0.92, Severity: "medium",
			Reason: "Package repository metadata changed between builds",
		}
	}
	return nil
}

// ENV-003: File ownership differs.
func ruleEnvironmentOwner(f types.FileDiff) *types.ClassifiedDiff {
	if f.OwnerA != "" && f.OwnerB != "" && f.OwnerA != f.OwnerB {
		return &types.ClassifiedDiff{
			File: f, Category: types.CategoryEnvironment,
			RuleID: "ENV-003", RuleName: "owner_diff",
			Confidence: 0.90, Severity: "low",
			Reason: "File ownership (UID/GID) differs between builds",
		}
	}
	return nil
}

// ORD-002: dpkg info ordering.
func ruleOrderingDpkgInfo(f types.FileDiff) *types.ClassifiedDiff {
	if strings.HasPrefix(f.Path, "/var/lib/dpkg/info/") && f.ChangeType == "added" {
		return &types.ClassifiedDiff{
			File: f, Category: types.CategoryOrdering,
			RuleID: "ORD-002", RuleName: "dpkg_info_ordering",
			Confidence: 0.80, Severity: "low",
			Reason: "dpkg info files may appear in different order",
		}
	}
	return nil
}
