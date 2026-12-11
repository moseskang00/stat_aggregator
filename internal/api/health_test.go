package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The test goes through NewRouter, so it checks the route wiring
// as well as the handler.
func TestHealth(t *testing.T) {
	router := NewRouter()

	t.Run("GET returns ok", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if got := strings.TrimSpace(rec.Body.String()); got != `{"status":"ok"}` {
			t.Fatalf("body = %s, want {\"status\":\"ok\"}", got)
		}
	})

	t.Run("POST is not allowed", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/health", nil))

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
		}
	})
}
