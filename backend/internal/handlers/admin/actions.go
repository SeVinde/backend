package admin

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/auth"
	"sevinde/internal/httpx"
	"sevinde/internal/models"
)

// action loads row :id of table, runs fn inside a transaction and responds
// with the fresh row. fn may write an error response and return handled=true.
func (h *handler) action(c *gin.Context, table string, fn func(tx *gorm.DB, m any) (handled bool, err error)) {
	t := registry[table]
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	m := h.load(c, t, id, false)
	if m == nil {
		return
	}
	handled := false
	err := h.db(c).Transaction(func(tx *gorm.DB) error {
		var err error
		handled, err = fn(tx, m)
		return err
	})
	if handled {
		return
	}
	if err != nil {
		dbError(c, err)
		return
	}
	if fresh := h.load(c, t, id, true); fresh != nil {
		h.respondRow(c, t, fresh, http.StatusOK)
	}
}

func (h *handler) userBan(c *gin.Context) {
	h.action(c, "users", func(tx *gorm.DB, m any) (bool, error) {
		u := m.(*models.User)
		if u.ID == auth.UserID(c) {
			httpx.ValidationError(c, map[string]string{"id": "Nu te poți bloca singur"})
			return true, nil
		}
		if err := tx.Unscoped().Model(u).Update("status", models.UserStatusBanned).Error; err != nil {
			return false, err
		}
		return false, auth.RevokeAllRefreshTokens(tx, u.ID)
	})
}

func (h *handler) userUnban(c *gin.Context) {
	h.action(c, "users", func(tx *gorm.DB, m any) (bool, error) {
		return false, tx.Unscoped().Model(m).Update("status", models.UserStatusActive).Error
	})
}

func (h *handler) userMakeAdmin(c *gin.Context) {
	h.action(c, "users", func(tx *gorm.DB, m any) (bool, error) {
		return false, tx.Unscoped().Model(m).Update("role", models.RoleAdmin).Error
	})
}

func (h *handler) listingApprove(c *gin.Context) {
	h.action(c, "listings", func(tx *gorm.DB, m any) (bool, error) {
		l := m.(*models.Listing)
		if l.Status == models.ListingStatusActive || l.Status == models.ListingStatusSold {
			httpx.Conflict(c, "Anunțul are deja statusul „"+l.Status+"”")
			return true, nil
		}
		now := time.Now().UTC()
		return false, tx.Unscoped().Model(l).Updates(map[string]any{
			"status":       models.ListingStatusActive,
			"published_at": now,
			"expires_at":   now.Add(models.ListingLifetime),
		}).Error
	})
}

func (h *handler) listingRemove(c *gin.Context) {
	h.action(c, "listings", func(tx *gorm.DB, m any) (bool, error) {
		return false, tx.Unscoped().Model(m).Update("status", models.ListingStatusRemoved).Error
	})
}

func (h *handler) listingPromote(c *gin.Context) {
	h.action(c, "listings", func(tx *gorm.DB, m any) (bool, error) {
		l := m.(*models.Listing)
		return false, tx.Unscoped().Model(l).Update("is_promoted", !l.IsPromoted).Error
	})
}

func (h *handler) reportResolve(c *gin.Context) { h.reportSet(c, models.ReportStatusResolved) }
func (h *handler) reportDismiss(c *gin.Context) { h.reportSet(c, models.ReportStatusDismissed) }

func (h *handler) reportSet(c *gin.Context, status string) {
	adminID := auth.UserID(c)
	h.action(c, "reports", func(tx *gorm.DB, m any) (bool, error) {
		return false, tx.Model(m).Updates(map[string]any{"status": status, "resolved_by": adminID}).Error
	})
}
