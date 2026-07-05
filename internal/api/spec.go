package handler

import (
	"mockigo/internal/util"
	"net/http"
	"regexp"
	"strings"
)

type MockEndpointRegistrationRequest struct {
	Path     string          `json:"path"`
	Method   string          `json:"method"`
	Request  MockRequestDto  `json:"request"`
	Response MockResponseDto `json:"response"`
}

type MockRequestDto struct {
	Headers map[string][]string `json:"headers"`
	Body    *RequestBodyDto     `json:"body"`
}

type RequestBodyDto struct {
	Type         string `json:"type"`
	Content      string `json:"content"`
	MatchesExact bool   `json:"matchesExact"`
}

type MockResponseDto struct {
	Status  int                 `json:"status"`
	Headers map[string][]string `json:"headers"`
	Body    string              `json:"body"`
}

type MockEndpointDetailResponse struct {
	ID       string          `json:"id"`
	Path     string          `json:"path"`
	Method   string          `json:"method"`
	Request  MockRequestDto  `json:"request"`
	Response MockResponseDto `json:"response"`
}

type ErrorResponse struct {
	Message string   `json:"message"`
	Errors  []string `json:"errors"`
}

var pathRegex = regexp.MustCompile(`^/(?:[a-zA-Z0-9\-._~!$&'()*+,;=:@]|%[0-9a-fA-F]{2})*(?:/(?:[a-zA-Z0-9\-._~!$&'()*+,;=:@]|%[0-9a-fA-F]{2})*)*$`)

func (r *MockEndpointRegistrationRequest) Validate() []error {
	v := validator{}

	httpMethods := []string{
		http.MethodGet, http.MethodHead, http.MethodPost,
		http.MethodPut, http.MethodPatch, http.MethodDelete,
		http.MethodConnect, http.MethodOptions, http.MethodTrace}

	requestBodyTypes := []string{"json", "xml", "form-urlencoded", "text"}

	v.Check(pathRegex.MatchString(r.Path),
		"path must be a valid URL path (only alphanumerics and -._~!$&'()*+,;=:@ allowed)", "path")

	v.Check(strings.TrimSpace(r.Method) != "", "must not be empty", "method")

	method := strings.ToUpper(strings.TrimSpace(r.Method))
	v.Check(util.Contains(httpMethods, method), "must be valid HTTP Method", "method")

	v.Check(r.Response.Status >= 100 && r.Response.Status <= 599,
		"status must be a valid HTTP status code", "response.status")

	if r.Request.Body != nil {
		v.Check(util.Contains(requestBodyTypes, r.Request.Body.Type),
			"must be one of [json, xml, form-urlencoded, text]", "request.body.type")

		if r.Request.Body.Type == "json" {
			v.Check(util.IsValidJson(r.Request.Body.Content), "invalid JSON", "request.body.content")
		}
		if r.Request.Body.Type == "xml" {
			v.Check(util.IsValidXML(r.Request.Body.Content), "invalid XML", "request.body.content")
		}
		if r.Request.Body.Type == "form-urlencoded" {
			v.Check(util.IsValidURLEncoded(r.Request.Body.Content), "invalid form-urlencoded", "request.body.content")
		}
	}

	return v.errs
}
