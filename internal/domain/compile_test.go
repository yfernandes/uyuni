package domain

import (
        "testing"
        "time"

        "github.com/yfernandes/yamlang/internal/config"
)

func TestCompilerCompile(t *testing.T) {
        // TODO: Implement test
        // Test compilation from Config to Model
        t.Skip("not implemented")
}

func TestFlattenExpenses(t *testing.T) {
        // TODO: Implement test
        // Test expense tree flattening
        t.Skip("not implemented")
}

func TestFlattenPurchases(t *testing.T) {
        // TODO: Implement test
        // Test purchase tree flattening with priority resolution
        t.Skip("not implemented")
}

func TestEffectivePriority(t *testing.T) {
        // TODO: Implement test
        // Test effective priority calculation
        // - Absolute vs relative
        // - Inheritance from parent
        t.Skip("not implemented")
}

func TestParseMonth(t *testing.T) {
        tests := []struct {
                name    string
                input   string
                want    time.Time
                wantErr bool
        }{
                {
                        name:  "valid month january",
                        input: "2025-01",
                        want:  time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
                },
                {
                        name:  "valid month december",
                        input: "2025-12",
                        want:  time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
                },
                {
                        name:  "valid month june",
                        input: "2025-06",
                        want:  time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
                },
                {
                        name:  "valid month february",
                        input: "2024-02",
                        want:  time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
                },
                {
                        name:    "invalid format missing month",
                        input:   "2025",
                        wantErr: true,
                },
                {
                        name:    "invalid format extra characters",
                        input:   "2025-01-01",
                        wantErr: true,
                },
                {
                        name:    "invalid format bad separator",
                        input:   "2025/01",
                        wantErr: true,
                },
                {
                        name:    "invalid month 13",
                        input:   "2025-13",
                        wantErr: true,
                },
                {
                        name:    "invalid month 00",
                        input:   "2025-00",
                        wantErr: true,
                },
                {
                        name:    "empty string",
                        input:   "",
                        wantErr: true,
                },
                {
                        name:    "invalid format letters",
                        input:   "invalid",
                        wantErr: true,
                },
        }

        for _, tt := range tests {
                t.Run(tt.name, func(t *testing.T) {
                        got, err := parseMonth(tt.input)
                        if (err != nil) != tt.wantErr {
                                t.Errorf("parseMonth(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
                                return
                        }
                        if !tt.wantErr && got != tt.want {
                                t.Errorf("parseMonth(%q) = %v, want %v", tt.input, got, tt.want)
                        }
                })
        }
}

func TestResolveEventMonth(t *testing.T) {
        compiler := NewCompiler()

        cfg := &config.Config{
                Events: map[string]config.Event{
                        "birthday": {
                                Label: "My Birthday",
                                Month: "2025-06",
                        },
                        "anniversary": {
                                Label: "Our Anniversary",
                                Month: "2025-12",
                        },
                        "invalid_month": {
                                Label: "Event with bad month",
                                Month: "2025-13",
                        },
                },
        }

        tests := []struct {
                name    string
                eventID string
                want    time.Time
                wantErr bool
        }{
                {
                        name:    "resolve valid event",
                        eventID: "birthday",
                        want:    time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
                },
                {
                        name:    "resolve another valid event",
                        eventID: "anniversary",
                        want:    time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
                },
                {
                        name:    "event not found",
                        eventID: "unknown",
                        wantErr: true,
                },
                {
                        name:    "invalid month in event",
                        eventID: "invalid_month",
                        wantErr: true,
                },
        }

        for _, tt := range tests {
                t.Run(tt.name, func(t *testing.T) {
                        got, err := compiler.resolveEventMonth(cfg, tt.eventID)
                        if (err != nil) != tt.wantErr {
                                t.Errorf("resolveEventMonth(%q) error = %v, wantErr %v", tt.eventID, err, tt.wantErr)
                                return
                        }
                        if !tt.wantErr && got != tt.want {
                                t.Errorf("resolveEventMonth(%q) = %v, want %v", tt.eventID, got, tt.want)
                        }
                })
        }
}

// Placeholder
var _ = config.Config{}