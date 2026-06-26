package handler

import (
	"io"
	"mockigo/internal/service"
	"net/http"
)

type MockEndpointHandlerDataMapper struct {
}

func (mapper MockEndpointHandlerDataMapper) mapToRequestModel(r *http.Request) (service.Request, error) {

	requestBody, err := io.ReadAll(r.Body)
	if err != nil {
		return service.Request{}, err
	}
	defer r.Body.Close()

	headers := make(map[string][]string)
	for k, v := range r.Header {
		headers[k] = v
	}

	return service.Request{
		Method:  r.Method,
		Path:    "/" + r.PathValue("path"),
		Headers: headers,
		Content: string(requestBody),
	}, nil
}

func (mapper MockEndpointHandlerDataMapper) mapToMockEndpointModel(req MockEndpointRegistrationRequest) service.MockEndpointModel {
	return service.MockEndpointModel{
		Path:     req.Path,
		Method:   req.Method,
		Request:  mapper.mapToMockRequestModel(req.Request),
		Response: mapper.mapToMockResponseModel(req.Response),
	}
}

func (mapper MockEndpointHandlerDataMapper) mapToMockRequestModel(req MockRequestDto) service.MockRequestModel {
	var body *service.MockRequestBodyModel
	if req.Body != nil {
		body = &service.MockRequestBodyModel{
			Type:         req.Body.Type,
			Content:      req.Body.Content,
			MatchesExact: req.Body.MatchesExact,
		}
	}
	return service.MockRequestModel{
		Headers: req.Headers,
		Body:    body,
	}
}

func (mapper MockEndpointHandlerDataMapper) mapToMockResponseModel(req MockResponseDto) service.MockResponseModel {
	return service.MockResponseModel{
		Status:  req.Status,
		Headers: req.Headers,
		Body:    req.Body,
	}
}

func (mapper MockEndpointHandlerDataMapper) mapToMockEndPointDetailResponse(endpoint service.MockEndpointModel) MockEndpointDetailResponse {
	var body *RequestBodyDto
	if endpoint.Request.Body != nil {
		body = &RequestBodyDto{
			Type:         endpoint.Request.Body.Type,
			Content:      endpoint.Request.Body.Content,
			MatchesExact: endpoint.Request.Body.MatchesExact,
		}
	}
	return MockEndpointDetailResponse{
		ID:     endpoint.Uid,
		Path:   endpoint.Path,
		Method: endpoint.Method,
		Request: MockRequestDto{
			Headers: endpoint.Request.Headers,
			Body:    body,
		},
		Response: MockResponseDto{
			Status:  endpoint.Response.Status,
			Headers: endpoint.Response.Headers,
			Body:    endpoint.Response.Body,
		},
	}
}

func (mapper MockEndpointHandlerDataMapper) mapToMockEndpointDetailResponseList(endpoints []service.MockEndpointModel) []MockEndpointDetailResponse {
	result := make([]MockEndpointDetailResponse, len(endpoints))
	for i, ep := range endpoints {
		result[i] = mapper.mapToMockEndPointDetailResponse(ep)
	}
	return result
}
