package users

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"sevinde/internal/auth"
	"sevinde/internal/httpx"
	"sevinde/internal/models"
	"sevinde/internal/serialize"
)

// blockUser: POST /users/:id/block → 200 {user_id, blocked:true} (idempotent).
// Self → 422 fields.id; unknown user → 404.
func (h *handler) blockUser(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	me := auth.UserID(c)
	if id == me {
		httpx.ValidationError(c, map[string]string{"id": "Nu te poți bloca pe tine"})
		return
	}
	db := h.db(c)
	var u models.User
	if err := db.First(&u, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httpx.NotFound(c, "Utilizatorul nu a fost găsit")
		} else {
			httpx.Internal(c, err)
		}
		return
	}
	b := models.UserBlock{BlockerID: me, BlockedID: id}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&b).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, gin.H{"user_id": id, "blocked": true})
}

// unblockUser: DELETE /users/:id/block → 200 {user_id, blocked:false} (idempotent).
func (h *handler) unblockUser(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	if err := h.db(c).Where("blocker_id = ? AND blocked_id = ?", auth.UserID(c), id).
		Delete(&models.UserBlock{}).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, gin.H{"user_id": id, "blocked": false})
}

// myBlocks: GET /users/me/blocks → {items:[User public]} (most recent block
// first; stats are zero).
func (h *handler) myBlocks(c *gin.Context) {
	db := h.db(c)
	var rows []models.UserBlock
	if err := db.Preload("Blocked", func(tx *gorm.DB) *gorm.DB { return tx.Unscoped() }).
		Where("blocker_id = ?", auth.UserID(c)).Order("id DESC").Find(&rows).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	items := make([]gin.H, 0, len(rows))
	for i := range rows {
		if rows[i].Blocked != nil {
			items = append(items, serialize.User(rows[i].Blocked, nil))
		}
	}
	httpx.OK(c, http.StatusOK, gin.H{"items": items})
}

// reportUser: POST /users/:id/report {reason, details} → 201. Nu pe sine (403), un raport per user raportat (409).
func (h *handler) reportUser(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	me := auth.UserID(c)
	if id == me {
		httpx.Forbidden(c, "Nu te poți raporta pe tine")
		return
	}
	var req struct {
		Reason  string `json:"reason"`
		Details string `json:"details"`
	}
	if !httpx.BindJSON(c, &req) {
		return
	}
	req.Reason = strings.TrimSpace(req.Reason)
	req.Details = strings.TrimSpace(req.Details)
	errs := map[string]string{}
	if !models.In(req.Reason, models.ReportReasons) {
		errs["reason"] = "Alege un motiv (scam, harassment, spam, fake, other)"
	}
	if len([]rune(req.Details)) > 1000 {
		errs["details"] = "Maxim 1000 de caractere"
	}
	if len(errs) > 0 {
		httpx.ValidationError(c, errs)
		return
	}
	db := h.db(c)
	var u models.User
	if err := db.First(&u, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httpx.NotFound(c, "Utilizatorul nu a fost găsit")
		} else {
			httpx.Internal(c, err)
		}
		return
	}
	var n int64
	if err := db.Model(&models.Report{}).Where("reported_user_id = ? AND reporter_id = ?", id, me).Count(&n).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	if n > 0 {
		httpx.Conflict(c, "Ai raportat deja acest utilizator")
		return
	}
	r := models.Report{ReportedUserID: &id, ReporterID: me, Reason: req.Reason, Details: req.Details, Status: models.ReportStatusOpen}
	if err := db.Create(&r).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	httpx.OK(c, http.StatusCreated, gin.H{
		"id": r.ID, "reported_user_id": id, "reason": r.Reason, "details": r.Details,
		"status": r.Status, "created_at": serialize.Time(r.CreatedAt),
	})
}
