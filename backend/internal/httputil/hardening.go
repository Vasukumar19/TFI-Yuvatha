package httputil

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

// SecurityHeadersHardened applies baseline API hardening headers.
func SecurityHeadersHardened() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		c.Header("Cross-Origin-Opener-Policy", "same-origin-allow-popups")
		c.Next()
	}
}

// BodySizeLimit caps incoming request body size to defend against memory exhaustion.
// Import endpoints may pass a larger limit via importMaxBytes.
func BodySizeLimit(defaultMaxBytes, importMaxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			limit := defaultMaxBytes
			if strings.HasSuffix(c.Request.URL.Path, "/import") {
				limit = importMaxBytes
			}
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		}
		c.Next()
	}
}

// CSRFOriginCheck protects cookie-authenticated mutating requests against cross-site request forgery.
func CSRFOriginCheck(allowedOrigins []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		m := c.Request.Method
		if m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions {
			c.Next()
			return
		}
		if strings.EqualFold(c.GetHeader("Sec-Fetch-Site"), "cross-site") {
			WriteError(c, http.StatusForbidden, "CSRF_BLOCKED", "Cross-site state-changing request rejected.", nil)
			c.Abort()
			return
		}
		origin := strings.TrimSpace(c.GetHeader("Origin"))
		if origin != "" {
			allowed := slices.Contains(allowedOrigins, origin)
			if !allowed {
				if u, err := url.Parse(origin); err == nil {
					if strings.EqualFold(u.Host, c.Request.Host) && (u.Scheme == "http" || u.Scheme == "https") {
						allowed = true
					}
				}
			}
			if !allowed {
				WriteError(c, http.StatusForbidden, "CSRF_BLOCKED", "Origin is not permitted for this request.", nil)
				c.Abort()
				return
			}
		}
		c.Next()
	}
}

// OpsMetrics tracks lightweight operational counters in memory without any PII.
type OpsMetrics struct {
	RequestsTotal  atomic.Int64
	Errors4xx      atomic.Int64
	Errors5xx      atomic.Int64
	SweeperRuns    atomic.Int64
	SweeperSettled atomic.Int64
	SweeperErrors  atomic.Int64
	AlertsSent     atomic.Int64
	WSActive       atomic.Int64
	lastSweeperAt  atomic.Int64 // unix seconds
	startedAt      time.Time
}

func NewOpsMetrics() *OpsMetrics {
	return &OpsMetrics{startedAt: time.Now().UTC()}
}

func (m *OpsMetrics) RecordSweeperRun(settled int) {
	m.SweeperRuns.Add(1)
	m.SweeperSettled.Add(int64(settled))
	m.lastSweeperAt.Store(time.Now().UTC().Unix())
}

func (m *OpsMetrics) Snapshot() map[string]any {
	var lastSweep any
	if ts := m.lastSweeperAt.Load(); ts > 0 {
		lastSweep = time.Unix(ts, 0).UTC().Format(time.RFC3339)
	}
	return map[string]any{
		"uptimeSec":      int64(time.Since(m.startedAt).Seconds()),
		"requestsTotal":  m.RequestsTotal.Load(),
		"errors4xx":      m.Errors4xx.Load(),
		"errors5xx":      m.Errors5xx.Load(),
		"sweeperRuns":    m.SweeperRuns.Load(),
		"sweeperSettled": m.SweeperSettled.Load(),
		"sweeperErrors":  m.SweeperErrors.Load(),
		"lastSweeperAt":  lastSweep,
		"wsActive":       m.WSActive.Load(),
		"alertsSent":     m.AlertsSent.Load(),
	}
}

// Alerter posts throttled webhook alerts (no PII) when server errors or sweeper failures occur.
type Alerter struct {
	webhookURL string
	metrics    *OpsMetrics
	client     *http.Client
	mu         sync.Mutex
	lastSent   map[string]time.Time
	cooldown   time.Duration
}

func NewAlerter(webhookURL string, metrics *OpsMetrics) *Alerter {
	return &Alerter{
		webhookURL: strings.TrimSpace(webhookURL),
		metrics:    metrics,
		client:     &http.Client{Timeout: 4 * time.Second},
		lastSent:   map[string]time.Time{},
		cooldown:   5 * time.Minute,
	}
}

func (a *Alerter) Notify(key, severity, message string) {
	if a == nil || a.webhookURL == "" {
		return
	}
	now := time.Now().UTC()
	a.mu.Lock()
	if prev, ok := a.lastSent[key]; ok && now.Sub(prev) < a.cooldown {
		a.mu.Unlock()
		return
	}
	a.lastSent[key] = now
	a.mu.Unlock()

	if a.metrics != nil {
		a.metrics.AlertsSent.Add(1)
	}
	payload, _ := json.Marshal(map[string]any{
		"service":  "tfi-yuvatha-backend",
		"key":      key,
		"severity": severity,
		"message":  message,
		"ts":       now.Format(time.RFC3339),
	})
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.webhookURL, bytes.NewReader(payload))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := a.client.Do(req)
		if err == nil && resp != nil {
			_ = resp.Body.Close()
		}
	}()
}

// RequestLoggerMiddleware emits structured JSON access logs containing zero PII
// (no query strings, no cookies, no emails, no handles, no request bodies).
func RequestLoggerMiddleware(logger *slog.Logger, metrics *OpsMetrics, alerter *Alerter) gin.HandlerFunc {
	if logger == nil {
		logger = slog.Default()
	}
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		status := c.Writer.Status()
		latencyMs := time.Since(start).Milliseconds()

		// Handle MaxBytesReader errors gracefully if handler didn't map it.
		if len(c.Errors) > 0 && status == http.StatusOK {
			var mbe *http.MaxBytesError
			if errors.As(c.Errors[0].Err, &mbe) {
				status = http.StatusRequestEntityTooLarge
			}
		}

		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		if metrics != nil {
			metrics.RequestsTotal.Add(1)
			if status >= 500 {
				metrics.Errors5xx.Add(1)
				if alerter != nil {
					alerter.Notify("http_5xx:"+route, "error", "5xx response on route "+route)
				}
			} else if status >= 400 {
				metrics.Errors4xx.Add(1)
			}
		}
		// Skip noisy health checks from info logs unless failing.
		if (route == "/healthz" || route == "/readyz") && status < 400 {
			return
		}
		reqID, _ := c.Get(RequestIDKey)
		logger.Info("http_request",
			"method", c.Request.Method,
			"route", route,
			"status", status,
			"latencyMs", latencyMs,
			"requestId", reqID,
		)
	}
}