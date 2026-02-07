package reader

import (
	"testing"
)

func TestCleanString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Normal string",
			input:    "Hello World",
			expected: "Hello World",
		},
		{
			name:     "String with null bytes",
			input:    "Hello\x00World\x00",
			expected: "HelloWorld",
		},
		{
			name:     "String with excessive whitespace",
			input:    "Hello   World  ",
			expected: "Hello World",
		},
		{
			name:     "String with # padding",
			input:    "Hello World####",
			expected: "Hello World",
		},
		{
			name:     "Thai string",
			input:    "สวัสดีครับ",
			expected: "สวัสดีครับ",
		},
		{
			name:     "Address with garbage (space + lowercase)",
			input:    "กรุงเทพมหานคร es.",
			expected: "กรุงเทพมหานคร",
		},
		{
			name:     "Address with garbage (long digits)",
			input:    "กรุงเทพมหานคร 1234567890123",
			expected: "กรุงเทพมหานคร",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cleanString(tt.input)
			if result != tt.expected {
				t.Errorf("cleanString(%q) = %q; want %q", tt.input, result, tt.expected)
			}
		})
	}
}

// Mock Reader for testing methods
type MockReader struct {
	*Reader
}

func TestFormatDate(t *testing.T) {
	r := &Reader{}
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Valid date",
			input:    "25321021",
			expected: "21/10/2532",
		},
		{
			name:     "Empty date",
			input:    "",
			expected: "",
		},
		{
			name:     "Short date",
			input:    "2532",
			expected: "2532",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := r.formatDate([]byte(tt.input))
			if result != tt.expected {
				t.Errorf("formatDate(%q) = %q; want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestFormatExpireDate(t *testing.T) {
	r := &Reader{}
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Normal expiry",
			input:    "25721020",
			expected: "20/10/2572",
		},
		{
			name:     "Lifetime card (99999999)",
			input:    "99999999",
			expected: "ตลอดชีพ",
		},
		{
			name:     "Lifetime card (empty)",
			input:    "        ",
			expected: "ตลอดชีพ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := r.formatExpireDate([]byte(tt.input))
			if result != tt.expected {
				t.Errorf("formatExpireDate(%q) = %q; want %q", tt.input, result, tt.expected)
			}
		})
	}
}
