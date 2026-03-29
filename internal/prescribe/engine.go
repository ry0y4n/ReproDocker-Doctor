// Package prescribe implements the Prescription Engine for fix recommendations.
package prescribe

import (
	"strings"

	"github.com/momosuke/reprodoctor/internal/types"
)

// Engine defines the interface for prescription operations.
type Engine interface {
	Prescribe(result *types.ClassificationResult) (*types.PrescriptionList, error)
}

// DBEngine implements Engine with a built-in prescription database.
type DBEngine struct {
	prescriptions []types.Prescription
}

// NewDBEngine creates a DBEngine loaded with all built-in prescriptions.
func NewDBEngine() *DBEngine {
	return &DBEngine{
		prescriptions: builtinPrescriptions(),
	}
}

// Prescribe finds matching prescriptions for the classification result.
func (e *DBEngine) Prescribe(result *types.ClassificationResult) (*types.PrescriptionList, error) {
	var matched []types.MatchedPrescription

	for _, rx := range e.prescriptions {
		diffs := e.findMatchingDiffs(rx, result)
		if len(diffs) == 0 {
			continue
		}

		matched = append(matched, types.MatchedPrescription{
			Prescription: rx,
			MatchedDiffs: diffs,
			Impact:       estimateImpact(rx, diffs),
		})
	}

	// Sort by severity (high first), then by number of matched diffs
	sortPrescriptions(matched)

	return &types.PrescriptionList{
		Prescriptions: matched,
		TotalCount:    len(matched),
	}, nil
}

func (e *DBEngine) findMatchingDiffs(rx types.Prescription, result *types.ClassificationResult) []types.ClassifiedDiff {
	var matched []types.ClassifiedDiff

	// Match by category
	if diffs, ok := result.Categories[rx.Category]; ok {
		for _, d := range diffs {
			if matchesPrescription(rx, d) {
				matched = append(matched, d)
			}
		}
	}

	return matched
}

