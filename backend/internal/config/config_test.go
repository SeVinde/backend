package config

import "testing"

func TestDefaults(t *testing.T) {
	for _, k := range []string{"APP_ENV", "PORT", "DB_DRIVER", "DB_DSN", "JWT_SECRET", "PUBLIC_BASE_URL", "UPLOAD_DIR",
		"RECAPTCHA_SITE_KEY", "RECAPTCHA_SECRET_KEY", "CAPTCHA_ENABLED", "CORS_ORIGINS", "ADMIN_DIR", "AUTH_RATE_LIMIT", "SEED_ON_START"} {
		t.Setenv(k, "")
	}
	cfg, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8080" || cfg.DBDriver != "sqlite" || cfg.DBDSN != "./data/sevinde.db" || cfg.PublicBaseURL != "http://localhost:8080" ||
		cfg.UploadDir != "./data/uploads" || !cfg.CaptchaEnabled || len(cfg.CORSOrigins) != 1 || cfg.CORSOrigins[0] != "*" ||
		cfg.AdminDir != "" || cfg.SeedOnStart || cfg.JWTSecret != DevJWTSecret || cfg.AuthRateLimit != 10 || cfg.RecaptchaSiteKey != TestRecaptchaSiteKey {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestProductionRequiresSecret(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", "")
	if _, err := FromEnv(); err == nil {
		t.Fatal("expected error")
	}
	t.Setenv("JWT_SECRET", "s3cret")
	t.Setenv("CAPTCHA_ENABLED", "false")
	t.Setenv("CORS_ORIGINS", "https://a.ro, https://b.ro")
	cfg, err := FromEnv()
	if err != nil || cfg.CaptchaEnabled || len(cfg.CORSOrigins) != 2 || cfg.RecaptchaSecretKey != "" {
		t.Fatalf("cfg = %+v err = %v", cfg, err)
	}
}

func TestSeedOnStart(t *testing.T) {
	t.Setenv("SEED_ON_START", "true")
	cfg, err := FromEnv()
	if err != nil || !cfg.SeedOnStart {
		t.Fatalf("cfg = %+v err = %v", cfg, err)
	}
}
