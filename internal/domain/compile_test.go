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
<<<<<<< HEAD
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
=======
	tests := []struct {
		name          string
		purchases     map[string]config.PurchaseNode
		defaults      config.PurchaseDefaults
		parentPath    []string
		parentPriority int
		expectedCount int
		checkFn       func(t *testing.T, purchases []*Purchase)
		shouldError   bool
	}{
		{
			name: "absolute priority ignores parent",
			purchases: map[string]config.PurchaseNode{
				"tech": {
					Priority: &config.Priority{Mode: "absolute", Level: 50},
					Cost:     1000,
				},
			},
			parentPath:     []string{},
			parentPriority: 100,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				if purchases[0].EffectivePriority != 50 {
					t.Errorf("expected priority 50, got %d", purchases[0].EffectivePriority)
				}
			},
		},
		{
			name: "relative priority adds to parent",
			purchases: map[string]config.PurchaseNode{
				"laptop": {
					Priority: &config.Priority{Mode: "relative", Level: 10},
					Cost:     3000,
				},
			},
			parentPath:     []string{},
			parentPriority: 100,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				if purchases[0].EffectivePriority != 110 {
					t.Errorf("expected priority 110, got %d", purchases[0].EffectivePriority)
				}
			},
		},
		{
			name: "no priority inherits from parent",
			purchases: map[string]config.PurchaseNode{
				"phone": {
					Cost: 1500,
				},
			},
			parentPath:     []string{},
			parentPriority: 50,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				if purchases[0].EffectivePriority != 50 {
					t.Errorf("expected priority 50, got %d", purchases[0].EffectivePriority)
				}
			},
		},
		{
			name: "shorthand $P creates relative priority",
			purchases: map[string]config.PurchaseNode{
				"upgrade": {
					P:    intPtr(-5),
					Cost: 500,
				},
			},
			parentPath:     []string{},
			parentPriority: 100,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				if purchases[0].EffectivePriority != 95 {
					t.Errorf("expected priority 95, got %d", purchases[0].EffectivePriority)
				}
			},
		},
		{
			name: "nested categories with mixed priority modes",
			purchases: map[string]config.PurchaseNode{
				"tech": {
					Priority: &config.Priority{Mode: "absolute", Level: 100},
					Children: map[string]config.PurchaseNode{
						"laptop": {
							Priority: &config.Priority{Mode: "relative", Level: 5},
							Cost:     3000,
						},
						"phone": {
							P:    intPtr(-10),
							Cost: 800,
						},
					},
				},
			},
			parentPath:     []string{},
			parentPriority: 0,
			expectedCount:  2,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				// laptop: absolute 100 + relative 5 = 105
				if purchases[0].EffectivePriority != 105 {
					t.Errorf("expected laptop priority 105, got %d", purchases[0].EffectivePriority)
				}
				// phone: absolute 100 + relative -10 = 90
				if purchases[1].EffectivePriority != 90 {
					t.Errorf("expected phone priority 90, got %d", purchases[1].EffectivePriority)
				}
			},
		},
		{
			name: "deep nesting (3+ levels) with priority propagation",
			purchases: map[string]config.PurchaseNode{
				"electronics": {
					Priority: &config.Priority{Mode: "absolute", Level: 50},
					Children: map[string]config.PurchaseNode{
						"computers": {
							P: intPtr(10),
							Children: map[string]config.PurchaseNode{
								"laptop": {
									P:    intPtr(5),
									Cost: 2000,
								},
							},
						},
					},
				},
			},
			parentPath:     []string{},
			parentPriority: 0,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				// electronics: absolute 50
				// computers: 50 + relative 10 = 60
				// laptop: 60 + relative 5 = 65
				if purchases[0].EffectivePriority != 65 {
					t.Errorf("expected priority 65, got %d", purchases[0].EffectivePriority)
				}
				if purchases[0].CategoryPath[0] != "electronics" {
					t.Errorf("expected category path to start with electronics")
				}
				if purchases[0].CategoryPath[1] != "computers" {
					t.Errorf("expected category path to include computers")
				}
			},
		},
		{
			name: "zero priority",
			purchases: map[string]config.PurchaseNode{
				"free": {
					Priority: &config.Priority{Mode: "absolute", Level: 0},
					Cost:     0, // Note: cost is 0, but children validation will catch this
				},
			},
			parentPath:     []string{},
			parentPriority: 100,
			expectedCount:  0,
			shouldError:    true, // Neither cost nor children
		},
		{
			name: "negative relative priority",
			purchases: map[string]config.PurchaseNode{
				"low_priority": {
					P:    intPtr(-50),
					Cost: 100,
				},
			},
			parentPath:     []string{},
			parentPriority: 100,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				if purchases[0].EffectivePriority != 50 {
					t.Errorf("expected priority 50, got %d", purchases[0].EffectivePriority)
				}
			},
		},
		{
			name: "large priority numbers",
			purchases: map[string]config.PurchaseNode{
				"critical": {
					Priority: &config.Priority{Mode: "absolute", Level: 10000},
					Cost:     5000,
				},
			},
			parentPath:     []string{},
			parentPriority: 5000,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				if purchases[0].EffectivePriority != 10000 {
					t.Errorf("expected priority 10000, got %d", purchases[0].EffectivePriority)
				}
			},
		},
		{
			name: "multiple items at same level",
			purchases: map[string]config.PurchaseNode{
				"item1": {
					Cost: 100,
				},
				"item2": {
					Priority: &config.Priority{Mode: "relative", Level: 10},
					Cost:     200,
				},
				"item3": {
					P:    intPtr(-5),
					Cost: 300,
				},
			},
			parentPath:     []string{},
			parentPriority: 50,
			expectedCount:  3,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				// Check all have correct priorities
				priorities := map[string]int{
					"item1": 50, // inherit
					"item2": 60, // 50 + 10
					"item3": 45, // 50 - 5
				}
				for _, p := range purchases {
					expected := priorities[p.Label]
					if p.EffectivePriority != expected {
						t.Errorf("%s: expected priority %d, got %d", p.Label, expected, p.EffectivePriority)
					}
				}
			},
		},
		{
			name: "category with no cost (only children)",
			purchases: map[string]config.PurchaseNode{
				"tech": {
					Priority: &config.Priority{Mode: "absolute", Level: 100},
					Children: map[string]config.PurchaseNode{
						"laptop": {
							Cost: 3000,
						},
					},
				},
			},
			parentPath:     []string{},
			parentPriority: 0,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				if purchases[0].CategoryPath[0] != "tech" || purchases[0].CategoryPath[1] != "laptop" {
					t.Errorf("expected category path to be [tech, laptop], got %v", purchases[0].CategoryPath)
				}
			},
		},
		{
			name: "error: node with neither cost nor children",
			purchases: map[string]config.PurchaseNode{
				"invalid": {
					Cost: 0,
					// No children, no cost
				},
			},
			parentPath:     []string{},
			parentPriority: 0,
			shouldError:    true,
		},
		{
			name: "category path construction",
			purchases: map[string]config.PurchaseNode{
				"electronics": {
					Children: map[string]config.PurchaseNode{
						"computers": {
							Children: map[string]config.PurchaseNode{
								"laptop": {
									Cost: 3000,
								},
							},
						},
					},
				},
			},
			parentPath:     []string{"category1"},
			parentPriority: 0,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				expected := []string{"category1", "electronics", "computers", "laptop"}
				if len(purchases[0].CategoryPath) != len(expected) {
					t.Errorf("category path length mismatch: expected %d, got %d", len(expected), len(purchases[0].CategoryPath))
				}
				for i, exp := range expected {
					if purchases[0].CategoryPath[i] != exp {
						t.Errorf("category path[%d]: expected %q, got %q", i, exp, purchases[0].CategoryPath[i])
					}
				}
			},
		},
		{
			name: "ID format",
			purchases: map[string]config.PurchaseNode{
				"tech": {
					Children: map[string]config.PurchaseNode{
						"laptop": {
							Cost: 3000,
						},
					},
				},
			},
			parentPath:     []string{},
			parentPriority: 0,
			expectedCount:  1,
			checkFn: func(t *testing.T, purchases []*Purchase) {
				if purchases[0].ID != "purchases.tech.laptop" {
					t.Errorf("expected ID 'purchases.tech.laptop', got %q", purchases[0].ID)
				}
			},
		},
	}

	compiler := NewCompiler()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			purchases, err := compiler.flattenPurchases(tt.purchases, tt.defaults, tt.parentPath, tt.parentPriority)

			if tt.shouldError && err == nil {
				t.Errorf("expected error, got nil")
				return
			}
			if !tt.shouldError && err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(purchases) != tt.expectedCount {
				t.Errorf("expected %d purchases, got %d", tt.expectedCount, len(purchases))
			}

			if tt.checkFn != nil && !tt.shouldError {
				tt.checkFn(t, purchases)
			}
		})
	}
}