func matchesPrescription(rx types.Prescription, d types.ClassifiedDiff) bool {
	// Match by rule ID if specified
	if len(rx.AppliesTo.RuleIDs) > 0 {
		found := false
		for _, rid := range rx.AppliesTo.RuleIDs {
			if rid == d.RuleID {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Match by path pattern if specified
	if len(rx.AppliesTo.Paths) > 0 {
		found := false
		for _, pattern := range rx.AppliesTo.Paths {
			if matchPath(pattern, d.File.Path) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// If no specific criteria, match all diffs in the category
	if len(rx.AppliesTo.RuleIDs) == 0 && len(rx.AppliesTo.Paths) == 0 {
		return true
	}

	return true
}

func matchPath(pattern, path string) bool {
	// Simple glob-like matching: ** matches any path segments
	if strings.Contains(pattern, "**") {
		// Replace ** with a wildcard: check if the literal parts exist in the path
		parts := strings.Split(pattern, "**")
		remaining := path
		for _, part := range parts {
			part = strings.Trim(part, "/")
			if part == "" {
				continue
			}
			idx := strings.Index(remaining, part)
			if idx < 0 {
				return false
			}
			remaining = remaining[idx+len(part):]
		}
		return true
	}
	// Direct prefix or contains match
	return strings.HasPrefix(path, pattern) || strings.Contains(path, pattern)
}

func estimateImpact(rx types.Prescription, diffs []types.ClassifiedDiff) string {
	count := len(diffs)
	switch {
	case count >= 20:
		return "high — affects many files"
	case count >= 5:
		return "medium — affects several files"
	default:
		return "low — affects few files"
	}
}

func sortPrescriptions(matched []types.MatchedPrescription) {
	// Simple insertion sort (small N)
	for i := 1; i < len(matched); i++ {
		j := i
		for j > 0 && comparePrescriptions(matched[j], matched[j-1]) {
			matched[j], matched[j-1] = matched[j-1], matched[j]
			j--
		}
	}
}

func comparePrescriptions(a, b types.MatchedPrescription) bool {
	// Higher severity first
	sevOrder := map[string]int{"high": 0, "medium": 1, "low": 2}
	sa := sevOrder[a.Prescription.Severity]
	sb := sevOrder[b.Prescription.Severity]
	if sa != sb {
		return sa < sb
	}
	// More matched diffs first
	return len(a.MatchedDiffs) > len(b.MatchedDiffs)
}

// --- Built-in Prescriptions ---

func builtinPrescriptions() []types.Prescription {
	return []types.Prescription{
		{
			ID:       "RX-TS-001",
			Category: types.CategoryTimestamp,
			Title:    "Set SOURCE_DATE_EPOCH",
			Description: "Set SOURCE_DATE_EPOCH environment variable to fix timestamps. " +
				"This is the standard method for reproducible builds.",
			Severity: "high",
			Fix: types.Fix{
				Type: "dockerfile",
				Before: `FROM python:3.11-slim
COPY . /app
RUN pip install -r requirements.txt`,
				After: `FROM python:3.11-slim
ARG SOURCE_DATE_EPOCH=0
ENV SOURCE_DATE_EPOCH=${SOURCE_DATE_EPOCH}
COPY . /app
RUN pip install -r requirements.txt`,
				Explanation: "SOURCE_DATE_EPOCH=0 fixes timestamps to Unix epoch. " +
					"For git-based projects, use: --build-arg SOURCE_DATE_EPOCH=$(git log -1 --format=%ct)",
			},
			References: []string{
				"https://reproducible-builds.org/specs/source-date-epoch/",
				"https://github.com/moby/buildkit/blob/master/docs/build-repro.md",
			},
			Tags: []string{"core", "timestamp"},
			AppliesTo: types.AppliesTo{
				RuleIDs: []string{"TS-001", "TS-002", "TS-003", "TS-005"},
			},
		},
		{
			ID:       "RX-TS-002",
			Category: types.CategoryTimestamp,
			Title:    "Use BuildKit repro policy",
			Description: "Use BuildKit's --source-date-epoch flag to clamp layer timestamps.",
			Severity: "high",
			Fix: types.Fix{
				Type: "buildkit",
				Before: `docker buildx build -t myapp .`,
				After: `docker buildx build \
  --source-date-epoch=$(git log -1 --format=%ct) \
  -t myapp .`,
				Explanation: "BuildKit v0.12+ supports --source-date-epoch to clamp timestamps.",
			},
			References: []string{
				"https://github.com/moby/buildkit/blob/master/docs/build-repro.md",
			},
			Tags: []string{"buildkit", "timestamp"},
			AppliesTo: types.AppliesTo{
				RuleIDs: []string{"TS-002", "TS-005"},
			},
		},
		{
			ID:       "RX-TS-004",
			Category: types.CategoryTimestamp,
			Title:    "Disable Python bytecode generation",
			Description: "Set PYTHONDONTWRITEBYTECODE=1 to prevent .pyc files with timestamps.",
			Severity: "low",
			Fix: types.Fix{
				Type:   "dockerfile",
				Before: `FROM python:3.11-slim`,
				After: `FROM python:3.11-slim
ENV PYTHONDONTWRITEBYTECODE=1`,
				Explanation: "Prevents .pyc file generation which embeds compilation timestamps.",
			},
			References: []string{
				"https://docs.python.org/3/using/cmdline.html#envvar-PYTHONDONTWRITEBYTECODE",
			},
			Tags: []string{"python", "timestamp"},
			AppliesTo: types.AppliesTo{
				RuleIDs: []string{"TS-004"},
			},
		},
		{
			ID:       "RX-PKG-001",
			Category: types.CategoryPackage,
			Title:    "Pin apt package versions",
			Description: "Specify exact versions for apt packages to prevent version drift.",
			Severity: "high",
			Fix: types.Fix{
				Type: "dockerfile",
				Before: `RUN apt-get update && apt-get install -y \
  curl \
  libssl3`,
				After: `RUN apt-get update && apt-get install -y \
  curl=7.88.1-10+deb12u5 \
  libssl3=3.0.13-1~deb12u1`,
				Explanation: "Pin package versions with package=version. " +
					"Check available versions with: apt-cache policy <package>",
			},
			References: []string{
				"https://reproducible-builds.org/docs/package-managers/",
			},
			Tags: []string{"apt", "pinning"},
			AppliesTo: types.AppliesTo{
				RuleIDs: []string{"PKG-001"},
			},
		},
		{
			ID:       "RX-PKG-002",
			Category: types.CategoryPackage,
			Title:    "Use pip with hash verification",
			Description: "Use pip-compile to generate locked requirements with hashes.",
			Severity: "high",
			Fix: types.Fix{
				Type: "dockerfile",
				Before: `COPY requirements.txt .
RUN pip install -r requirements.txt`,
				After: `# Generate with: pip-compile --generate-hashes
COPY requirements.txt .
RUN pip install --require-hashes --no-deps -r requirements.txt`,
				Explanation: "pip-compile generates pinned requirements with SHA-256 hashes for verification.",
			},
			References: []string{
				"https://pip.pypa.io/en/stable/topics/secure-installs/",
				"https://github.com/jazzband/pip-tools",
			},
			Tags: []string{"pip", "python", "pinning"},
			AppliesTo: types.AppliesTo{
				RuleIDs: []string{"PKG-002"},
			},
		},
		{
			ID:       "RX-PKG-003",
			Category: types.CategoryPackage,
			Title:    "Use npm ci with package-lock.json",
			Description: "Replace npm install with npm ci for deterministic installs.",
			Severity: "high",
			Fix: types.Fix{
				Type: "dockerfile",
				Before: `COPY package.json .
RUN npm install`,
				After: `COPY package.json package-lock.json .
RUN npm ci --ignore-scripts`,
				Explanation: "npm ci strictly follows package-lock.json for deterministic dependency resolution.",
			},
			References: []string{
				"https://docs.npmjs.com/cli/v10/commands/npm-ci",
			},
			Tags: []string{"npm", "node", "pinning"},
			AppliesTo: types.AppliesTo{
				RuleIDs: []string{"PKG-003"},
			},
		},
		{
			ID:       "RX-PKG-004",
			Category: types.CategoryPackage,
			Title:    "Vendor Go modules",
			Description: "Use go mod vendor to include dependencies in the repository.",
			Severity: "medium",
			Fix: types.Fix{
				Type: "dockerfile",
				Before: `COPY go.mod go.sum .
RUN go mod download
COPY . .
RUN go build -o /app`,
				After: `COPY go.mod go.sum .
COPY vendor/ vendor/
COPY . .
RUN go build -mod=vendor -o /app`,
				Explanation: "Run 'go mod vendor' locally, commit vendor/, and build with -mod=vendor.",
			},
			References: []string{
				"https://go.dev/ref/mod#go-mod-vendor",
			},
			Tags: []string{"go", "vendor"},
			AppliesTo: types.AppliesTo{
				RuleIDs: []string{"PKG-004"},
			},
		},
		{
			ID:       "RX-ARC-001",
			Category: types.CategoryArchive,
			Title:    "Create deterministic tar archives",
			Description: "Use tar options to eliminate non-deterministic metadata.",
			Severity: "medium",
			Fix: types.Fix{
				Type: "dockerfile",
				Before: `RUN tar czf output.tar.gz /data`,
				After: `RUN tar czf output.tar.gz \
  --sort=name \
  --mtime="@${SOURCE_DATE_EPOCH:-0}" \
  --clamp-mtime \
  --owner=0 --group=0 --numeric-owner \
  /data`,
				Explanation: "--sort=name orders entries, --mtime+--clamp-mtime fixes timestamps, " +
					"--owner=0 --group=0 fixes ownership.",
			},
			References: []string{
				"https://reproducible-builds.org/docs/archives/",
			},
			Tags: []string{"tar", "archive"},
			AppliesTo: types.AppliesTo{
				RuleIDs: []string{"ARC-001"},
			},
		},
		{
			ID:       "RX-ARC-002",
			Category: types.CategoryArchive,
			Title:    "Use gzip -n for deterministic compression",
			Description: "Remove timestamps and filenames from gzip headers.",
			Severity: "low",
			Fix: types.Fix{
				Type:        "dockerfile",
				Before:      `RUN gzip output.log`,
				After:       `RUN gzip -n output.log`,
				Explanation: "-n prevents storing the original filename and timestamp in the gzip header.",
			},
			References: []string{
				"https://reproducible-builds.org/docs/archives/",
			},
			Tags: []string{"gzip", "archive"},
			AppliesTo: types.AppliesTo{
				RuleIDs: []string{"ARC-002"},
			},
		},
		{
			ID:       "RX-NET-001",
			Category: types.CategoryNetwork,
			Title:    "Verify downloads with SHA-256 hashes",
			Description: "Add hash verification to all downloaded files.",
			Severity: "high",
			Fix: types.Fix{
				Type: "dockerfile",
				Before: `RUN curl -fsSL https://example.com/tool.tar.gz | tar xz`,
				After: `ARG TOOL_SHA256=abc123...
RUN curl -fsSL -o /tmp/tool.tar.gz https://example.com/tool.tar.gz && \
    echo "${TOOL_SHA256}  /tmp/tool.tar.gz" | sha256sum -c - && \
    tar xzf /tmp/tool.tar.gz -C /usr/local/bin/`,
				Explanation: "Download file, verify SHA-256 hash, then extract. " +
					"Build fails if content changed.",
			},
			References: []string{
				"https://reproducible-builds.org/docs/source-download/",
			},
			Tags: []string{"download", "hash", "security"},
			AppliesTo: types.AppliesTo{
				RuleIDs: []string{"NET-003", "NET-004"},
			},
		},
		{
			ID:       "RX-ORD-001",
			Category: types.CategoryOrdering,
			Title:    "Sort file lists deterministically",
			Description: "Use LC_ALL=C sort for locale-independent deterministic ordering.",
			Severity: "low",
			Fix: types.Fix{
				Type:        "dockerfile",
				Before:      `RUN find /data -name "*.txt" -exec cat {} + > combined.txt`,
				After:       `RUN find /data -name "*.txt" | LC_ALL=C sort | xargs cat > combined.txt`,
				Explanation: "LC_ALL=C ensures sort order is not locale-dependent.",
			},
			References: []string{
				"https://reproducible-builds.org/docs/stable-inputs/",
			},
			Tags: []string{"sort", "ordering"},
			AppliesTo: types.AppliesTo{
				RuleIDs: []string{"ORD-002"},
			},
		},
		{
			ID:       "RX-ENV-001",
			Category: types.CategoryEnvironment,
			Title:    "Use multi-stage build to isolate environment",
			Description: "Use multi-stage builds to prevent build environment leaking into the final image.",
			Severity: "medium",
			Fix: types.Fix{
				Type: "dockerfile",
				Before: `FROM golang:1.22
COPY . .
RUN go build -o /app
CMD ["/app"]`,
				After: `FROM golang:1.22 AS builder
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -buildid=" -o /app

FROM scratch
COPY --from=builder /app /app
CMD ["/app"]`,
				Explanation: "-trimpath removes build paths, -ldflags removes debug info and build ID, " +
					"scratch base isolates from build environment.",
			},
			References: []string{
				"https://reproducible-builds.org/docs/build-path/",
			},
			Tags: []string{"multistage", "environment"},
			AppliesTo: types.AppliesTo{
				RuleIDs: []string{"ENV-003"},
			},
		},
	}
}
