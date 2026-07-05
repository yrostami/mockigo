package handler

import "mockigo/internal/service"

type mockService struct {
	addFn                   func(model service.MockEndpointModel) (service.MockEndpointModel, error)
	searchFn                func(path, method string, page, size int32) ([]service.MockEndpointModel, error)
	updateFn                func(id string, mock service.MockEndpointModel) (service.MockEndpointModel, error)
	deleteFn                func(id string) error
	respondeFn              func(request service.Request) (service.MockResponseModel, error)
}

func (m *mockService) Add(model service.MockEndpointModel) (service.MockEndpointModel, error) {
	return m.addFn(model)
}

func (m *mockService) SearchByPathAndMethod(path, method string, page, size int32) ([]service.MockEndpointModel, error) {
	return m.searchFn(path, method, page, size)
}

func (m *mockService) Update(id string, mock service.MockEndpointModel) (service.MockEndpointModel, error) {
	return m.updateFn(id, mock)
}

func (m *mockService) Delete(id string) error {
	return m.deleteFn(id)
}

func (m *mockService) Responde(request service.Request) (service.MockResponseModel, error) {
	return m.respondeFn(request)
}

func defaultMockService() *mockService {
	return &mockService{
		addFn: func(model service.MockEndpointModel) (service.MockEndpointModel, error) {
			return service.MockEndpointModel{Uid: "generated-id", Path: model.Path, Method: model.Method, Response: model.Response}, nil
		},
		searchFn: func(path, method string, page, size int32) ([]service.MockEndpointModel, error) {
			return nil, nil
		},
		updateFn: func(id string, mock service.MockEndpointModel) (service.MockEndpointModel, error) {
			return mock, nil
		},
		deleteFn: func(id string) error {
			return nil
		},
		respondeFn: func(request service.Request) (service.MockResponseModel, error) {
			return service.MockResponseModel{}, nil
		},
	}
}