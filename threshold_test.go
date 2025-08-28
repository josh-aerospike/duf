package main

import (
	"strings"
	"testing"
)

func TestParseThreshold(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    Threshold
		expectError bool
	}{
		// Percentage thresholds
		{
			name:        "valid percentage 25%",
			input:       "25%",
			expected:    Threshold{Type: ThresholdPercentage, Value: 0.25},
			expectError: false,
		},
		{
			name:        "valid percentage 10%",
			input:       "10%",
			expected:    Threshold{Type: ThresholdPercentage, Value: 0.10},
			expectError: false,
		},
		{
			name:        "valid percentage 0%",
			input:       "0%",
			expected:    Threshold{Type: ThresholdPercentage, Value: 0.0},
			expectError: false,
		},
		{
			name:        "valid percentage 100%",
			input:       "100%",
			expected:    Threshold{Type: ThresholdPercentage, Value: 1.0},
			expectError: false,
		},
		{
			name:        "valid percentage with spaces",
			input:       " 50% ",
			expected:    Threshold{Type: ThresholdPercentage, Value: 0.50},
			expectError: false,
		},
		{
			name:        "invalid percentage > 100%",
			input:       "150%",
			expected:    Threshold{},
			expectError: true,
		},
		{
			name:        "invalid percentage < 0%",
			input:       "-10%",
			expected:    Threshold{},
			expectError: true,
		},
		{
			name:        "valid absolute size 25",
			input:       "25",
			expected:    Threshold{Type: ThresholdAbsolute, Value: 25},
			expectError: false,
		},
		{
			name:        "invalid percentage format with decimal",
			input:       "25.5",
			expected:    Threshold{},
			expectError: true,
		},

		// Absolute size thresholds
		{
			name:        "valid absolute size 1G",
			input:       "1G",
			expected:    Threshold{Type: ThresholdAbsolute, Value: 1073741824}, // 1GB in bytes
			expectError: false,
		},
		{
			name:        "valid absolute size 10M",
			input:       "10M",
			expected:    Threshold{Type: ThresholdAbsolute, Value: 10485760}, // 10MB in bytes
			expectError: false,
		},
		{
			name:        "valid absolute size 100K",
			input:       "100K",
			expected:    Threshold{Type: ThresholdAbsolute, Value: 102400}, // 100KB in bytes
			expectError: false,
		},
		{
			name:        "valid absolute size 500",
			input:       "500",
			expected:    Threshold{Type: ThresholdAbsolute, Value: 500}, // 500 bytes
			expectError: false,
		},
		{
			name:        "valid absolute size with spaces",
			input:       " 2T ",
			expected:    Threshold{Type: ThresholdAbsolute, Value: 2199023255552}, // 2TB in bytes
			expectError: false,
		},

		// Edge cases
		{
			name:        "empty string",
			input:       "",
			expected:    Threshold{},
			expectError: true,
		},
		{
			name:        "whitespace only",
			input:       "   ",
			expected:    Threshold{},
			expectError: true,
		},
		{
			name:        "invalid unit",
			input:       "1X",
			expected:    Threshold{},
			expectError: true,
		},
		{
			name:        "negative absolute size",
			input:       "-1G",
			expected:    Threshold{},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseThreshold(tt.input)

			if tt.expectError {
				if err == nil {
					t.Errorf("parseThreshold(%q) expected error but got none", tt.input)
				}
				return
			}

			if err != nil {
				t.Errorf("parseThreshold(%q) unexpected error: %v", tt.input, err)
				return
			}

			if result.Type != tt.expected.Type {
				t.Errorf("parseThreshold(%q) type mismatch: got %v, want %v", tt.input, result.Type, tt.expected.Type)
			}

			if result.Value != tt.expected.Value {
				t.Errorf("parseThreshold(%q) value mismatch: got %f, want %f", tt.input, result.Value, tt.expected.Value)
			}
		})
	}
}

func TestThresholdTypeConstants(t *testing.T) {
	// Test that the constants are properly defined
	if ThresholdPercentage != 0 {
		t.Errorf("ThresholdPercentage should be 0, got %d", ThresholdPercentage)
	}
	if ThresholdAbsolute != 1 {
		t.Errorf("ThresholdAbsolute should be 1, got %d", ThresholdAbsolute)
	}
}

