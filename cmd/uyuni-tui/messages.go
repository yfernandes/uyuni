package main

import "github.com/yfernandes/uyuni/pkg/uyuni"

// ProjectionLoadedMsg is sent when a new projection has been computed
type ProjectionLoadedMsg struct {
	Result *uyuni.ProjectionResult
}

// ErrorMsg is sent when an error occurs
type ErrorMsg struct {
	Err error
}

// EditableField represents which field is being edited
type EditableField string

const (
	FieldHorizon    EditableField = "horizon"
	FieldStartMonth EditableField = "start_month"
)

// PurchaseEditedMsg is sent when a purchase has been edited
type PurchaseEditedMsg struct {
	PurchaseID string
	Label      string
	Cost       float64
	Priority   int
}
