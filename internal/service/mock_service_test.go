package service

import (
	"testing"

	"mockigo/internal/entity"
	mkgoErr "mockigo/internal/error"
	"mockigo/internal/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestService() (*MockEndpointServiceImpl, *repository.MockEndpointInMemoryRepository) {
	repo := &repository.MockEndpointInMemoryRepository{}
	mapper := MockEndpointDataMapper{}
	return NewMockEndpointService(repo, mapper), repo
}

func TestMockEndpointService_Add(t *testing.T) {
	service, repo := newTestService()

	t.Run("successful add", func(t *testing.T) {
		model := MockEndpointModel{
			Method: "POST",
			Path:   "/api/test",
			Request: MockRequestModel{
				Headers: map[string][]string{"Content-Type": {"application/json"}},
			},
			Response: MockResponseModel{
				Status: 200,
				Body:   `{"message": "ok"}`,
			},
		}

		result, err := service.Add(model)

		require.NoError(t, err)
		assert.NotEmpty(t, result.Uid)
		assert.Equal(t, "POST", result.Method)
		assert.Equal(t, "/api/test", result.Path)

		saved, err := repo.FindById(result.Uid)
		require.NoError(t, err)
		assert.Equal(t, "POST", saved.Method)
		assert.Equal(t, "/api/test", saved.Path)
	})

	t.Run("normalizes method to uppercase", func(t *testing.T) {
		model := MockEndpointModel{
			Method: "post",
			Path:   "/api/test",
		}

		result, err := service.Add(model)

		require.NoError(t, err)
		assert.Equal(t, "POST", result.Method)
	})

	t.Run("normalizes path trim", func(t *testing.T) {
		model := MockEndpointModel{
			Method: "GET",
			Path:   "  /api/test  ",
		}

		result, err := service.Add(model)

		require.NoError(t, err)
		assert.Equal(t, "/api/test", result.Path)
	})

	t.Run("repository error returns internal error", func(t *testing.T) {
		service := &MockEndpointServiceImpl{
			dataMapper: MockEndpointDataMapper{},
			repo:       &failingRepo{},
		}

		_, err := service.Add(MockEndpointModel{Method: "GET", Path: "/test"})
		assert.Error(t, err)
		var internalErr mkgoErr.InternalError
		assert.ErrorAs(t, err, &internalErr)
	})
}

func TestMockEndpointService_Responde(t *testing.T) {
	service, repo := newTestService()

	setupMocks := func() {
		repo.Save(&entity.MockEndpoint{
			Uid:    "1",
			Method: "GET",
			Path:   "/api/users",
			Request: entity.MockRequest{
				Headers: map[string][]string{"Content-Type": {"application/json"}},
			},
			Response: entity.MockResponse{
				Status: 200,
				Body:   `{"users": []}`,
			},
		})
		repo.Save(&entity.MockEndpoint{
			Uid:    "2",
			Method: "GET",
			Path:   "/api/users",
			Request: entity.MockRequest{
				Headers: map[string][]string{"Content-Type": {"application/json"}},
				Body: &entity.MockRequestBody{
					Type:         "json",
					Content:      `{"filter": "active"}`,
					MatchesExact: false,
				},
			},
			Response: entity.MockResponse{
				Status: 200,
				Body:   `{"users": [{"id": 1, "status": "active"}]}`,
			},
		})
	}

	t.Run("matches by URL only when no headers or body criteria", func(t *testing.T) {
		repo.Save(&entity.MockEndpoint{
			Uid:    "3",
			Method: "GET",
			Path:   "/api/users",
			Request: entity.MockRequest{
				Headers: nil,
				Body:    nil,
			},
			Response: entity.MockResponse{
				Status: 200,
				Body:   `{"users": []}`,
			},
		})
		req := Request{Method: "GET", Path: "/api/users", Headers: nil, Content: ""}

		resp, err := service.Responde(req)

		require.NoError(t, err)
		assert.Equal(t, 200, resp.Status)
		assert.Equal(t, `{"users": []}`, resp.Body)
	})

	t.Run("matches by headers when headers match", func(t *testing.T) {
		setupMocks()
		req := Request{
			Method:  "GET",
			Path:    "/api/users",
			Headers: map[string][]string{"Content-Type": {"application/json"}},
			Content: "",
		}

		resp, err := service.Responde(req)

		require.NoError(t, err)
		assert.Equal(t, 200, resp.Status)
	})

	t.Run("matches by body subset when body matches", func(t *testing.T) {
		setupMocks()
		req := Request{
			Method:  "GET",
			Path:    "/api/users",
			Headers: map[string][]string{"Content-Type": {"application/json"}},
			Content: `{"filter": "active", "extra": "value"}`,
		}

		resp, err := service.Responde(req)

		require.NoError(t, err)
		assert.Equal(t, 200, resp.Status)
		assert.Equal(t, `{"users": [{"id": 1, "status": "active"}]}`, resp.Body)
	})

	t.Run("returns NotFoundError when no match", func(t *testing.T) {
		setupMocks()
		req := Request{Method: "POST", Path: "/api/unknown"}

		_, err := service.Responde(req)

		assert.Error(t, err)
		var notFound mkgoErr.NotFoundError
		assert.ErrorAs(t, err, &notFound)
	})

	t.Run("repository error returns internal error", func(t *testing.T) {
		service := &MockEndpointServiceImpl{
			dataMapper: MockEndpointDataMapper{},
			repo:       &failingRepo{},
		}

		_, err := service.Responde(Request{Method: "GET", Path: "/test"})
		assert.Error(t, err)
		var internalErr mkgoErr.InternalError
		assert.ErrorAs(t, err, &internalErr)
	})
}

