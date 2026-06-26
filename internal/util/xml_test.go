package util

import (
	"encoding/xml"
	"testing"
)

func TestMatchXML(t *testing.T) {
	tests := []struct {
		name     string
		xml1     string
		xml2     string
		expected bool
	}{
		{
			name:     "identical simple elements",
			xml1:     `<root><child>text</child></root>`,
			xml2:     `<root><child>text</child></root>`,
			expected: true,
		},
		{
			name:     "different whitespace only",
			xml1:     `<root>  <child>text</child>  </root>`,
			xml2:     `<root><child>text</child></root>`,
			expected: true,
		},
		{
			name:     "different attribute order",
			xml1:     `<root a="1" b="2"/>`,
			xml2:     `<root b="2" a="1"/>`,
			expected: true,
		},
		{
			name:     "self-closing vs empty element",
			xml1:     `<root><child/></root>`,
			xml2:     `<root><child></child></root>`,
			expected: true,
		},
		{
			name:     "different text content",
			xml1:     `<root>hello</root>`,
			xml2:     `<root>world</root>`,
			expected: false,
		},
		{
			name:     "different element names",
			xml1:     `<root><a/></root>`,
			xml2:     `<root><b/></root>`,
			expected: false,
		},
		{
			name:     "ignore comments",
			xml1:     `<root><!-- comment --><child/></root>`,
			xml2:     `<root><child/></root>`,
			expected: true,
		},
		{
			name:     "whitespace inside text preserved",
			xml1:     `<root>hello world</root>`,
			xml2:     `<root>hello world</root>`,
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match, err := MatchXML(tt.xml1, tt.xml2, true, true)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if match != tt.expected {
				t.Errorf("MatchXML() = %v, want %v", match, tt.expected)
			}
		})
	}
}

