// Package models contains every GORM model of SeVinde (docs/SPEC.md §2).
//
// Conventions:
//   - ids are uint autoincrement, JSON keys are snake_case;
//   - all timestamps are stored in UTC (db.Open sets gorm NowFunc to UTC);
//   - users and listings are soft-deleted (gorm.DeletedAt);
//   - nullable columns are pointers (*uint, *float64, *time.Time, ...).
package models

import (
	"time"

	"gorm.io/gorm"
)

// ---- enums ---------------------------------------------------------------

// User roles / statuses.
const (
	RoleUser  = "user"
	RoleAdmin = "admin"

	UserStatusActive = "active"
	UserStatusBanned = "banned"
)

// Listing conditions.
const (
	ConditionNew     = "new"
	ConditionLikeNew = "like_new"
	ConditionUsed    = "used"
)

// Listing statuses.
const (
	ListingStatusDraft    = "draft"
	ListingStatusPending  = "pending"
	ListingStatusActive   = "active"
	ListingStatusReserved = "reserved"
	ListingStatusSold     = "sold"
	ListingStatusExpired  = "expired"
	ListingStatusRemoved  = "removed"
)

// Currencies.
const (
	CurrencyRON = "RON"
	CurrencyEUR = "EUR"
)

// Conversation statuses.
const (
	ConversationStatusOpen     = "open"
	ConversationStatusReserved = "reserved"
	ConversationStatusSold     = "sold"
	ConversationStatusClosed   = "closed"
)

// Message types.
const (
	MessageTypeText   = "text"
	MessageTypeOffer  = "offer"
	MessageTypeSystem = "system"
)

// Offer statuses.
const (
	OfferStatusPending   = "pending"
	OfferStatusAccepted  = "accepted"
	OfferStatusDeclined  = "declined"
	OfferStatusCountered = "countered"
	OfferStatusExpired   = "expired"
)

// Report reasons / statuses.
const (
	ReportReasonScam          = "scam"
	ReportReasonProhibited    = "prohibited"
	ReportReasonDuplicate     = "duplicate"
	ReportReasonWrongCategory = "wrong_category"
	ReportReasonOther         = "other"
	ReportReasonHarassment    = "harassment"
	ReportReasonSpam          = "spam"
	ReportReasonFake          = "fake"

	ReportStatusOpen      = "open"
	ReportStatusResolved  = "resolved"
	ReportStatusDismissed = "dismissed"
)

// Notification types.
const (
	NotificationTypeOffer       = "offer"
	NotificationTypeMessage     = "message"
	NotificationTypeSavedSearch = "saved_search"
	NotificationTypeSystem      = "system"
	NotificationTypeListing     = "listing"
)

// Durations used by several modules.
const (
	ListingLifetime  = 60 * 24 * time.Hour // expires_at = published_at + 60 days
	OfferLifetime    = 48 * time.Hour      // offers expire after 48h
	MaxListingImages = 10
)

// Enum value lists (useful for validation and the admin schema).
var (
	Roles                = []string{RoleUser, RoleAdmin}
	UserStatuses         = []string{UserStatusActive, UserStatusBanned}
	Conditions           = []string{ConditionNew, ConditionLikeNew, ConditionUsed}
	ListingStatuses      = []string{ListingStatusDraft, ListingStatusPending, ListingStatusActive, ListingStatusReserved, ListingStatusSold, ListingStatusExpired, ListingStatusRemoved}
	Currencies           = []string{CurrencyRON, CurrencyEUR}
	ConversationStatuses = []string{ConversationStatusOpen, ConversationStatusReserved, ConversationStatusSold, ConversationStatusClosed}
	MessageTypes         = []string{MessageTypeText, MessageTypeOffer, MessageTypeSystem}
	OfferStatuses        = []string{OfferStatusPending, OfferStatusAccepted, OfferStatusDeclined, OfferStatusCountered, OfferStatusExpired}
	ReportReasons        = []string{ReportReasonScam, ReportReasonProhibited, ReportReasonDuplicate, ReportReasonWrongCategory, ReportReasonOther, ReportReasonHarassment, ReportReasonSpam, ReportReasonFake}
	ReportStatuses       = []string{ReportStatusOpen, ReportStatusResolved, ReportStatusDismissed}
	NotificationTypes    = []string{NotificationTypeOffer, NotificationTypeMessage, NotificationTypeSavedSearch, NotificationTypeSystem, NotificationTypeListing}
)

// In reports whether v is one of the allowed values.
func In(v string, allowed []string) bool {
	for _, a := range allowed {
		if a == v {
			return true
		}
	}
	return false
}

// ---- models ---------------------------------------------------------------

