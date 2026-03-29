// Package types defines the core data types for ReproDocker Doctor.
package types

import "time"

// --- Build types ---

// BuildRequest represents a request to build Docker images.
type BuildRequest struct {
	Dockerfile string            `json:"dockerfile"`
	Context    string            `json:"context"`
	BuildArgs  map[string]string `json:"build_args,omitempty"`
	Builder    string            `json:"builder"`
	Platform   string            `json:"platform,omitempty"`
	NoCache    bool              `json:"no_cache"`
	Delay      time.Duration     `json:"delay"`
}

// BuildResult holds the result of two consecutive builds.
type BuildResult struct {
	ImageRef1 string        `json:"image_ref1"`
	ImageRef2 string        `json:"image_ref2"`
	Snapshot  BuildSnapshot `json:"snapshot"`
	BuildLog1 string        `json:"build_log1"`
	BuildLog2 string        `json:"build_log2"`
	Duration1 time.Duration `json:"duration1"`
	Duration2 time.Duration `json:"duration2"`
}

// BuildSnapshot captures the build environment state.
type BuildSnapshot struct {
	DockerVersion   string            `json:"docker_version"`
	BuildKitVersion string            `json:"buildkit_version"`
	Platform        string            `json:"platform"`
	BuildArgs       map[string]string `json:"build_args,omitempty"`
	EnvVars         map[string]string `json:"env_vars,omitempty"`
	SourceDateEpoch string            `json:"source_date_epoch,omitempty"`
	ReproPolicy     string            `json:"repro_policy,omitempty"`
	Timestamp       time.Time         `json:"timestamp"`
}

// --- Diff types ---

// StructuredDiff is the structured representation of an OCI image diff.
type StructuredDiff struct {
	ImageA      ImageInfo    `json:"image_a"`
	ImageB      ImageInfo    `json:"image_b"`
	IsIdentical bool         `json:"is_identical"`
	Layers      []LayerDiff  `json:"layers"`
	Files       []FileDiff   `json:"files"`
	Config      ConfigDiff   `json:"config"`
	Manifest    ManifestDiff `json:"manifest"`
	Summary     DiffSummary  `json:"summary"`
}

// ImageInfo holds metadata about an OCI image.
type ImageInfo struct {
	Ref        string `json:"ref"`
	Digest     string `json:"digest"`
	Size       int64  `json:"size"`
	Created    string `json:"created"`
	LayerCount int    `json:"layer_count"`
}

// LayerDiff represents the diff between two layers.
type LayerDiff struct {
	Index       int        `json:"index"`
	DigestA     string     `json:"digest_a"`
	DigestB     string     `json:"digest_b"`
	SizeA       int64      `json:"size_a"`
	SizeB       int64      `json:"size_b"`
	IsIdentical bool       `json:"is_identical"`
	Files       []FileDiff `json:"files"`
}

// FileDiff represents a file-level diff.
type FileDiff struct {
	Path       string `json:"path"`
	ChangeType string `json:"change_type"` // added, removed, modified
	SizeA      int64  `json:"size_a"`
	SizeB      int64  `json:"size_b"`
	MtimeA     string `json:"mtime_a,omitempty"`
	MtimeB     string `json:"mtime_b,omitempty"`
	HashA      string `json:"hash_a,omitempty"`
	HashB      string `json:"hash_b,omitempty"`
	ModeA      string `json:"mode_a,omitempty"`
	ModeB      string `json:"mode_b,omitempty"`
	OwnerA     string `json:"owner_a,omitempty"`
	OwnerB     string `json:"owner_b,omitempty"`
	LayerIndex int    `json:"layer_index"`
}

// ConfigDiff represents differences in OCI image configuration.
type ConfigDiff struct {
	IsIdentical bool   `json:"is_identical"`
	CreatedA    string `json:"created_a,omitempty"`
	CreatedB    string `json:"created_b,omitempty"`
	Details     string `json:"details,omitempty"`
}

// ManifestDiff represents differences in OCI image manifest.
type ManifestDiff struct {
	IsIdentical bool   `json:"is_identical"`
	DigestA     string `json:"digest_a,omitempty"`
	DigestB     string `json:"digest_b,omitempty"`
	Details     string `json:"details,omitempty"`
}

// DiffSummary provides aggregate statistics about the diff.
type DiffSummary struct {
	TotalFiles     int   `json:"total_files"`
	IdenticalFiles int   `json:"identical_files"`
	ModifiedFiles  int   `json:"modified_files"`
	AddedFiles     int   `json:"added_files"`
	RemovedFiles   int   `json:"removed_files"`
	TotalBytes     int64 `json:"total_bytes"`
	DiffBytes      int64 `json:"diff_bytes"`
}

// --- Classification types ---

// Category represents a diff classification category.
type Category string

