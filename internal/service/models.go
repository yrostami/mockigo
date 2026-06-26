package service

import "fmt"

type MockEndpointModel struct {
	Uid      string
	Method   string
	Path     string
	Request  MockRequestModel
	Response MockResponseModel
}

type MockRequestModel struct {
	Headers map[string][]string
	Body    *MockRequestBodyModel
}

type MockRequestBodyModel struct {
	Type         string
	Content      string
	MatchesExact bool
}

type MockResponseModel struct {
	Status  int
	Headers map[string][]string
	Body    string
}

// MatchingLevel represents the degree of match between a request and a mock
type MatchingLevel int

const (
	// MatchingLevelNotMatched indicates no match was found (value = 0)
	MatchingLevelNotMatched MatchingLevel = iota

	// MatchingLevelMatchByURL indicates match by URL only
	MatchingLevelMatchByURL

	// MatchingLevelMatchByHeaders indicates match by headers only
	MatchingLevelMatchByHeaders

	// MatchingLevelMatchByBodySubset indicates partial body match
	MatchingLevelMatchByBodySubset

	// MatchingLevelMatchByBodyExact indicates exact body match
	MatchingLevelMatchByBodyExact
)

// String returns a human-readable representation of the MatchingLevel
func (ml MatchingLevel) String() string {
	switch ml {
	case MatchingLevelNotMatched:
		return "NotMatched"
	case MatchingLevelMatchByURL:
		return "MatchByURL"
	case MatchingLevelMatchByHeaders:
		return "MatchByHeaders"
	case MatchingLevelMatchByBodySubset:
		return "MatchByBodySubset"
	case MatchingLevelMatchByBodyExact:
		return "MatchByBodyExact"
	default:
		return fmt.Sprintf("MatchingLevel(%d)", int(ml))
	}
}

type Request struct {
	Method  string
	Path    string
	Headers map[string][]string
	Content string
}