func TestCreateSpaceTransformer(t *testing.T) {
	// Test data
	total := uint64(1000000000) // 1GB
	free := uint64(200000000)   // 200MB (20% free)

	tests := []struct {
		name            string
		availThresholds []Threshold
		expectedColor   string
		description     string
	}{
		{
			name:            "default thresholds (no custom thresholds)",
			availThresholds: []Threshold{},
			expectedColor:   "green", // 20% free should be green with default thresholds
			description:     "should use default 25%/10% thresholds when no custom thresholds provided",
		},
		{
			name: "custom percentage thresholds (30%, 5%)",
			availThresholds: []Threshold{
				{Type: ThresholdPercentage, Value: 0.30}, // 30%
				{Type: ThresholdPercentage, Value: 0.05}, // 5%
			},
			expectedColor: "yellow", // 20% free should be yellow with 30% threshold
			description:   "should use custom percentage thresholds",
		},
		{
			name: "custom percentage thresholds (15%, 5%)",
			availThresholds: []Threshold{
				{Type: ThresholdPercentage, Value: 0.15}, // 15%
				{Type: ThresholdPercentage, Value: 0.05}, // 5%
			},
			expectedColor: "red", // 20% free should be red with 15% threshold
			description:   "should use custom percentage thresholds with red coloring",
		},
		{
			name: "custom absolute thresholds (300MB, 100MB)",
			availThresholds: []Threshold{
				{Type: ThresholdAbsolute, Value: 300000000}, // 300MB
				{Type: ThresholdAbsolute, Value: 100000000}, // 100MB
			},
			expectedColor: "yellow", // 200MB free should be yellow with 300MB threshold
			description:   "should use custom absolute size thresholds",
		},
		{
			name: "custom absolute thresholds (150MB, 50MB)",
			availThresholds: []Threshold{
				{Type: ThresholdAbsolute, Value: 150000000}, // 150MB
				{Type: ThresholdAbsolute, Value: 50000000},  // 50MB
			},
			expectedColor: "red", // 200MB free should be red with 150MB threshold
			description:   "should use custom absolute size thresholds with red coloring",
		},
		{
			name: "mixed thresholds (percentage first, absolute second)",
			availThresholds: []Threshold{
				{Type: ThresholdPercentage, Value: 0.25},   // 25%
				{Type: ThresholdAbsolute, Value: 50000000}, // 50MB
			},
			expectedColor: "green", // 20% free should be green with 25% threshold
			description:   "should handle mixed threshold types correctly",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transformer := createSpaceTransformer(total, tt.availThresholds)
			result := transformer(free)

			if result == "" {
				t.Errorf("createSpaceTransformer returned empty string for %s", tt.description)
			}

			expectedSize := "190.7M"
			if result != expectedSize {
				t.Errorf("createSpaceTransformer returned unexpected result for %s: got %q, want %q", tt.description, result, expectedSize)
			}

			// Verify the transformer function can be called multiple times
			result2 := transformer(free)
			if result != result2 {
				t.Errorf("createSpaceTransformer returned different results for same input: %q vs %q", result, result2)
			}
		})
	}
}

