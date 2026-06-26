// Package repository provides an in-memory implementation of the MockEndpointRepository interface
// using Go's sync.Map for concurrent-safe storage.
package repository

import (
	"mockigo/internal/entity"
	mkgoErr "mockigo/internal/error"
	"mockigo/internal/util"
	"sort"
	"strings"
	"sync"
	"time"
)

// MockEndpointInMemoryRepository implements MockEndpointRepository using an in-memory sync.Map.
// This is useful for testing and development purposes where persistence is not required.
type MockEndpointInMemoryRepository struct {
	store sync.Map
}

// Close is a no-op for the in-memory repository.
func (repo *MockEndpointInMemoryRepository) Close() error { return nil }

// Save stores a mock endpoint in memory.
// Generates a UID if blank, retrying on collision.
func (repo *MockEndpointInMemoryRepository) Save(mock *entity.MockEndpoint) error {
	if util.IsBlank(mock.Uid) {
		for {
			mock.Uid = util.GenerateID()
			if !repo.exists(mock.Uid) {
				break
			}
		}
	} else if repo.exists(mock.Uid) {
		return mkgoErr.DuplicatedIdError{Id: mock.Uid}
	}
	mock.CreatedAt = time.Now()
	mock.ModifiedAt = mock.CreatedAt
	repo.store.Store(mock.Uid, *mock)
	return nil
}

// Update replaces an existing in-memory mock endpoint by id.
// Preserves the original CreatedAt and sets ModifiedAt to now.
// Returns NotFoundError if the id does not exist.
func (repo *MockEndpointInMemoryRepository) Update(id string, newMock entity.MockEndpoint) error {
	oldMock, exists := repo.store.Load(id)
	if !exists {
		return mkgoErr.NotFoundError{ResourceId: id}
	}

	newMock.CreatedAt = (oldMock.(entity.MockEndpoint)).CreatedAt
	newMock.ModifiedAt = time.Now()
	repo.store.Swap(id, newMock)
	return nil
}

// FindById retrieves a mock endpoint by its UID from memory.
// Returns NotFoundError if the id does not exist.
func (repo *MockEndpointInMemoryRepository) FindById(id string) (entity.MockEndpoint, error) {
	value, ok := repo.store.Load(id)
	if !ok {
		return entity.MockEndpoint{}, mkgoErr.NotFoundError{ResourceId: id}
	}

	return value.(entity.MockEndpoint), nil
}

// FindAll returns all mock endpoints, with pagination.
func (repo *MockEndpointInMemoryRepository) FindAll(page, size int32) ([]entity.MockEndpoint, error) {
	criteria := func(endpoint entity.MockEndpoint) bool { return true }
	return repo.search(criteria, page, size), nil
}

// FindAllByPathAndMethod retrieves all mock endpoints matching the given exact path and HTTP method (unpaginated).
func (repo *MockEndpointInMemoryRepository) FindAllByPathAndMethod(path string, method string) ([]entity.MockEndpoint, error) {
	var results []entity.MockEndpoint

	searchFunc := func(key any, value any) bool {
		endpoint := value.(entity.MockEndpoint)
		if endpoint.Path == path && endpoint.Method == method {
			results = append(results, endpoint)
		}
		return true
	}
	repo.store.Range(searchFunc)

	return results, nil
}

// SearchByPathAndMethod filters endpoints by path substring and exact method match, with pagination.
func (repo *MockEndpointInMemoryRepository) SearchByPathAndMethod(path string, method string, page, size int32) ([]entity.MockEndpoint, error) {
	criteria := func(endpoint entity.MockEndpoint) bool {
		return strings.Contains(endpoint.Path, path) && endpoint.Method == method
	}
	return repo.search(criteria, page, size), nil
}

// SearchByPath filters endpoints by path substring match, with pagination.
func (repo *MockEndpointInMemoryRepository) SearchByPath(path string, page, size int32) ([]entity.MockEndpoint, error) {
	criteria := func(endpoint entity.MockEndpoint) bool {
		return strings.Contains(endpoint.Path, path)
	}
	return repo.search(criteria, page, size), nil
}

// SearchByMethod filters endpoints by HTTP method, with pagination.
func (repo *MockEndpointInMemoryRepository) SearchByMethod(method string, page, size int32) ([]entity.MockEndpoint, error) {
	criteria := func(endpoint entity.MockEndpoint) bool {
		return endpoint.Method == method
	}
	return repo.search(criteria, page, size), nil
}

// search performs an in-memory filtered search with pagination and sorting by CreatedAt descending.
func (repo *MockEndpointInMemoryRepository) search(criteria func(value entity.MockEndpoint) bool, page, size int32) []entity.MockEndpoint {
	var results []entity.MockEndpoint

	searchFunc := func(key any, value any) bool {
		endpoint := value.(entity.MockEndpoint)
		if criteria(endpoint) {
			results = append(results, endpoint)
		}
		return true
	}
	repo.store.Range(searchFunc)

	sort.Slice(results, func(i, j int) bool {
		return results[i].CreatedAt.After(results[j].CreatedAt)
	})

	return getPage(results, page, size)
}

// exists checks whether a given UID already exists in the store.
func (repo *MockEndpointInMemoryRepository) exists(id string) bool {
	_, ok := repo.store.Load(id)
	return ok
}

// DeleteById removes a mock endpoint from memory by its UID and returns the deleted entity.
// Returns NotFoundError if the id does not exist.
func (repo *MockEndpointInMemoryRepository) DeleteById(id string) (entity.MockEndpoint, error) {
	value, ok := repo.store.LoadAndDelete(id)
	if !ok {
		return entity.MockEndpoint{}, mkgoErr.NotFoundError{ResourceId: id}
	}

	return value.(entity.MockEndpoint), nil
}

// getPage extracts a slice subset for the requested page and size.
func getPage(all []entity.MockEndpoint, page, size int32) []entity.MockEndpoint {
	n := len(all)
	if n == 0 {
		return nil
	}

	start := int(page * size)
	if start >= n {
		return []entity.MockEndpoint{}
	}

	end := start + int(size)
	if end > n {
		end = n
	}

	pageContent := make([]entity.MockEndpoint, 0, end-start)
	for _, mock := range all[start:end] {
		pageContent = append(pageContent, mock)
	}
	return pageContent
}
