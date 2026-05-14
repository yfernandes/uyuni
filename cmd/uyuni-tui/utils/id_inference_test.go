package utils

import (
	"testing"
)

func TestLabelToID(t *testing.T) {
	tests := []struct {
		label    string
		expected string
	}{
		// Basic conversions
		{"Dry Food", "dry_food"},
		{"Monthly Rent", "monthly_rent"},
		{"Electricity", "electricity"},

		// Edge cases
		{"", ""},
		{"UPPERCASE", "uppercase"},
		{"MixedCase", "mixedcase"},

		// Multiple spaces
		{"Multi   Spaces", "multi___spaces"},

		// Single word
		{"Item", "item"},

		// Numbers
		{"Test123", "test123"},
		{"123Test", "123test"},

		// Already lowercase with underscores
		{"already_good", "already_good"},
	}

	for _, tc := range tests {
		t.Run(tc.label, func(t *testing.T) {
			result := LabelToID(tc.label)
			if result != tc.expected {
				t.Errorf("LabelToID(%q) = %q, want %q", tc.label, result, tc.expected)
			}
		})
	}
}

func TestInferParentPath(t *testing.T) {
	tests := []struct {
		selectedID   string
		relationship string
		expectedPath string
		expectedOK   bool
	}{
		// Child relationship - selected ID IS the parent
		{"housing.rent", "child", "housing.rent", true},
		{"housing", "child", "housing", true},
		{"a.b.c.d", "child", "a.b.c.d", true},
		{"", "child", "", true},

		// Sibling relationship - extract parent
		{"housing.rent", "sibling", "housing", true},
		{"housing", "sibling", "", true},
		{"a.b.c", "sibling", "a.b", true},
		{"a.b.c.d", "sibling", "a.b.c", true},
		{"", "sibling", "", true},

		// Invalid relationship
		{"housing", "invalid", "", false},
		{"housing.rent", "unknown", "", false},
	}

	for _, tc := range tests {
		name := tc.selectedID + "/" + tc.relationship
		t.Run(name, func(t *testing.T) {
			path, ok := InferParentPath(tc.selectedID, tc.relationship)
			if ok != tc.expectedOK {
				t.Errorf("InferParentPath(%q, %q) ok = %v, want %v", tc.selectedID, tc.relationship, ok, tc.expectedOK)
			}
			if path != tc.expectedPath {
				t.Errorf("InferParentPath(%q, %q) = %q, want %q", tc.selectedID, tc.relationship, path, tc.expectedPath)
			}
		})
	}
}

func TestBuildFullID(t *testing.T) {
	tests := []struct {
		parent   string
		suffix   string
		expected string
	}{
		// Normal cases
		{"housing", "rent", "housing.rent"},
		{"housing.utilities", "electric", "housing.utilities.electric"},

		// Empty parent
		{"", "housing", "housing"},
		{"", "a.b.c", "a.b.c"},

		// Empty suffix
		{"housing", "", "housing"},
		{"a.b.c", "", "a.b.c"},

		// Both empty
		{"", "", ""},

		// Complex paths
		{"a.b.c", "d.e.f", "a.b.c.d.e.f"},
	}

	for _, tc := range tests {
		name := tc.parent + "/" + tc.suffix
		t.Run(name, func(t *testing.T) {
			result := BuildFullID(tc.parent, tc.suffix)
			if result != tc.expected {
				t.Errorf("BuildFullID(%q, %q) = %q, want %q", tc.parent, tc.suffix, result, tc.expected)
			}
		})
	}
}

// Integration test: Full flow from label to ID
func TestLabelToIDFlow(t *testing.T) {
	tests := []struct {
		name         string
		selectedID   string
		relationship string
		label        string
		expected     string
	}{
		{
			name:         "Add child to housing category",
			selectedID:   "housing",
			relationship: "child",
			label:        "Electricity Bill",
			expected:     "housing.electricity_bill",
		},
		{
			name:         "Add sibling to housing.rent",
			selectedID:   "housing.rent",
			relationship: "sibling",
			label:        "HOA Fee",
			expected:     "housing.hoa_fee",
		},
		{
			name:         "Add at root level",
			selectedID:   "",
			relationship: "child",
			label:        "Transportation",
			expected:     "transportation",
		},
		{
			name:         "Add nested sibling",
			selectedID:   "health.medicine.medication_a",
			relationship: "sibling",
			label:        "Medication B",
			expected:     "health.medicine.medication_b",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parentPath, ok := InferParentPath(tc.selectedID, tc.relationship)
			if !ok {
				t.Fatalf("InferParentPath failed")
			}

			idSuffix := LabelToID(tc.label)
			fullID := BuildFullID(parentPath, idSuffix)

			if fullID != tc.expected {
				t.Errorf("Full flow: got %q, want %q", fullID, tc.expected)
			}
		})
	}
}
