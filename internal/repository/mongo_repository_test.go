package repository

import (
	"mockigo/internal/entity"
	mkgoErr "mockigo/internal/error"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestMongoSave(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mt.Run("successful save", func(mt *mtest.T) {
		repo := NewMockEndpointMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateCursorResponse(
			0,
			"mockigo.mock_endpoints",
			mtest.FirstBatch,
			bson.D{{Key: "n", Value: int64(0)}},
		))

		mt.AddMockResponses(mtest.CreateSuccessResponse(
			bson.E{Key: "n", Value: 1},
			bson.E{Key: "ok", Value: 1},
		))

		mock := &entity.MockEndpoint{
			Uid:    "m1",
			Method: "GET",
			Path:   "/mongo",
			Response: entity.MockResponse{
				Status: 200,
				Body:   "ok",
			},
		}
		err := repo.Save(mock)
		assert.NoError(t, err)
	})

	mt.Run("duplicate UID via count > 0", func(mt *mtest.T) {
		repo := NewMockEndpointMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateCursorResponse(
			0,
			"mockigo.mock_endpoints",
			mtest.FirstBatch,
			bson.D{{Key: "n", Value: int64(1)}},
		))

		mock := &entity.MockEndpoint{Uid: "dup1", Method: "POST"}
		err := repo.Save(mock)
		assert.Error(t, err)
		var dupErr mkgoErr.DuplicatedIdError
		assert.ErrorAs(t, err, &dupErr)
	})

	mt.Run("duplicate key error from MongoDB", func(mt *mtest.T) {
		repo := NewMockEndpointMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateCursorResponse(
			0,
			"mockigo.mock_endpoints",
			mtest.FirstBatch,
			bson.D{{Key: "n", Value: int64(0)}},
		))
		mt.AddMockResponses(mtest.CreateWriteErrorsResponse(mtest.WriteError{
			Index:   0,
			Code:    11000,
			Message: "duplicate key error",
		}))

		mock := &entity.MockEndpoint{Uid: "dup2", Method: "PUT"}
		err := repo.Save(mock)
		assert.Error(t, err)
		var dupErr mkgoErr.DuplicatedIdError
		assert.ErrorAs(t, err, &dupErr)
	})
}

func TestMongoUpdate(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mt.Run("successful update", func(mt *mtest.T) {
		repo := NewMockEndpointMongoRepository(mt.Coll)
		createdAt := time.Now().Add(-1 * time.Hour)
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "mockigo.mock_endpoints", mtest.FirstBatch, bson.D{
			{Key: "uid", Value: "mu1"},
			{Key: "method", Value: "GET"},
			{Key: "path", Value: "/old"},
			{Key: "createdAt", Value: createdAt},
			{Key: "modifiedAt", Value: createdAt},
		}))

		mt.AddMockResponses(mtest.CreateSuccessResponse(
			bson.E{Key: "n", Value: int32(1)},         // MatchedCount
			bson.E{Key: "nModified", Value: int32(1)}, // ModifiedCount
		))

		newMock := entity.MockEndpoint{
			Method: "PATCH",
			Path:   "/new",
		}
		err := repo.Update("mu1", newMock)
		assert.NoError(t, err)
	})

	mt.Run("update non-existent", func(mt *mtest.T) {
		repo := NewMockEndpointMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "mockigo.mock_endpoints", mtest.FirstBatch))

		err := repo.Update("missing", entity.MockEndpoint{})
		assert.Error(t, err)
		var notFound mkgoErr.NotFoundError
		assert.ErrorAs(t, err, &notFound)
	})
}

func TestMongoFindById(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mt.Run("existing id", func(mt *mtest.T) {
		repo := NewMockEndpointMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "mockigo.mock_endpoints", mtest.FirstBatch, bson.D{
			{Key: "uid", Value: "mf1"},
			{Key: "method", Value: "GET"},
			{Key: "path", Value: "/find"},
		}))

		mock, err := repo.FindById("mf1")
		assert.NoError(t, err)
		assert.Equal(t, "mf1", mock.Uid)
	})

	mt.Run("non-existing id", func(mt *mtest.T) {
		repo := NewMockEndpointMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "mockigo.mock_endpoints", mtest.FirstBatch))

		_, err := repo.FindById("missing")
		assert.Error(t, err)
		var notFound mkgoErr.NotFoundError
		assert.ErrorAs(t, err, &notFound)
	})
}

