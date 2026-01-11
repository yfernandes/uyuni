package utils

import "strings"

// LabelToID converts a human-readable label to an ID segment using lowercase and underscores.
// Example: "Dry Food" → "dry_food", "My Item" → "my_item"
func LabelToID(label string) string {
	if label == "" {
		return ""
	}
	// Convert to lowercase
	id := strings.ToLower(label)
	// Replace spaces with underscores
	id = strings.ReplaceAll(id, " ", "_")
	return id
}

// InferParentPath determines the parent path based on a selected node ID and desired relationship.
// For "child" relationship: returns the selectedID itself (selectedID is the parent)
// For "sibling" relationship: returns the parent of selectedID (or empty if selectedID is at root)
// Returns (parentPath, ok bool) where ok is false if the operation is invalid
func InferParentPath(selectedID string, relationship string) (string, bool) {
	switch relationship {
	case "child":
		// The selected node IS the parent, so return it as-is
		return selectedID, true

	case "sibling":
		// We need the parent of the selected node
		if selectedID == "" {
			// No selection, can't infer parent, but allow creating at root level
			return "", true
		}

		// Find the last dot to extract parent
		lastDot := strings.LastIndex(selectedID, ".")
		if lastDot == -1 {
			// selectedID is at root level (no dots), so parent is empty string (root)
			return "", true
		}

		// Return everything before the last dot
		return selectedID[:lastDot], true

	default:
		return "", false
	}
}

// BuildFullID combines a parent path and ID suffix into a complete dot-separated ID.
// Example: BuildFullID("housing", "rent") → "housing.rent"
// Example: BuildFullID("", "housing") → "housing"
func BuildFullID(parentPath, idSuffix string) string {
	if parentPath == "" {
		return idSuffix
	}
	if idSuffix == "" {
		return parentPath
	}
	return parentPath + "." + idSuffix
}
