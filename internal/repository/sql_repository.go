// Package repository provides SQL-based implementation of the MockEndpointRepository interface
// using a relational database (SQLite/PostgreSQL-compatible schema).
package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"mockigo/internal/entity"
	mkgoErr "mockigo/internal/error"
	"mockigo/internal/util"
)

// MockEndpointSQLRepository implements MockEndpointRepository using a SQL database.
type MockEndpointSQLRepository struct {
	db *sql.DB
}

// NewMockEndpointSQLRepository creates a new SQL-backed repository and initializes the schema.
func NewMockEndpointSQLRepository(db *sql.DB) (*MockEndpointSQLRepository, error) {
	repo := &MockEndpointSQLRepository{db: db}
	if err := repo.InitSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}
	return repo, nil
}

// InitSchema creates the mock_endpoints table if it does not already exist.
func (repo *MockEndpointSQLRepository) InitSchema() error {
	query := `CREATE TABLE IF NOT EXISTS mock_endpoints (
		uid TEXT PRIMARY KEY,
		method TEXT NOT NULL,
		path TEXT NOT NULL,
		request TEXT,
		response TEXT,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		modified_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);`
	_, err := repo.db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create mock_endpoints table: %w", err)
	}
	return nil
}

// Close closes the underlying database connection.
func (repo *MockEndpointSQLRepository) Close() error {
	return repo.db.Close()
}

// Save inserts a new mock endpoint row into the database.
// Returns DuplicatedIdError if the UID is blank or already exists.
func (repo *MockEndpointSQLRepository) Save(mock *entity.MockEndpoint) error {
	if util.IsBlank(mock.Uid) || repo.exists(mock.Uid) {
		return mkgoErr.DuplicatedIdError{Id: mock.Uid}
	}

	mock.CreatedAt = time.Now()
	mock.ModifiedAt = time.Now()

	query := `INSERT INTO mock_endpoints (
		uid, method, path, request, reponse, created_at, modified_at
	) VALUES (?, ?, ?, ?, ?, ?, ?)`

	reqJSON, err := json.Marshal(mock.Request)
	if err != nil {
		return fmt.Errorf("failed to marshal request headers: %w", err)
	}
	respJSON, err := json.Marshal(mock.Response)
	if err != nil {
		return fmt.Errorf("failed to marshal response headers: %w", err)
	}

	_, err = repo.db.Exec(query,
		mock.Uid,
		mock.Method,
		mock.Path,
		reqJSON,
		respJSON,
		mock.CreatedAt,
		mock.ModifiedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert mock endpoint: %w", err)
	}
	return nil
}

