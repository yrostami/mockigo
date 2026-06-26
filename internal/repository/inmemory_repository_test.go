package repository

import (
	"mockigo/internal/entity"
	mkgoErr "mockigo/internal/error"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestInMemorySave(t *testing.T) {
	repo := &MockEndpointInMemoryRepository{}

	t.Run("successful save", func(t *testing.T) {
		mock := entity.MockEndpoint{Uid: "1", Method: "GET", Path: "/test"}
		err := repo.Save(&mock)
		assert.NoError(t, err)

		saved, err := repo.FindById("1")
		assert.NoError(t, err)
		assert.Equal(t, "1", saved.Uid)
		assert.NotZero(t, saved.CreatedAt)
		assert.NotZero(t, saved.ModifiedAt)
	})

	t.Run("duplicate UID", func(t *testing.T) {
		mock := entity.MockEndpoint{Uid: "2", Method: "POST", Path: "/dup"}
		err := repo.Save(&mock)
		assert.NoError(t, err)

		err = repo.Save(&mock)
		assert.Error(t, err)
		var dupErr mkgoErr.DuplicatedIdError
		assert.ErrorAs(t, err, &dupErr)
		assert.Equal(t, "2", dupErr.Id)
	})

	t.Run("blank UID", func(t *testing.T) {
		mock := entity.MockEndpoint{Uid: "", Method: "DELETE", Path: "/blank"}
		err := repo.Save(&mock)
		assert.NoError(t, err)
		assert.NotZero(t, mock.CreatedAt)
		assert.NotZero(t, mock.ModifiedAt)
		assert.NotZero(t, mock.Uid)
	})
}

func TestInMemoryUpdate(t *testing.T) {
	repo := &MockEndpointInMemoryRepository{}

	initial := entity.MockEndpoint{
		Uid:    "update1",
		Method: "PUT",
		Path:   "/original",
	}
	repo.Save(&initial)

	t.Run("successful update", func(t *testing.T) {
		updated := entity.MockEndpoint{
			Method: "PATCH",
			Path:   "/updated",
		}
		err := repo.Update("update1", updated)
		assert.NoError(t, err)

		saved, _ := repo.FindById("update1")
		assert.Equal(t, "PATCH", saved.Method)
		assert.Equal(t, "/updated", saved.Path)
		assert.Equal(t, initial.CreatedAt, saved.CreatedAt)
		assert.WithinDuration(t, time.Now(), saved.ModifiedAt, time.Second)
	})

	t.Run("updating non-existent id", func(t *testing.T) {
		err := repo.Update("nonexistent", entity.MockEndpoint{})
		assert.Error(t, err)
		var notFound mkgoErr.NotFoundError
		assert.ErrorAs(t, err, &notFound)
		assert.Equal(t, "nonexistent", notFound.ResourceId)
	})
}

func TestInMemoryFindById(t *testing.T) {
	repo := &MockEndpointInMemoryRepository{}
	repo.Save(&entity.MockEndpoint{Uid: "find1", Method: "GET", Path: "/find"})

	t.Run("existing id", func(t *testing.T) {
		mock, err := repo.FindById("find1")
		assert.NoError(t, err)
		assert.Equal(t, "find1", mock.Uid)
	})

	t.Run("non-existing id", func(t *testing.T) {
		_, err := repo.FindById("missing")
		assert.Error(t, err)
		var notFound mkgoErr.NotFoundError
		assert.ErrorAs(t, err, &notFound)
	})
}

func TestInMemoryFindAll(t *testing.T) {
	repo := &MockEndpointInMemoryRepository{}
	results, err := repo.FindAll(0, 10)
	assert.NoError(t, err)
	assert.Empty(t, results)

	for i := 1; i <= 20; i++ {
		repo.Save(&entity.MockEndpoint{
			Uid:    string(rune('A' + i - 1)),
			Method: "GET",
			Path:   "/endpoint",
		})
	}

	t.Run("first page of size 5", func(t *testing.T) {
		results, err := repo.FindAll(0, 5)
		assert.NoError(t, err)
		assert.Len(t, results, 5)
	})

	t.Run("second page of size 5", func(t *testing.T) {
		results, err := repo.FindAll(1, 5)
		assert.NoError(t, err)
		assert.Len(t, results, 5)
	})

	t.Run("page beyond length returns empty", func(t *testing.T) {
		results, err := repo.FindAll(100, 10)
		assert.NoError(t, err)
		assert.Empty(t, results)
	})

	t.Run("results sorted by CreatedAt descending", func(t *testing.T) {
		results, _ := repo.FindAll(0, 20)
		for i := 1; i < len(results); i++ {
			assert.True(t, results[i-1].CreatedAt.After(results[i].CreatedAt) ||
				results[i-1].CreatedAt.Equal(results[i].CreatedAt))
		}
	})
}

func TestInMemorySearchByPath(t *testing.T) {
	repo := &MockEndpointInMemoryRepository{}
	repo.Save(&entity.MockEndpoint{Uid: "s1", Path: "/api/v1/users"})
	repo.Save(&entity.MockEndpoint{Uid: "s2", Path: "/api/v1/products"})
	repo.Save(&entity.MockEndpoint{Uid: "s3", Path: "/api/v2/users"})

	t.Run("search by partial path", func(t *testing.T) {
		results, err := repo.SearchByPath("users", 0, 10)
		assert.NoError(t, err)
		assert.Len(t, results, 2)
	})

	t.Run("search with no matches", func(t *testing.T) {
		results, err := repo.SearchByPath("nonexistent", 0, 10)
		assert.NoError(t, err)
		assert.Empty(t, results)
	})

	t.Run("pagination", func(t *testing.T) {
		results, err := repo.SearchByPath("/api", 0, 2)
		assert.NoError(t, err)
		assert.Len(t, results, 2)
	})
}

func TestInMemorySearchByPathAndMethod(t *testing.T) {
	repo := &MockEndpointInMemoryRepository{}
	repo.Save(&entity.MockEndpoint{Uid: "sm1", Path: "/api/users", Method: "GET"})
	repo.Save(&entity.MockEndpoint{Uid: "sm2", Path: "/api/users", Method: "POST"})
	repo.Save(&entity.MockEndpoint{Uid: "sm3", Path: "/api/items", Method: "GET"})

	t.Run("filter by path and method", func(t *testing.T) {
		results, err := repo.SearchByPathAndMethod("users", "GET", 0, 10)
		assert.NoError(t, err)
		assert.Len(t, results, 1)
		assert.Equal(t, "sm1", results[0].Uid)
	})

	t.Run("no match", func(t *testing.T) {
		results, err := repo.SearchByPathAndMethod("items", "DELETE", 0, 10)
		assert.NoError(t, err)
		assert.Empty(t, results)
	})
}

func TestInMemoryFindAllByPathAndMethod(t *testing.T) {
	repo := &MockEndpointInMemoryRepository{}

	repo.Save(&entity.MockEndpoint{Uid: "fpm1", Path: "/api/users", Method: "GET"})
	repo.Save(&entity.MockEndpoint{Uid: "fpm2", Path: "/api/users", Method: "POST"})
	repo.Save(&entity.MockEndpoint{Uid: "fpm3", Path: "/api/items", Method: "GET"})
	repo.Save(&entity.MockEndpoint{Uid: "fpm4", Path: "/api/users", Method: "GET"})

	t.Run("match path and method - multiple results", func(t *testing.T) {
		results, err := repo.FindAllByPathAndMethod("/api/users", "GET")
		assert.NoError(t, err)
		assert.Len(t, results, 2)

		uids := make(map[string]bool)
		for _, r := range results {
			uids[r.Uid] = true
		}
		assert.True(t, uids["fpm1"])
		assert.True(t, uids["fpm4"])
	})

	t.Run("no match", func(t *testing.T) {
		results, err := repo.FindAllByPathAndMethod("/api/unknown", "DELETE")
		assert.NoError(t, err)
		assert.Empty(t, results)
	})

	t.Run("match only path but different method", func(t *testing.T) {
		results, err := repo.FindAllByPathAndMethod("/api/users", "POST")
		assert.NoError(t, err)
		assert.Len(t, results, 1)
		assert.Equal(t, "fpm2", results[0].Uid)
	})

	t.Run("single match returns one result", func(t *testing.T) {
		results, err := repo.FindAllByPathAndMethod("/api/items", "GET")
		assert.NoError(t, err)
		assert.Len(t, results, 1)
		assert.Equal(t, "fpm3", results[0].Uid)
	})

	t.Run("empty store returns empty", func(t *testing.T) {
		emptyRepo := &MockEndpointInMemoryRepository{}
		results, err := emptyRepo.FindAllByPathAndMethod("/any", "ANY")
		assert.NoError(t, err)
		assert.Empty(t, results)
	})
}

func TestInMemoryDeleteById(t *testing.T) {
	repo := &MockEndpointInMemoryRepository{}
	repo.Save(&entity.MockEndpoint{Uid: "del1", Path: "/delete"})

	t.Run("successful delete", func(t *testing.T) {
		deleted, err := repo.DeleteById("del1")
		assert.NoError(t, err)
		assert.Equal(t, "del1", deleted.Uid)

		_, err = repo.FindById("del1")
		assert.Error(t, err)
	})

	t.Run("delete non-existent", func(t *testing.T) {
		_, err := repo.DeleteById("nonexistent")
		assert.Error(t, err)
		var notFound mkgoErr.NotFoundError
		assert.ErrorAs(t, err, &notFound)
	})
}
