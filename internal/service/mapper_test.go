package service

import (
	"testing"

	"mockigo/internal/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockEndpointDataMapper_toResponseModel(t *testing.T) {
	mapper := MockEndpointDataMapper{}

	t.Run("maps response correctly", func(t *testing.T) {
		resp := entity.MockResponse{
			Status: 200,
			Headers: map[string][]string{
				"Content-Type": {"application/json"},
			},
			Body: `{"message": "ok"}`,
		}

		model := mapper.toResponseModel(resp)

		assert.Equal(t, 200, model.Status)
		assert.Equal(t, resp.Headers, model.Headers)
		assert.Equal(t, `{"message": "ok"}`, model.Body)
	})

	t.Run("handles nil headers", func(t *testing.T) {
		resp := entity.MockResponse{
			Status:  404,
			Headers: nil,
			Body:    "not found",
		}

		model := mapper.toResponseModel(resp)

		assert.Equal(t, 404, model.Status)
		assert.Nil(t, model.Headers)
		assert.Equal(t, "not found", model.Body)
	})
}

func TestMockEndpointDataMapper_toMockEndpoint(t *testing.T) {
	mapper := MockEndpointDataMapper{}

	t.Run("maps model to entity without body", func(t *testing.T) {
		model := MockEndpointModel{
			Uid:    "123",
			Method: "POST",
			Path:   "/api/test",
			Request: MockRequestModel{
				Headers: map[string][]string{"Content-Type": {"application/json"}},
			},
			Response: MockResponseModel{
				Status: 200,
				Body:   `{"result": "ok"}`,
			},
		}

		entity := mapper.toMockEndpoint(model)

		assert.Equal(t, "123", entity.Uid)
		assert.Equal(t, "POST", entity.Method)
		assert.Equal(t, "/api/test", entity.Path)
		assert.Equal(t, model.Request.Headers, entity.Request.Headers)
		assert.Nil(t, entity.Request.Body)
		assert.Equal(t, 200, entity.Response.Status)
		assert.Equal(t, `{"result": "ok"}`, entity.Response.Body)
	})

	t.Run("maps model to entity with request body", func(t *testing.T) {
		model := MockEndpointModel{
			Uid:    "456",
			Method: "PUT",
			Path:   "/api/update",
			Request: MockRequestModel{
				Headers: map[string][]string{"Content-Type": {"application/json"}},
				Body: &MockRequestBodyModel{
					Type:         "json",
					Content:      `{"id": 1}`,
					MatchesExact: true,
				},
			},
			Response: MockResponseModel{
				Status: 201,
				Body:   `{"updated": true}`,
			},
		}

		entity := mapper.toMockEndpoint(model)

		require.NotNil(t, entity.Request.Body)
		assert.Equal(t, "json", entity.Request.Body.Type)
		assert.Equal(t, `{"id": 1}`, entity.Request.Body.Content)
		assert.True(t, entity.Request.Body.MatchesExact)
	})

	t.Run("handles nil request headers and body", func(t *testing.T) {
		model := MockEndpointModel{
			Method: "GET",
			Path:   "/api/simple",
			Response: MockResponseModel{
				Status: 200,
				Body:   "ok",
			},
		}

		entity := mapper.toMockEndpoint(model)

		assert.Equal(t, "GET", entity.Method)
		assert.Equal(t, "/api/simple", entity.Path)
		assert.Nil(t, entity.Request.Headers)
		assert.Nil(t, entity.Request.Body)
	})
}

