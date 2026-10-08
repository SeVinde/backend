package models

import "time"

// Page is a static content page (terms, privacy policy, help, about) shown by
// the apps via GET /pages and GET /pages/:slug. Body is Markdown.
type Page struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Slug        string    `gorm:"size:120;not null;uniqueIndex" json:"slug"`
	Title       string    `gorm:"size:200;not null" json:"title"`
	Body        string    `gorm:"type:text;not null" json:"body"`
	IsPublished bool      `gorm:"not null;default:true" json:"is_published"`
	SortOrder   int       `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
