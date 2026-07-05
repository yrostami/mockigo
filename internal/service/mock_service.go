package service

import (
	"log/slog"
	entities "mockigo/internal/entity"
	mkgoErrs "mockigo/internal/error"
	"mockigo/internal/repository"
	"mockigo/internal/util"
	"sort"
	"strings"
)

// MockEndpointService defines the interface for mock endpoint CRUD and request matching.
type MockEndpointService interface {
	Add(model MockEndpointModel) (MockEndpointModel, error)
	SearchByPathAndMethod(path, method string, page, size int32) ([]MockEndpointModel, error)
	Update(id string, mock MockEndpointModel) (MockEndpointModel, error)
	Delete(id string) error
	Responde(request Request) (MockResponseModel, error)
}

// NewMockEndpointService creates a new MockEndpointServiceImpl with the given repository and data mapper.
func NewMockEndpointService(repo repository.MockEndpointRepository, dataMapper MockEndpointDataMapper) *MockEndpointServiceImpl {
	return &MockEndpointServiceImpl{dataMapper: dataMapper, repo: repo}
}

// MockEndpointServiceImpl handles CRUD operations for mock endpoints.
type MockEndpointServiceImpl struct {
	dataMapper MockEndpointDataMapper
	repo       repository.MockEndpointRepository
}

// Add creates a new mock endpoint, persists it, and returns the model with its assigned UID.
func (m *MockEndpointServiceImpl) Add(model MockEndpointModel) (MockEndpointModel, error) {
	normalizeEndpointModel(&model)
	mockEndpointEntity := m.dataMapper.toMockEndpoint(model)
	err := m.repo.Save(&mockEndpointEntity)
	if err != nil {
		return MockEndpointModel{}, mkgoErrs.InternalError{Err: err}
	}
	model.Uid = mockEndpointEntity.Uid
	return model, nil
}

// Responde finds the best matching mock response for the given request based on matching level.
func (m *MockEndpointServiceImpl) Responde(request Request) (MockResponseModel, error) {
	mockEndpoints, err := m.repo.FindAllByPathAndMethod(request.Path, request.Method)
	if err != nil {
		slog.Error("error while fetching all mock endpoints by the URL path and method")
		return MockResponseModel{}, mkgoErrs.InternalError{}
	}
	return m.getBestMatchingResponse(mockEndpoints, request)
}

func (m *MockEndpointServiceImpl) getBestMatchingResponse(mockEndpoints []entities.MockEndpoint, request Request) (MockResponseModel, error) {
	var bestMatch entities.MockResponse
	var bestLevel MatchingLevel = MatchingLevelNotMatched

	for _, ep := range mockEndpoints {
		requestModel := m.dataMapper.toMockRequestModel(ep.Request)
		level, err := m.matchMockRequest(requestModel, request.Headers, request.Content)
		if err != nil {
			return MockResponseModel{}, err
		}

		if level > bestLevel {
			bestLevel = level
			bestMatch = ep.Response
		}
	}

	if bestLevel == MatchingLevelNotMatched {
		return MockResponseModel{}, mkgoErrs.NotFoundError{}
	}

	return m.dataMapper.toResponseModel(bestMatch), nil
}

// GetAll returns all stored mock endpoints by the provided path and method with pagination (page, size).
func (m *MockEndpointServiceImpl) SearchByPathAndMethod(path, method string, page, size int32) ([]MockEndpointModel, error) {
	var err error
	var results []entities.MockEndpoint

	if util.IsNotBlank(path) && util.IsNotBlank(method) {
		results, err = m.repo.SearchByPathAndMethod(path, method, page, size)
	} else if util.IsNotBlank(path) && util.IsBlank(method) {
		results, err = m.repo.SearchByPath(path, page, size)
	} else if util.IsBlank(path) && util.IsNotBlank(method) {
		results, err = m.repo.SearchByMethod(method, page, size)
	} else {
		results, err = m.repo.FindAll(page, size)
	}

	if err != nil {
		return nil, err
	}

	return m.dataMapper.toMockEndpointModelList(results), nil
}

