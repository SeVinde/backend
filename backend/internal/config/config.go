// Package config loads the application configuration from environment
// variables (optionally from a .env file).
package config

import (
	"errors"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// DevJWTSecret is used when JWT_SECRET is missing outside production.
const DevJWTSecret = "sevinde-dev-insecure-secret-change-me"

// Google reCAPTCHA v2 public test keys (used as dev defaults).
const (
	TestRecaptchaSiteKey   = "6LeIxAcTAAAAAJcZVRqyHh71UMIEGNQ_MXjiZKhI"
	TestRecaptchaSecretKey = "6LeIxAcTAAAAAGG-vFI1TnRWxMZNFuojJ4WifJWe"
)

// Config holds every runtime setting of the backend (see docs/SPEC.md §4).
type Config struct {
	Env                string // APP_ENV: development (default) | production | test
	Port               string
	DBDriver           string // sqlite | postgres
	DBDSN              string
	JWTSecret          string
	PublicBaseURL      string // without trailing slash
	UploadDir          string
	RecaptchaSiteKey   string
	RecaptchaSecretKey string
	CaptchaEnabled     bool
	CORSOrigins        []string
	AdminDir           string
	// SeedOnStart runs the idempotent demo seed (internal/seed) at server start.
	SeedOnStart bool
	// AuthRateLimit is the number of POST /auth/* requests allowed per minute per IP.
	AuthRateLimit int
}

// IsProduction reports whether APP_ENV=production.
func (c *Config) IsProduction() bool { return c.Env == "production" }

// Load reads .env (if present) and the process environment.
func Load() (*Config, error) {
	_ = godotenv.Load() // optional
	return FromEnv()
}

// FromEnv builds a Config from the current environment only.
func FromEnv() (*Config, error) {
	cfg := &Config{
		Env:                get("APP_ENV", "development"),
		Port:               get("PORT", "8080"),
		DBDriver:           strings.ToLower(get("DB_DRIVER", "sqlite")),
		DBDSN:              get("DB_DSN", "./data/sevinde.db"),
		JWTSecret:          os.Getenv("JWT_SECRET"),
		PublicBaseURL:      strings.TrimRight(get("PUBLIC_BASE_URL", "http://localhost:8080"), "/"),
		UploadDir:          get("UPLOAD_DIR", "./data/uploads"),
		RecaptchaSiteKey:   os.Getenv("RECAPTCHA_SITE_KEY"),
		RecaptchaSecretKey: os.Getenv("RECAPTCHA_SECRET_KEY"),
		CaptchaEnabled:     getBool("CAPTCHA_ENABLED", true),
		CORSOrigins:        splitList(get("CORS_ORIGINS", "*")),
		AdminDir:           os.Getenv("ADMIN_DIR"),
		SeedOnStart:        getBool("SEED_ON_START", false),
		AuthRateLimit:      getInt("AUTH_RATE_LIMIT", 10),
	}
	if cfg.DBDriver != "sqlite" && cfg.DBDriver != "postgres" {
		return nil, errors.New("config: DB_DRIVER must be sqlite or postgres")
	}
	// Outside production default to Google's public reCAPTCHA test keys (always pass).
	if !cfg.IsProduction() && cfg.RecaptchaSiteKey == "" && cfg.RecaptchaSecretKey == "" {
		cfg.RecaptchaSiteKey = TestRecaptchaSiteKey
		cfg.RecaptchaSecretKey = TestRecaptchaSecretKey
	}
	if cfg.JWTSecret == "" {
		if cfg.IsProduction() {
			return nil, errors.New("config: JWT_SECRET is required in production")
		}
		log.Println("WARNING: JWT_SECRET is not set – using an insecure development secret")
		cfg.JWTSecret = DevJWTSecret
	}
	return cfg, nil
}

func get(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return def
}

func getBool(key string, def bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return def
	}
	b, err := strconv.ParseBool(strings.TrimSpace(v))
	if err != nil {
		return def
	}
	return b
}

func getInt(key string, def int) int {
	v, ok := os.LookupEnv(key)
	if !ok {
		return def
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return def
	}
	return n
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
