package handler

import (
	"encoding/json"
	"errors"
	mkgoErrs "mockigo/internal/error"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleServiceError(t *testing.T) {
	t.Run("NotFoundError returns 404", func(t *testing.T) {
		w := httptest.NewRecorder()
		HandleServiceError(w, mkgoErrs.NotFoundError{ResourceId: "abc"})

		assertStatusCode(t, w, http.StatusNotFound)
		var resp ErrorResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Message != "Not Found" {
			t.Errorf("expected 'Not Found', got '%s'", resp.Message)
		}
	})

	t.Run("DuplicatedIdError returns 409", func(t *testing.T) {
		w := httptest.NewRecorder()
		HandleServiceError(w, mkgoErrs.DuplicatedIdError{Id: "abc"})

		assertStatusCode(t, w, http.StatusConflict)
		var resp ErrorResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Message != "Conflict" {
			t.Errorf("expected 'Conflict', got '%s'", resp.Message)
		}
	})

	t.Run("UnsupportedError returns 400", func(t *testing.T) {
		w := httptest.NewRecorder()
		HandleServiceError(w, mkgoErrs.UnsupportedError{Msg: "not supported"})

		assertStatusCode(t, w, http.StatusBadRequest)
		var resp ErrorResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Message != "Bad Request" {
			t.Errorf("expected 'Bad Request', got '%s'", resp.Message)
		}
	})

	t.Run("InternalError returns 500", func(t *testing.T) {
		w := httptest.NewRecorder()
		HandleServiceError(w, mkgoErrs.InternalError{})

		assertStatusCode(t, w, http.StatusInternalServerError)
		var resp ErrorResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Message != "Internal Error" {
			t.Errorf("expected 'Internal Error', got '%s'", resp.Message)
		}
	})

	t.Run("unknown error returns 500", func(t *testing.T) {
		w := httptest.NewRecorder()
		HandleServiceError(w, errors.New("some unknown error"))

		assertStatusCode(t, w, http.StatusInternalServerError)
		var resp ErrorResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Message != "Internal Error" {
			t.Errorf("expected 'Internal Error', got '%s'", resp.Message)
		}
	})
}

func TestHandleDecodeError(t *testing.T) {
	w := httptest.NewRecorder()
	HandleDecodeError(w, errors.New("bad json"))

	assertStatusCode(t, w, http.StatusBadRequest)
	var resp ErrorResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Message != "Invalid Request Body" {
		t.Errorf("expected 'Invalid Request Body', got '%s'", resp.Message)
	}
	if len(resp.Errors) != 1 || resp.Errors[0] != "bad json" {
		t.Errorf("expected ['bad json'], got %v", resp.Errors)
	}
}

func TestHandleValidationError(t *testing.T) {
	t.Run("returns 400 with error strings", func(t *testing.T) {
		w := httptest.NewRecorder()
		errs := []error{
			mkgoErrs.ValidationError{Field: "path", Msg: "must not be empty"},
			mkgoErrs.ValidationError{Field: "method", Msg: "invalid method"},
		}
		HandleValidationError(w, errs)

		assertStatusCode(t, w, http.StatusBadRequest)
		var resp ErrorResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Message != "Invalid Request Body" {
			t.Errorf("expected 'Invalid Request Body', got '%s'", resp.Message)
		}
		if len(resp.Errors) != 2 {
			t.Fatalf("expected 2 errors, got %d: %v", len(resp.Errors), resp.Errors)
		}
	})

	t.Run("empty error list", func(t *testing.T) {
		w := httptest.NewRecorder()
		HandleValidationError(w, nil)

		assertStatusCode(t, w, http.StatusBadRequest)
		var resp ErrorResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Message != "Invalid Request Body" {
			t.Errorf("expected 'Invalid Request Body', got '%s'", resp.Message)
		}
		if len(resp.Errors) != 0 {
			t.Errorf("expected 0 errors, got %d", len(resp.Errors))
		}
	})
}

func TestWriteErrorResponse(t *testing.T) {
	t.Run("writes status, message, and errors", func(t *testing.T) {
		w := httptest.NewRecorder()
		WriteErrorResponse(w, http.StatusTeapot, "I'm a teapot", errors.New("short"), errors.New("stout"))

		assertStatusCode(t, w, http.StatusTeapot)
		if w.Header().Get("Content-Type") != "application/json" {
			t.Errorf("expected Content-Type application/json, got '%s'", w.Header().Get("Content-Type"))
		}
		var resp ErrorResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Message != "I'm a teapot" {
			t.Errorf("expected message 'I'm a teapot', got '%s'", resp.Message)
		}
		if len(resp.Errors) != 2 || resp.Errors[0] != "short" || resp.Errors[1] != "stout" {
			t.Errorf("expected ['short', 'stout'], got %v", resp.Errors)
		}
	})

	t.Run("no errors", func(t *testing.T) {
		w := httptest.NewRecorder()
		WriteErrorResponse(w, http.StatusInternalServerError, "Internal Error")

		assertStatusCode(t, w, http.StatusInternalServerError)
		var resp ErrorResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Message != "Internal Error" {
			t.Errorf("expected 'Internal Error', got '%s'", resp.Message)
		}
		if len(resp.Errors) != 0 {
			t.Errorf("expected 0 errors, got %d", len(resp.Errors))
		}
	})

	t.Run("nil error produces empty string in errors", func(t *testing.T) {
		w := httptest.NewRecorder()
		WriteErrorResponse(w, 400, "bad", nil)

		assertStatusCode(t, w, 400)
		var resp ErrorResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		if len(resp.Errors) != 1 || resp.Errors[0] != "" {
			t.Errorf("expected [''], got %v", resp.Errors)
		}
	})
}

func assertStatusCode(t *testing.T, w *httptest.ResponseRecorder, expected int) {
	t.Helper()
	if w.Code != expected {
		t.Errorf("expected status %d, got %d", expected, w.Code)
	}
}