package models

import "time"

// EmailVerification is the pending e-mail verification code of a user (one
// row per user; only the sha256 hash of the 6-digit code is stored).
type EmailVerification struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;uniqueIndex" json:"user_id"`
	User      *User     `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	CodeHash  string    `gorm:"size:64;not null" json:"code_hash"`
	ExpiresAt time.Time `gorm:"not null" json:"expires_at"`
	Attempts  int       `gorm:"not null;default:0" json:"attempts"`
	// SentAt is the time the current code was e-mailed (resend rate limit).
	SentAt    time.Time `gorm:"not null" json:"sent_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