// Update modifies an existing database row by UID using a transactional
// delete-then-insert pattern. Preserves the original CreatedAt.
func (repo *MockEndpointSQLRepository) Update(id string, newMock entity.MockEndpoint) error {
	tx, err := repo.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Find the existing mock to get CreatedAt and ensure it exists
	oldMock, err := repo.FindById(id)
	if err != nil {
		return err
	}

	// Delete the old row within the transaction
	deleteQuery := `DELETE FROM mock_endpoints WHERE uid = ?`
	result, err := tx.Exec(deleteQuery, id)
	if err != nil {
		return fmt.Errorf("failed to delete old mock endpoint: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return mkgoErr.NotFoundError{ResourceId: id}
	}

	// Prepare the new mock with preserved CreatedAt and updated ModifiedAt
	newMock.Uid = id
	newMock.CreatedAt = oldMock.CreatedAt
	newMock.ModifiedAt = time.Now()

	// Insert the new row (same logic as Save but using transaction)
	insertQuery := `INSERT INTO mock_endpoints (
		uid, method, path, request, response, created_at, modified_at
	) VALUES (?, ?, ?, ?, ?, ?, ?)`

	reqJSON, err := json.Marshal(newMock.Request)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}
	respJSON, err := json.Marshal(newMock.Response)
	if err != nil {
		return fmt.Errorf("failed to marshal response: %w", err)
	}

	_, err = tx.Exec(insertQuery,
		newMock.Uid,
		newMock.Method,
		newMock.Path,
		reqJSON,
		respJSON,
		newMock.CreatedAt,
		newMock.ModifiedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert updated mock endpoint: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// SearchByPathAndMethod queries rows by path (LIKE) and exact HTTP method, with pagination.
func (repo *MockEndpointSQLRepository) SearchByPathAndMethod(path string, method string, page, size int32) ([]entity.MockEndpoint, error) {
	query := `SELECT * FROM mock_endpoints WHERE path LIKE ? AND method = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`
	return repo.search(query, "%"+path+"%", method, page, size)
}

// FindAllByPathAndMethod retrieves all mock endpoints by the given exact path and HTTP method (unpaginated).
func (repo *MockEndpointSQLRepository) FindAllByPathAndMethod(path string, method string) ([]entity.MockEndpoint, error) {
	query := `SELECT * FROM mock_endpoints WHERE path LIKE ? AND method = ? ORDER BY created_at DESC`
	return repo.search(query, path, method)
}

// SearchByPath queries rows by path substring (LIKE), with pagination.
func (repo *MockEndpointSQLRepository) SearchByPath(path string, page, size int32) ([]entity.MockEndpoint, error) {
	query := `SELECT * FROM mock_endpoints WHERE path LIKE ? ORDER BY created_at DESC LIMIT ? OFFSET ?`
	return repo.search(query, "%"+path+"%", page, size)
}

// SearchByMethod queries rows by path HTTP method, with pagination.
func (repo *MockEndpointSQLRepository) SearchByMethod(method string, page, size int32) ([]entity.MockEndpoint, error) {
	query := `SELECT * FROM mock_endpoints WHERE method = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`
	return repo.search(query, method, page, size)
}

// FindById retrieves a single row by its UID.
// Returns NotFoundError if no row matches.
func (repo *MockEndpointSQLRepository) FindById(id string) (entity.MockEndpoint, error) {
	query := `SELECT * FROM mock_endpoints WHERE uid = ?`
	rows, err := repo.db.Query(query, id)
	if err != nil {
		return entity.MockEndpoint{}, fmt.Errorf("failed to query mock endpoint: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		return entity.MockEndpoint{}, mkgoErr.NotFoundError{ResourceId: id}
	}

	mock, err := scanMockEndpoint(rows)
	if err != nil {
		return entity.MockEndpoint{}, fmt.Errorf("failed to scan mock endpoint: %w", err)
	}
	return mock, nil
}

// FindAll returns all rows with pagination, ordered by created_at descending.
func (repo *MockEndpointSQLRepository) FindAll(page, size int32) ([]entity.MockEndpoint, error) {
	query := `SELECT * FROM mock_endpoints ORDER BY created_at DESC LIMIT ? OFFSET ?`
	return repo.search(query, page, size)
}

// DeleteById removes a row by its UID and returns the deleted entity.
// Returns NotFoundError if the id does not exist.
func (repo *MockEndpointSQLRepository) DeleteById(id string) (entity.MockEndpoint, error) {
	mock, err := repo.FindById(id)
	if err != nil {
		return entity.MockEndpoint{}, err
	}

	query := `DELETE FROM mock_endpoints WHERE uid = ?`
	_, err = repo.db.Exec(query, id)
	if err != nil {
		return entity.MockEndpoint{}, fmt.Errorf("failed to delete mock endpoint: %w", err)
	}
	return mock, nil
}

// exists checks whether a row with the given UID exists in the database.
func (repo *MockEndpointSQLRepository) exists(id string) bool {
	query := `SELECT COUNT(*) FROM mock_endpoints WHERE uid = ?`
	var count int
	err := repo.db.QueryRow(query, id).Scan(&count)
	return err == nil && count > 0
}

// search performs a paginated SQL query with the given query and arguments.
func (repo *MockEndpointSQLRepository) search(query string, args ...interface{}) ([]entity.MockEndpoint, error) {
	rows, err := repo.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query mock endpoints: %w", err)
	}
	defer rows.Close()

	var results []entity.MockEndpoint
	for rows.Next() {
		mock, err := scanMockEndpoint(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan mock endpoint: %w", err)
		}
		results = append(results, mock)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}
	return results, nil
}

// scanMockEndpoint scans a database row into an entity.MockEndpoint struct.
// It handles JSON unmarshaling for headers and nullable fields for request body.
func scanMockEndpoint(rows *sql.Rows) (entity.MockEndpoint, error) {
	var mock entity.MockEndpoint
	var reqJSON, respJSON []byte

	err := rows.Scan(
		&mock.Uid,
		&mock.Method,
		&mock.Path,
		&reqJSON,
		&respJSON,
		&mock.CreatedAt,
		&mock.ModifiedAt,
	)
	if err != nil {
		return entity.MockEndpoint{}, err
	}

	// Parse request
	if len(reqJSON) > 0 {
		if err := json.Unmarshal(reqJSON, &mock.Request); err != nil {
			return entity.MockEndpoint{}, fmt.Errorf("failed to unmarshal request: %w", err)
		}
	}
	// Parse response
	if len(respJSON) > 0 {
		if err := json.Unmarshal(respJSON, &mock.Response); err != nil {
			return entity.MockEndpoint{}, fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}

	return mock, nil
}
