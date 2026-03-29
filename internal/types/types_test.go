package types

import (
	"testing"
)

func TestAllCategories(t *testing.T) {
	cats := AllCategories()
	if len(cats) != 7 {
		t.Errorf("expected 7 categories, got %d", len(cats))
	}
	if cats[0] != CategoryTimestamp {
		t.Errorf("expected first category to be TS, got %s", cats[0])
	}
	if cats[6] != CategoryUnknown {
		t.Errorf("expected last category to be UNK, got %s", cats[6])
	}
}

func TestCategoryLabel(t *testing.T) {
	tests := []struct {
		cat  Category
		want string
	}{
		{CategoryTimestamp, "Timestamp"},
		{CategoryPackage, "Package"},
		{CategoryArchive, "Archive"},
		{CategoryOrdering, "Ordering"},
		{CategoryNetwork, "Network"},
		{CategoryEnvironment, "Environment"},
		{CategoryUnknown, "Unknown"},
		{Category("CUSTOM"), "CUSTOM"},
	}
	for _, tt := range tests {
		got := CategoryLabel(tt.cat)
		if got != tt.want {
			t.Errorf("CategoryLabel(%q) = %q, want %q", tt.cat, got, tt.want)
		}
	}
}