func TestMockEndpointService_SearchByPathAndMethod(t *testing.T) {
	service, repo := newTestService()

	repo.Save(&entity.MockEndpoint{Uid: "1", Method: "GET", Path: "/api/users"})
	repo.Save(&entity.MockEndpoint{Uid: "2", Method: "POST", Path: "/api/users"})
	repo.Save(&entity.MockEndpoint{Uid: "3", Method: "GET", Path: "/api/products"})

	t.Run("search by path and method", func(t *testing.T) {
		results, err := service.SearchByPathAndMethod("/api/users", "GET", 0, 10)

		require.NoError(t, err)
		assert.Len(t, results, 1)
		assert.Equal(t, "1", results[0].Uid)
	})

	t.Run("search by path only", func(t *testing.T) {
		results, err := service.SearchByPathAndMethod("/api/users", "", 0, 10)

		require.NoError(t, err)
		assert.Len(t, results, 2)
	})

	t.Run("search by method only", func(t *testing.T) {
		results, err := service.SearchByPathAndMethod("", "GET", 0, 10)

		require.NoError(t, err)
		assert.Len(t, results, 2)
	})

	t.Run("search all when both blank", func(t *testing.T) {
		results, err := service.SearchByPathAndMethod("", "", 0, 10)

		require.NoError(t, err)
		assert.Len(t, results, 3)
	})

	t.Run("pagination", func(t *testing.T) {
		results, err := service.SearchByPathAndMethod("/api", "", 0, 2)

		require.NoError(t, err)
		assert.Len(t, results, 2)
	})

	t.Run("repository error", func(t *testing.T) {
		service := &MockEndpointServiceImpl{
			dataMapper: MockEndpointDataMapper{},
			repo:       &failingRepo{},
		}

		_, err := service.SearchByPathAndMethod("/test", "GET", 0, 10)
		assert.Error(t, err)
	})
}

