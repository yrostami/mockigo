// Package repository defines the data access layer interfaces and implementations
// for storing and retrieving mock endpoint configurations.
package repository

import (
	"mockigo/internal/entity"
)

// MockEndpointRepository defines the contract for mock endpoint persistence operations.
type MockEndpointRepository interface {
	// Save persists a new mock endpoint.
	// Returns an error if a mock endpoint with the same UID already exists.
	Save(mock *entity.MockEndpoint) error

	// Update modifies an existing mock endpoint identified by its id.
	// Uses the provided newMock data, preserving the original CreatedAt timestamp.
	Update(id string, newMock entity.MockEndpoint) error

	// SearchByPathAndMethod searches for mock endpoints matching the given path (substring)
	// and HTTP method, with pagination support (page, size).
	SearchByPathAndMethod(path string, method string, page, size int32) ([]entity.MockEndpoint, error)

	// SearchByPath searches for mock endpoints whose path contains the given substring,
	// with pagination support.
	SearchByPath(path string, page, size int32) ([]entity.MockEndpoint, error)

	// SearchByMethod searches for mock endpointswith the given HTTP method,
	// with pagination support.
	SearchByMethod(method string, page, size int32) ([]entity.MockEndpoint, error)

	// FindById retrieves a single mock endpoint by its UID.
	// Returns NotFoundError if the id does not exist.
	FindById(id string) (entity.MockEndpoint, error)

	// FindAll returns all mock endpoints by the given URL path and method with pagination, ordered by creation date descending.
	FindAllByPathAndMethod(path string, method string) ([]entity.MockEndpoint, error)

	// FindAll returns all mock endpoints with pagination, ordered by creation date descending.
	FindAll(page, size int32) ([]entity.MockEndpoint, error)

	// DeleteById removes a mock endpoint by its UID and returns the deleted entity.
	// Returns NotFoundError if the id does not exist.
	DeleteById(id string) (entity.MockEndpoint, error)

	// Close releases any underlying resources (e.g. database connections).
	Close() error
}