// User is an account (soft-deleted).
type User struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	Email         string         `gorm:"size:255;not null;uniqueIndex" json:"email"`
	PasswordHash  string         `gorm:"size:255;not null" json:"-"`
	Name          string         `gorm:"size:80;not null" json:"name"`
	Phone         string         `gorm:"size:40" json:"phone"`
	AvatarURL     string         `gorm:"size:500" json:"avatar_url"`
	Role          string         `gorm:"size:16;not null;default:user;index" json:"role"`
	Status        string         `gorm:"size:16;not null;default:active;index" json:"status"`
	EmailVerified bool           `gorm:"not null;default:false" json:"email_verified"`
	PhoneVerified bool           `gorm:"not null;default:false" json:"phone_verified"`
	City          string         `gorm:"size:100" json:"city"`
	Lat           *float64       `json:"lat"`
	Lng           *float64       `json:"lng"`
	Bio           string         `gorm:"size:1000" json:"bio"`
	LastLoginAt   *time.Time     `json:"last_login_at"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}

// IsAdmin reports whether the user has the admin role.
func (u *User) IsAdmin() bool { return u != nil && u.Role == RoleAdmin }

// IsBanned reports whether the user is banned.
func (u *User) IsBanned() bool { return u != nil && u.Status == UserStatusBanned }

// RefreshToken is an opaque refresh token (only its sha256 hash is stored).
type RefreshToken struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	User      *User     `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	TokenHash string    `gorm:"size:64;not null;uniqueIndex" json:"token_hash"`
	ExpiresAt time.Time `gorm:"not null" json:"expires_at"`
	Revoked   bool      `gorm:"not null;default:false" json:"revoked"`
	UserAgent string    `gorm:"size:255" json:"user_agent"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PasswordReset stores a one-time password reset token (sha256 hash). Not in
// SPEC §2 – added for /auth/forgot-password and /auth/reset-password.
type PasswordReset struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"not null;index" json:"user_id"`
	User      *User      `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	TokenHash string     `gorm:"size:64;not null;uniqueIndex" json:"token_hash"`
	ExpiresAt time.Time  `gorm:"not null" json:"expires_at"`
	UsedAt    *time.Time `json:"used_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// Category is a node of the category tree.
type Category struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	ParentID  *uint      `gorm:"index" json:"parent_id"`
	Parent    *Category  `gorm:"foreignKey:ParentID;constraint:OnDelete:SET NULL" json:"-"`
	Children  []Category `gorm:"foreignKey:ParentID" json:"children,omitempty"`
	Name      string     `gorm:"size:100;not null" json:"name"`
	Slug      string     `gorm:"size:120;not null;uniqueIndex" json:"slug"`
	Icon      string     `gorm:"size:1000" json:"icon"`
	SortOrder int        `gorm:"not null;default:0" json:"sort_order"`
	IsActive  bool       `gorm:"not null;default:true" json:"is_active"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// Listing is a classified ad (soft-deleted).
type Listing struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	UserID         uint       `gorm:"not null;index" json:"user_id"`
	User           User       `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	CategoryID     uint       `gorm:"not null;index" json:"category_id"`
	Category       Category   `gorm:"foreignKey:CategoryID;constraint:OnDelete:RESTRICT" json:"category,omitempty"`
	Title          string     `gorm:"size:80;not null" json:"title"`
	Description    string     `gorm:"type:text;not null" json:"description"`
	Price          float64    `gorm:"not null;default:0;index" json:"price"`
	Currency       string     `gorm:"size:3;not null;default:RON" json:"currency"`
	Condition      string     `gorm:"size:16;not null;default:used" json:"condition"`
	AcceptsOffers  bool       `gorm:"not null;default:false" json:"accepts_offers"`
	Status         string     `gorm:"size:16;not null;default:draft;index" json:"status"`
	City           string     `gorm:"size:100;index" json:"city"`
	Area           string     `gorm:"size:100" json:"area"`
	Lat            float64    `gorm:"index" json:"lat"`
	Lng            float64    `gorm:"index" json:"lng"`
	ViewsCount     int        `gorm:"not null;default:0" json:"views_count"`
	FavoritesCount int        `gorm:"not null;default:0" json:"favorites_count"`
	IsPromoted     bool       `gorm:"not null;default:false;index" json:"is_promoted"`
	PublishedAt    *time.Time `gorm:"index" json:"published_at"`
	ExpiresAt      *time.Time `json:"expires_at"`
	// ExpiryNotifiedAt is set by the expiry job (internal/jobs) when the
	// "expires in N days" warning was sent for the current expires_at.
	ExpiryNotifiedAt *time.Time     `json:"expiry_notified_at"`
	BuyerID          *uint          `gorm:"index" json:"buyer_id"`
	Buyer            *User          `gorm:"foreignKey:BuyerID;constraint:OnDelete:SET NULL" json:"buyer,omitempty"`
	Ref              string         `gorm:"size:20;not null;uniqueIndex" json:"ref"`
	Images           []ListingImage `gorm:"foreignKey:ListingID;constraint:OnDelete:CASCADE" json:"images,omitempty"`
	Specs            []ListingSpec  `gorm:"foreignKey:ListingID;constraint:OnDelete:CASCADE" json:"specs,omitempty"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}

// ListingImage is a photo of a listing (first by sort_order = cover). URL is
// stored relative ("/uploads/...") or absolute (external); serializers turn it
// into an absolute URL.
type ListingImage struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ListingID uint      `gorm:"not null;index" json:"listing_id"`
	URL       string    `gorm:"size:500;not null" json:"url"`
	SortOrder int       `gorm:"not null;default:0" json:"sort_order"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ListingSpec is a key/value specification row of a listing.