func TestMatchXML_Errors(t *testing.T) {
	tests := []struct {
		name    string
		xml1    string
		xml2    string
		wantErr bool
	}{
		{
			name:    "malformed first XML",
			xml1:    `<root><unclosed>`,
			xml2:    `<root></root>`,
			wantErr: true,
		},
		{
			name:    "malformed second XML",
			xml1:    `<root></root>`,
			xml2:    `<root><unclosed>`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := MatchXML(tt.xml1, tt.xml2, true, true)
			if (err != nil) != tt.wantErr {
				t.Errorf("MatchXML() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestMatchXMLSubset(t *testing.T) {
	tests := []struct {
		name     string
		xml1     string
		xml2     string
		expected bool
	}{
		{
			name:     "identical simple elements",
			xml1:     `<root><child>text</child></root>`,
			xml2:     `<root><child>text</child></root>`,
			expected: true,
		},
		{
			name:     "extra element in second",
			xml1:     `<root><child/></root>`,
			xml2:     `<root><extra/><child/></root>`,
			expected: true, // extra element ignored
		},
		{
			name:     "extra deeper element",
			xml1:     `<root><a><b/></a></root>`,
			xml2:     `<root><a><c/><b/></a></root>`,
			expected: true,
		},
		{
			name:     "extra attribute in second",
			xml1:     `<root id="1"/>`,
			xml2:     `<root id="1" extra="ignored"/>`,
			expected: true,
		},
		{
			name:     "missing required element",
			xml1:     `<root><a/><b/></root>`,
			xml2:     `<root><a/></root>`,
			expected: false, // 'b' missing
		},
		{
			name:     "order must be preserved",
			xml1:     `<root><a/><b/></root>`,
			xml2:     `<root><b/><a/></root>`,
			expected: false, // order mismatch (a before b required)
		},
		{
			name:     "different attribute order (still matches)",
			xml1:     `<root a="1" b="2"/>`,
			xml2:     `<root b="2" a="1"/>`,
			expected: true,
		},
		{
			name:     "different text content",
			xml1:     `<root>hello</root>`,
			xml2:     `<root>world</root>`,
			expected: false,
		},
		{
			name:     "extra text before/after",
			xml1:     `<root>hello</root>`,
			xml2:     `<root>extra hello</root>`,
			expected: false, // text must match exactly (no extra characters)
		},
		{
			name:     "self-closing vs empty element",
			xml1:     `<root><child/></root>`,
			xml2:     `<root><child></child></root>`,
			expected: true,
		},
		{
			name:     "ignored comments in second",
			xml1:     `<root><child/></root>`,
			xml2:     `<root><!-- comment --><child/></root>`,
			expected: true,
		},
		{
			name:     "different element names",
			xml1:     `<root><a/></root>`,
			xml2:     `<root><b/></root>`,
			expected: false,
		},
		{
			name:     "nested extra elements everywhere",
			xml1:     `<book><title>Go</title><author>John</author></book>`,
			xml2:     `<book><isbn>123</isbn><title>Go</title><publisher>O'Reilly</publisher><author>John</author><year>2026</year></book>`,
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match, err := MatchXML(tt.xml1, tt.xml2, true, false)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if match != tt.expected {
				t.Errorf("MatchXMLSubset() = %v, want %v", match, tt.expected)
			}
		})
	}
}

func TestMatchXMLSubset_Errors(t *testing.T) {
	tests := []struct {
		name    string
		xml1    string
		xml2    string
		wantErr bool
	}{
		{
			name:    "malformed first XML",
			xml1:    `<root><unclosed>`,
			xml2:    `<root></root>`,
			wantErr: true,
		},
		{
			name:    "malformed second XML",
			xml1:    `<root></root>`,
			xml2:    `<root><unclosed>`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := MatchXML(tt.xml1, tt.xml2, true, false)
			if (err != nil) != tt.wantErr {
				t.Errorf("MatchXMLSubset() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDecodeXMLToNode(t *testing.T) {
	tests := []struct {
		name             string
		xml              string
		ignoreWhitespace bool
		wantRoot         bool
		wantName         string
		wantErr          bool
	}{
		{
			name:     "simple element",
			xml:      `<root/>`,
			wantRoot: true,
			wantName: "root",
		},
		{
			name:     "element with attributes",
			xml:      `<root a="1" b="2"/>`,
			wantRoot: true,
			wantName: "root",
		},
		{
			name:     "nested children",
			xml:      `<root><child/></root>`,
			wantRoot: true,
			wantName: "root",
		},
		{
			name:     "text content",
			xml:      `<root>hello</root>`,
			wantRoot: true,
			wantName: "root",
		},
		{
			name:     "malformed XML",
			xml:      `<root><unclosed>`,
			wantRoot: false,
			wantErr:  true,
		},
		{
			name:     "no root element",
			xml:      ``,
			wantRoot: false,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decodeXMLToNode(tt.xml, tt.ignoreWhitespace)
			if (err != nil) != tt.wantErr {
				t.Fatalf("decodeXMLToNode() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantRoot {
				if got == nil {
					t.Fatal("decodeXMLToNode() returned nil root")
				}
				if got.Name.Local != tt.wantName {
					t.Errorf("decodeXMLToNode() root name = %q, want %q", got.Name.Local, tt.wantName)
				}
			}
		})
	}
}

func TestDecodeXMLToNode_CommentIgnored(t *testing.T) {
	node, err := decodeXMLToNode(`<root><!-- comment --><child/></root>`, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(node.Children) != 1 || node.Children[0].Name.Local != "child" {
		t.Errorf("expected 1 child (child), got %d children", len(node.Children))
	}
}

func TestDecodeXMLToNode_WhitespacePreserved(t *testing.T) {
	node, err := decodeXMLToNode(`<root>  </root>`, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(node.Children) != 1 || node.Children[0].Type != "text" {
		t.Fatalf("expected 1 text child, got %d children", len(node.Children))
	}
	if node.Children[0].Content != "  " {
		t.Errorf("expected content %q, got %q", "  ", node.Children[0].Content)
	}
}

func TestDecodeXMLToNode_WhitespaceIgnored(t *testing.T) {
	node, err := decodeXMLToNode(`<root>  </root>`, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(node.Children) != 0 {
		t.Errorf("expected 0 children when whitespace ignored, got %d", len(node.Children))
	}
}

func TestDecodeXMLToNode_AdjacentTextCoalesced(t *testing.T) {
	node, err := decodeXMLToNode(`<root>hello</root>`, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(node.Children) != 1 || node.Children[0].Content != "hello" {
		t.Errorf("expected single text child 'hello', got %d children with content %q",
			len(node.Children),
			node.Children[0].Content,
		)
	}
}

func TestCompareSubset(t *testing.T) {
	tests := []struct {
		name     string
		a        string
		b        string
		expected bool
	}{
		{
			name:     "identical elements",
			a:        `<root><child/></root>`,
			b:        `<root><child/></root>`,
			expected: true,
		},
		{
			name:     "different element name",
			a:        `<a/>`,
			b:        `<b/>`,
			expected: false,
		},
		{
			name:     "different namespace",
			a:        `<ns:a xmlns:ns="http://a"/>`,
			b:        `<ns:a xmlns:ns="http://b"/>`,
			expected: false,
		},
		{
			name:     "a has subset of b's attrs",
			a:        `<root a="1"/>`,
			b:        `<root a="1" b="2"/>`,
			expected: true,
		},
		{
			name:     "a missing attr that b has",
			a:        `<root a="1" b="2"/>`,
			b:        `<root a="1"/>`,
			expected: false,
		},
		{
			name:     "attr value mismatch",
			a:        `<root a="1"/>`,
			b:        `<root a="2"/>`,
			expected: false,
		},
		{
			name:     "different text content",
			a:        `<root>hello</root>`,
			b:        `<root>world</root>`,
			expected: false,
		},
		{
			name:     "same text content",
			a:        `<root>hello</root>`,
			b:        `<root>hello</root>`,
			expected: true,
		},
		{
			name:     "children subset match",
			a:        `<root><a/><b/></root>`,
			b:        `<root><extra/><a/><b/></root>`,
			expected: true,
		},
		{
			name:     "children order mismatch",
			a:        `<root><a/><b/></root>`,
			b:        `<root><b/><a/></root>`,
			expected: false,
		},
		{
			name:     "text vs element type mismatch",
			a:        `<root>text</root>`,
			b:        `<root><child/></root>`,
			expected: false,
		},
		{
			name:     "nil a",
			a:        ``,
			b:        `<root/>`,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var nodeA, nodeB *Node
			var err error
			if tt.a != "" {
				nodeA, err = decodeXMLToNode(tt.a, true)
				if err != nil {
					t.Fatalf("failed to parse xml1: %v", err)
				}
			}
			nodeB, err = decodeXMLToNode(tt.b, true)
			if err != nil {
				t.Fatalf("failed to parse xml2: %v", err)
			}

			got := compareSubset(nodeA, nodeB)
			if got != tt.expected {
				t.Errorf("compareSubset() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestIsSubsequence(t *testing.T) {
	makeNodes := func(names ...string) []*Node {
		nodes := make([]*Node, len(names))
		for i, name := range names {
			nodes[i] = &Node{
				Type:     "element",
				Name:     xml.Name{Local: name},
				Attrs:    map[xml.Name]string{},
				Children: []*Node{},
			}
		}
		return nodes
	}

	tests := []struct {
		name     string
		sub      []string
		sup      []string
		expected bool
	}{
		{
			name:     "exact match",
			sub:      []string{"a", "b"},
			sup:      []string{"a", "b"},
			expected: true,
		},
		{
			name:     "sub is subsequence with extras",
			sub:      []string{"a", "b"},
			sup:      []string{"x", "a", "y", "b", "z"},
			expected: true,
		},
		{
			name:     "missing element",
			sub:      []string{"a", "b"},
			sup:      []string{"a"},
			expected: false,
		},
		{
			name:     "order mismatch",
			sub:      []string{"a", "b"},
			sup:      []string{"b", "a"},
			expected: false,
		},
		{
			name:     "empty sub",
			sub:      []string{},
			sup:      []string{"a", "b"},
			expected: true,
		},
		{
			name:     "both empty",
			sub:      []string{},
			sup:      []string{},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isSubsequence(makeNodes(tt.sub...), makeNodes(tt.sup...))
			if got != tt.expected {
				t.Errorf("isSubsequence() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestIsValidXML(t *testing.T) {
	tests := []struct {
		name string
		xml  string
		want bool
	}{
		{"empty string", "", false},
		{"whitespace only", "   ", false},
		{"valid self-closing", `<root/>`, true},
		{"valid with children", `<root><child>text</child></root>`, true},
		{"valid with attributes", `<root a="1" b="2"/>`, true},
		{"valid with namespace", `<ns:root xmlns:ns="http://example.com"/>`, true},
		{"malformed no close", `<root><child>`, false},
		{"malformed mismatched tags", `<root><child></wrong></root>`, false},
		{"malformed double open", `<root><child></child></root></extra>`, false},
		{"valid complex nested", `<root><a><b><c/></b></a></root>`, true},
		{"just text no tags", `hello`, false},
		{"valid with comments", `<root><!-- comment --><child/></root>`, true},
		{"valid xml declaration", `<?xml version="1.0"?><root/>`, true},
		{"malformed attribute", `<root attr="unclosed>`, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidXML(tt.xml); got != tt.want {
				t.Errorf("IsValidXml() = %v, want %v", got, tt.want)
			}
		})
	}
}
