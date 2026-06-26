package handler

import (
	"encoding/json"
	"log/slog"
	"mockigo/internal/service"
	"net/http"
	"strconv"
	"strings"
)

type AdminHandler struct {
	mockService *service.MockEndpointService
	mapper      MockEndpointHandlerDataMapper
}

func NewAdminHandler(mockService *service.MockEndpointService, mapper MockEndpointHandlerDataMapper) *AdminHandler {
	return &AdminHandler{mockService: mockService, mapper: mapper}
}

func (h *AdminHandler) searchMockEndpoints(w http.ResponseWriter, r *http.Request) {
	slog.Debug("searchMockEndpoints called", "path", r.URL.Query().Get("path"), "method", r.URL.Query().Get("method"), "page", r.URL.Query().Get("page"), "size", r.URL.Query().Get("size"))
	path := strings.TrimSpace(r.URL.Query().Get("path"))
	method := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("method")))
	page := parseInt32Param(r.URL.Query().Get("page"), 0)
	size := parseInt32Param(r.URL.Query().Get("size"), 20)

	results, err := h.mockService.SearchByPathAndMethod(path, method, page, size)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	response := h.mapper.mapToMockEndpointDetailResponseList(results)
	json.NewEncoder(w).Encode(response)
}

func (h *AdminHandler) addMockEndpoint(w http.ResponseWriter, r *http.Request) {
	slog.Debug("addMockEndpoint called")
	endpointRequest := MockEndpointRegistrationRequest{}

	if err := json.NewDecoder(r.Body).Decode(&endpointRequest); err != nil {
		HandleDecodeError(w, err)
		return
	}
	defer r.Body.Close()
	slog.Debug("addMockEndpoint request", "endpoint", endpointRequest)

	if errs := endpointRequest.Validate(); len(errs) > 0 {
		HandleValidationError(w, errs)
		return
	}

	createdMockEndpoint, err := h.mockService.Add(h.mapper.mapToMockEndpointModel(endpointRequest))
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	json.NewEncoder(w).Encode(h.mapper.mapToMockEndPointDetailResponse(createdMockEndpoint))
}

func (h *AdminHandler) updateMockEndpoint(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	slog.Debug("updateMockEndpoint called", "id", id)

	endpointRequest := MockEndpointRegistrationRequest{}

	if err := json.NewDecoder(r.Body).Decode(&endpointRequest); err != nil {
		HandleDecodeError(w, err)
		return
	}
	defer r.Body.Close()
	slog.Debug("updateMockEndpoint request", "id", id, "endpoint", endpointRequest)

	if errs := endpointRequest.Validate(); len(errs) > 0 {
		HandleValidationError(w, errs)
		return
	}

	updatedMockEndpoint, err := h.mockService.Update(id, h.mapper.mapToMockEndpointModel(endpointRequest))
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	json.NewEncoder(w).Encode(h.mapper.mapToMockEndPointDetailResponse(updatedMockEndpoint))
}

func (h *AdminHandler) deleteMockEndpoint(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	slog.Debug("deleteMockEndpoint called", "id", id)

	err := h.mockService.Delete(id)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *AdminHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /admin/search", h.searchMockEndpoints)
	mux.HandleFunc("POST /admin/add", h.addMockEndpoint)
	mux.HandleFunc("PUT /admin/update/{id}", h.updateMockEndpoint)
	mux.HandleFunc("DELETE /admin/delete/{id}", h.deleteMockEndpoint)
}

func parseInt32Param(val string, defaultVal int32) int32 {
	intVal, err := strconv.ParseInt(val, 10, 32)
	if err != nil {
		return defaultVal
	}
	return int32(intVal)
}