type ListingSpec struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ListingID uint      `gorm:"not null;index" json:"listing_id"`
	Key       string    `gorm:"size:80;not null" json:"key"`
	Value     string    `gorm:"size:255;not null" json:"value"`
	SortOrder int       `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Favorite is a saved listing; unique (user_id, listing_id).
type Favorite struct {
	ID        uint     `gorm:"primaryKey" json:"id"`
	UserID    uint     `gorm:"not null;uniqueIndex:idx_favorites_user_listing" json:"user_id"`
	User      *User    `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	ListingID uint     `gorm:"not null;uniqueIndex:idx_favorites_user_listing;index" json:"listing_id"`
	Listing   *Listing `gorm:"constraint:OnDelete:CASCADE" json:"listing,omitempty"`
	// PriceAtSave is the listing price when it was favorited (0 = unknown);
	// GET /favorites reports a price drop against it.
	PriceAtSave float64   `gorm:"not null;default:0" json:"price_at_save"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SavedSearch is a stored search with optional alerts.
type SavedSearch struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	UserID        uint       `gorm:"not null;index" json:"user_id"`
	User          *User      `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	Query         string     `gorm:"size:200" json:"query"`
	CategoryID    *uint      `gorm:"index" json:"category_id"`
	Category      *Category  `gorm:"constraint:OnDelete:SET NULL" json:"category,omitempty"`
	MinPrice      *float64   `json:"min_price"`
	MaxPrice      *float64   `json:"max_price"`
	Condition     *string    `gorm:"size:16" json:"condition"`
	AcceptsOffers *bool      `json:"accepts_offers"`
	City          string     `gorm:"size:100" json:"city"`
	Lat           *float64   `json:"lat"`
	Lng           *float64   `json:"lng"`
	RadiusKm      *float64   `json:"radius_km"`
	AlertsEnabled bool       `gorm:"not null;default:true" json:"alerts_enabled"`
	LastSeenAt    *time.Time `json:"last_seen_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// Conversation is a chat about a listing between a buyer and its seller;
// unique (listing_id, buyer_id).
type Conversation struct {
	ID                 uint       `gorm:"primaryKey" json:"id"`
	ListingID          uint       `gorm:"not null;uniqueIndex:idx_conversations_listing_buyer" json:"listing_id"`
	Listing            Listing    `gorm:"foreignKey:ListingID;constraint:OnDelete:CASCADE" json:"listing,omitempty"`
	BuyerID            uint       `gorm:"not null;uniqueIndex:idx_conversations_listing_buyer;index" json:"buyer_id"`
	Buyer              User       `gorm:"foreignKey:BuyerID;constraint:OnDelete:CASCADE" json:"buyer,omitempty"`
	SellerID           uint       `gorm:"not null;index" json:"seller_id"`
	Seller             User       `gorm:"foreignKey:SellerID;constraint:OnDelete:CASCADE" json:"seller,omitempty"`
	LastMessageAt      *time.Time `gorm:"index" json:"last_message_at"`
	LastMessagePreview string     `gorm:"size:255" json:"last_message_preview"`
	Status             string     `gorm:"size:16;not null;default:open" json:"status"`
	BuyerUnread        int        `gorm:"not null;default:0" json:"buyer_unread"`
	SellerUnread       int        `gorm:"not null;default:0" json:"seller_unread"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// Message is a chat message. SenderID nil = system message.