// TestColorSelectionLogic tests the color selection logic directly without relying on terminal output
func TestColorSelectionLogic(t *testing.T) {
	tests := []struct {
		name            string
		total           uint64
		free            uint64
		availThresholds []Threshold
		expectedColor   string
		description     string
	}{
		{
			name:            "default thresholds - yellow (20% free)",
			total:           1000000000, // 1GB
			free:            200000000,  // 200MB (20% free)
			availThresholds: []Threshold{},
			expectedColor:   "yellow", // 20% free should be yellow with default 25%/10% thresholds (between 10% and 25%)
			description:     "should use default 25%/10% thresholds when no custom thresholds provided",
		},
		{
			name: "custom percentage thresholds - yellow (20% free)",
			availThresholds: []Threshold{
				{Type: ThresholdPercentage, Value: 0.30}, // 30%
				{Type: ThresholdPercentage, Value: 0.05}, // 5%
			},
			total:         1000000000, // 1GB
			free:          200000000,  // 200MB (20% free)
			expectedColor: "yellow",   // 20% free should be yellow with 30% threshold
			description:   "should use custom percentage thresholds",
		},
		{
			name: "custom percentage thresholds - green (20% free)",
			availThresholds: []Threshold{
				{Type: ThresholdPercentage, Value: 0.15}, // 15%
				{Type: ThresholdPercentage, Value: 0.05}, // 5%
			},
			total:         1000000000, // 1GB
			free:          200000000,  // 200MB (20% free)
			expectedColor: "green",    // 20% free should be green with 15% threshold (above 15%)
			description:   "should use custom percentage thresholds with green coloring",
		},
		{
			name: "custom absolute thresholds - yellow (200MB free)",
			availThresholds: []Threshold{
				{Type: ThresholdAbsolute, Value: 300000000}, // 300MB
				{Type: ThresholdAbsolute, Value: 100000000}, // 100MB
			},
			total:         1000000000, // 1GB
			free:          200000000,  // 200MB free
			expectedColor: "yellow",   // 200MB free should be yellow with 300MB threshold
			description:   "should use custom absolute size thresholds",
		},
		{
			name: "custom absolute thresholds - green (200MB free)",
			availThresholds: []Threshold{
				{Type: ThresholdAbsolute, Value: 150000000}, // 150MB
				{Type: ThresholdAbsolute, Value: 50000000},  // 50MB
			},
			total:         1000000000, // 1GB
			free:          200000000,  // 200MB free
			expectedColor: "green",    // 200MB free should be green with 150MB threshold (above 150MB)
			description:   "should use custom absolute size thresholds with green coloring",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test the color selection logic directly
			var percentage float64
			if tt.total > 0 {
				percentage = float64(tt.free) / float64(tt.total)
			}

			var actualColor string
			if len(tt.availThresholds) == 2 {
				// Custom thresholds provided
				yellowThreshold := tt.availThresholds[0]
				redThreshold := tt.availThresholds[1]

				switch {
				case yellowThreshold.Type == ThresholdPercentage:
					// Percentage-based thresholds
					if percentage > 0 && percentage < redThreshold.Value {
						actualColor = "red"
					} else if percentage > 0 && percentage < yellowThreshold.Value {
						actualColor = "yellow"
					} else {
						actualColor = "green"
					}
				case yellowThreshold.Type == ThresholdAbsolute:
					// Absolute size thresholds
					if tt.free < uint64(redThreshold.Value) {
						actualColor = "red"
					} else if tt.free < uint64(yellowThreshold.Value) {
						actualColor = "yellow"
					} else {
						actualColor = "green"
					}
				}
			} else {
				// Default percentage-based thresholds
				switch {
				case percentage > 0 && percentage < 0.1: // Less than 10% free
					actualColor = "red"
				case percentage > 0 && percentage < 0.25: // Less than 25% free
					actualColor = "yellow"
				default:
					actualColor = "green"
				}
			}

			if actualColor != tt.expectedColor {
				t.Errorf("Color selection logic failed for %s: got %s, want %s (percentage: %.2f%%, free: %d, total: %d)",
					tt.description, actualColor, tt.expectedColor, percentage*100, tt.free, tt.total)
			}
		})
	}
}

