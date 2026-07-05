package util

import (
	"testing"
)

func TestMatchUrlEncoded(t *testing.T) {
	tests := []struct {
		name       string
		s1         string
		s2         string
		matchExact bool
		expected   bool
	}{
		{
			name:       "identical simple query",
			s1:         "a=1&b=2",
			s2:         "a=1&b=2",
			matchExact: true,
			expected:   true,
		},
		{
			name:       "different order with exact match",
			s1:         "a=1&b=2",
			s2:         "b=2&a=1",
			matchExact: true,
			expected:   true,
		},
		{
			name:       "different order with subset match",
			s1:         "a=1&b=2",
			s2:         "b=2&a=1",
			matchExact: false,
			expected:   true,
		},
		{
			name:       "extra param in second with exact match",
			s1:         "a=1",
			s2:         "a=1&b=2",
			matchExact: true,
			expected:   false,
		},
		{
			name:       "extra param in second with subset match",
			s1:         "a=1",
			s2:         "a=1&b=2",
			matchExact: false,
			expected:   true,
		},
		{
			name:       "missing key in second",
			s1:         "a=1&b=2",
			s2:         "a=1",
			matchExact: false,
			expected:   false,
		},
		{
			name:       "different values",
			s1:         "a=1",
			s2:         "a=2",
			matchExact: true,
			expected:   false,
		},
		{
			name:       "url-encoded value matches decoded value",
			s1:         "name=John%20Doe",
			s2:         "name=John Doe",
			matchExact: true,
			expected:   true,
		},
		{
			name:       "multiple values for same key identical",
			s1:         "a=1&a=2",
			s2:         "a=1&a=2",
			matchExact: true,
			expected:   true,
		},
		{
			name:       "multiple values for same key different order",
			s1:         "a=1&a=2",
			s2:         "a=2&a=1",
			matchExact: true,
			expected:   false, // order matters within slice
		},
		{
			name:       "multiple values subset",
			s1:         "a=1",
			s2:         "a=1&a=2",
			matchExact: false,
			expected:   false, // v1 has [a:1], v2 has [a:1,2], values differ
		},
		{
			name:       "empty strings",
			s1:         "",
			s2:         "",
			matchExact: true,
			expected:   true,
		},
		{
			name:       "empty vs non-empty",
			s1:         "",
			s2:         "a=1",
			matchExact: true,
			expected:   false,
		},
		{
			name:       "empty vs non-empty subset",
			s1:         "",
			s2:         "a=1",
			matchExact: false,
			expected:   true, // empty map is subset of any
		},
		{
			name:       "key without value",
			s1:         "flag",
			s2:         "flag=",
			matchExact: true,
			expected:   true, // both result in key with empty string value
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match, err := MatchUrlEncoded(tt.s1, tt.s2, tt.matchExact)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if match != tt.expected {
				t.Errorf("MatchUrlEncoded() = %v, want %v", match, tt.expected)
			}
		})
	}
}

func TestMatchUrlEncoded_Errors(t *testing.T) {
	tests := []struct {
		name string
		s1   string
		s2   string
	}{
		{
			name: "malformed first query",
			s1:   "a=%ZZ",
			s2:   "a=1",
		},
		{
			name: "malformed second query",
			s1:   "a=1",
			s2:   "a=%ZZ",
		},
		{
			name: "both malformed",
			s1:   "a=%GG",
			s2:   "b=%HH",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := MatchUrlEncoded(tt.s1, tt.s2, true)
			if err == nil {
				t.Error("expected an error but got none")
			}
		})
	}
}

func TestIsValidURLEncoded(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		expected bool
	}{
		{"valid simple", "a=1&b=2", true},
		{"valid single pair", "key=value", true},
		{"valid URL encoded", "name=John%20Doe", true},
		{"valid key only", "flag=", true},
		{"valid key without value", "flag", true},
		{"valid empty string", "", true},
		{"invalid hex escape", "a=%ZZ", false},
		{"invalid percent at end", "a=%", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidURLEncoded(tt.value)
			if result != tt.expected {
				t.Errorf("IsValidURLEncoded(%q) = %v, want %v", tt.value, result, tt.expected)
			}
		})
	}
}
