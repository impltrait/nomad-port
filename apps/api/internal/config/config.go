package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env                string
	HTTPAddr           string
	DBWriterDSN        string
	DBReaderDSN        string
	DBMaxConns         int32
	DBMinConns         int32
	DBExecMode         string // cache_describe | simple_protocol | cache_statement
	RedisAddr          string
	RedisPassword      string
	RedisDB            int
	JWTSecret          string
	JWTTTL             time.Duration
	CORSAllowedOrigins []string
	WebRevalidateURL   string
	RevalidateSecret   string
	RateLimitReadRPM   int
	RateLimitWriteRPM  int
	L2CacheMaxCost     int64
	L2CacheDefaultTTL  time.Duration
}

func Load() (*Config, error) {
	ttlHours := getEnvInt("JWT_TTL_HOURS", 72)
	l2TTLSec := getEnvInt("L2_CACHE_DEFAULT_TTL_SEC", 30)

	cfg := &Config{
		Env:                getEnv("ENV", "development"),
		HTTPAddr:           getEnv("HTTP_ADDR", ":8080"),
		DBWriterDSN:        getEnv("DB_WRITER_DSN", "postgres://remotecn:remotecn_dev@localhost:6432/remotecn?sslmode=disable"),
		DBReaderDSN:        getEnv("DB_READER_DSN", ""),
		DBMaxConns:         int32(getEnvInt("DB_MAX_CONNS", 20)),
		DBMinConns:         int32(getEnvInt("DB_MIN_CONNS", 2)),
		DBExecMode:         getEnv("DB_EXEC_MODE", "cache_describe"),
		RedisAddr:          getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:      getEnv("REDIS_PASSWORD", ""),
		RedisDB:            getEnvInt("REDIS_DB", 0),
		JWTSecret:          getEnv("JWT_SECRET", "remotecn-dev-secret-change-in-production"),
		JWTTTL:             time.Duration(ttlHours) * time.Hour,
		CORSAllowedOrigins: splitCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
		WebRevalidateURL:   getEnv("WEB_REVALIDATE_URL", "http://localhost:3000/api/revalidate"),
		RevalidateSecret:   getEnv("REVALIDATE_SECRET", "remotecn-revalidate-dev"),
		RateLimitReadRPM:   getEnvInt("RATE_LIMIT_READ_RPM", 120),
		RateLimitWriteRPM:  getEnvInt("RATE_LIMIT_WRITE_RPM", 20),
		L2CacheMaxCost:     int64(getEnvInt("L2_CACHE_MAX_COST", 64*1024*1024)),
		L2CacheDefaultTTL:  time.Duration(l2TTLSec) * time.Second,
	}

	if cfg.DBReaderDSN == "" {
		cfg.DBReaderDSN = cfg.DBWriterDSN
	}

	if cfg.Env == "production" && len(cfg.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 bytes in production")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}
