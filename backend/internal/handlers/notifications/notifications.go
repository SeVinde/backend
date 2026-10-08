// Package notifications implements the /notifications routes (docs/SPEC.md
// §3.1). Notifications are created by other modules through internal/notify.
package notifications

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/app"
	"sevinde/internal/auth"
	"sevinde/internal/httpx"
	"sevinde/internal/models"
	"sevinde/internal/notify"
	"sevinde/internal/serialize"
)

// Register mounts GET /notifications, POST /notifications/read-all and
// POST /notifications/:id/read (all authenticated).
func Register(api *gin.RouterGroup, deps app.Deps) {
	h := &handler{db: deps.DB}
	g := api.Group("/notifications", auth.RequireAuth(deps.DB))
	g.GET("", h.list)
	g.POST("/read-all", h.readAll)
	g.POST("/:id/read", h.read)
}

type handler struct {
	db *gorm.DB
}

// Notification serializes a notification; data is decoded from its JSON
// string into an object (null when empty or invalid).
func Notification(n *models.Notification) gin.H {
	var data any
	if n.Data != "" {
		var m map[string]any
		if json.Unmarshal([]byte(n.Data), &m) == nil {
			data = m
		}
	}
	return gin.H{
		"id":         n.ID,
		"type":       n.Type,
		"title":      n.Title,
		"body":       n.Body,
		"data":       data,
		"read_at":    serialize.TimePtr(n.ReadAt),
		"is_read":    n.ReadAt != nil,
		"created_at": serialize.Time(n.CreatedAt),
	}
}

// list: GET /notifications?page&per_page&unread=1 (newest first) →
// {items,total,page,per_page,unread_count}.
func (h *handler) list(c *gin.Context) {
	db := h.db.WithContext(c.Request.Context())
	uid := auth.UserID(c)
	page, perPage := httpx.Paginate(c)

	q := db.Model(&models.Notification{}).Where("user_id = ?", uid)
	if v := c.Query("unread"); v == "1" || v == "true" {
		q = q.Where("read_at IS NULL")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	var rows []models.Notification
	if err := q.Order("created_at DESC, id DESC").Offset(httpx.Offset(page, perPage)).Limit(perPage).Find(&rows).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	items := make([]gin.H, 0, len(rows))
	for i := range rows {
		items = append(items, Notification(&rows[i]))
	}
	resp := httpx.Paged(items, total, page, perPage)
	resp["unread_count"] = notify.UnreadCount(db, uid)
	httpx.OK(c, http.StatusOK, resp)
}

// read: POST /notifications/:id/read → the notification (+ unread_count).
// Other users' notifications are reported as 404.
func (h *handler) read(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	db := h.db.WithContext(c.Request.Context())
	uid := auth.UserID(c)
	var n models.Notification
	if err := db.Where("id = ? AND user_id = ?", id, uid).First(&n).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httpx.NotFound(c, "Notificarea nu a fost găsită")
			return
		}
		httpx.Internal(c, err)
		return
	}
	if n.ReadAt == nil {
		now := time.Now().UTC()
		if err := db.Model(&n).Update("read_at", now).Error; err != nil {
			httpx.Internal(c, err)
			return
		}
		n.ReadAt = &now
	}
	resp := Notification(&n)
	resp["unread_count"] = notify.UnreadCount(db, uid)
	httpx.OK(c, http.StatusOK, resp)
}

// readAll: POST /notifications/read-all → {updated, unread_count: 0}.
func (h *handler) readAll(c *gin.Context) {
	db := h.db.WithContext(c.Request.Context())
	res := db.Model(&models.Notification{}).
		Where("user_id = ? AND read_at IS NULL", auth.UserID(c)).
		Update("read_at", time.Now().UTC())
	if res.Error != nil {
		httpx.Internal(c, res.Error)
		return
	}
	httpx.OK(c, http.StatusOK, gin.H{"updated": res.RowsAffected, "unread_count": 0})
}
