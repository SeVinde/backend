package main

import (
	"gorm.io/gorm"

	"sevinde/internal/config"
	"sevinde/internal/models"
)

// seedListings seeds ~30 demo listings with generated images.
//
// TODO(listings agent): implement idempotently (e.g. upsert by `ref`). users is
// keyed by the email local part: "admin", "ioana", "radu", "andrei", "ana",
// "mihai", "elena". Categories exist already (look them up by slug, e.g.
// "telefoane", "biciclete", "mobilier"). Write images under cfg.UploadDir and
// store their URL as "/uploads/<path>".
func seedListings(db *gorm.DB, cfg *config.Config, users map[string]models.User) error {
	_, _, _ = db, cfg, users
	return nil
}
