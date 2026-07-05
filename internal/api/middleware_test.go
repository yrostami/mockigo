package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type panicHandler struct{}

func (p panicHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	panic("boom")
}

type normalHandler struct {
	status  int
	body    string
	called  bool
}

func (n *normalHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	n.called = true
	w.WriteHeader(n.status)
	if n.body != "" {
		w.Write([]byte(n.body))
	}
}

func TestRecoveryMiddleware(t *testing.T) {
	t.Run("recovers from panic and returns 500", func(t *testing.T) {
		middleware := RecoveryMiddleware(panicHandler{})
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()

		middleware.ServeHTTP(w, req)

		if w.Code != http.StatusInternalServerError {
			t.Errorf("expected status 500, got %d", w.Code)
		}
		var resp ErrorResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		if resp.Message != "Internal Server Error" {
			t.Errorf("expected 'Internal Server Error', got '%s'", resp.Message)
		}
		if w.Header().Get("Content-Type") != "application/json" {
			t.Errorf("expected Content-Type application/json, got '%s'", w.Header().Get("Content-Type"))
		}
	})

	t.Run("passes through when no panic", func(t *testing.T) {
		h := &normalHandler{status: http.StatusOK, body: "ok"}
		middleware := RecoveryMiddleware(h)
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()

		middleware.ServeHTTP(w, req)

		if !h.called {
			t.Error("handler was not called")
		}
		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}
		if w.Body.String() != "ok" {
			t.Errorf("expected body 'ok', got '%s'", w.Body.String())
		}
	})

	t.Run("propagates non-200 status from handler", func(t *testing.T) {
		h := &normalHandler{status: http.StatusCreated, body: "created"}
		middleware := RecoveryMiddleware(h)
		req := httptest.NewRequest(http.MethodPost, "/test", nil)
		w := httptest.NewRecorder()

		middleware.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Errorf("expected status 201, got %d", w.Code)
		}
	})
}