package diff

import (
	"testing"

	"github.com/momosuke/reprodoctor/internal/types"
)

func TestParseDiffociOutput_Empty(t *testing.T) {
	diff, err := ParseDiffociOutput("", "img1", "img2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !diff.IsIdentical {
		t.Error("expected IsIdentical=true for empty output")
	}
	if len(diff.Files) != 0 {
		t.Errorf("expected 0 files, got %d", len(diff.Files))
	}
}

func TestParseDiffociOutput_SingleChange(t *testing.T) {
	output := "C /usr/lib/test.so\n"
	diff, err := ParseDiffociOutput(output, "img1", "img2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if diff.IsIdentical {
		t.Error("expected IsIdentical=false")
	}
	if len(diff.Files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(diff.Files))
	}
	f := diff.Files[0]
	if f.Path != "/usr/lib/test.so" {
		t.Errorf("path = %q, want /usr/lib/test.so", f.Path)
	}
	if f.ChangeType != "modified" {
		t.Errorf("changeType = %q, want modified", f.ChangeType)
	}
}

func TestParseDiffociOutput_MultipleChanges(t *testing.T) {
	output := `A /new/file.txt
D /deleted/file.log
M /modified/config.json
C /changed/data.bin
`
	diff, err := ParseDiffociOutput(output, "a:1", "b:2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diff.Files) != 4 {
		t.Fatalf("expected 4 files, got %d", len(diff.Files))
	}

	expected := []struct {
		path       string
		changeType string
	}{
		{"/new/file.txt", "added"},
		{"/deleted/file.log", "removed"},
		{"/modified/config.json", "modified"},
		{"/changed/data.bin", "modified"},
	}

	for i, e := range expected {
		if diff.Files[i].Path != e.path {
			t.Errorf("file[%d].Path = %q, want %q", i, diff.Files[i].Path, e.path)
		}
		if diff.Files[i].ChangeType != e.changeType {
			t.Errorf("file[%d].ChangeType = %q, want %q", i, diff.Files[i].ChangeType, e.changeType)
		}
	}
}

func TestParseDiffociOutput_WithLayerHeaders(t *testing.T) {
	output := `layer 0:
A /layer0/file.txt
layer 1:
M /layer1/file.txt
D /layer1/old.log
`
	diff, err := ParseDiffociOutput(output, "img1", "img2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diff.Files) != 3 {
		t.Fatalf("expected 3 files, got %d", len(diff.Files))
	}

	if diff.Files[0].LayerIndex != 1 {
		t.Errorf("file[0].LayerIndex = %d, want 1", diff.Files[0].LayerIndex)
	}
	if diff.Files[1].LayerIndex != 2 {
		t.Errorf("file[1].LayerIndex = %d, want 2", diff.Files[1].LayerIndex)
	}
	if diff.Files[2].LayerIndex != 2 {
		t.Errorf("file[2].LayerIndex = %d, want 2", diff.Files[2].LayerIndex)
	}
}

func TestParseDiffociOutput_PlusMinusPrefix(t *testing.T) {
	output := `+/added/file.txt
-/removed/file.txt
`
	diff, err := ParseDiffociOutput(output, "img1", "img2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diff.Files) != 2 {
		t.Fatalf("expected 2 files, got %d", len(diff.Files))
	}
	if diff.Files[0].ChangeType != "added" {
		t.Errorf("expected 'added', got %q", diff.Files[0].ChangeType)
	}
	if diff.Files[1].ChangeType != "removed" {
		t.Errorf("expected 'removed', got %q", diff.Files[1].ChangeType)
	}
}

func TestComputeSummary(t *testing.T) {
	changeTypes := []string{"added", "added", "removed", "modified", "modified", "modified"}
	s := computeSummary(toFileDiffs(changeTypes))
	if s.TotalFiles != 6 {
		t.Errorf("TotalFiles = %d, want 6", s.TotalFiles)
	}
	if s.AddedFiles != 2 {
		t.Errorf("AddedFiles = %d, want 2", s.AddedFiles)
	}
	if s.RemovedFiles != 1 {
		t.Errorf("RemovedFiles = %d, want 1", s.RemovedFiles)
	}
	if s.ModifiedFiles != 3 {
		t.Errorf("ModifiedFiles = %d, want 3", s.ModifiedFiles)
	}
}

func TestParseDiffociOutput_ImageRefs(t *testing.T) {
	diff, err := ParseDiffociOutput("", "myapp:v1", "myapp:v2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if diff.ImageA.Ref != "myapp:v1" {
		t.Errorf("ImageA.Ref = %q, want myapp:v1", diff.ImageA.Ref)
	}
	if diff.ImageB.Ref != "myapp:v2" {
		t.Errorf("ImageB.Ref = %q, want myapp:v2", diff.ImageB.Ref)
	}
}

func TestParseFileLine_Invalid(t *testing.T) {
	tests := []string{
		"",
		"x",
		"just some random text that is not a file diff",
	}

	for _, line := range tests {
		fd := parseFileLine(line, 0)
		if fd != nil {
			t.Errorf("parseFileLine(%q) should return nil, got %+v", line, fd)
		}
	}
}

func TestNewDiffociEngine(t *testing.T) {
	e := NewDiffociEngine()
	if e.BinaryPath == "" {
		t.Error("expected non-empty BinaryPath")
	}
}

// Helpers

func toFileDiffs(changeTypes []string) []types.FileDiff {
	var result []types.FileDiff
	for _, ct := range changeTypes {
		result = append(result, types.FileDiff{ChangeType: ct})
	}
	return result
}
