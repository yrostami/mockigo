package service

import (
	"mockigo/internal/entity"
)

type MockEndpointDataMapper struct {
}

func (m MockEndpointDataMapper) toResponseModel(response entity.MockResponse) MockResponseModel {
	return MockResponseModel{
		Status:  response.Status,
		Headers: response.Headers,
		Body:    response.Body,
	}
}

func (m MockEndpointDataMapper) toMockEndpoint(endpointModel MockEndpointModel) entity.MockEndpoint {
	mockEntity := entity.MockEndpoint{
		Uid:    endpointModel.Uid,
		Method: endpointModel.Method,
		Path:   endpointModel.Path,

		Request: entity.MockRequest{
			Headers: endpointModel.Request.Headers,
		},

		Response: entity.MockResponse{
			Status:  endpointModel.Response.Status,
			Headers: endpointModel.Response.Headers,
			Body:    endpointModel.Response.Body,
		},
	}

	if endpointModel.Request.Body != nil {
		mockEntity.Request.Body = &entity.MockRequestBody{
			Type:         endpointModel.Request.Body.Type,
			MatchesExact: endpointModel.Request.Body.MatchesExact,
			Content:      endpointModel.Request.Body.Content,
		}
	}

	return mockEntity
}

func (m MockEndpointDataMapper) toMockRequestModel(mockReq entity.MockRequest) MockRequestModel {
	mockReqModel := MockRequestModel{
		Headers: mockReq.Headers,
	}
	if mockReq.Body != nil {
		mockReqModel.Body = &MockRequestBodyModel{
			Type:         mockReq.Body.Type,
			MatchesExact: mockReq.Body.MatchesExact,
			Content:      mockReq.Body.Content,
		}
	}
	return mockReqModel
}

func (m MockEndpointDataMapper) toMockEndpointModel(endpoint entity.MockEndpoint) MockEndpointModel {
	endpointModel := MockEndpointModel{
		Uid:    endpoint.Uid,
		Method: endpoint.Method,
		Path:   endpoint.Path,

		Request: m.toMockRequestModel(endpoint.Request),

		Response: MockResponseModel{
			Status:  endpoint.Response.Status,
			Headers: endpoint.Response.Headers,
			Body:    endpoint.Response.Body,
		},
	}

	return endpointModel
}

func (m MockEndpointDataMapper) toMockEndpointModelList(endpoints []entity.MockEndpoint) []MockEndpointModel {
	if len(endpoints) == 0 {
		return nil
	}
	endpointModels := make([]MockEndpointModel, 0, len(endpoints))

	for _, endpoint := range endpoints {
		endpointModels = append(endpointModels, m.toMockEndpointModel(endpoint))
	}
	return endpointModels
}
