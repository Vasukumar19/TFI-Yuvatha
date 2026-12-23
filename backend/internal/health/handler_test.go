package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestLive(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	NewHandler(nil, nil).Register(r)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if body["status"] != "ok" || body["service"] != "tfi-yuvatha-api" {
		t.Fatalf("unexpected body: %#v", body)
	}
}

func TestReady(t *testing.T) {
	gin.SetMode(gin.TestMode)
	okPing := func(context.Context) error { return nil }
	failPing := func(context.Context) error { return errors.New("boom") }

	tests := []struct {
		name     string
		pg       Pinger
		redis    Pinger
		wantCode int
		wantStat string
	}{
		{"all healthy", okPing, okPing, http.StatusOK, "ready"},
		{"postgres down", failPing, okPing, http.StatusServiceUnavailable, "degraded"},
		{"redis down", okPing, failPing, http.StatusServiceUnavailable, "degraded"},
		{"both unconfigured", nil, nil, http.StatusServiceUnavailable, "degraded"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			NewHandler(tc.pg, tc.redis).Register(r)

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
			r.ServeHTTP(w, req)

			if w.Code != tc.wantCode {
				t.Fatalf("expected %d, got %d (%s)", tc.wantCode, w.Code, w.Body.String())
			}
			var body map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid json: %v", err)
			}
			if body["status"] != tc.wantStat {
				t.Fatalf("expected status %q, got %#v", tc.wantStat, body)
			}
		})
	}
}