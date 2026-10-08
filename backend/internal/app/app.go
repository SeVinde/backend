// Package app holds the dependencies shared by all HTTP modules. It must not
// import any handler package (handlers import app, server imports both).
package app

import (
	"gorm.io/gorm"

	"sevinde/internal/captcha"
	"sevinde/internal/config"
	"sevinde/internal/mailer"
	"sevinde/internal/storage"
)

// Deps is passed to every module's Register(api *gin.RouterGroup, deps app.Deps).
type Deps struct {
	DB      *gorm.DB
	Cfg     *config.Config
	Storage storage.Storage
	Captcha captcha.Verifier
	// Mailer sends e-mails (verification codes, password resets). nil-safe:
	// use deps.Mail(), which falls back to mailer.LogMailer.
	Mailer mailer.Mailer
}

// Mail returns d.Mailer, or a LogMailer when it is nil.
func (d Deps) Mail() mailer.Mailer { return mailer.OrLog(d.Mailer) }
