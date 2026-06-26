// Package repository provides MongoDB-based implementation of the MockEndpointRepository interface.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"mockigo/internal/entity"
	mkgoErr "mockigo/internal/error"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MockEndpointMongoRepository implements MockEndpointRepository using MongoDB as the storage backend.
type MockEndpointMongoRepository struct {
	collection *mongo.Collection
}

// NewMockEndpointMongoRepository creates a new MongoDB-backed repository.
func NewMockEndpointMongoRepository(collection *mongo.Collection) *MockEndpointMongoRepository {
	return &MockEndpointMongoRepository{collection: collection}
}

// Save inserts a new mock endpoint document into MongoDB.
// It checks for duplicate UID before inserting.
func (repo *MockEndpointMongoRepository) Save(mock *entity.MockEndpoint) error {

	// Check if document already exists with the same Uid
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	count, err := repo.collection.CountDocuments(ctx, bson.M{"uid": mock.Uid})
	if err != nil {
		return fmt.Errorf("failed to check for existing document: %w", err)
	}
	if count > 0 {
		return mkgoErr.DuplicatedIdError{Id: mock.Uid}
	}

	mock.CreatedAt = time.Now()
	mock.ModifiedAt = time.Now()

	_, err = repo.collection.InsertOne(ctx, mock)
	if err != nil {
		// Handle MongoDB duplicate key error (code 11000)
		var writeErr mongo.WriteException
		if errors.As(err, &writeErr) {
			for _, we := range writeErr.WriteErrors {
				if we.Code == 11000 {
					return mkgoErr.DuplicatedIdError{Id: mock.Uid}
				}
			}
		}
		return fmt.Errorf("failed to insert mock endpoint: %w", err)
	}
	return nil
}

// Update modifies an existing document by its UID.
// Preserves the original CreatedAt timestamp and sets ModifiedAt to now.
func (repo *MockEndpointMongoRepository) Update(id string, newMock entity.MockEndpoint) error {
	oldMock, err := repo.FindById(id)
	if err != nil {
		return err
	}

	newMock.Uid = id
	newMock.CreatedAt = oldMock.CreatedAt
	newMock.ModifiedAt = time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"uid": id}
	result, err := repo.collection.ReplaceOne(ctx, filter, newMock)
	if err != nil {
		return fmt.Errorf("failed to update mock endpoint: %w", err)
	}
	if result.ModifiedCount == 0 {
		return mkgoErr.NotFoundError{ResourceId: id}
	}
	return nil
}

// SearchByPathAndMethod queries documents by path (regex) and exact HTTP method match, with pagination.
func (repo *MockEndpointMongoRepository) SearchByPathAndMethod(path string, method string, page, size int32) ([]entity.MockEndpoint, error) {
	filter := bson.M{
		"method": method,
		"path":   bson.M{"$regex": path},
	}
	return repo.search(filter, page, size)
}

// FindAllByPathAndMethod retrieves all mock endpoints by the given exact path and HTTP method (unpaginated).
func (repo *MockEndpointMongoRepository) FindAllByPathAndMethod(path string, method string) ([]entity.MockEndpoint, error) {
	filter := bson.M{"method": method, "path": path}
	return repo.searchUnpaginated(filter)
}

// SearchByPath queries documents by path substring match (regex), with pagination.
func (repo *MockEndpointMongoRepository) SearchByPath(path string, page, size int32) ([]entity.MockEndpoint, error) {
	filter := bson.M{"path": bson.M{"$regex": path}}
	return repo.search(filter, page, size)
}

// SearchByMethod queries documents by HTTP method, with pagination.
func (repo *MockEndpointMongoRepository) SearchByMethod(method string, page, size int32) ([]entity.MockEndpoint, error) {
	filter := bson.M{"method": method}
	return repo.search(filter, page, size)
}

// FindById retrieves a single document by its UID.
// Returns NotFoundError if no document matches.
func (repo *MockEndpointMongoRepository) FindById(id string) (entity.MockEndpoint, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var mock entity.MockEndpoint
	err := repo.collection.FindOne(ctx, bson.M{"uid": id}).Decode(&mock)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return entity.MockEndpoint{}, mkgoErr.NotFoundError{ResourceId: id}
		}
		return entity.MockEndpoint{}, fmt.Errorf("failed to find mock endpoint: %w", err)
	}
	return mock, nil
}

// FindAll returns all documents with pagination, ordered by createdAt descending.
func (repo *MockEndpointMongoRepository) FindAll(page, size int32) ([]entity.MockEndpoint, error) {
	filter := bson.M{}
	return repo.search(filter, page, size)
}

// Close disconnects the underlying MongoDB client.
func (repo *MockEndpointMongoRepository) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return repo.collection.Database().Client().Disconnect(ctx)
}

// DeleteById removes a document by its UID and returns the deleted entity.
// Returns NotFoundError if the id does not exist.
func (repo *MockEndpointMongoRepository) DeleteById(id string) (entity.MockEndpoint, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var mock entity.MockEndpoint
	err := repo.collection.FindOneAndDelete(ctx, bson.M{"uid": id}).Decode(&mock)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return entity.MockEndpoint{}, mkgoErr.NotFoundError{ResourceId: id}
		}
		return entity.MockEndpoint{}, fmt.Errorf("failed to delete mock endpoint: %w", err)
	}

	return mock, nil
}

// search performs a paginated MongoDB query with sorting by createdAt descending.
func (repo *MockEndpointMongoRepository) search(filter bson.M, page, size int32) ([]entity.MockEndpoint, error) {
	skip := int64(page) * int64(size)
	limit := int64(size)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := repo.collection.Find(ctx, filter, &options.FindOptions{
		Skip:  &skip,
		Limit: &limit,
		Sort:  bson.D{{Key: "createdAt", Value: -1}},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query mock endpoints: %w", err)
	}
	defer cursor.Close(ctx)

	var results []entity.MockEndpoint
	if err := cursor.All(ctx, &results); err != nil {
		return nil, fmt.Errorf("failed to decode mock endpoints: %w", err)
	}
	return results, nil
}

// searchUnpaginated performs a MongoDB query without pagination, sorted by createdAt descending.
func (repo *MockEndpointMongoRepository) searchUnpaginated(filter bson.M) ([]entity.MockEndpoint, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := repo.collection.Find(ctx, filter, &options.FindOptions{
		Sort: bson.D{{Key: "createdAt", Value: -1}},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query mock endpoints: %w", err)
	}
	defer cursor.Close(ctx)

	var results []entity.MockEndpoint
	if err := cursor.All(ctx, &results); err != nil {
		return nil, fmt.Errorf("failed to decode mock endpoints: %w", err)
	}
	return results, nil
}
