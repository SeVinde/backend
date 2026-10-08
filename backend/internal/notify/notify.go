// Package notify creates in-app notifications (models.Notification). It has no
// HTTP dependencies so any module (chat, listings, searches, admin) can use it,
// also inside a db.Transaction (pass the tx).
package notify

import (
	"encoding/json"
	"fmt"

	"gorm.io/gorm"

	"sevinde/internal/models"
)

// Create stores a notification for userID. typ must be one of
// models.NotificationTypes; data (optional) is stored as a JSON string.
// userID 0 is a no-op.
func Create(db *gorm.DB, userID uint, typ, title, body string, data map[string]any) error {
	if userID == 0 {
		return nil
	}
	if !models.In(typ, models.NotificationTypes) {
		return fmt.Errorf("notify: invalid notification type %q", typ)
	}
	raw := ""
	if len(data) > 0 {
		b, err := json.Marshal(data)
		if err != nil {
			return fmt.Errorf("notify: marshal data: %w", err)
		}
		raw = string(b)
	}
	n := models.Notification{UserID: userID, Type: typ, Title: title, Body: body, Data: raw}
	return db.Create(&n).Error
}

// UnreadCount returns the number of unread notifications of userID.
func UnreadCount(db *gorm.DB, userID uint) int64 {
	var n int64
	db.Model(&models.Notification{}).Where("user_id = ? AND read_at IS NULL", userID).Count(&n)
	return n
}
