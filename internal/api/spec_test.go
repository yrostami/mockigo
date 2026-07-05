package handler

import (
	mkgoErr "mockigo/internal/error"
	"net/http"
	"testing"
)

func TestMockEndpointRegistrationRequest_Validate(t *testing.T) {
	validRequest := MockEndpointRegistrationRequest{
		Path:   "/api/test",
		Method: "POST",
		Response: MockResponseDto{
			Status: 200,
		},
	}

	t.Run("valid request passes all checks", func(t *testing.T) {
		errs := validRequest.Validate()
		if len(errs) != 0 {
			t.Fatalf("expected no errors, got %d: %v", len(errs), errs)
		}
	})

	t.Run("fails on invalid path", func(t *testing.T) {
		req := validRequest
		req.Path = "no-slash"

		errs := req.Validate()
		assertErrCount(t, errs, 1)
		assertValidationError(t, errs[0], "path", "path must be a valid URL path")
	})

	t.Run("fails on empty method", func(t *testing.T) {
		req := validRequest
		req.Method = ""

		errs := req.Validate()
		if len(errs) < 1 {
			t.Fatalf("expected at least 1 error, got %d", len(errs))
		}
		assertValidationError(t, errs[0], "method", "must not be empty")
	})

	t.Run("fails on invalid HTTP method", func(t *testing.T) {
		req := validRequest
		req.Method = "INVALID"

		errs := req.Validate()
		assertErrCount(t, errs, 1)
		assertValidationError(t, errs[0], "method", "must be valid HTTP Method")
	})

	t.Run("all HTTP methods pass", func(t *testing.T) {
		methods := []string{
			http.MethodGet, http.MethodHead, http.MethodPost,
			http.MethodPut, http.MethodPatch, http.MethodDelete,
			http.MethodConnect, http.MethodOptions, http.MethodTrace,
		}
		for _, m := range methods {
			req := validRequest
			req.Method = m
			errs := req.Validate()
			if len(errs) != 0 {
				t.Errorf("method %s should pass validation, got errors: %v", m, errs)
			}
		}
	})

	t.Run("fails on status below 100", func(t *testing.T) {
		req := validRequest
		req.Response.Status = 99

		errs := req.Validate()
		assertErrCount(t, errs, 1)
		assertValidationError(t, errs[0], "response.status", "status must be a valid HTTP status code")
	})

	t.Run("fails on status above 599", func(t *testing.T) {
		req := validRequest
		req.Response.Status = 600

		errs := req.Validate()
		assertErrCount(t, errs, 1)
		assertValidationError(t, errs[0], "response.status", "status must be a valid HTTP status code")
	})

	t.Run("status 100 and 599 pass", func(t *testing.T) {
		for _, s := range []int{100, 599} {
			req := validRequest
			req.Response.Status = s
			errs := req.Validate()
			if len(errs) != 0 {
				t.Errorf("status %d should pass validation, got errors: %v", s, errs)
			}
		}
	})

	t.Run("no request body skips body validation", func(t *testing.T) {
		req := validRequest
		req.Request.Body = nil

		errs := req.Validate()
		if len(errs) != 0 {
			t.Fatalf("expected no errors without body, got %d: %v", len(errs), errs)
		}
	})

	t.Run("fails on invalid request body type", func(t *testing.T) {
		req := validRequest
		req.Request.Body = &RequestBodyDto{Type: "binary", Content: "abc"}

		errs := req.Validate()
		assertErrCount(t, errs, 1)
		assertValidationError(t, errs[0], "request.body.type", "must be one of")
	})

	t.Run("all valid body types pass", func(t *testing.T) {
		tests := []struct {
			bodyType string
			content  string
		}{
			{"json", `{"key": "value"}`},
			{"xml", "<root><child/></root>"},
			{"form-urlencoded", "key=value"},
			{"text", "hello"},
		}
		for _, tt := range tests {
			req := validRequest
			req.Request.Body = &RequestBodyDto{Type: tt.bodyType, Content: tt.content}
			errs := req.Validate()
			if len(errs) != 0 {
				t.Errorf("body type %s should pass validation, got errors: %v", tt.bodyType, errs)
			}
		}
	})

	t.Run("fails on invalid JSON body content", func(t *testing.T) {
		req := validRequest
		req.Request.Body = &RequestBodyDto{Type: "json", Content: "not-json"}

		errs := req.Validate()
		assertErrCount(t, errs, 1)
		assertValidationError(t, errs[0], "request.body.content", "invalid JSON")
	})

	t.Run("valid JSON body content passes", func(t *testing.T) {
		req := validRequest
		req.Request.Body = &RequestBodyDto{Type: "json", Content: `{"key": "value"}`}

		errs := req.Validate()
		if len(errs) != 0 {
			t.Fatalf("expected no errors for valid JSON, got %d: %v", len(errs), errs)
		}
	})

	t.Run("fails on invalid form-urlencoded body content", func(t *testing.T) {
		req := validRequest
		req.Request.Body = &RequestBodyDto{Type: "form-urlencoded", Content: "a=%ZZ"}

		errs := req.Validate()
		assertErrCount(t, errs, 1)
		assertValidationError(t, errs[0], "request.body.content", "invalid form-urlencoded")
	})

	t.Run("valid form-urlencoded body content passes", func(t *testing.T) {
		req := validRequest
		req.Request.Body = &RequestBodyDto{Type: "form-urlencoded", Content: "a=1&b=2&name=John%20Doe"}

		errs := req.Validate()
		if len(errs) != 0 {
			t.Fatalf("expected no errors for valid form-urlencoded, got %d: %v", len(errs), errs)
		}
	})

	t.Run("fails on invalid XML body content", func(t *testing.T) {
		req := validRequest
		req.Request.Body = &RequestBodyDto{Type: "xml", Content: "not-xml>"}

		errs := req.Validate()
		assertErrCount(t, errs, 1)
		assertValidationError(t, errs[0], "request.body.content", "invalid XML")
	})

	t.Run("valid XML body content passes", func(t *testing.T) {
		req := validRequest
		req.Request.Body = &RequestBodyDto{Type: "xml", Content: "<root></root>"}

		errs := req.Validate()
		if len(errs) != 0 {
			t.Fatalf("expected no errors for valid XML, got %d: %v", len(errs), errs)
		}
	})

	t.Run("accumulates multiple validation errors", func(t *testing.T) {
		req := MockEndpointRegistrationRequest{
			Path:     "",
			Method:   "",
			Response: MockResponseDto{Status: 0},
		}

		errs := req.Validate()
		if len(errs) < 3 {
			t.Fatalf("expected at least 3 errors, got %d: %v", len(errs), errs)
		}
	})

	t.Run("valid path with URL encoded chars", func(t *testing.T) {
		req := validRequest
		req.Path = "/api/resource%20name"

		errs := req.Validate()
		if len(errs) != 0 {
			t.Errorf("URL-encoded path should pass, got errors: %v", errs)
		}
	})

	t.Run("valid path with special chars", func(t *testing.T) {
		req := validRequest
		req.Path = "/api/test-path_v1~data!$&'()*+,;=:@"

		errs := req.Validate()
		if len(errs) != 0 {
			t.Errorf("special chars path should pass, got errors: %v", errs)
		}
	})

	t.Run("multiple path segments", func(t *testing.T) {
		req := validRequest
		req.Path = "/api/v1/users/123/profile"

		errs := req.Validate()
		if len(errs) != 0 {
			t.Errorf("multi-segment path should pass, got errors: %v", errs)
		}
	})
}

func assertErrCount(t *testing.T, errs []error, expected int) {
	t.Helper()
	if len(errs) != expected {
		t.Fatalf("expected %d error(s), got %d: %v", expected, len(errs), errs)
	}
}

func assertValidationError(t *testing.T, err error, field string, msgPrefix string) {
	t.Helper()
	valErr, ok := err.(mkgoErr.ValidationError)
	if !ok {
		t.Fatalf("expected ValidationError, got %T", err)
	}
	if valErr.Field != field {
		t.Errorf("expected field '%s', got '%s'", field, valErr.Field)
	}
	if len(valErr.Msg) < len(msgPrefix) || valErr.Msg[:len(msgPrefix)] != msgPrefix {
		t.Errorf("expected msg starting with '%s', got '%s'", msgPrefix, valErr.Msg)
	}
}