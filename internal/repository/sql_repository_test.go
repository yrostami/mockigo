package repository

import (
	"database/sql/driver"
	"encoding/json"
	"mockigo/internal/entity"
	mkgoErr "mockigo/internal/error"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func setupSQLMock(t *testing.T) (*MockEndpointSQLRepository, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS mock_endpoints").WillReturnResult(sqlmock.NewResult(0, 0))

	repo, err := NewMockEndpointSQLRepository(db)
	assert.NoError(t, err)
	return repo, mock
}

func TestSQLSave(t *testing.T) {
	repo, mock := setupSQLMock(t)

	t.Run("successful save", func(t *testing.T) {
		mock.ExpectQuery("SELECT COUNT(.+) FROM mock_endpoints WHERE uid = ?").
			WithArgs("save1").
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

		mock.ExpectExec("INSERT INTO mock_endpoints").
			WithArgs("save1", "GET", "/test", sqlmock.AnyArg(), sqlmock.AnyArg(),
				sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(1, 1))

		mockEnt := &entity.MockEndpoint{
			Uid:    "save1",
			Method: "GET",
			Path:   "/test",
			Response: entity.MockResponse{
				Status: 200,
				Body:   "ok",
			},
		}
		err := repo.Save(mockEnt)
		assert.NoError(t, err)
		assert.Nil(t, mock.ExpectationsWereMet())
	})

	t.Run("duplicate UID", func(t *testing.T) {
		mock.ExpectQuery("SELECT COUNT(.+) FROM mock_endpoints WHERE uid = ?").
			WithArgs("dup1").
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

		mockEnt := &entity.MockEndpoint{Uid: "dup1", Method: "POST"}
		err := repo.Save(mockEnt)
		assert.Error(t, err)
		var dupErr mkgoErr.DuplicatedIdError
		assert.ErrorAs(t, err, &dupErr)
		assert.Nil(t, mock.ExpectationsWereMet())
	})

	t.Run("blank UID", func(t *testing.T) {
		mockEnt := &entity.MockEndpoint{Uid: "", Method: "DELETE"}
		err := repo.Save(mockEnt)
		assert.Error(t, err)
		var dupErr mkgoErr.DuplicatedIdError
		assert.ErrorAs(t, err, &dupErr)
		assert.Nil(t, mock.ExpectationsWereMet())
	})
}

func rowValues(ep entity.MockEndpoint) []driver.Value {
	reqBytes, _ := json.Marshal(ep.Request)
	respBytes, _ := json.Marshal(ep.Response)
	return []driver.Value{ep.Uid, ep.Method, ep.Path, reqBytes, respBytes, ep.CreatedAt, ep.ModifiedAt}
}

func rowsFromEndpoint(ep entity.MockEndpoint) *sqlmock.Rows {
	vals := rowValues(ep)
	return sqlmock.NewRows([]string{"uid", "method", "path", "request", "response", "created_at", "modified_at"}).
		AddRow(vals...)
}

var testEndpoint = entity.MockEndpoint{
	Uid:    "test1",
	Method: "GET",
	Path:   "/api/test",
	Request: entity.MockRequest{
		Headers: map[string][]string{"Content-Type": {"application/json"}},
	},
	Response: entity.MockResponse{
		Status: 200,
		Body:   `{"status":"ok"}`,
	},
	CreatedAt:  time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
	ModifiedAt: time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC),
}

// --- FindById ---

