package util

import "testing"

func TestMatchJson(t *testing.T) {
	tests := []struct {
		name       string
		json1      string
		json2      string
		matchExact bool
		want       bool
		wantErr    bool
	}{
		// Exact match: true
		{
			name:       "equal simple objects",
			json1:      `{"a":1,"b":2}`,
			json2:      `{"b":2,"a":1}`,
			matchExact: true,
			want:       true,
		},
		{
			name:       "equal nested objects",
			json1:      `{"x":{"y":10}}`,
			json2:      `{"x":{"y":10}}`,
			matchExact: true,
			want:       true,
		},
		{
			name:       "equal arrays",
			json1:      `[1,2,3]`,
			json2:      `[1,2,3]`,
			matchExact: true,
			want:       true,
		},
		{
			name:       "equal primitives",
			json1:      `"hello"`,
			json2:      `"hello"`,
			matchExact: true,
			want:       true,
		},
		{
			name:       "equal numbers as json.Number",
			json1:      `123`,
			json2:      `123`,
			matchExact: true,
			want:       true,
		},
		{
			name:       "null values",
			json1:      `null`,
			json2:      `null`,
			matchExact: true,
			want:       true,
		},
		{
			name:       "different numeric representation",
			json1:      `123`,
			json2:      `123.0`,
			matchExact: true,
			want:       false,
		},
		{
			name:       "different numeric values",
			json1:      `123`,
			json2:      `124`,
			matchExact: true,
			want:       false,
		},
		{
			name:       "different structure - object vs array",
			json1:      `{"a":1}`,
			json2:      `[1]`,
			matchExact: true,
			want:       false,
		},
		{
			name:       "different nested value",
			json1:      `{"a":{"b":1}}`,
			json2:      `{"a":{"b":2}}`,
			matchExact: true,
			want:       false,
		},
		{
			name:       "array length differs",
			json1:      `[1,2]`,
			json2:      `[1]`,
			matchExact: true,
			want:       false,
		},
		{
			name:       "exact: first JSON invalid",
			json1:      `{a:1}`,
			json2:      `{"a":1}`,
			matchExact: true,
			wantErr:    true,
		},
		{
			name:       "exact: second JSON invalid",
			json1:      `{"a":1}`,
			json2:      `{a:1}`,
			matchExact: true,
			wantErr:    true,
		},
		{
			name:       "both invalid",
			json1:      `invalid`,
			json2:      `bad`,
			matchExact: true,
			wantErr:    true,
		},

		// Subset match: true
		{
			name:  "identical objects",
			json1: `{"a":1,"b":2}`,
			json2: `{"a":1,"b":2}`,
			want:  true,
		},
		{
			name:  "object subset",
			json1: `{"a":1}`,
			json2: `{"a":1,"b":2}`,
			want:  true,
		},
		{
			name:  "nested object subset",
			json1: `{"x":{"y":10}}`,
			json2: `{"x":{"y":10,"z":20}}`,
			want:  true,
		},
		{
			name:  "array with same order and length",
			json1: `[1,2]`,
			json2: `[1,2,3]`,
			want:  false,
		},
		{
			name:  "subset array with exact match (full equality)",
			json1: `[1,2]`,
			json2: `[1,2]`,
			want:  true,
		},
		{
			name:  "primitive string subset",
			json1: `"hello"`,
			json2: `"hello"`,
			want:  true,
		},
		{
			name:  "primitive number subset (converted to float64)",
			json1: `123`,
			json2: `123`,
			want:  true,
		},
		{
			name:  "numeric equivalence despite representation (float vs int)",
			json1: `123`,
			json2: `123.0`,
			want:  true,
		},
		{
			name:  "null subset",
			json1: `null`,
			json2: `null`,
			want:  true,
		},
		{
			name:  "empty object subset of non-empty",
			json1: `{}`,
			json2: `{"a":1}`,
			want:  true,
		},
		{
			name:  "missing key in superset",
			json1: `{"a":1,"c":3}`,
			json2: `{"a":1,"b":2}`,
			want:  false,
		},
		{
			name:  "different primitive value",
			json1: `{"a":1}`,
			json2: `{"a":2}`,
			want:  false,
		},
		{
			name:  "nested value mismatch",
			json1: `{"x":{"y":10}}`,
			json2: `{"x":{"y":20}}`,
			want:  false,
		},
		{
			name:  "type mismatch - object vs array",
			json1: `{"a":1}`,
			json2: `[{"a":1}]`,
			want:  false,
		},
		{
			name:  "array length mismatch",
			json1: `[1,2]`,
			json2: `[1]`,
			want:  false,
		},
		{
			name:  "array order mismatch",
			json1: `[1,2]`,
			json2: `[2,1]`,
			want:  false,
		},
		{
			name:  "different primitive types",
			json1: `"123"`,
			json2: `123`,
			want:  false,
		},
		{
			name:    "subset: first JSON invalid",
			json1:   `{a:1}`,
			json2:   `{"a":1}`,
			wantErr: true,
		},
		{
			name:    "subset: second JSON invalid",
			json1:   `{"a":1}`,
			json2:   `{a:1}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := MatchJson(tt.json1, tt.json2, tt.matchExact)
			if (err != nil) != tt.wantErr {
				t.Errorf("MatchJson() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("MatchJson() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsValidJson(t *testing.T) {
	tests := []struct {
		name string
		json string
		want bool
	}{
		{
			name: "valid object",
			json: `{"a":1}`,
			want: true,
		},
		{
			name: "valid array",
			json: `[1,2,3]`,
			want: true,
		},
		{
			name: "valid string",
			json: `"hello"`,
			want: true,
		},
		{
			name: "valid number",
			json: `123`,
			want: true,
		},
		{
			name: "valid boolean",
			json: `true`,
			want: true,
		},
		{
			name: "valid null",
			json: `null`,
			want: true,
		},
		{
			name: "empty string",
			json: ``,
			want: false,
		},
		{
			name: "whitespace only",
			json: `   `,
			want: false,
		},
		{
			name: "invalid syntax",
			json: `{a:1}`,
			want: false,
		},
		{
			name: "garbage text",
			json: `not json at all`,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidJson(tt.json); got != tt.want {
				t.Errorf("IsValidJson() = %v, want %v", got, tt.want)
			}
		})
	}
}
