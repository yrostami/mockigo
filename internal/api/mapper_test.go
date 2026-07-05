package handler

import (
	"io"
	"mockigo/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMockEndpointHandlerDataMapper_mapToRequestModel(t *testing.T) {
	mapper := MockEndpointHandlerDataMapper{}

	t.Run("maps request with body and headers", func(t *testing.T) {
		body := strings.NewReader(`{"key": "value"}`)
		req := httptest.NewRequest(http.MethodPost, "/mock/api/test", body)
		req.Header.Set("Content-Type", "application/json")
		req.SetPathValue("path", "api/test")

		result, err := mapper.mapToRequestModel(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Method != "POST" {
			t.Errorf("expected Method 'POST', got '%s'", result.Method)
		}
		if result.Path != "/api/test" {
			t.Errorf("expected Path '/api/test', got '%s'", result.Path)
		}
		if result.Content != `{"key": "value"}` {
			t.Errorf("expected Content '{\"key\": \"value\"}', got '%s'", result.Content)
		}
		if result.Headers["Content-Type"][0] != "application/json" {
			t.Errorf("expected Content-Type header, got %v", result.Headers)
		}
	})

	t.Run("maps request with no body", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/mock/api/test", nil)
		req.SetPathValue("path", "api/test")

		result, err := mapper.mapToRequestModel(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Method != "GET" {
			t.Errorf("expected Method 'GET', got '%s'", result.Method)
		}
		if result.Content != "" {
			t.Errorf("expected empty Content, got '%s'", result.Content)
		}
	})

	t.Run("error reading body propagates", func(t *testing.T) {
		errReader := &errorReader{err: io.ErrUnexpectedEOF}
		req := httptest.NewRequest(http.MethodPost, "/mock/api/test", errReader)
		req.SetPathValue("path", "api/test")

		_, err := mapper.mapToRequestModel(req)
		if err == nil {
			t.Fatal("expected an error but got none")
		}
	})
}

func TestMockEndpointHandlerDataMapper_mapToMockEndpointModel(t *testing.T) {
	mapper := MockEndpointHandlerDataMapper{}

	t.Run("maps all fields including nested request and response", func(t *testing.T) {
		req := MockEndpointRegistrationRequest{
			Path:   "/api/test",
			Method: "POST",
			Request: MockRequestDto{
				Headers: map[string][]string{"Content-Type": {"application/json"}},
				Body: &RequestBodyDto{
					Type:         "json",
					Content:      `{"key": "value"}`,
					MatchesExact: true,
				},
			},
			Response: MockResponseDto{
				Status:  200,
				Headers: map[string][]string{"X-Custom": {"val1"}},
				Body:    `{"message": "ok"}`,
			},
		}

		result := mapper.mapToMockEndpointModel(req)

		if result.Path != "/api/test" {
			t.Errorf("expected Path '/api/test', got '%s'", result.Path)
		}
		if result.Method != "POST" {
			t.Errorf("expected Method 'POST', got '%s'", result.Method)
		}
		if result.Response.Status != 200 {
			t.Errorf("expected Status 200, got %d", result.Response.Status)
		}
		if result.Response.Body != `{"message": "ok"}` {
			t.Errorf("expected Body '{\"message\": \"ok\"}', got '%s'", result.Response.Body)
		}
		if result.Response.Headers["X-Custom"][0] != "val1" {
			t.Errorf("expected X-Custom header, got %v", result.Response.Headers)
		}
		if result.Request.Headers["Content-Type"][0] != "application/json" {
			t.Errorf("expected Content-Type header, got %v", result.Request.Headers)
		}
		if result.Request.Body == nil {
			t.Fatal("expected non-nil request body")
		}
		if result.Request.Body.Type != "json" {
			t.Errorf("expected Type 'json', got '%s'", result.Request.Body.Type)
		}
		if result.Request.Body.Content != `{"key": "value"}` {
			t.Errorf("expected Content, got '%s'", result.Request.Body.Content)
		}
		if !result.Request.Body.MatchesExact {
			t.Error("expected MatchesExact true")
		}
	})

	t.Run("nil body maps to nil service body", func(t *testing.T) {
		req := MockEndpointRegistrationRequest{
			Path:   "/api/test",
			Method: "GET",
		}

		result := mapper.mapToMockEndpointModel(req)

		if result.Request.Body != nil {
			t.Errorf("expected nil body, got %+v", result.Request.Body)
		}
	})
}

func TestMockEndpointHandlerDataMapper_mapToMockEndPointDetailResponse(t *testing.T) {
	mapper := MockEndpointHandlerDataMapper{}

	t.Run("maps full endpoint with body", func(t *testing.T) {
		endpoint := service.MockEndpointModel{
			Uid:    "abc-123",
			Path:   "/api/test",
			Method: "POST",
			Request: service.MockRequestModel{
				Headers: map[string][]string{"Content-Type": {"application/json"}},
				Body: &service.MockRequestBodyModel{
					Type:         "json",
					Content:      `{"key": "value"}`,
					MatchesExact: false,
				},
			},
			Response: service.MockResponseModel{
				Status:  201,
				Headers: map[string][]string{"X-Custom": {"val1", "val2"}},
				Body:    `{"message": "ok"}`,
			},
		}

		result := mapper.mapToMockEndPointDetailResponse(endpoint)

		if result.ID != "abc-123" {
			t.Errorf("expected ID 'abc-123', got '%s'", result.ID)
		}
		if result.Path != "/api/test" {
			t.Errorf("expected Path '/api/test', got '%s'", result.Path)
		}
		if result.Method != "POST" {
			t.Errorf("expected Method 'POST', got '%s'", result.Method)
		}
		if result.Response.Status != 201 {
			t.Errorf("expected Status 201, got %d", result.Response.Status)
		}
		if result.Response.Body != `{"message": "ok"}` {
			t.Errorf("expected Body, got '%s'", result.Response.Body)
		}
		if len(result.Response.Headers["X-Custom"]) != 2 {
			t.Errorf("expected 2 X-Custom values, got %d", len(result.Response.Headers["X-Custom"]))
		}
		if result.Request.Headers["Content-Type"][0] != "application/json" {
			t.Errorf("expected Content-Type header, got %v", result.Request.Headers)
		}
		if result.Request.Body == nil {
			t.Fatal("expected non-nil body")
		}
		if result.Request.Body.Type != "json" {
			t.Errorf("expected Type 'json', got '%s'", result.Request.Body.Type)
		}
	})

	t.Run("maps endpoint with nil body", func(t *testing.T) {
		endpoint := service.MockEndpointModel{
			Uid:    "abc-123",
			Path:   "/api/test",
			Method: "GET",
			Response: service.MockResponseModel{
				Status:  200,
				Headers: map[string][]string{},
				Body:    "",
			},
		}

		result := mapper.mapToMockEndPointDetailResponse(endpoint)

		if result.Request.Body != nil {
			t.Errorf("expected nil body, got %+v", result.Request.Body)
		}
	})
}

func TestMockEndpointHandlerDataMapper_mapToMockEndpointDetailResponseList(t *testing.T) {
	mapper := MockEndpointHandlerDataMapper{}

	t.Run("maps multiple endpoints", func(t *testing.T) {
		endpoints := []service.MockEndpointModel{
			{Uid: "1", Path: "/api/one", Method: "GET", Response: service.MockResponseModel{Status: 200}},
			{Uid: "2", Path: "/api/two", Method: "POST", Response: service.MockResponseModel{Status: 201}},
		}

		result := mapper.mapToMockEndpointDetailResponseList(endpoints)

		if len(result) != 2 {
			t.Fatalf("expected 2 results, got %d", len(result))
		}
		if result[0].ID != "1" {
			t.Errorf("expected first ID '1', got '%s'", result[0].ID)
		}
		if result[1].ID != "2" {
			t.Errorf("expected second ID '2', got '%s'", result[1].ID)
		}
	})

	t.Run("empty list returns empty", func(t *testing.T) {
		result := mapper.mapToMockEndpointDetailResponseList(nil)

		if len(result) != 0 {
			t.Errorf("expected empty slice, got %v", result)
		}
	})

	t.Run("single endpoint", func(t *testing.T) {
		endpoints := []service.MockEndpointModel{
			{Uid: "only", Path: "/api/only", Method: "DELETE", Response: service.MockResponseModel{Status: 204}},
		}

		result := mapper.mapToMockEndpointDetailResponseList(endpoints)

		if len(result) != 1 {
			t.Fatalf("expected 1 result, got %d", len(result))
		}
		if result[0].ID != "only" {
			t.Errorf("expected ID 'only', got '%s'", result[0].ID)
		}
	})
}

type errorReader struct {
	err error
}

func (e *errorReader) Read(p []byte) (int, error) {
	return 0, e.err
}