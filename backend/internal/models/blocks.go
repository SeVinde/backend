package models

import "time"

// UserBlock records that BlockerID blocked BlockedID; unique (blocker_id,
// blocked_id). A block in either direction prevents contact (conversations,
// messages, offers) between the two users (see internal/blocks).
type UserBlock struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	BlockerID uint      `gorm:"not null;uniqueIndex:idx_user_blocks_pair" json:"blocker_id"`
	Blocker   *User     `gorm:"foreignKey:BlockerID;constraint:OnDelete:CASCADE" json:"-"`
	BlockedID uint      `gorm:"not null;uniqueIndex:idx_user_blocks_pair;index" json:"blocked_id"`
	Blocked   *User     `gorm:"foreignKey:BlockedID;constraint:OnDelete:CASCADE" json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