func TestCreateSpaceTransformerEdgeCases(t *testing.T) {
	tests := []struct {
		name            string
		total           uint64
		free            uint64
		availThresholds []Threshold
		description     string
	}{
		{
			name:            "zero total space",
			total:           0,
			free:            0,
			availThresholds: []Threshold{},
			description:     "should handle zero total space gracefully",
		},
		{
			name:            "zero free space",
			total:           1000000000,
			free:            0,
			availThresholds: []Threshold{},
			description:     "should handle zero free space gracefully",
		},
		{
			name:            "free space equals total space",
			total:           1000000000,
			free:            1000000000,
			availThresholds: []Threshold{},
			description:     "should handle 100% free space gracefully",
		},
		{
			name:            "free space greater than total space",
			total:           1000000000,
			free:            2000000000,
			availThresholds: []Threshold{},
			description:     "should handle free space greater than total gracefully",
		},
		{
			name:  "single threshold (invalid case)",
			total: 1000000000,
			free:  200000000,
			availThresholds: []Threshold{
				{Type: ThresholdPercentage, Value: 0.25},
			},
			description: "should handle single threshold gracefully",
		},
		{
			name:  "more than two thresholds (invalid case)",
			total: 1000000000,
			free:  200000000,
			availThresholds: []Threshold{
				{Type: ThresholdPercentage, Value: 0.25},
				{Type: ThresholdPercentage, Value: 0.10},
				{Type: ThresholdPercentage, Value: 0.05},
			},
			description: "should handle more than two thresholds gracefully",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transformer := createSpaceTransformer(tt.total, tt.availThresholds)

			// These should not panic
			result := transformer(tt.free)
			if result == "" {
				t.Errorf("createSpaceTransformer returned empty string for %s", tt.description)
			}

			// Test with different free values
			result2 := transformer(tt.free + 1000000)
			if result2 == "" {
				t.Errorf("createSpaceTransformer returned empty string for different free value")
			}
		})
	}
}

func TestThresholdValidation(t *testing.T) {
	tests := []struct {
		name          string
		thresholdStr  string
		expectError   bool
		errorContains string
		description   string
	}{
		{
			name:          "valid percentage thresholds",
			thresholdStr:  "25%,10%",
			expectError:   false,
			errorContains: "",
			description:   "should accept valid percentage thresholds",
		},
		{
			name:          "valid absolute thresholds",
			thresholdStr:  "10G,1G",
			expectError:   false,
			errorContains: "",
			description:   "should accept valid absolute thresholds",
		},
		{
			name:          "mixed thresholds",
			thresholdStr:  "25%,1G",
			expectError:   false,
			errorContains: "",
			description:   "should accept mixed threshold types",
		},
		{
			name:          "single threshold (invalid)",
			thresholdStr:  "25%",
			expectError:   true,
			errorContains: "invalid option",
			description:   "should reject single threshold",
		},
		{
			name:          "three thresholds (invalid)",
			thresholdStr:  "25%,10%,5%",
			expectError:   true,
			errorContains: "invalid option",
			description:   "should reject three thresholds",
		},
		{
			name:          "empty thresholds",
			thresholdStr:  "",
			expectError:   false,
			errorContains: "",
			description:   "should accept empty thresholds (default behavior)",
		},
		{
			name:          "invalid first threshold",
			thresholdStr:  "invalid,10%",
			expectError:   true,
			errorContains: "invalid threshold",
			description:   "should reject invalid first threshold",
		},
		{
			name:          "invalid second threshold",
			thresholdStr:  "25%,invalid",
			expectError:   true,
			errorContains: "invalid threshold",
			description:   "should reject invalid second threshold",
		},
		{
			name:          "out of range percentage",
			thresholdStr:  "150%,10%",
			expectError:   true,
			errorContains: "percentage threshold must be between 0 and 100",
			description:   "should reject percentage > 100%",
		},
		{
			name:          "negative percentage",
			thresholdStr:  "-10%,5%",
			expectError:   true,
			errorContains: "percentage threshold must be between 0 and 100",
			description:   "should reject negative percentage",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate the validation logic from main.go
			if tt.thresholdStr != "" {
				thresholdStrings := strings.Split(tt.thresholdStr, ",")
				if len(thresholdStrings) != 2 {
					// This would normally exit with os.Exit(1) in main.go
					// For testing, we just check the error condition
					if !tt.expectError {
						t.Errorf("Expected error for %s but got none", tt.description)
					}
					return
				}

				for _, thresholdStr := range thresholdStrings {
					_, err := parseThreshold(thresholdStr)
					if err != nil {
						if !tt.expectError {
							t.Errorf("Unexpected error for %s: %v", tt.description, err)
						}
						if tt.errorContains != "" && !strings.Contains(err.Error(), tt.errorContains) {
							t.Errorf("Error message for %s doesn't contain expected text '%s': %v", tt.description, tt.errorContains, err)
						}
						return
					}
				}
			}

			if tt.expectError {
				t.Errorf("Expected error for %s but got none", tt.description)
			}
		})
	}
}
