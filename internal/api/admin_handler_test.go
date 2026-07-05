package handler

import (
	"bytes"
	"encoding/json"
	mkgoErrs "mockigo/internal/error"
	"mockigo/internal/service"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdminHandler_searchMockEndpoints(t *testing.T) {
	t.Run("success - returns mock endpoints", func(t *testing.T) {
		expected := []service.MockEndpointModel{
			{Uid: "1", Path: "/api/test", Method: "GET", Response: service.MockResponseModel{Status: 200}},
		}
		svc := defaultMockService()
		svc.searchFn = func(path, method string, page, size int32) ([]service.MockEndpointModel, error) {
			assert.Equal(t, "/api/test", path)
			assert.Equal(t, "GET", method)
			assert.Equal(t, int32(0), page)
			assert.Equal(t, int32(20), size)
			return expected, nil
		}
		h := NewAdminHandler(svc, MockEndpointHandlerDataMapper{})

		req := httptest.NewRequest(http.MethodGet, "/admin/search?path=/api/test&method=get", nil)
		w := httptest.NewRecorder()
		h.searchMockEndpoints(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp []MockEndpointDetailResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		require.Len(t, resp, 1)
		assert.Equal(t, "1", resp[0].ID)
		assert.Equal(t, "/api/test", resp[0].Path)
		assert.Equal(t, "GET", resp[0].Method)
		assert.Equal(t, 200, resp[0].Response.Status)
	})

	t.Run("search by method only", func(t *testing.T) {
		all := []service.MockEndpointModel{
			{Uid: "1", Path: "/api/one", Method: "GET"},
			{Uid: "2", Path: "/api/two", Method: "POST"},
		}
		svc := defaultMockService()
		svc.searchFn = func(path, method string, page, size int32) ([]service.MockEndpointModel, error) {
			assert.Equal(t, "GET", method)
			var filtered []service.MockEndpointModel
			for _, m := range all {
				if m.Method == method {
					filtered = append(filtered, m)
				}
			}
			return filtered, nil
		}
		h := NewAdminHandler(svc, MockEndpointHandlerDataMapper{})

		req := httptest.NewRequest(http.MethodGet, "/admin/search?method=GET", nil)
		w := httptest.NewRecorder()
		h.searchMockEndpoints(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp []MockEndpointDetailResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Len(t, resp, 1)
		assert.Equal(t, "GET", resp[0].Method)
	})

	t.Run("custom pagination", func(t *testing.T) {
		svc := defaultMockService()
		svc.searchFn = func(path, method string, page, size int32) ([]service.MockEndpointModel, error) {
			assert.Equal(t, int32(0), page)
			assert.Equal(t, int32(2), size)
			return []service.MockEndpointModel{
				{Uid: "1"}, {Uid: "2"},
			}, nil
		}
		h := NewAdminHandler(svc, MockEndpointHandlerDataMapper{})

		req := httptest.NewRequest(http.MethodGet, "/admin/search?path=/api/test&method=get&page=0&size=2", nil)
		w := httptest.NewRecorder()
		h.searchMockEndpoints(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp []MockEndpointDetailResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Len(t, resp, 2)
	})

	t.Run("empty results", func(t *testing.T) {
		h := NewAdminHandler(defaultMockService(), MockEndpointHandlerDataMapper{})

		req := httptest.NewRequest(http.MethodGet, "/admin/search", nil)
		w := httptest.NewRecorder()
		h.searchMockEndpoints(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp []MockEndpointDetailResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Empty(t, resp)
	})

	t.Run("service error - returns error response", func(t *testing.T) {
		svc := defaultMockService()
		svc.searchFn = func(path, method string, page, size int32) ([]service.MockEndpointModel, error) {
			return nil, mkgoErrs.InternalError{}
		}
		h := NewAdminHandler(svc, MockEndpointHandlerDataMapper{})

		req := httptest.NewRequest(http.MethodGet, "/admin/search", nil)
		w := httptest.NewRecorder()
		h.searchMockEndpoints(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		var errResp ErrorResponse
		json.Unmarshal(w.Body.Bytes(), &errResp)
		assert.Equal(t, "Internal Error", errResp.Message)
	})
}

func TestAdminHandler_addMockEndpoint(t *testing.T) {
	t.Run("success - creates and returns mock endpoint", func(t *testing.T) {
		svc := defaultMockService()
		svc.addFn = func(model service.MockEndpointModel) (service.MockEndpointModel, error) {
			assert.Equal(t, "/api/test", model.Path)
			assert.Equal(t, "POST", model.Method)
			return service.MockEndpointModel{
				Uid: "new-id", Path: "/api/test", Method: "POST",
				Response: service.MockResponseModel{Status: 201},
			}, nil
		}
		h := NewAdminHandler(svc, MockEndpointHandlerDataMapper{})

		body := MockEndpointRegistrationRequest{
			Path:   "/api/test",
			Method: "POST",
			Response: MockResponseDto{Status: 201},
		}
		bodyBytes, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "/admin/add", bytes.NewReader(bodyBytes))
		w := httptest.NewRecorder()
		h.addMockEndpoint(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp MockEndpointDetailResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, "new-id", resp.ID)
		assert.Equal(t, "/api/test", resp.Path)
		assert.Equal(t, 201, resp.Response.Status)
	})

	t.Run("decode error - returns 400", func(t *testing.T) {
		h := NewAdminHandler(defaultMockService(), MockEndpointHandlerDataMapper{})

		req := httptest.NewRequest(http.MethodPost, "/admin/add", bytes.NewReader([]byte("{invalid")))
		w := httptest.NewRecorder()
		h.addMockEndpoint(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var errResp ErrorResponse
		json.Unmarshal(w.Body.Bytes(), &errResp)
		assert.Equal(t, "Invalid Request Body", errResp.Message)
	})

	t.Run("validation error - returns 400", func(t *testing.T) {
		h := NewAdminHandler(defaultMockService(), MockEndpointHandlerDataMapper{})

		body := MockEndpointRegistrationRequest{Path: "", Method: ""}
		bodyBytes, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "/admin/add", bytes.NewReader(bodyBytes))
		w := httptest.NewRecorder()
		h.addMockEndpoint(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var errResp ErrorResponse
		json.Unmarshal(w.Body.Bytes(), &errResp)
		assert.Equal(t, "Invalid Request Body", errResp.Message)
		assert.NotEmpty(t, errResp.Errors)
	})

	t.Run("service error - returns conflict", func(t *testing.T) {
		svc := defaultMockService()
		svc.addFn = func(model service.MockEndpointModel) (service.MockEndpointModel, error) {
			return service.MockEndpointModel{}, mkgoErrs.DuplicatedIdError{Id: "existing"}
		}
		h := NewAdminHandler(svc, MockEndpointHandlerDataMapper{})

		body := MockEndpointRegistrationRequest{
			Path:   "/api/test",
			Method: "POST",
			Response: MockResponseDto{Status: 200},
		}
		bodyBytes, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "/admin/add", bytes.NewReader(bodyBytes))
		w := httptest.NewRecorder()
		h.addMockEndpoint(w, req)

		assert.Equal(t, http.StatusConflict, w.Code)
	})
}

func TestAdminHandler_updateMockEndpoint(t *testing.T) {
	t.Run("success - updates and returns mock endpoint", func(t *testing.T) {
		svc := defaultMockService()
		svc.updateFn = func(id string, mock service.MockEndpointModel) (service.MockEndpointModel, error) {
			assert.Equal(t, "123", id)
			assert.Equal(t, "/api/updated", mock.Path)
			return service.MockEndpointModel{
				Uid: "123", Path: "/api/updated", Method: "PUT",
				Response: service.MockResponseModel{Status: 201, Body: `{"updated": true}`},
			}, nil
		}
		h := NewAdminHandler(svc, MockEndpointHandlerDataMapper{})

		body := MockEndpointRegistrationRequest{
			Path:   "/api/updated",
			Method: "PUT",
			Response: MockResponseDto{Status: 201, Body: `{"updated": true}`},
		}
		bodyBytes, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPut, "/admin/update/123", bytes.NewReader(bodyBytes))
		req.SetPathValue("id", "123")
		w := httptest.NewRecorder()
		h.updateMockEndpoint(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp MockEndpointDetailResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, "123", resp.ID)
		assert.Equal(t, "/api/updated", resp.Path)
		assert.Equal(t, 201, resp.Response.Status)
		assert.Equal(t, `{"updated": true}`, resp.Response.Body)
	})

	t.Run("decode error - returns 400", func(t *testing.T) {
		h := NewAdminHandler(defaultMockService(), MockEndpointHandlerDataMapper{})

		req := httptest.NewRequest(http.MethodPut, "/admin/update/123", bytes.NewReader([]byte("{invalid")))
		req.SetPathValue("id", "123")
		w := httptest.NewRecorder()
		h.updateMockEndpoint(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("validation error - returns 400", func(t *testing.T) {
		h := NewAdminHandler(defaultMockService(), MockEndpointHandlerDataMapper{})

		body := MockEndpointRegistrationRequest{Path: "", Method: ""}
		bodyBytes, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPut, "/admin/update/123", bytes.NewReader(bodyBytes))
		req.SetPathValue("id", "123")
		w := httptest.NewRecorder()
		h.updateMockEndpoint(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("not found - returns 404", func(t *testing.T) {
		svc := defaultMockService()
		svc.updateFn = func(id string, mock service.MockEndpointModel) (service.MockEndpointModel, error) {
			return service.MockEndpointModel{}, mkgoErrs.NotFoundError{ResourceId: "nonexistent"}
		}
		h := NewAdminHandler(svc, MockEndpointHandlerDataMapper{})

		body := MockEndpointRegistrationRequest{
			Path:   "/api/test",
			Method: "PUT",
			Response: MockResponseDto{Status: 200},
		}
		bodyBytes, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPut, "/admin/update/nonexistent", bytes.NewReader(bodyBytes))
		req.SetPathValue("id", "nonexistent")
		w := httptest.NewRecorder()
		h.updateMockEndpoint(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestAdminHandler_deleteMockEndpoint(t *testing.T) {
	t.Run("success - returns 204", func(t *testing.T) {
		var deletedID string
		svc := defaultMockService()
		svc.deleteFn = func(id string) error {
			deletedID = id
			return nil
		}
		h := NewAdminHandler(svc, MockEndpointHandlerDataMapper{})

		req := httptest.NewRequest(http.MethodDelete, "/admin/delete/123", nil)
		req.SetPathValue("id", "123")
		w := httptest.NewRecorder()
		h.deleteMockEndpoint(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
		assert.Equal(t, "123", deletedID)
	})

	t.Run("not found - returns 404", func(t *testing.T) {
		svc := defaultMockService()
		svc.deleteFn = func(id string) error {
			return mkgoErrs.NotFoundError{ResourceId: id}
		}
		h := NewAdminHandler(svc, MockEndpointHandlerDataMapper{})

		req := httptest.NewRequest(http.MethodDelete, "/admin/delete/nonexistent", nil)
		req.SetPathValue("id", "nonexistent")
		w := httptest.NewRecorder()
		h.deleteMockEndpoint(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestAdminHandler_RegisterRoutes(t *testing.T) {
	svc := defaultMockService()
	h := NewAdminHandler(svc, MockEndpointHandlerDataMapper{})
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	t.Run("GET /admin/search is registered", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/admin/search", nil)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("POST /admin/add is registered", func(t *testing.T) {
		body := MockEndpointRegistrationRequest{
			Path:   "/test",
			Method: "POST",
			Response: MockResponseDto{Status: 200},
		}
		bodyBytes, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "/admin/add", bytes.NewReader(bodyBytes))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("PUT /admin/update/{id} is registered", func(t *testing.T) {
		called := false
		svc.updateFn = func(id string, mock service.MockEndpointModel) (service.MockEndpointModel, error) {
			called = true
			return mock, nil
		}
		body := MockEndpointRegistrationRequest{
			Path:   "/test",
			Method: "PUT",
			Response: MockResponseDto{Status: 200},
		}
		bodyBytes, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPut, "/admin/update/123", bytes.NewReader(bodyBytes))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.True(t, called)
	})

	t.Run("DELETE /admin/delete/{id} is registered", func(t *testing.T) {
		called := false
		svc.deleteFn = func(id string) error {
			called = true
			return nil
		}
		req := httptest.NewRequest(http.MethodDelete, "/admin/delete/123", nil)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		assert.Equal(t, http.StatusNoContent, w.Code)
		assert.True(t, called)
	})
}

func TestAdminHandler_parseInt32Param(t *testing.T) {
	t.Run("valid integer", func(t *testing.T) {
		assert.Equal(t, int32(42), parseInt32Param("42", 0))
	})

	t.Run("invalid returns default", func(t *testing.T) {
		assert.Equal(t, int32(10), parseInt32Param("abc", 10))
	})

	t.Run("empty returns default", func(t *testing.T) {
		assert.Equal(t, int32(5), parseInt32Param("", 5))
	})
}