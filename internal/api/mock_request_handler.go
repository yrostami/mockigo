package handler

import (
	"log/slog"
	"mockigo/internal/service"
	"net/http"
)

const serveAPIPrefix = "/mock/"

type MockEndpointHandler struct {
	mockService *service.MockEndpointService
	mapper      MockEndpointHandlerDataMapper
}

func NewMockRequestHandler(mockService *service.MockEndpointService, mapper MockEndpointHandlerDataMapper) *MockEndpointHandler {
	return &MockEndpointHandler{
		mockService: mockService,
		mapper:      mapper,
	}
}

func (h *MockEndpointHandler) serveMockResponse(w http.ResponseWriter, r *http.Request) {
	slog.Debug("serveMockResponse called", "method", r.Method, "path", r.URL.Path)
	requestModel, err := h.mapper.mapToRequestModel(r)
	if err != nil {
		HandleDecodeError(w, err)
		return
	}

	response, err := h.mockService.Responde(requestModel)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	for key, values := range response.Headers {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	w.WriteHeader(response.Status)
	if response.Body != "" {
		w.Write([]byte(response.Body))
	}
}

func (h *MockEndpointHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/mock/{path...}", h.serveMockResponse)
}
