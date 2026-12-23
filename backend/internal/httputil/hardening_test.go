package httputil

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSecurityMiddlewares(t *testing.T) {
	gin.SetMode(gin.TestMode)
	metrics := NewOpsMetrics()
	r := gin.New()
	r.Use(
		RequestIDMiddleware(),
		RequestLoggerMiddleware(nil, metrics, nil),
		SecurityHeadersHardened(),
		BodySizeLimit(64, 128),
		CSRFOriginCheck([]string{"https://tfi.example"}),
	)
	r.POST("/api/v1/echo", func(c *gin.Context) {
		var body map[string]any
		if err := c.ShouldBindJSON(&body); err != nil {
			if strings.Contains(err.Error(), "http: request body too large") {
				WriteError(c, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "Request body too large.", nil)
				return
			}
			WriteError(c, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	// 1. Cross-site Origin blocked (CSRF).
	req := httptest.NewRequest(http.MethodPost, "/api/v1/echo", strings.NewReader(`{"a":1}`))
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 CSRF for evil Origin, got %d", w.Code)
	}

	// 2. Sec-Fetch-Site: cross-site blocked.
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/echo", strings.NewReader(`{"a":1}`))
	req2.Header.Set("Sec-Fetch-Site", "cross-site")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusForbidden {
		t.Fatalf("expected 403 CSRF for cross-site Sec-Fetch-Site, got %d", w2.Code)
	}

	// 3. Allowed Origin passes + hardening headers present.
	req3 := httptest.NewRequest(http.MethodPost, "/api/v1/echo", strings.NewReader(`{"a":1}`))
	req3.Header.Set("Origin", "https://tfi.example")
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusOK {
		t.Fatalf("expected 200 allowed origin, got %d", w3.Code)
	}
	if w3.Header().Get("X-Frame-Options") != "DENY" ||
		w3.Header().Get("X-Content-Type-Options") != "nosniff" ||
		w3.Header().Get("Cross-Origin-Opener-Policy") != "same-origin-allow-popups" {
		t.Fatalf("missing security headers: %v", w3.Header())
	}

	// 4. Oversized body rejected with 413.
	big := `{"x":"` + strings.Repeat("a", 120) + `"}`
	req4 := httptest.NewRequest(http.MethodPost, "/api/v1/echo", bytes.NewBufferString(big))
	req4.Header.Set("Origin", "https://tfi.example")
	req4.Header.Set("Content-Type", "application/json")
	w4 := httptest.NewRecorder()
	r.ServeHTTP(w4, req4)
	if w4.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 oversized body, got %d %s", w4.Code, w4.Body.String())
	}
	if metrics.RequestsTotal.Load() != 4 {
		t.Fatalf("expected 4 requests counted, got %d", metrics.RequestsTotal.Load())
	}
}