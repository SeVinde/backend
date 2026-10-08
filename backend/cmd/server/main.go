// Command server starts the SeVinde REST API.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"sevinde/internal/app"
	"sevinde/internal/captcha"
	"sevinde/internal/config"
	"sevinde/internal/db"
	"sevinde/internal/jobs"
	"sevinde/internal/mailer"
	"sevinde/internal/seed"
	"sevinde/internal/server"
	"sevinde/internal/storage"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	gdb, err := db.Open(cfg)
	if err != nil {
		log.Fatal(err)
	}
	if err := db.AutoMigrate(gdb); err != nil {
		log.Fatal(err)
	}
	if cfg.SeedOnStart {
		// Idempotent (upsert by email / slug / ref) – safe on every start.
		log.Println("SEED_ON_START=true – seeding demo data…")
		if err := seed.Run(gdb, cfg); err != nil {
			log.Fatal(err)
		}
		log.Println("seed: done")
	}
	st, err := storage.NewLocal(cfg.UploadDir)
	if err != nil {
		log.Fatal(err)
	}
	deps := app.Deps{
		DB:      gdb,
		Cfg:     cfg,
		Storage: st,
		Captcha: captcha.NewGoogle(cfg.RecaptchaSecretKey, cfg.CaptchaEnabled),
		Mailer: mailer.New(mailer.Config{Host: cfg.SMTPHost, Port: cfg.SMTPPort, User: cfg.SMTPUser,
			Pass: cfg.SMTPPass, From: cfg.SMTPFrom}),
	}
	if cfg.SMTPHost == "" {
		log.Println("mailer: SMTP_HOST is not set – e-mails are written to the log")
	}
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           server.New(deps),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("SeVinde API listening on :%s (db=%s, captcha=%v)", cfg.Port, cfg.DBDriver, cfg.CaptchaEnabled)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Listing expiry job: once at start, then every EXPIRY_JOB_INTERVAL (0 = off).
	jobCtx, stopJobs := context.WithCancel(context.Background())
	jobsDone := jobs.Start(jobCtx, gdb, cfg.ExpiryJobInterval)
	if cfg.ExpiryJobInterval > 0 {
		log.Printf("jobs: listing expiry every %s", cfg.ExpiryJobInterval)
	}

	<-ctx.Done()
	log.Println("shutting down…")
	stopJobs()
	<-jobsDone
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	if sqlDB, err := gdb.DB(); err == nil {
		_ = sqlDB.Close()
	}
}