func TestSQLFindById(t *testing.T) {
	t.Run("found", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		mock.ExpectQuery("SELECT .+ FROM mock_endpoints WHERE uid = ?").
			WithArgs("test1").
			WillReturnRows(rowsFromEndpoint(testEndpoint))

		result, err := repo.FindById("test1")
		assert.NoError(t, err)
		assert.Equal(t, testEndpoint.Uid, result.Uid)
		assert.Equal(t, testEndpoint.Method, result.Method)
		assert.Equal(t, testEndpoint.Path, result.Path)
		assert.Nil(t, mock.ExpectationsWereMet())
	})

	t.Run("not found", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		mock.ExpectQuery("SELECT .+ FROM mock_endpoints WHERE uid = ?").
			WithArgs("nonexistent").
			WillReturnRows(sqlmock.NewRows([]string{"uid", "method", "path", "request", "response", "created_at", "modified_at"}))

		_, err := repo.FindById("nonexistent")
		assert.Error(t, err)
		var notFoundErr mkgoErr.NotFoundError
		assert.ErrorAs(t, err, &notFoundErr)
		assert.Equal(t, "nonexistent", notFoundErr.ResourceId)
		assert.Nil(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		mock.ExpectQuery("SELECT .+ FROM mock_endpoints WHERE uid = ?").
			WithArgs("error").
			WillReturnError(driver.ErrBadConn)

		_, err := repo.FindById("error")
		assert.Error(t, err)
		assert.Nil(t, mock.ExpectationsWereMet())
	})
}

func TestSQLFindAll(t *testing.T) {
	t.Run("returns results", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		ep2 := testEndpoint
		ep2.Uid = "test2"

		mock.ExpectQuery("SELECT .+ FROM mock_endpoints ORDER BY created_at DESC LIMIT .+ OFFSET .+").
			WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnRows(
				sqlmock.NewRows([]string{"uid", "method", "path", "request", "response", "created_at", "modified_at"}).
					AddRow(rowValues(testEndpoint)...).
					AddRow(rowValues(ep2)...),
			)

		results, err := repo.FindAll(1, 10)
		assert.NoError(t, err)
		assert.Len(t, results, 2)
		assert.Nil(t, mock.ExpectationsWereMet())
	})

	t.Run("empty result", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		mock.ExpectQuery("SELECT .+ FROM mock_endpoints ORDER BY created_at DESC LIMIT .+ OFFSET .+").
			WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnRows(sqlmock.NewRows([]string{"uid", "method", "path", "request", "response", "created_at", "modified_at"}))

		results, err := repo.FindAll(1, 10)
		assert.NoError(t, err)
		assert.Empty(t, results)
		assert.Nil(t, mock.ExpectationsWereMet())
	})
}

func TestSQLDeleteById(t *testing.T) {
	t.Run("successful delete", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		// FindById call inside DeleteById
		mock.ExpectQuery("SELECT .+ FROM mock_endpoints WHERE uid = ?").
			WithArgs("test1").
			WillReturnRows(rowsFromEndpoint(testEndpoint))

		mock.ExpectExec("DELETE FROM mock_endpoints WHERE uid = ?").
			WithArgs("test1").
			WillReturnResult(sqlmock.NewResult(1, 1))

		deleted, err := repo.DeleteById("test1")
		assert.NoError(t, err)
		assert.Equal(t, testEndpoint.Uid, deleted.Uid)
		assert.Nil(t, mock.ExpectationsWereMet())
	})

	t.Run("not found", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		mock.ExpectQuery("SELECT .+ FROM mock_endpoints WHERE uid = ?").
			WithArgs("nonexistent").
			WillReturnRows(sqlmock.NewRows([]string{"uid", "method", "path", "request", "response", "created_at", "modified_at"}))

		_, err := repo.DeleteById("nonexistent")
		assert.Error(t, err)
		var notFoundErr mkgoErr.NotFoundError
		assert.ErrorAs(t, err, &notFoundErr)
		assert.Nil(t, mock.ExpectationsWereMet())
	})
}