func TestMockEndpointDataMapper_toMockRequestModel(t *testing.T) {
	mapper := MockEndpointDataMapper{}

	t.Run("maps request without body", func(t *testing.T) {
		req := entity.MockRequest{
			Headers: map[string][]string{"Accept": {"application/json"}},
			Body:    nil,
		}

		model := mapper.toMockRequestModel(req)

		assert.Equal(t, req.Headers, model.Headers)
		assert.Nil(t, model.Body)
	})

	t.Run("maps request with body", func(t *testing.T) {
		req := entity.MockRequest{
			Headers: map[string][]string{"Content-Type": {"application/json"}},
			Body: &entity.MockRequestBody{
				Type:         "json",
				Content:      `{"filter": "active"}`,
				MatchesExact: false,
			},
		}

		model := mapper.toMockRequestModel(req)

		require.NotNil(t, model.Body)
		assert.Equal(t, "json", model.Body.Type)
		assert.Equal(t, `{"filter": "active"}`, model.Body.Content)
		assert.False(t, model.Body.MatchesExact)
	})
}

func TestMockEndpointDataMapper_toMockEndpointModel(t *testing.T) {
	mapper := MockEndpointDataMapper{}

	t.Run("maps entity to model without request body", func(t *testing.T) {
		ent := entity.MockEndpoint{
			Uid:    "789",
			Method: "DELETE",
			Path:   "/api/delete/1",
			Request: entity.MockRequest{
				Headers: map[string][]string{"Authorization": {"Bearer token"}},
				Body:    nil,
			},
			Response: entity.MockResponse{
				Status: 204,
				Headers: map[string][]string{"X-Deleted": {"true"}},
				Body:   "",
			},
		}

		model := mapper.toMockEndpointModel(ent)

		assert.Equal(t, "789", model.Uid)
		assert.Equal(t, "DELETE", model.Method)
		assert.Equal(t, "/api/delete/1", model.Path)
		assert.Equal(t, ent.Request.Headers, model.Request.Headers)
		assert.Nil(t, model.Request.Body)
		assert.Equal(t, 204, model.Response.Status)
		assert.Equal(t, ent.Response.Headers, model.Response.Headers)
		assert.Equal(t, "", model.Response.Body)
	})

	t.Run("maps entity to model with request body", func(t *testing.T) {
		ent := entity.MockEndpoint{
			Uid:    "999",
			Method: "PATCH",
			Path:   "/api/patch",
			Request: entity.MockRequest{
				Headers: map[string][]string{"Content-Type": {"application/json"}},
				Body: &entity.MockRequestBody{
					Type:         "form-urlencoded",
					Content:      "key=value",
					MatchesExact: true,
				},
			},
			Response: entity.MockResponse{
				Status: 200,
				Body:   "patched",
			},
		}

		model := mapper.toMockEndpointModel(ent)

		require.NotNil(t, model.Request.Body)
		assert.Equal(t, "form-urlencoded", model.Request.Body.Type)
		assert.Equal(t, "key=value", model.Request.Body.Content)
		assert.True(t, model.Request.Body.MatchesExact)
	})
}

func TestMockEndpointDataMapper_toMockEndpointModelList(t *testing.T) {
	mapper := MockEndpointDataMapper{}

	t.Run("maps list of entities", func(t *testing.T) {
		entities := []entity.MockEndpoint{
			{
				Uid:    "1",
				Method: "GET",
				Path:   "/api/1",
				Response: entity.MockResponse{Status: 200, Body: "one"},
			},
			{
				Uid:    "2",
				Method: "POST",
				Path:   "/api/2",
				Response: entity.MockResponse{Status: 201, Body: "two"},
			},
			{
				Uid:    "3",
				Method: "PUT",
				Path:   "/api/3",
				Response: entity.MockResponse{Status: 200, Body: "three"},
			},
		}

		models := mapper.toMockEndpointModelList(entities)

		require.Len(t, models, 3)
		assert.Equal(t, "1", models[0].Uid)
		assert.Equal(t, "GET", models[0].Method)
		assert.Equal(t, "2", models[1].Uid)
		assert.Equal(t, "POST", models[1].Method)
		assert.Equal(t, "3", models[2].Uid)
		assert.Equal(t, "PUT", models[2].Method)
	})

	t.Run("returns nil for empty list", func(t *testing.T) {
		models := mapper.toMockEndpointModelList([]entity.MockEndpoint{})
		assert.Nil(t, models)
	})
}