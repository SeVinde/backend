// Package pages serves the public content pages (terms, privacy, help,
// about): GET /pages and GET /pages/:slug. Only published pages are visible;
// pages are edited from the admin (table "pages").
package pages

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/app"
	"sevinde/internal/httpx"
	"sevinde/internal/models"
	"sevinde/internal/serialize"
)

// Register mounts GET /pages and GET /pages/:slug (public).
func Register(api *gin.RouterGroup, deps app.Deps) {
	h := &handler{deps: deps}
	api.GET("/pages", h.list)
	api.GET("/pages/:slug", h.get)
}

type handler struct {
	deps app.Deps
}

func (h *handler) db(c *gin.Context) *gorm.DB { return h.deps.DB.WithContext(c.Request.Context()) }

func (h *handler) list(c *gin.Context) {
	var pages []models.Page
	if err := h.db(c).Select("slug, title, sort_order").Where("is_published = ?", true).
		Order("sort_order, id").Find(&pages).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	items := make([]gin.H, 0, len(pages))
	for _, p := range pages {
		items = append(items, gin.H{"slug": p.Slug, "title": p.Title, "sort_order": p.SortOrder})
	}
	httpx.OK(c, http.StatusOK, gin.H{"items": items})
}

func (h *handler) get(c *gin.Context) {
	slug := strings.ToLower(strings.TrimSpace(c.Param("slug")))
	var p models.Page
	err := h.db(c).Where("slug = ? AND is_published = ?", slug, true).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		httpx.NotFound(c, "Pagina nu a fost găsită")
		return
	}
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, gin.H{
		"slug": p.Slug, "title": p.Title, "body": p.Body, "updated_at": serialize.Time(p.UpdatedAt),
	})
}
