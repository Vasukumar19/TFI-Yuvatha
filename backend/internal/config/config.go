package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

// Config holds environment-derived runtime settings.
type Config struct {
	Port                  string
	AppEnv                string
	DatabaseURL           string
	DBMaxConns            int
	RedisURL              string
	CORSAllowedOrigins    []string
	CookieSecure          bool
	GoogleClientID        string
	GuestRateLimitPerHour int
	WSConnLimitPerMin     int
	BotStartLimitPerMin   int
	BattleTickWorkers     int
	BotThinkMinMs         int
	BotThinkMaxMs         int
	SweeperIntervalSec    int
	QueueIdlePollSec      int
	StaticDir             string
	AlertWebhookURL       string
	MetricsToken          string
}

func Load() Config {
	origins := strings.Split(envOr("CORS_ALLOWED_ORIGINS", "http://localhost:5173"), ",")
	cleaned := make([]string, 0, len(origins))
	for _, o := range origins {
		if trimmed := strings.TrimSpace(o); trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	botMin := envIntAllowZero("BOT_THINK_MIN_MS", 3000)
	botMax := envIntAllowZero("BOT_THINK_MAX_MS", 5000)
	if botMax < botMin {
		botMax = botMin
	}
	return Config{
		Port:                  envOr("PORT", "8080"),
		AppEnv:                envOr("APP_ENV", "development"),
		DatabaseURL:           os.Getenv("DATABASE_URL"),
		DBMaxConns:            envInt("DB_MAX_CONNS", 32),
		RedisURL:              os.Getenv("REDIS_URL"),
		CORSAllowedOrigins:    cleaned,
		CookieSecure:          envBool("COOKIE_SECURE", false),
		GoogleClientID:        strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID")),
		GuestRateLimitPerHour: envInt("GUEST_RATE_LIMIT_PER_HOUR", 20),
		WSConnLimitPerMin:     envInt("WS_CONN_LIMIT_PER_MIN", 60),
		BotStartLimitPerMin:   envInt("BOT_START_LIMIT_PER_MIN", 15),
		BattleTickWorkers:     envInt("BATTLE_TICK_WORKERS", 24),
		BotThinkMinMs:         botMin,
		BotThinkMaxMs:         botMax,
		SweeperIntervalSec:    envInt("SWEEPER_INTERVAL_SEC", 30),
		QueueIdlePollSec:      envIntAllowZero("QUEUE_IDLE_POLL_SEC", 60),
		StaticDir:             strings.TrimSpace(os.Getenv("STATIC_DIR")),
		AlertWebhookURL:       strings.TrimSpace(os.Getenv("ALERT_WEBHOOK_URL")),
		MetricsToken:          strings.TrimSpace(os.Getenv("METRICS_TOKEN")),
	}
}

// ValidateProduction refuses unsafe defaults when APP_ENV=production.
func (c Config) ValidateProduction() error {
	if strings.ToLower(c.AppEnv) != "production" {
		return nil
	}
	if !c.CookieSecure {
		return errors.New("COOKIE_SECURE must be true in production")
	}
	if strings.TrimSpace(c.DatabaseURL) == "" || strings.Contains(c.DatabaseURL, "change_me_local_only") {
		return errors.New("DATABASE_URL must be set with a strong non-default password in production")
	}
	if strings.TrimSpace(c.RedisURL) == "" {
		return errors.New("REDIS_URL must be set in production")
	}
	if len(c.CORSAllowedOrigins) == 0 {
		return errors.New("CORS_ALLOWED_ORIGINS must be explicitly configured in production")
	}
	for _, o := range c.CORSAllowedOrigins {
		if o == "*" || strings.HasPrefix(o, "http://localhost") || strings.HasPrefix(o, "http://127.0.0.1") {
			return errors.New("CORS_ALLOWED_ORIGINS cannot contain '*' or localhost in production")
		}
	}
	return nil
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if v == "" {
		return fallback
	}
	return v == "true" || v == "1" || v == "yes"
}

func envInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func envIntAllowZero(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return fallback
	}
	return n
}