const (
	CategoryTimestamp   Category = "TS"
	CategoryPackage    Category = "PKG"
	CategoryArchive    Category = "ARC"
	CategoryOrdering   Category = "ORD"
	CategoryNetwork    Category = "NET"
	CategoryEnvironment Category = "ENV"
	CategoryUnknown    Category = "UNK"
)

// AllCategories returns all known categories in priority order.
func AllCategories() []Category {
	return []Category{
		CategoryTimestamp,
		CategoryPackage,
		CategoryArchive,
		CategoryOrdering,
		CategoryNetwork,
		CategoryEnvironment,
		CategoryUnknown,
	}
}

// CategoryLabel returns a human-readable label for a category.
func CategoryLabel(c Category) string {
	labels := map[Category]string{
		CategoryTimestamp:   "Timestamp",
		CategoryPackage:    "Package",
		CategoryArchive:    "Archive",
		CategoryOrdering:   "Ordering",
		CategoryNetwork:    "Network",
		CategoryEnvironment: "Environment",
		CategoryUnknown:    "Unknown",
	}
	if l, ok := labels[c]; ok {
		return l
	}
	return string(c)
}

// ClassifiedDiff is a file diff with classification info attached.
type ClassifiedDiff struct {
	File       FileDiff `json:"file"`
	Category   Category `json:"category"`
	RuleID     string   `json:"rule_id"`
	RuleName   string   `json:"rule_name"`
	Confidence float64  `json:"confidence"`
	Severity   string   `json:"severity"` // low, medium, high
	Reason     string   `json:"reason"`
}

// ClassificationResult holds the full classification output.
type ClassificationResult struct {
	Categories  map[Category][]ClassifiedDiff `json:"categories"`
	Summary     ClassificationSummary         `json:"summary"`
	UnknownRate float64                       `json:"unknown_rate"`
}

// ClassificationSummary provides aggregate stats about classification.
type ClassificationSummary struct {
	TotalDiffs     int              `json:"total_diffs"`
	ByCategory     map[Category]int `json:"by_category"`
	BySeverity     map[string]int   `json:"by_severity"`
	TopCategory    Category         `json:"top_category"`
	ClassifiedRate float64          `json:"classified_rate"`
}

// --- Prescription types ---

// Prescription is a single fix recommendation.
type Prescription struct {
	ID          string   `yaml:"id"          json:"id"`
	Category    Category `yaml:"category"    json:"category"`
	Title       string   `yaml:"title"       json:"title"`
	Description string   `yaml:"description" json:"description"`
	Severity    string   `yaml:"severity"    json:"severity"`
	Fix         Fix      `yaml:"fix"         json:"fix"`
	References  []string `yaml:"references"  json:"references"`
	Tags        []string `yaml:"tags"        json:"tags"`
	AppliesTo   AppliesTo `yaml:"applies_to" json:"applies_to"`
}

// AppliesTo defines the matching criteria for a prescription.
type AppliesTo struct {
	RuleIDs []string `yaml:"rule_ids" json:"rule_ids"`
	Paths   []string `yaml:"paths"    json:"paths"`
}

// Fix describes a concrete code change.
type Fix struct {
	Type        string `yaml:"type"        json:"type"` // dockerfile, buildkit, ci, env
	Before      string `yaml:"before"      json:"before"`
	After       string `yaml:"after"       json:"after"`
	Explanation string `yaml:"explanation" json:"explanation"`
}

// MatchedPrescription is a prescription matched to specific diffs.
type MatchedPrescription struct {
	Prescription Prescription     `json:"prescription"`
	MatchedDiffs []ClassifiedDiff `json:"matched_diffs"`
	Impact       string           `json:"impact"`
}

// PrescriptionList holds matched prescriptions.
type PrescriptionList struct {
	Prescriptions []MatchedPrescription `json:"prescriptions"`
	TotalCount    int                   `json:"total_count"`
}

// --- Score types ---

// ScoreResult holds the reproducibility score.
type ScoreResult struct {
	ReproScore     int                  `json:"repro_score"`
	Grade          string               `json:"grade"`
	Label          string               `json:"label"`
	Color          string               `json:"color"`
	CategoryImpact map[Category]float64 `json:"category_impact"`
	MatchedBytes   int64                `json:"matched_bytes"`
	TotalBytes     int64                `json:"total_bytes"`
	BadgeSVG       string               `json:"badge_svg,omitempty"`
}

// --- Report types ---

// ReportContext aggregates all data needed to generate a report.
type ReportContext struct {
	Score          ScoreResult          `json:"score"`
	Classification ClassificationResult `json:"classification"`
	Prescriptions  PrescriptionList     `json:"prescriptions"`
	Diff           StructuredDiff       `json:"diff"`
	Build          *BuildResult         `json:"build,omitempty"`
	LLMSummary     string               `json:"llm_summary,omitempty"`
}
