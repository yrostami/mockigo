package entity

import "time"

type MockRequest struct {
	Headers map[string][]string `bson:"headers"`
	Body    *MockRequestBody    `bson:"body"`
}

type MockRequestBody struct {
	Type         string `bson:"type"`
	Content      string `bson:"content"`
	MatchesExact bool   `bson:"matchesExact"`
}

type MockResponse struct {
	Status  int                 `bson:"status"`
	Headers map[string][]string `bson:"headers"`
	Body    string              `bson:"body"`
}

type MockEndpoint struct {
	Uid        string       `bson:"uid"`
	Method     string       `bson:"method"`
	Path       string       `bson:"path"`
	Request    MockRequest  `bson:"request"`
	Response   MockResponse `bson:"response"`
	CreatedAt  time.Time    `bson:"createdAt"`
	ModifiedAt time.Time    `bson:"modifiedAt"`
}
