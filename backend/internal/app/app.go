// Package app holds the dependencies shared by all HTTP modules. It must not
// import any handler package (handlers import app, server imports both).
package app

import (
	"gorm.io/gorm"

	"sevinde/internal/captcha"
	"sevinde/internal/config"
	"sevinde/internal/storage"
)

// Deps is passed to every module's Register(api *gin.RouterGroup, deps app.Deps).
type Deps struct {
	DB      *gorm.DB
	Cfg     *config.Config
	Storage storage.Storage
	Captcha captcha.Verifier
}
