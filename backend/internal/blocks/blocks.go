// Package blocks answers "did one user block another" (models.UserBlock).
// A block in either direction forbids contact between the two users
// (new conversations, messages, offers – see internal/handlers/chat).
package blocks

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/httpx"
	"sevinde/internal/models"
)

// Error code and message of the 403 answered when users blocked each other.
const (
	Code    = "blocked"
	Message = "Nu poți contacta acest utilizator"
)

// Exists reports whether a blocked b or b blocked a. Database errors count
// as "not blocked".
func Exists(db *gorm.DB, a, b uint) bool {
	if a == 0 || b == 0 || a == b {
		return false
	}
	var n int64
	db.Model(&models.UserBlock{}).
		Where("(blocker_id = ? AND blocked_id = ?) OR (blocker_id = ? AND blocked_id = ?)", a, b, b, a).
		Count(&n)
	return n > 0
}

// Has reports whether blocker blocked blocked (one direction only).
func Has(db *gorm.DB, blocker, blocked uint) bool {
	if blocker == 0 || blocked == 0 {
		return false
	}
	var n int64
	db.Model(&models.UserBlock{}).Where("blocker_id = ? AND blocked_id = ?", blocker, blocked).Count(&n)
	return n > 0
}

// BlockedBy returns a subquery selecting the ids blocked by blocker, usable
// as q.Where("seller_id NOT IN (?)", blocks.BlockedBy(db, uid)).
func BlockedBy(db *gorm.DB, blocker uint) *gorm.DB {
	return db.Model(&models.UserBlock{}).Select("blocked_id").Where("blocker_id = ?", blocker)
}

// Abort writes 403 {"error":{"code":"blocked","message":Message}}.
func Abort(c *gin.Context) {
	httpx.Error(c, http.StatusForbidden, Code, Message)
}