func TestSQLUpdate(t *testing.T) {
	t.Run("successful update", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		updatedMock := entity.MockEndpoint{
			Method: "POST",
			Path:   "/api/updated",
			Response: entity.MockResponse{
				Status: 201,
				Body:   "updated",
			},
		}

		// Begin transaction FIRST, then FindById inside transaction
		mock.ExpectBegin()
		mock.ExpectQuery("SELECT .+ FROM mock_endpoints WHERE uid = ?").
			WithArgs("test1").
			WillReturnRows(rowsFromEndpoint(testEndpoint))
		mock.ExpectExec("DELETE FROM mock_endpoints WHERE uid = ?").
			WithArgs("test1").
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectExec("INSERT INTO mock_endpoints").
			WithArgs("test1", "POST", "/api/updated", sqlmock.AnyArg(), sqlmock.AnyArg(),
				testEndpoint.CreatedAt, sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		err := repo.Update("test1", updatedMock)
		assert.NoError(t, err)
		assert.Nil(t, mock.ExpectationsWereMet())
	})

	t.Run("id not found", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		mock.ExpectBegin()
		mock.ExpectQuery("SELECT .+ FROM mock_endpoints WHERE uid = ?").
			WithArgs("nonexistent").
			WillReturnRows(sqlmock.NewRows([]string{"uid", "method", "path", "request", "response", "created_at", "modified_at"}))

		err := repo.Update("nonexistent", entity.MockEndpoint{})
		assert.Error(t, err)
		var notFoundErr mkgoErr.NotFoundError
		assert.ErrorAs(t, err, &notFoundErr)
		assert.Nil(t, mock.ExpectationsWereMet())
	})

	t.Run("delete fails within transaction", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		mock.ExpectBegin()
		mock.ExpectQuery("SELECT .+ FROM mock_endpoints WHERE uid = ?").
			WithArgs("test1").
			WillReturnRows(rowsFromEndpoint(testEndpoint))
		mock.ExpectExec("DELETE FROM mock_endpoints WHERE uid = ?").
			WithArgs("test1").
			WillReturnError(driver.ErrBadConn)

		err := repo.Update("test1", entity.MockEndpoint{})
		assert.Error(t, err)
		assert.Nil(t, mock.ExpectationsWereMet())
	})

	t.Run("new row with request/response headers", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		reqHeaders := map[string][]string{"Accept": {"*/*"}}
		respHeaders := map[string][]string{"Content-Type": {"text/plain"}}

		updatedMock := entity.MockEndpoint{
			Method: "PUT",
			Path:   "/api/with-headers",
			Request: entity.MockRequest{
				Headers: reqHeaders,
			},
			Response: entity.MockResponse{
				Status:  204,
				Headers: respHeaders,
				Body:    "",
			},
		}

		mock.ExpectBegin()
		mock.ExpectQuery("SELECT .+ FROM mock_endpoints WHERE uid = ?").
			WithArgs("test1").
			WillReturnRows(rowsFromEndpoint(testEndpoint))
		mock.ExpectExec("DELETE FROM mock_endpoints WHERE uid = ?").
			WithArgs("test1").
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectExec("INSERT INTO mock_endpoints").
			WithArgs("test1", "PUT", "/api/with-headers", sqlmock.AnyArg(), sqlmock.AnyArg(),
				testEndpoint.CreatedAt, sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		err := repo.Update("test1", updatedMock)
		assert.NoError(t, err)
		assert.Nil(t, mock.ExpectationsWereMet())
	})
}

func TestSQLSearchByPath(t *testing.T) {
	t.Run("returns matching rows", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		mock.ExpectQuery("SELECT .+ FROM mock_endpoints WHERE path LIKE .+ ORDER BY created_at DESC LIMIT .+ OFFSET .+").
			WithArgs("%/test%", sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnRows(
				sqlmock.NewRows([]string{"uid", "method", "path", "request", "response", "created_at", "modified_at"}).
					AddRow(rowValues(testEndpoint)...),
			)

		results, err := repo.SearchByPath("/test", 1, 10)
		assert.NoError(t, err)
		assert.Len(t, results, 1)
		assert.Equal(t, "test1", results[0].Uid)
		assert.Nil(t, mock.ExpectationsWereMet())
	})

	t.Run("no matches", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		mock.ExpectQuery("SELECT .+ FROM mock_endpoints WHERE path LIKE .+ ORDER BY created_at DESC LIMIT .+ OFFSET .+").
			WithArgs("%/nomatch%", sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnRows(sqlmock.NewRows([]string{"uid", "method", "path", "request", "response", "created_at", "modified_at"}))

		results, err := repo.SearchByPath("/nomatch", 1, 10)
		assert.NoError(t, err)
		assert.Empty(t, results)
		assert.Nil(t, mock.ExpectationsWereMet())
	})
}