// Update replaces the stored mock endpoint identified by id with the provided mock.
func (m *MockEndpointServiceImpl) Update(id string, mock MockEndpointModel) (MockEndpointModel, error) {
	normalizeEndpointModel(&mock)
	mock.Uid = id
	mockEndpointEntity := m.dataMapper.toMockEndpoint(mock)
	if err := m.repo.Update(id, mockEndpointEntity); err != nil {
		return MockEndpointModel{}, err
	}
	return mock, nil
}

// Delete removes the stored mock endpoint identified by id.
func (m *MockEndpointServiceImpl) Delete(id string) error {
	_, err := m.repo.DeleteById(id)
	return err
}

// normalizeEndpointModel normalizes fields of a mock endpoint for reliable matching:
// method is uppercased, path is trimmed, and headers are normalized.
func normalizeEndpointModel(newMock *MockEndpointModel) {
	newMock.Method = strings.ToUpper(newMock.Method)
	newMock.Path = strings.TrimSpace(newMock.Path)
	newMock.Request.Headers = normalizeHeaders(newMock.Request.Headers)
	newMock.Response.Headers = normalizeHeaders(newMock.Response.Headers)
}

// normalizeHeaders lowercases header keys and sorts their values for stable comparison.
func normalizeHeaders(h map[string][]string) map[string][]string {
	if h == nil {
		return nil
	}
	out := make(map[string][]string, len(h))
	for k, vals := range h {
		lk := strings.ToLower(k)
		copied := make([]string, len(vals))
		copy(copied, vals)
		sort.Strings(copied)
		out[lk] = copied
	}
	return out
}

// matchMockRequest compares a stored mock request criteria against incoming headers and body.
// Returns true if the criteria match, false otherwise.
// If the stored mock has nil Body, body is not required. Headers must match exactly.
func (m *MockEndpointServiceImpl) matchMockRequest(mockReq MockRequestModel, headers map[string][]string, body string) (MatchingLevel, error) {
	// compare headers
	mockHeaders := normalizeHeaders(mockReq.Headers)
	inputHeaders := normalizeHeaders(headers)

	// If mock has more headers than input, cannot match
	if len(mockHeaders) > len(inputHeaders) {
		return MatchingLevelNotMatched, nil
	}
	for mockHeaderKey, mockHeaderValues := range mockHeaders {
		inputHeaderValues, ok := inputHeaders[mockHeaderKey]
		if !ok {
			return MatchingLevelNotMatched, nil
		}

		if len(mockHeaderValues) != len(inputHeaderValues) {
			return MatchingLevelNotMatched, nil
		}

		// Check that all mock header values are present in input
		for _, mockHeaderValue := range mockHeaderValues {
			if !util.Contains(inputHeaderValues, mockHeaderValue) {
				return MatchingLevelNotMatched, nil
			}
		}
	}

	// If mock has no body criteria, determine matching level based on headers
	if mockReq.Body == nil {
		if len(mockHeaders) > 0 {
			return MatchingLevelMatchByHeaders, nil
		} else {
			return MatchingLevelMatchByURL, nil
		}
	}

	// If mock has body criteria but input has empty body, cannot match
	if body == "" {
		return MatchingLevelNotMatched, nil
	}

	// Validate and match body based on type
	var matched bool
	var err error
	switch mockReq.Body.Type {
	case "json":
		matched, err = util.MatchJson(mockReq.Body.Content, body, mockReq.Body.MatchesExact)
	case "xml":
		matched, err = util.MatchXML(mockReq.Body.Content, body, true, mockReq.Body.MatchesExact)
	case "form-urlencoded":
		matched, err = util.MatchUrlEncoded(mockReq.Body.Content, body, mockReq.Body.MatchesExact)
	case "text":
		matched, err = strings.TrimSpace(mockReq.Body.Content) == strings.TrimSpace(body), nil
	default:
		err = mkgoErrs.UnsupportedError{Msg: "unsupported mock endpoint request body type: " + mockReq.Body.Type}
	}

	if err != nil || !matched {
		return MatchingLevelNotMatched, err
	}

	if mockReq.Body.MatchesExact {
		return MatchingLevelMatchByBodyExact, nil
	}

	return MatchingLevelMatchByBodySubset, nil
}