func TestEffectivePriority(t *testing.T) {
	// Test effective priority calculation with various parent priorities
	tests := []struct {
		name           string
		parentPriority int
		mode           string
		level          int
		expected       int
	}{
		{"absolute ignores parent", 100, "absolute", 50, 50},
		{"relative adds positive", 100, "relative", 10, 110},
		{"relative adds negative", 100, "relative", -50, 50},
		{"absolute zero", 100, "absolute", 0, 0},
		{"relative zero", 100, "relative", 0, 100},
		{"deep relative", 1000, "relative", 100, 1100},
	}

	compiler := NewCompiler()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			purchases, err := compiler.flattenPurchases(
				map[string]config.PurchaseNode{
					"item": {
						Priority: &config.Priority{Mode: tt.mode, Level: tt.level},
						Cost:     100,
					},
				},
				config.PurchaseDefaults{},
				[]string{},
				tt.parentPriority,
			)

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(purchases) != 1 {
				t.Errorf("expected 1 purchase, got %d", len(purchases))
				return
			}

			if purchases[0].EffectivePriority != tt.expected {
				t.Errorf("expected priority %d, got %d", tt.expected, purchases[0].EffectivePriority)
			}
		})
	}
>>>>>>> task/purchase-priorities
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

<<<<<<< HEAD
// Placeholder
var _ = config.Config{}
=======
// intPtr is a helper function to create a pointer to an int
func intPtr(i int) *int {
	return &i
}
>>>>>>> task/purchase-priorities
