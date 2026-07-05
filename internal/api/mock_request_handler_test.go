package handler

import (
	"io"
	mkgoErrs "mockigo/internal/error"
	"mockigo/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMockEndpointHandler_serveMockResponse(t *testing.T) {
	t.Run("success - returns matched response", func(t *testing.T) {
		svc := defaultMockService()
		svc.respondeFn = func(request service.Request) (service.MockResponseModel, error) {
			assert.Equal(t, "GET", request.Method)
			assert.Equal(t, "/api/test", request.Path)
			return service.MockResponseModel{
				Status: 200,
				Headers: map[string][]string{"Content-Type": {"application/json"}},
				Body:   `{"message": "ok"}`,
			}, nil
		}
		h := NewMockRequestHandler(svc, MockEndpointHandlerDataMapper{})

		req := httptest.NewRequest(http.MethodGet, "/mock/api/test", nil)
		req.SetPathValue("path", "api/test")
		w := httptest.NewRecorder()
		h.serveMockResponse(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
		body, _ := io.ReadAll(w.Body)
		assert.Equal(t, `{"message": "ok"}`, string(body))
	})

	t.Run("success - no body", func(t *testing.T) {
		svc := defaultMockService()
		svc.respondeFn = func(request service.Request) (service.MockResponseModel, error) {
			return service.MockResponseModel{Status: 204}, nil
		}
		h := NewMockRequestHandler(svc, MockEndpointHandlerDataMapper{})

		req := httptest.NewRequest(http.MethodPost, "/mock/api/test", nil)
		req.SetPathValue("path", "api/test")
		w := httptest.NewRecorder()
		h.serveMockResponse(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
		body, _ := io.ReadAll(w.Body)
		assert.Empty(t, body)
	})

	t.Run("success - multiple response headers", func(t *testing.T) {
		svc := defaultMockService()
		svc.respondeFn = func(request service.Request) (service.MockResponseModel, error) {
			return service.MockResponseModel{
				Status: 200,
				Headers: map[string][]string{
					"X-Custom":  {"value1", "value2"},
					"Set-Cookie": {"session=abc"},
				},
				Body: "ok",
			}, nil
		}
		h := NewMockRequestHandler(svc, MockEndpointHandlerDataMapper{})

		req := httptest.NewRequest(http.MethodGet, "/mock/api/test", nil)
		req.SetPathValue("path", "api/test")
		w := httptest.NewRecorder()
		h.serveMockResponse(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, []string{"value1", "value2"}, w.Header().Values("X-Custom"))
		assert.Equal(t, "session=abc", w.Header().Get("Set-Cookie"))
		body, _ := io.ReadAll(w.Body)
		assert.Equal(t, "ok", string(body))
	})

	t.Run("request body is forwarded to service", func(t *testing.T) {
		svc := defaultMockService()
		svc.respondeFn = func(request service.Request) (service.MockResponseModel, error) {
			assert.Equal(t, "POST", request.Method)
			assert.Equal(t, "/api/test", request.Path)
			assert.Equal(t, `{"key": "value"}`, request.Content)
			return service.MockResponseModel{Status: 200, Body: "matched"}, nil
		}
		h := NewMockRequestHandler(svc, MockEndpointHandlerDataMapper{})

		body := strings.NewReader(`{"key": "value"}`)
		req := httptest.NewRequest(http.MethodPost, "/mock/api/test", body)
		req.SetPathValue("path", "api/test")
		w := httptest.NewRecorder()
		h.serveMockResponse(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("not found - returns 404", func(t *testing.T) {
		svc := defaultMockService()
		svc.respondeFn = func(request service.Request) (service.MockResponseModel, error) {
			return service.MockResponseModel{}, mkgoErrs.NotFoundError{}
		}
		h := NewMockRequestHandler(svc, MockEndpointHandlerDataMapper{})

		req := httptest.NewRequest(http.MethodGet, "/mock/nonexistent", nil)
		req.SetPathValue("path", "nonexistent")
		w := httptest.NewRecorder()
		h.serveMockResponse(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("service internal error - returns 500", func(t *testing.T) {
		svc := defaultMockService()
		svc.respondeFn = func(request service.Request) (service.MockResponseModel, error) {
			return service.MockResponseModel{}, mkgoErrs.InternalError{}
		}
		h := NewMockRequestHandler(svc, MockEndpointHandlerDataMapper{})

		req := httptest.NewRequest(http.MethodGet, "/mock/api/test", nil)
		req.SetPathValue("path", "api/test")
		w := httptest.NewRecorder()
		h.serveMockResponse(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestMockEndpointHandler_RegisterRoutes(t *testing.T) {
	svc := defaultMockService()
	svc.respondeFn = func(request service.Request) (service.MockResponseModel, error) {
		return service.MockResponseModel{Status: 200, Body: "matched"}, nil
	}
	h := NewMockRequestHandler(svc, MockEndpointHandlerDataMapper{})
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	tests := []struct {
		name   string
		method string
		path   string
	}{
		{"GET request", http.MethodGet, "/mock/api/test"},
		{"POST request", http.MethodPost, "/mock/api/test"},
		{"PUT request", http.MethodPut, "/mock/api/test"},
		{"DELETE request", http.MethodDelete, "/mock/api/test"},
		{"nested path", http.MethodGet, "/mock/a/b/c"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)
			assert.Equal(t, http.StatusOK, w.Code)
			body, _ := io.ReadAll(w.Body)
			assert.Equal(t, "matched", string(body))
		})
	}
}