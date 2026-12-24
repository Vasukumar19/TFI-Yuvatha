package main

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"tfi-yuvatha/backend/internal/admin"
	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/battle"
	"tfi-yuvatha/backend/internal/config"
	"tfi-yuvatha/backend/internal/health"
	"tfi-yuvatha/backend/internal/heroes"
	"tfi-yuvatha/backend/internal/httputil"
	"tfi-yuvatha/backend/internal/matchmaking"
	"tfi-yuvatha/backend/internal/moderation"
	"tfi-yuvatha/backend/internal/platform/db"
	"tfi-yuvatha/backend/internal/platform/redis"
	"tfi-yuvatha/backend/internal/questions"
	"tfi-yuvatha/backend/internal/rankings"
	"tfi-yuvatha/backend/internal/realtime"
	"tfi-yuvatha/backend/internal/scoring"
	"tfi-yuvatha/backend/internal/studio"
	"tfi-yuvatha/backend/internal/users"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg := config.Load()

	if err := cfg.ValidateProduction(); err != nil {
		logger.Error("unsafe production configuration", "error", err.Error())
		os.Exit(1)
	}
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, cancelSweep := context.WithCancel(context.Background())
	defer cancelSweep()

	metrics := httputil.NewOpsMetrics()
	alerter := httputil.NewAlerter(cfg.AlertWebhookURL, metrics)

	var pgPing health.Pinger
	pgPool, pgErr := db.ConnectWithPool(ctx, cfg.DatabaseURL, int32(cfg.DBMaxConns))
	if pgErr != nil {
		logger.Error("postgres not ready at startup", "error", pgErr.Error())
		alerter.Notify("pg_startup", "critical", "postgres not ready at startup")
		if cfg.AppEnv == "production" && cfg.DatabaseURL != "" {
			os.Exit(1)
		}
		if cfg.DatabaseURL != "" {
			capturedPgErr := pgErr
			pgPing = func(context.Context) error { return capturedPgErr }
		}
	} else {
		defer pgPool.Close()
		pgPing = pgPool.Ping
	}

	var redisPing health.Pinger
	redisClient, redisErr := redis.Connect(ctx, cfg.RedisURL)
	if redisErr != nil {
		logger.Warn("redis not ready at startup", "error", redisErr.Error())
		alerter.Notify("redis_startup", "critical", "redis not ready at startup")
		if cfg.RedisURL != "" {
			capturedRedisErr := redisErr
			redisPing = func(context.Context) error { return capturedRedisErr }
		}
	} else {
		defer func() { _ = redisClient.Close() }()
		redisPing = func(c context.Context) error { return redisClient.Ping(c).Err() }
	}

	if cfg.GoogleClientID == "" {
		logger.Info("GOOGLE_CLIENT_ID not set; google linking/login endpoints will return 503 until configured")
	}

	router := gin.New()
	router.Use(
		gin.Recovery(),
		httputil.RequestIDMiddleware(),
		httputil.RequestLoggerMiddleware(logger, metrics, alerter),
		httputil.SecurityHeadersHardened(),
		httputil.BodySizeLimit(1<<20, 2<<20),
		httputil.CORSMiddleware(cfg.CORSAllowedOrigins),
		httputil.CSRFOriginCheck(cfg.CORSAllowedOrigins),
	)

	health.NewHandler(pgPing, redisPing).Register(router)

	modFilter := moderation.DefaultFilter()
	api := router.Group("/api/v1")

	var heroRepo heroes.Repository
	var authSvc *auth.Service
	var usersRepo users.Repository
	var rtHub *realtime.Hub
	var rankSvc *rankings.Service
	var studioSvc *studio.Service
	var limiter auth.RateLimiter
	if pgPool != nil {
		if loaded, blErr := modFilter.LoadFromDB(ctx, pgPool); blErr != nil {
			logger.Warn("blocklist_terms load warning", "error", blErr.Error())
		} else {
			logger.Info("blocklist terms loaded", "count", loaded)
		}
		heroRepo = heroes.NewPgRepository(pgPool)
		limiter = auth.NewRedisRateLimiter(redisClient)
		googleVerifier := auth.NewTokenInfoVerifier(cfg.GoogleClientID)
		authSvc = auth.NewService(auth.NewPgRepository(pgPool), modFilter, limiter, googleVerifier, cfg.GuestRateLimitPerHour)
		usersRepo = users.NewPgRepository(pgPool)

		qRepo := questions.NewPgRepository(pgPool)
		battleStore := battle.NewPgStore(pgPool)
		battleStore.SetTxSettler(scoring.SettleBattleTx)
		battleEngine := battle.NewEngine(battleStore, qRepo, battle.RealClock{}, battle.DefaultConfig(), nil)

		var queue matchmaking.Queue
		var presence realtime.PresenceStore
		if redisClient != nil {
			queue = matchmaking.NewRedisQueue(redisClient)
			presence = realtime.NewRedisPresence(redisClient)
		} else {
			logger.Warn("redis unavailable; matchmaking queue disabled until redis is ready")
		}
		inviteStore := matchmaking.NewPgInviteStore(pgPool)
		metaStore := realtime.NewPgMetaStore(pgPool)
		rankSvc = rankings.NewService(pgPool, redisClient, qRepo, battle.RealClock{})
		studioSvc = studio.NewService(pgPool, modFilter, battle.RealClock{})
		studioSvc.StartSweeper(ctx, time.Duration(cfg.SweeperIntervalSec)*time.Second, logger, func(err error) {
			metrics.SweeperErrors.Add(1)
			alerter.Notify("sweeper_error", "error", "studio sweeper failed: "+err.Error())
		}, func(settled int) {
			metrics.RecordSweeperRun(settled)
		})

		rtHub = realtime.NewHub(battleEngine, queue, inviteStore, metaStore, presence, limiter, realtime.Config{
			AllowedOrigins: cfg.CORSAllowedOrigins,
			TickWorkers:    cfg.BattleTickWorkers,
			BotThinkMin:    time.Duration(cfg.BotThinkMinMs) * time.Millisecond,
			BotThinkMax:    time.Duration(cfg.BotThinkMaxMs) * time.Millisecond,
			WSConnLimit:    cfg.WSConnLimitPerMin,
			BotStartLimit:  cfg.BotStartLimitPerMin,
			QueueIdlePoll:  time.Duration(cfg.QueueIdlePollSec) * time.Second,
		}, logger)
		rtHub.SetModerationFilter(modFilter)
		rtHub.SetConnDeltaHook(func(delta int64) {
			metrics.WSActive.Add(delta)
		})
		rtHub.SetDraftBridge(&realtime.DraftBridge{
			Snapshot: func(c context.Context, roomID, userID string) (any, string, string, string, error) {
				rv, err := studioSvc.GetDraftRoomForUser(c, roomID, userID)
				if err != nil {
					return nil, "", "", "", err
				}
				return rv, rv.PlayerAUserID, rv.PlayerBUserID, rv.State, nil
			},
			Pick: func(c context.Context, roomID, userID string, turnIndex int, talentID string) (string, string, error) {
				_, err := studioSvc.SubmitDraftPick(c, roomID, userID, turnIndex, talentID)
				if err == nil {
					return "", "", nil
				}
				switch {
				case errors.Is(err, studio.ErrNotYourTurn):
					return "NOT_YOUR_TURN", err.Error(), err
				case errors.Is(err, studio.ErrCardTaken):
					return "CARD_TAKEN", err.Error(), err
				case errors.Is(err, studio.ErrTurnExpired):
					return "TURN_EXPIRED", err.Error(), err
				case errors.Is(err, studio.ErrForbidden):
					return "FORBIDDEN", err.Error(), err
				default:
					return "INVALID_PAYLOAD", err.Error(), err
				}
			},
			Advance: func(c context.Context, roomID string) (bool, string, error) {
				res, err := studioSvc.AdvanceDraft(c, roomID)
				if err != nil {
					return false, "", err
				}
				if len(res) == 0 {
					return false, "picking", nil
				}
				st := "picking"
				if res[len(res)-1].Ready {
					st = "ready"
				}
				return true, st, nil
			},
			ListActive: studioSvc.ListActiveDraftIDs,
		})
		studioSvc.SetDraftNotifier(rtHub.TrackDraft)
		if err := rtHub.Start(ctx); err != nil {
			logger.Warn("realtime hub start error", "error", err.Error())
		} else {
			defer rtHub.Close()
		}
	}

	heroes.NewHandler(heroRepo).Register(api)
	authHandler := auth.NewHandler(authSvc, cfg.CookieSecure)
	authHandler.SetRateLimiter(limiter)
	authHandler.Register(api)
	if usersRepo != nil {
		users.NewHandler(usersRepo, modFilter).Register(api, authHandler.RequireAuth())
	} else {
		unavail := func(c *gin.Context) {
			httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database is not available.", nil)
		}
		api.GET("/me", unavail)
		api.PATCH("/me", unavail)
		api.PUT("/me/hero", unavail)
		api.DELETE("/me", unavail)
	}
	realtime.NewHandler(rtHub, authSvc).Register(router, api, authHandler.RequireAuth())
	rankings.NewHandler(rankSvc, authSvc).Register(api, authHandler.RequireAuth())
	studioHandler := studio.NewHandler(studioSvc, authSvc)
	studioHandler.SetRateLimiter(limiter)
	studioHandler.Register(api, authHandler.RequireAuth())
	var admSvc *admin.Service
	if pgPool != nil {
		admSvc = admin.NewService(pgPool, modFilter)
		admHandler := admin.NewHandler(admSvc)
		admHandler.SetRateLimiter(limiter)
		admHandler.SetAuthService(authSvc)
		admHandler.Register(api, authHandler.RequireAuth())
	} else {
		unavailAdm := func(c *gin.Context) {
			httputil.WriteError(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database is not available.", nil)
		}
		api.GET("/talent", unavailAdm)
		api.GET("/dialogues", unavailAdm)
		api.GET("/question-categories", unavailAdm)
		api.GET("/buzz", unavailAdm)
		api.GET("/buzz/:id", unavailAdm)
	}

	// Protected ops metrics endpoint (X-Metrics-Token header OR admin session).
	api.GET("/ops/metrics", func(c *gin.Context) {
		tok := c.GetHeader("X-Metrics-Token")
		if cfg.MetricsToken != "" && tok != "" && subtle.ConstantTimeCompare([]byte(tok), []byte(cfg.MetricsToken)) == 1 {
			c.JSON(http.StatusOK, metrics.Snapshot())
			return
		}
		if authSvc != nil {
			if raw, err := c.Cookie(auth.SessionCookieName); err == nil && raw != "" {
				if u, err := authSvc.Authenticate(c.Request.Context(), raw); err == nil && u.Role == "admin" {
					c.JSON(http.StatusOK, metrics.Snapshot())
					return
				}
			}
		}
		httputil.WriteError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Metrics token or admin session required.", nil)
	})

	// Optional single-container SPA hosting (used on Render free tier so /, /api, and /ws share one origin).
	if cfg.StaticDir != "" {
		staticRoot := filepath.Clean(cfg.StaticDir)
		indexHTMLPath := filepath.Join(staticRoot, "index.html")
		indexTemplateBytes, _ := os.ReadFile(indexHTMLPath)
		indexTemplate := string(indexTemplateBytes)
		publicOrigin := "https://tfi-yuvatha.onrender.com"
		if len(cfg.CORSAllowedOrigins) > 0 && cfg.CORSAllowedOrigins[0] != "" {
			publicOrigin = strings.TrimRight(cfg.CORSAllowedOrigins[0], "/")
		}
		const spaCSP = "default-src 'self'; script-src 'self' https://accounts.google.com; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com https://accounts.google.com; font-src 'self' https://fonts.gstatic.com; img-src 'self' data: blob: https://*.googleusercontent.com; frame-src https://accounts.google.com; connect-src 'self' ws: wss: https://accounts.google.com; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"
		router.NoRoute(func(c *gin.Context) {
			p := c.Request.URL.Path
			if strings.HasPrefix(p, "/api/") || p == "/ws" || (c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead) {
				httputil.WriteError(c, http.StatusNotFound, "NOT_FOUND", "Route not found.", nil)
				return
			}
			rel := strings.TrimPrefix(filepath.Clean("/"+p), "/")
			candidate := filepath.Join(staticRoot, rel)
			if rel != "" && strings.HasPrefix(candidate, staticRoot+string(os.PathSeparator)) {
				if info, statErr := os.Stat(candidate); statErr == nil && !info.IsDir() {
					if strings.HasPrefix(rel, "assets"+string(os.PathSeparator)) {
						c.Header("Cache-Control", "public, max-age=31536000, immutable")
					} else {
						c.Header("Cache-Control", "public, max-age=86400")
					}
					c.File(candidate)
					return
				}
			}
			if rel == "favicon.ico" {
				c.Status(http.StatusNoContent)
				return
			}
			c.Header("Cache-Control", "no-cache")
			c.Header("Content-Security-Policy", spaCSP)
			if admSvc != nil && indexTemplate != "" && strings.HasPrefix(p, "/studio/buzz/") {
				movieID := strings.TrimSuffix(strings.TrimPrefix(p, "/studio/buzz/"), "/")
				if movieID != "" && !strings.Contains(movieID, "/") && len(movieID) <= 64 {
					lookupCtx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
					item, lookupErr := admSvc.GetMovieBuzz(lookupCtx, "", movieID)
					cancel()
					if lookupErr == nil && item != nil {
						ogTitle := html.EscapeString(item.Title + " — Movie Buzz | TFI Yuvatha")
						parts := []string{item.ReleaseLabel}
						if item.LeadTag != nil && strings.TrimSpace(*item.LeadTag) != "" {
							parts = append(parts, strings.TrimSpace(*item.LeadTag))
						}
						parts = append(parts, fmt.Sprintf("%d Interested · %d Not Interested. Vote on TFI Yuvatha!", item.InterestedCount, item.NotInterestedCount))
						ogDesc := html.EscapeString(strings.Join(parts, " • "))
						ogURL := html.EscapeString(publicOrigin + "/studio/buzz/" + item.ID)
						patched := strings.Replace(indexTemplate, `<meta property="og:title" content="TFI Yuvatha" />`, `<meta property="og:title" content="`+ogTitle+`" />`, 1)
						patched = strings.Replace(patched, `<meta property="og:description" content="Telugu cinema 1v1 quiz battles, daily trivia show, fanbase rankings, and Fan Studio." />`, `<meta property="og:description" content="`+ogDesc+`" />`, 1)
						patched = strings.Replace(patched, `<meta property="og:url" content="https://tfi-yuvatha.onrender.com/" />`, `<meta property="og:url" content="`+ogURL+`" />`, 1)
						patched = strings.Replace(patched, `<title>TFI Yuvatha</title>`, `<title>`+ogTitle+`</title>`, 1)
						c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(patched))
						return
					}
				}
			}
			c.File(indexHTMLPath)
		})
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("server starting", "port", cfg.Port, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server listen failed", "error", err.Error())
			alerter.Notify("listen_failed", "critical", "server listen failed")
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	cancelSweep()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	logger.Info("server shutting down")
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err.Error())
	}
}