func TestSQLSearchByPathAndMethod(t *testing.T) {
	t.Run("returns matching rows", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		mock.ExpectQuery("SELECT .+ FROM mock_endpoints WHERE path LIKE .+ AND method = .+ ORDER BY created_at DESC LIMIT .+ OFFSET .+").
			WithArgs("%/test%", "GET", sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnRows(
				sqlmock.NewRows([]string{"uid", "method", "path", "request", "response", "created_at", "modified_at"}).
					AddRow(rowValues(testEndpoint)...),
			)

		results, err := repo.SearchByPathAndMethod("/test", "GET", 1, 10)
		assert.NoError(t, err)
		assert.Len(t, results, 1)
		assert.Equal(t, "GET", results[0].Method)
		assert.Nil(t, mock.ExpectationsWereMet())
	})

	t.Run("no matches", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		mock.ExpectQuery("SELECT .+ FROM mock_endpoints WHERE path LIKE .+ AND method = .+ ORDER BY created_at DESC LIMIT .+ OFFSET .+").
			WithArgs("%/test%", "POST", sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnRows(sqlmock.NewRows([]string{"uid", "method", "path", "request", "response", "created_at", "modified_at"}))

		results, err := repo.SearchByPathAndMethod("/test", "POST", 1, 10)
		assert.NoError(t, err)
		assert.Empty(t, results)
		assert.Nil(t, mock.ExpectationsWereMet())
	})
}

func TestSQLFindAllByPathAndMethod(t *testing.T) {
	t.Run("returns matching rows", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		ep2 := testEndpoint
		ep2.Uid = "test2"

		mock.ExpectQuery("SELECT .+ FROM mock_endpoints WHERE path LIKE .+ AND method = .+ ORDER BY created_at DESC").
			WithArgs("/api/test", "GET").
			WillReturnRows(
				sqlmock.NewRows([]string{"uid", "method", "path", "request", "response", "created_at", "modified_at"}).
					AddRow(rowValues(testEndpoint)...).
					AddRow(rowValues(ep2)...),
			)

		results, err := repo.FindAllByPathAndMethod("/api/test", "GET")
		assert.NoError(t, err)
		assert.Len(t, results, 2)
		assert.Equal(t, "test1", results[0].Uid)
		assert.Equal(t, "test2", results[1].Uid)
		assert.Nil(t, mock.ExpectationsWereMet())
	})

	t.Run("no matches", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		mock.ExpectQuery("SELECT .+ FROM mock_endpoints WHERE path LIKE .+ AND method = .+ ORDER BY created_at DESC").
			WithArgs("/nonexistent", "POST").
			WillReturnRows(sqlmock.NewRows([]string{"uid", "method", "path", "request", "response", "created_at", "modified_at"}))

		results, err := repo.FindAllByPathAndMethod("/nonexistent", "POST")
		assert.NoError(t, err)
		assert.Empty(t, results)
		assert.Nil(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		repo, mock := setupSQLMock(t)

		mock.ExpectQuery("SELECT .+ FROM mock_endpoints WHERE path LIKE .+ AND method = .+ ORDER BY created_at DESC").
			WithArgs("/error", "GET").
			WillReturnError(driver.ErrBadConn)

		_, err := repo.FindAllByPathAndMethod("/error", "GET")
		assert.Error(t, err)
		assert.Nil(t, mock.ExpectationsWereMet())
	})
}