func TestMongoFindAll(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mt.Run("with results", func(mt *mtest.T) {
		repo := NewMockEndpointMongoRepository(mt.Coll)
		first := mtest.CreateCursorResponse(0, "mockigo.mock_endpoints", mtest.FirstBatch,
			bson.D{
				{Key: "uid", Value: "ma1"},
				{Key: "method", Value: "GET"}},
			bson.D{
				{Key: "uid", Value: "ma2"},
				{Key: "method", Value: "POST"},
			})
		killCursors := mtest.CreateCursorResponse(1, "mockigo.mock_endpoints", mtest.NextBatch)
		mt.AddMockResponses(first, killCursors)

		results, err := repo.FindAll(0, 10)
		assert.NoError(t, err)
		assert.Len(t, results, 2)
	})

	mt.Run("empty result", func(mt *mtest.T) {
		repo := NewMockEndpointMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "mockigo.mock_endpoints", mtest.FirstBatch))

		results, err := repo.FindAll(0, 10)
		assert.NoError(t, err)
		assert.Empty(t, results)
	})
}

func TestMongoSearchByPath(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mt.Run("search with results", func(mt *mtest.T) {
		repo := NewMockEndpointMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "mockigo.mock_endpoints", mtest.FirstBatch, bson.D{
			{Key: "uid", Value: "ms1"},
			{Key: "path", Value: "/api/users"},
		}))

		results, err := repo.SearchByPath("users", 0, 10)
		assert.NoError(t, err)
		assert.Len(t, results, 1)
		assert.Equal(t, "/api/users", results[0].Path)
	})

	mt.Run("search with no matches", func(mt *mtest.T) {
		repo := NewMockEndpointMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "mockigo.mock_endpoints", mtest.FirstBatch))

		results, err := repo.SearchByPath("nonexistent", 0, 10)
		assert.NoError(t, err)
		assert.Empty(t, results)
	})
}

func TestMongoSearchByPathAndMethod(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mt.Run("filter by path and method", func(mt *mtest.T) {
		repo := NewMockEndpointMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "mockigo.mock_endpoints", mtest.FirstBatch, bson.D{
			{Key: "uid", Value: "ms2"},
			{Key: "path", Value: "/api/items"},
			{Key: "method", Value: "POST"},
		}))

		results, err := repo.SearchByPathAndMethod("items", "POST", 0, 10)
		assert.NoError(t, err)
		assert.Len(t, results, 1)
		assert.Equal(t, "POST", results[0].Method)
	})

	mt.Run("no match", func(mt *mtest.T) {
		repo := NewMockEndpointMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "mockigo.mock_endpoints", mtest.FirstBatch))

		results, err := repo.SearchByPathAndMethod("users", "DELETE", 0, 10)
		assert.NoError(t, err)
		assert.Empty(t, results)
	})
}

func TestMongoDeleteById(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mt.Run("successful delete", func(mt *mtest.T) {
		repo := NewMockEndpointMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateSuccessResponse(
			bson.E{Key: "value", Value: bson.D{
				{Key: "uid", Value: "md1"},
				{Key: "method", Value: "GET"},
				{Key: "path", Value: "/delete"},
			}},
		))

		_, err := repo.DeleteById("md1")
		assert.NoError(t, err)
	})

	mt.Run("delete non-existent", func(mt *mtest.T) {
		repo := NewMockEndpointMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateSuccessResponse())

		_, err := repo.DeleteById("missing")
		assert.Error(t, err)
		notFound := mkgoErr.NotFoundError{ResourceId: "missing"}
		assert.ErrorAs(t, err, &notFound)
	})
}

func TestMongoFindAllByPathAndMethod(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mt.Run("find by exact path and method with results", func(mt *mtest.T) {
		repo := NewMockEndpointMongoRepository(mt.Coll)
		first := mtest.CreateCursorResponse(0, "mockigo.mock_endpoints", mtest.FirstBatch,
			bson.D{
				{Key: "uid", Value: "mfp1"},
				{Key: "method", Value: "GET"},
				{Key: "path", Value: "/api/exact"},
			},
			bson.D{
				{Key: "uid", Value: "mfp2"},
				{Key: "method", Value: "GET"},
				{Key: "path", Value: "/api/exact"},
			})
		killCursors := mtest.CreateCursorResponse(1, "mockigo.mock_endpoints", mtest.NextBatch)
		mt.AddMockResponses(first, killCursors)

		results, err := repo.FindAllByPathAndMethod("/api/exact", "GET")
		assert.NoError(t, err)
		assert.Len(t, results, 2)
		assert.Equal(t, "mfp1", results[0].Uid)
		assert.Equal(t, "mfp2", results[1].Uid)
	})

	mt.Run("no matches", func(mt *mtest.T) {
		repo := NewMockEndpointMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "mockigo.mock_endpoints", mtest.FirstBatch))

		results, err := repo.FindAllByPathAndMethod("/api/missing", "DELETE")
		assert.NoError(t, err)
		assert.Empty(t, results)
	})
}