func TestMockEndpointService_Update(t *testing.T) {
	service, repo := newTestService()

	repo.Save(&entity.MockEndpoint{
		Uid:    "update1",
		Method: "PUT",
		Path:   "/original",
	})

	t.Run("successful update", func(t *testing.T) {
		model := MockEndpointModel{
			Method: "PATCH",
			Path:   "/updated",
			Response: MockResponseModel{
				Status: 201,
			},
		}

		result, err := service.Update("update1", model)

		require.NoError(t, err)
		assert.Equal(t, "update1", result.Uid)
		assert.Equal(t, "PATCH", result.Method)
		assert.Equal(t, "/updated", result.Path)
		assert.Equal(t, 201, result.Response.Status)
	})

	t.Run("update non-existent returns error", func(t *testing.T) {
		model := MockEndpointModel{Method: "GET", Path: "/test"}

		_, err := service.Update("nonexistent", model)

		assert.Error(t, err)
		var notFound mkgoErr.NotFoundError
		assert.ErrorAs(t, err, &notFound)
	})

	t.Run("normalizes on update", func(t *testing.T) {
		model := MockEndpointModel{
			Method: "post",
			Path:   "  /normalized  ",
		}

		result, err := service.Update("update1", model)

		require.NoError(t, err)
		assert.Equal(t, "POST", result.Method)
		assert.Equal(t, "/normalized", result.Path)
	})
}

func TestMockEndpointService_Delete(t *testing.T) {
	service, repo := newTestService()

	repo.Save(&entity.MockEndpoint{Uid: "del1", Path: "/delete"})

	t.Run("successful delete", func(t *testing.T) {
		err := service.Delete("del1")

		require.NoError(t, err)
		_, err = repo.FindById("del1")
		assert.Error(t, err)
	})

	t.Run("delete non-existent returns error", func(t *testing.T) {
		err := service.Delete("nonexistent")

		assert.Error(t, err)
		var notFound mkgoErr.NotFoundError
		assert.ErrorAs(t, err, &notFound)
	})
}

func TestNormalizeEndpointModel(t *testing.T) {
	t.Run("normalizes method to uppercase", func(t *testing.T) {
		model := MockEndpointModel{Method: "post"}
		normalizeEndpointModel(&model)
		assert.Equal(t, "POST", model.Method)
	})

	t.Run("trims path", func(t *testing.T) {
		model := MockEndpointModel{Path: "  /api/test  "}
		normalizeEndpointModel(&model)
		assert.Equal(t, "/api/test", model.Path)
	})

	t.Run("normalizes request headers", func(t *testing.T) {
		model := MockEndpointModel{
			Request: MockRequestModel{
				Headers: map[string][]string{"Content-Type": {"application/json"}, "X-Custom": {"value"}},
			},
		}
		normalizeEndpointModel(&model)
		assert.Equal(t, []string{"application/json"}, model.Request.Headers["content-type"])
		assert.Equal(t, []string{"value"}, model.Request.Headers["x-custom"])
	})

	t.Run("normalizes response headers", func(t *testing.T) {
		model := MockEndpointModel{
			Response: MockResponseModel{
				Headers: map[string][]string{"Content-Type": {"application/json"}},
			},
		}
		normalizeEndpointModel(&model)
		assert.Equal(t, []string{"application/json"}, model.Response.Headers["content-type"])
	})

	t.Run("handles nil headers", func(t *testing.T) {
		model := MockEndpointModel{}
		normalizeEndpointModel(&model)
		assert.Nil(t, model.Request.Headers)
		assert.Nil(t, model.Response.Headers)
	})
}

func TestNormalizeHeaders(t *testing.T) {
	t.Run("lowercases keys and sorts values", func(t *testing.T) {
		input := map[string][]string{
			"Content-Type": {"application/json", "text/plain"},
			"X-Custom":     {"value2", "value1"},
		}

		result := normalizeHeaders(input)

		assert.Equal(t, []string{"application/json", "text/plain"}, result["content-type"])
		assert.Equal(t, []string{"value1", "value2"}, result["x-custom"])
	})

	t.Run("handles nil", func(t *testing.T) {
		result := normalizeHeaders(nil)
		assert.Nil(t, result)
	})

	t.Run("handles empty", func(t *testing.T) {
		result := normalizeHeaders(map[string][]string{})
		assert.NotNil(t, result)
		assert.Empty(t, result)
	})
}

