package service

import (
	entities "mockigo/internal/entity"
)

type MockEndpointDataMapper struct {
}

func (m MockEndpointDataMapper) toResponseModel(response entities.MockResponse) MockResponseModel {
	return MockResponseModel{
		Status:  response.Status,
		Headers: response.Headers,
		Body:    response.Body,
	}
}

func (m MockEndpointDataMapper) toMockEndpoint(model MockEndpointModel) entities.MockEndpoint {
	mockEntity := entities.MockEndpoint{
		Uid:    model.Uid,
		Method: model.Method,
		Path:   model.Path,

		Request: entities.MockRequest{
			Headers: model.Request.Headers,
		},

		Response: entities.MockResponse{
			Status:  model.Response.Status,
			Headers: model.Response.Headers,
			Body:    model.Response.Body,
		},
	}

	if model.Request.Body != nil {
		mockEntity.Request.Body = &entities.MockRequestBody{
			Type:         model.Request.Body.Type,
			MatchesExact: model.Request.Body.MatchesExact,
			Content:      model.Request.Body.Content,
		}
	}

	return mockEntity
}

func (m MockEndpointDataMapper) toMockRequestModel(entityReq entities.MockRequest) MockRequestModel {
	model := MockRequestModel{
		Headers: entityReq.Headers,
	}
	if entityReq.Body != nil {
		model.Body = &MockRequestBodyModel{
			Type:         entityReq.Body.Type,
			MatchesExact: entityReq.Body.MatchesExact,
			Content:      entityReq.Body.Content,
		}
	}
	return model
}

func (m MockEndpointDataMapper) toMockEndpointModel(entity entities.MockEndpoint) MockEndpointModel {
	model := MockEndpointModel{
		Uid:    entity.Uid,
		Method: entity.Method,
		Path:   entity.Path,

		Request: m.toMockRequestModel(entity.Request),

		Response: MockResponseModel{
			Status:  entity.Response.Status,
			Headers: entity.Response.Headers,
			Body:    entity.Response.Body,
		},
	}

	return model
}

func (m MockEndpointDataMapper) toMockEndpointModelList(entityList []entities.MockEndpoint) []MockEndpointModel {
	if len(entityList) == 0 {
		return nil
	}
	models := make([]MockEndpointModel, 0, len(entityList))

	for _, entity := range entityList {
		models = append(models, m.toMockEndpointModel(entity))
	}
	return models
}