type Message struct {
	ID             uint          `gorm:"primaryKey" json:"id"`
	ConversationID uint          `gorm:"not null;index" json:"conversation_id"`
	Conversation   *Conversation `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	SenderID       *uint         `gorm:"index" json:"sender_id"`
	Sender         *User         `gorm:"foreignKey:SenderID;constraint:OnDelete:SET NULL" json:"-"`
	Type           string        `gorm:"size:16;not null;default:text" json:"type"`
	Text           string        `gorm:"type:text" json:"text"`
	OfferID        *uint         `gorm:"index" json:"offer_id"`
	Offer          *Offer        `gorm:"foreignKey:OfferID;constraint:OnDelete:SET NULL" json:"offer,omitempty"`
	ReadAt         *time.Time    `json:"read_at"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

// Offer is a price offer inside a conversation. MessageID points to the
// "offer" message (no FK constraint, to avoid a messages<->offers cycle).
type Offer struct {
	ID             uint          `gorm:"primaryKey" json:"id"`
	ConversationID uint          `gorm:"not null;index" json:"conversation_id"`
	Conversation   *Conversation `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	ListingID      uint          `gorm:"not null;index" json:"listing_id"`
	Listing        *Listing      `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	FromUserID     uint          `gorm:"not null;index" json:"from_user_id"`
	FromUser       *User         `gorm:"foreignKey:FromUserID;constraint:OnDelete:CASCADE" json:"-"`
	ToUserID       uint          `gorm:"not null;index" json:"to_user_id"`
	ToUser         *User         `gorm:"foreignKey:ToUserID;constraint:OnDelete:CASCADE" json:"-"`
	Amount         float64       `gorm:"not null" json:"amount"`
	Currency       string        `gorm:"size:3;not null;default:RON" json:"currency"`
	Status         string        `gorm:"size:16;not null;default:pending;index" json:"status"`
	ExpiresAt      time.Time     `json:"expires_at"`
	MessageID      *uint         `gorm:"index" json:"message_id"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

// Review is a rating of a seller; unique (reviewer_id, listing_id).
type Review struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	ListingID  *uint     `gorm:"uniqueIndex:idx_reviews_reviewer_listing" json:"listing_id"`
	Listing    *Listing  `gorm:"constraint:OnDelete:SET NULL" json:"-"`
	ReviewerID uint      `gorm:"not null;uniqueIndex:idx_reviews_reviewer_listing" json:"reviewer_id"`
	Reviewer   *User     `gorm:"foreignKey:ReviewerID;constraint:OnDelete:CASCADE" json:"-"`
	SellerID   uint      `gorm:"not null;index" json:"seller_id"`
	Seller     *User     `gorm:"foreignKey:SellerID;constraint:OnDelete:CASCADE" json:"-"`
	Rating     int       `gorm:"not null" json:"rating"`
	Comment    string    `gorm:"type:text" json:"comment"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Report is a user report about a listing.
type Report struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	ListingID      *uint     `gorm:"index" json:"listing_id"`
	Listing        *Listing  `gorm:"constraint:OnDelete:CASCADE" json:"listing,omitempty"`
	ReportedUserID *uint     `gorm:"index" json:"reported_user_id"`
	ReportedUser   *User     `gorm:"foreignKey:ReportedUserID;constraint:OnDelete:CASCADE" json:"-"`
	ReporterID     uint      `gorm:"not null;index" json:"reporter_id"`
	Reporter       *User     `gorm:"foreignKey:ReporterID;constraint:OnDelete:CASCADE" json:"-"`
	Reason         string    `gorm:"size:32;not null" json:"reason"`
	Details        string    `gorm:"type:text" json:"details"`
	Status         string    `gorm:"size:16;not null;default:open;index" json:"status"`
	ResolvedBy     *uint     `json:"resolved_by"`
	Resolver       *User     `gorm:"foreignKey:ResolvedBy;constraint:OnDelete:SET NULL" json:"-"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Transaction is created when a listing becomes sold.
type Transaction struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ListingID uint      `gorm:"not null;index" json:"listing_id"`
	Listing   *Listing  `gorm:"constraint:OnDelete:CASCADE" json:"listing,omitempty"`
	SellerID  uint      `gorm:"not null;index" json:"seller_id"`
	Seller    *User     `gorm:"foreignKey:SellerID;constraint:OnDelete:CASCADE" json:"-"`
	BuyerID   *uint     `gorm:"index" json:"buyer_id"`
	Buyer     *User     `gorm:"foreignKey:BuyerID;constraint:OnDelete:SET NULL" json:"-"`
	Amount    float64   `gorm:"not null" json:"amount"`
	Currency  string    `gorm:"size:3;not null;default:RON" json:"currency"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Notification is an in-app notification. Data is a JSON string.
type Notification struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"not null;index" json:"user_id"`
	User      *User      `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	Type      string     `gorm:"size:20;not null" json:"type"`
	Title     string     `gorm:"size:200;not null" json:"title"`
	Body      string     `gorm:"type:text" json:"body"`
	Data      string     `gorm:"type:text" json:"data"`
	ReadAt    *time.Time `gorm:"index" json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// All returns one pointer of every model, in migration order.
func All() []any {
	return []any{
		&User{}, &RefreshToken{}, &PasswordReset{}, &Category{},
		&Listing{}, &ListingImage{}, &ListingSpec{}, &Favorite{}, &SavedSearch{},
		&Conversation{}, &Offer{}, &Message{}, &Review{}, &Report{},
		&Transaction{}, &Notification{},
	}
}