func TestMatchMockRequest(t *testing.T) {
	testCases := []struct {
		name          string
		mockReq       MockRequestModel
		inputHeaders  map[string][]string
		inputBody     string
		expectedLevel MatchingLevel
		expectedError bool
	}{
		{
			name: "no criteria matches any request",
			mockReq: MockRequestModel{
				Headers: nil,
				Body:    nil,
			},
			inputHeaders:  map[string][]string{},
			inputBody:     "",
			expectedLevel: MatchingLevelMatchByURL,
			expectedError: false,
		},
		{
			name: "headers match exactly",
			mockReq: MockRequestModel{
				Headers: map[string][]string{"Content-Type": {"application/json"}},
				Body:    nil,
			},
			inputHeaders:  map[string][]string{"Content-Type": {"application/json"}},
			inputBody:     "",
			expectedLevel: MatchingLevelMatchByHeaders,
			expectedError: false,
		},
		{
			name: "missing required header fails",
			mockReq: MockRequestModel{
				Headers: map[string][]string{"Content-Type": {"application/json"}},
				Body:    nil,
			},
			inputHeaders:  map[string][]string{},
			inputBody:     "",
			expectedLevel: MatchingLevelNotMatched,
			expectedError: false,
		},
		{
			name: "header value mismatch fails",
			mockReq: MockRequestModel{
				Headers: map[string][]string{"Content-Type": {"application/json"}},
				Body:    nil,
			},
			inputHeaders:  map[string][]string{"Content-Type": {"text/plain"}},
			inputBody:     "",
			expectedLevel: MatchingLevelNotMatched,
			expectedError: false,
		},
		{
			name: "mock has more headers than input fails",
			mockReq: MockRequestModel{
				Headers: map[string][]string{"Content-Type": {"application/json"}, "X-Custom": {"value"}},
				Body:    nil,
			},
			inputHeaders:  map[string][]string{"Content-Type": {"application/json"}},
			inputBody:     "",
			expectedLevel: MatchingLevelNotMatched,
			expectedError: false,
		},
		{
			name: "json body subset match",
			mockReq: MockRequestModel{
				Headers: nil,
				Body: &MockRequestBodyModel{
					Type:         "json",
					Content:      `{"filter": "active"}`,
					MatchesExact: false,
				},
			},
			inputHeaders:  map[string][]string{},
			inputBody:     `{"filter": "active", "extra": "value"}`,
			expectedLevel: MatchingLevelMatchByBodySubset,
			expectedError: false,
		},
		{
			name: "json body exact match",
			mockReq: MockRequestModel{
				Headers: nil,
				Body: &MockRequestBodyModel{
					Type:         "json",
					Content:      `{"filter": "active"}`,
					MatchesExact: true,
				},
			},
			inputHeaders:  map[string][]string{},
			inputBody:     `{"filter": "active"}`,
			expectedLevel: MatchingLevelMatchByBodyExact,
			expectedError: false,
		},
		{
			name: "json body exact mismatch fails",
			mockReq: MockRequestModel{
				Headers: nil,
				Body: &MockRequestBodyModel{
					Type:         "json",
					Content:      `{"filter": "active"}`,
					MatchesExact: true,
				},
			},
			inputHeaders:  map[string][]string{},
			inputBody:     `{"filter": "inactive"}`,
			expectedLevel: MatchingLevelNotMatched,
			expectedError: false,
		},
		{
			name: "empty input body fails when mock has body",
			mockReq: MockRequestModel{
				Headers: nil,
				Body: &MockRequestBodyModel{
					Type:         "json",
					Content:      `{"filter": "active"}`,
					MatchesExact: false,
				},
			},
			inputHeaders:  map[string][]string{},
			inputBody:     "",
			expectedLevel: MatchingLevelNotMatched,
			expectedError: false,
		},
		{
			name: "xml body subset match",
			mockReq: MockRequestModel{
				Headers: nil,
				Body: &MockRequestBodyModel{
					Type:         "xml",
					Content:      `<root><item>value</item></root>`,
					MatchesExact: false,
				},
			},
			inputHeaders:  map[string][]string{},
			inputBody:     `<root><item>value</item><extra>data</extra></root>`,
			expectedLevel: MatchingLevelMatchByBodySubset,
			expectedError: false,
		},
		{
			name: "form-urlencoded body match",
			mockReq: MockRequestModel{
				Headers: nil,
				Body: &MockRequestBodyModel{
					Type:         "form-urlencoded",
					Content:      "key1=value1&key2=value2",
					MatchesExact: false,
				},
			},
			inputHeaders:  map[string][]string{},
			inputBody:     "key1=value1&key2=value2&key3=value3",
			expectedLevel: MatchingLevelMatchByBodySubset,
			expectedError: false,
		},
		{
			name: "text body match",
			mockReq: MockRequestModel{
				Headers: nil,
				Body: &MockRequestBodyModel{
					Type:         "text",
					Content:      "hello world",
					MatchesExact: true,
				},
			},
			inputHeaders:  map[string][]string{},
			inputBody:     "hello world",
			expectedLevel: MatchingLevelMatchByBodyExact,
			expectedError: false,
		},
		{
			name: "unsupported body type returns error",
			mockReq: MockRequestModel{
				Headers: nil,
				Body: &MockRequestBodyModel{
					Type:    "unsupported",
					Content: "data",
				},
			},
			inputHeaders:  map[string][]string{},
			inputBody:     "data",
			expectedLevel: MatchingLevelNotMatched,
			expectedError: true,
		},
		{
			name: "header case insensitive match",
			mockReq: MockRequestModel{
				Headers: map[string][]string{"content-type": {"application/json"}},
				Body:    nil,
			},
			inputHeaders:  map[string][]string{"Content-Type": {"application/json"}},
			inputBody:     "",
			expectedLevel: MatchingLevelMatchByHeaders,
			expectedError: false,
		},
		{
			name: "multiple header values all must match",
			mockReq: MockRequestModel{
				Headers: map[string][]string{"Accept": {"application/json", "text/plain"}},
				Body:    nil,
			},
			inputHeaders:  map[string][]string{"Accept": {"application/json", "text/plain"}},
			inputBody:     "",
			expectedLevel: MatchingLevelMatchByHeaders,
			expectedError: false,
		},
		{
			name: "multiple header values subset fails",
			mockReq: MockRequestModel{
				Headers: map[string][]string{"Accept": {"application/json", "text/plain"}},
				Body:    nil,
			},
			inputHeaders:  map[string][]string{"Accept": {"application/json"}},
			inputBody:     "",
			expectedLevel: MatchingLevelNotMatched,
			expectedError: false,
		},
	}

	m := MockEndpointServiceImpl{}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			level, err := m.matchMockRequest(tc.mockReq, tc.inputHeaders, tc.inputBody)

			assert.Equal(t, tc.expectedLevel, level)
			if tc.expectedError {
				assert.Error(t, err)
				var unsupported mkgoErr.UnsupportedError
				assert.ErrorAs(t, err, &unsupported)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

type failingRepo struct{}

func (f *failingRepo) Save(*entity.MockEndpoint) error {
	return assert.AnError
}
func (f *failingRepo) Update(string, entity.MockEndpoint) error {
	return assert.AnError
}
func (f *failingRepo) SearchByPathAndMethod(string, string, int32, int32) ([]entity.MockEndpoint, error) {
	return nil, assert.AnError
}
func (f *failingRepo) SearchByPath(string, int32, int32) ([]entity.MockEndpoint, error) {
	return nil, assert.AnError
}
func (f *failingRepo) SearchByMethod(string, int32, int32) ([]entity.MockEndpoint, error) {
	return nil, assert.AnError
}
func (f *failingRepo) FindById(string) (entity.MockEndpoint, error) {
	return entity.MockEndpoint{}, assert.AnError
}
func (f *failingRepo) FindAllByPathAndMethod(string, string) ([]entity.MockEndpoint, error) {
	return nil, assert.AnError
}
func (f *failingRepo) FindAll(int32, int32) ([]entity.MockEndpoint, error) {
	return nil, assert.AnError
}
func (f *failingRepo) DeleteById(string) (entity.MockEndpoint, error) {
	return entity.MockEndpoint{}, assert.AnError
}
func (f *failingRepo) Close() error {
	return nil
}
