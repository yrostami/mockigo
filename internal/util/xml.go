package util

import (
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	xmlparser "github.com/moolekkari/validatexml-go"
)

type Node struct {
	Type     string
	Name     xml.Name
	Attrs    map[xml.Name]string
	Content  string
	Children []*Node
}

// MatchXML compares two XML strings for structural and semantic equivalence.
//
// It parses both XML strings into node trees, ignoring comments, processing
// instructions, and directives. The ignoreWhitespace parameter controls whether
// whitespace-only text nodes are stripped during parsing.
//
// When exactMatch is true, the comparison is bidirectional: it verifies that
// every element and attribute in xml1 appears in xml2 and vice versa, ensuring
// the two XML documents are structurally identical (ignoring order of child
// elements, which are matched as subsequences).
//
// When exactMatch is false, the comparison is one-directional: it only checks
// that xml1 is a structural subset of xml2 (i.e., all elements and attributes
// in xml1 are present in xml2). Extra elements or attributes in xml2 are
// ignored.
func MatchXML(xml1, xml2 string, ignoreWhitespace bool, exactMatch bool) (bool, error) {
	node1, err := decodeXMLToNode(xml1, ignoreWhitespace)
	if err != nil {
		return false, fmt.Errorf("first XML: %w", err)
	}
	node2, err := decodeXMLToNode(xml2, ignoreWhitespace)
	if err != nil {
		return false, fmt.Errorf("second XML: %w", err)
	}

	if exactMatch {
		// exact compare by checking both directions for exact match
		return compareSubset(node1, node2) && compareSubset(node2, node1), nil
	}
	return compareSubset(node1, node2), nil
}

// decodeXMLToNode parses an XML string and returns the root element node.
// It ignores comments, processing instructions, and optionally whitespace-only text nodes.
func decodeXMLToNode(xmlStr string, ignoreWhitespace bool) (*Node, error) {
	decoder := xml.NewDecoder(strings.NewReader(xmlStr))
	var stack []*Node
	var root *Node

	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse error: %w", err)
		}

		switch t := token.(type) {
		case xml.StartElement:
			attrs := make(map[xml.Name]string)
			for _, attr := range t.Attr {
				attrs[attr.Name] = attr.Value
			}
			node := &Node{
				Type:     "element",
				Name:     t.Name,
				Attrs:    attrs,
				Children: []*Node{},
			}
			if len(stack) == 0 {
				root = node
			} else {
				parent := stack[len(stack)-1]
				parent.Children = append(parent.Children, node)
			}
			stack = append(stack, node)

		case xml.EndElement:
			if len(stack) == 0 {
				return nil, fmt.Errorf("unexpected closing tag </%s>", t.Name.Local)
			}
			stack = stack[:len(stack)-1]

		case xml.CharData:
			text := string(t)
			if ignoreWhitespace && strings.TrimSpace(text) == "" {
				continue
			}
			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				// Coalesce adjacent text nodes
				if len(parent.Children) > 0 && parent.Children[len(parent.Children)-1].Type == "text" {
					parent.Children[len(parent.Children)-1].Content += text
				} else {
					parent.Children = append(parent.Children, &Node{
						Type:    "text",
						Content: text,
					})
				}
			}

		case xml.Comment, xml.ProcInst, xml.Directive:
			// ignore completely
			continue
		}
	}

	if root == nil {
		return nil, fmt.Errorf("no root element found")
	}
	return root, nil
}

// compareSubset returns true if node 'a' is structurally and textually contained
// in node 'b' (i.e., 'a' is a subset of 'b'). Extra elements, attributes, and text
// nodes in 'b' are ignored. Element order is preserved (subsequence match).
func compareSubset(a, b *Node) bool {
	if a == nil || b == nil {
		return a == b
	}

	if a.Type != b.Type {
		return false
	}

	switch a.Type {
	case "text":
		// exact text match (whitespace already normalized by caller)
		return a.Content == b.Content

	case "element":
		// element names must match
		if a.Name.Space != b.Name.Space || a.Name.Local != b.Name.Local {
			return false
		}
		// all attributes in 'a' must exist in 'b' with same value
		for name, val := range a.Attrs {
			if bVal, ok := b.Attrs[name]; !ok || val != bVal {
				return false
			}
		}
		// children of 'a' must appear as a subsequence in children of 'b'
		return isSubsequence(a.Children, b.Children)
	default:
		return false
	}
}

// isSubsequence checks if nodes 'sub' can be matched in order within nodes 'sup'
// allowing extra nodes in 'sup' between matches.
func isSubsequence(sub, sup []*Node) bool {
	i := 0
	for _, supNode := range sup {
		if i < len(sub) && compareSubset(sub[i], supNode) {
			i++
		}
	}
	return i == len(sub)
}

func IsValidXML(xmlData string) bool {
	xmlData = strings.TrimSpace(xmlData)
	if xmlData == "" {
		return false
	}

	_, err := xmlparser.Parse([]byte(xmlData))
	if err != nil {
		return false
	}
	return true
}
