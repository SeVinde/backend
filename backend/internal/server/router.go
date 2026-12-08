// Package server builds the Gin engine and registers every HTTP module.
package server

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"sevinde/internal/app"
	"sevinde/internal/auth"
	"sevinde/internal/handlers/admin"
	authh "sevinde/internal/handlers/auth"
	captchah "sevinde/internal/handlers/captcha"
	"sevinde/internal/handlers/categories"
	"sevinde/internal/handlers/chat"
	"sevinde/internal/handlers/cities"
	"sevinde/internal/handlers/favorites"
	"sevinde/internal/handlers/listings"
	"sevinde/internal/handlers/notifications"
	"sevinde/internal/handlers/pages"
	"sevinde/internal/handlers/searches"
	"sevinde/internal/handlers/source"
	"sevinde/internal/handlers/users"
	"sevinde/internal/httpx"
	"sevinde/internal/serialize"
)

// Version is reported by /healthz (override with -ldflags "-X sevinde/internal/server.Version=...").
var Version = "dev"

// Deps is an alias of app.Deps (kept here for convenience).
type Deps = app.Deps

// New builds the HTTP engine: CORS, recovery, logger, /healthz, /uploads,
// /admin SPA (when ADMIN_DIR is set) and every /api/v1 module.
func New(deps Deps) *gin.Engine {
	auth.SetSecret(deps.Cfg.JWTSecret)
	serialize.SetBaseURL(deps.Cfg.PublicBaseURL)

	r := gin.New()
	r.Use(gin.Recovery())
	if gin.Mode() != gin.TestMode {
		r.Use(gin.Logger())
	}
	r.Use(cors.New(corsConfig(deps.Cfg.CORSOrigins)))
	r.MaxMultipartMemory = 16 << 20

	r.GET("/healthz", func(c *gin.Context) {
		dbStatus := "ok"
		if sqlDB, err := deps.DB.DB(); err != nil || sqlDB.PingContext(c.Request.Context()) != nil {
			dbStatus = "error"
		}
		status := http.StatusOK
		if dbStatus != "ok" {
			status = http.StatusServiceUnavailable
		}
		c.JSON(status, gin.H{"status": "ok", "db": dbStatus, "version": Version})
	})

	if deps.Cfg.UploadDir != "" {
		r.Static("/uploads", deps.Cfg.UploadDir)
	}
	if deps.Cfg.AdminDir != "" {
		mountAdmin(r, deps.Cfg.AdminDir)
	}

	api := r.Group("/api/v1")
	// AGPL-3.0 secțiunea 13: fiecare răspuns API indică codul sursă (vezi NOTICE).
	api.Use(source.Header())
	source.Register(api, deps)
	authh.Register(api, deps)
	admin.Register(api, deps)
	categories.Register(api, deps)
	cities.Register(api, deps)
	captchah.Register(api, deps)
	chat.Register(api, deps)
	notifications.Register(api, deps)
	listings.Register(api, deps)
	favorites.Register(api, deps)
	searches.Register(api, deps)
	users.Register(api, deps)
	pages.Register(api, deps)

	// Module înregistrate de alți agenți: listings, favorites, searches, users,
	// chat, notifications, admin – fiecare expune
	// Register(api *gin.RouterGroup, deps Deps) (Deps = app.Deps) și se adaugă aici, ex.:
	//
	//	listings.Register(api, deps)
	//	favorites.Register(api, deps)
	//	searches.Register(api, deps)
	//	users.Register(api, deps)
	//	chat.Register(api, deps)
	//	notifications.Register(api, deps)
	//	admin.Register(api, deps)

	r.NoRoute(func(c *gin.Context) {
		httpx.NotFound(c, "Ruta nu există")
	})
	return r
}

func corsConfig(origins []string) cors.Config {
	cfg := cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length", "Retry-After", source.HeaderName},
		MaxAge:           12 * time.Hour,
		AllowCredentials: false,
	}
	all := len(origins) == 0
	for _, o := range origins {
		if o == "*" {
			all = true
		}
	}
	if all {
		cfg.AllowAllOrigins = true
	} else {
		cfg.AllowOrigins = origins
	}
	return cfg
}

// mountAdmin serves the admin SPA build at /admin with index.html fallback.
func mountAdmin(r *gin.Engine, dir string) {
	index := filepath.Join(dir, "index.html")
	serve := func(c *gin.Context) {
		rel := strings.TrimPrefix(path.Clean("/"+c.Param("filepath")), "/")
		if rel != "" {
			full := filepath.Join(dir, filepath.FromSlash(rel))
			if st, err := os.Stat(full); err == nil && !st.IsDir() {
				if strings.HasPrefix(rel, "assets/") {
					// Vite emits content-hashed file names under assets/.
					c.Header("Cache-Control", "public, max-age=31536000, immutable")
				}
				c.File(full)
				return
			}
			if strings.HasPrefix(rel, "assets/") {
				// A missing bundle must not fall back to index.html (it would be parsed as JS/CSS).
				httpx.NotFound(c, "Fișier inexistent")
				return
			}
		}
		// SPA fallback: client-side routes (/admin/listings, /admin/users?view=3, …).
		c.Header("Cache-Control", "no-cache")
		c.File(index)
	}
	r.GET("/admin", func(c *gin.Context) { c.Redirect(http.StatusMovedPermanently, "/admin/") })
	r.GET("/admin/*filepath", serve)
	r.HEAD("/admin/*filepath", serve)
}
