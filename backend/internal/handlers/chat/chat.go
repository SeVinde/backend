// Package chat implements conversations, messages and offers
// (docs/SPEC.md §3.1, flow described in backend/README.md "Flux chat/oferte").
package chat

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/app"
	"sevinde/internal/auth"
	"sevinde/internal/blocks"
	"sevinde/internal/chatcore"
	"sevinde/internal/httpx"
	"sevinde/internal/models"
	"sevinde/internal/serialize"
)

// Limits.
const (
	MaxMessageRunes  = 2000
	PreviewRunes     = chatcore.PreviewRunes
	DefaultPageLimit = 50
	MaxPageLimit     = 100
)

// Register mounts the /conversations and /offers routes (all authenticated).
func Register(api *gin.RouterGroup, deps app.Deps) {
	h := &handler{db: deps.DB}
	requireAuth := auth.RequireAuth(deps.DB)

	g := api.Group("/conversations", requireAuth)
	g.GET("", h.listConversations)
	g.POST("", h.createConversation)
	g.GET("/:id", h.getConversation)
	g.GET("/:id/messages", h.listMessages)
	g.POST("/:id/messages", h.sendMessage)
	g.POST("/:id/read", h.markRead)
	g.POST("/:id/offers", h.createOffer)

	o := api.Group("/offers", requireAuth)
	o.POST("/:id/accept", h.acceptOffer)
	o.POST("/:id/decline", h.declineOffer)
	o.POST("/:id/counter", h.counterOffer)
}

type handler struct {
	db *gorm.DB
}

// errHandled signals that a response was already written inside a transaction.
var errHandled = errors.New("chat: response already written")

func now() time.Time { return time.Now().UTC() }

// preloadConversation adds the relations needed by serialize.Conversation.
// Listings and users are soft-deletable; conversations keep showing them.
func preloadConversation(q *gorm.DB) *gorm.DB {
	return q.
		Preload("Listing", func(tx *gorm.DB) *gorm.DB { return tx.Unscoped() }).
		Preload("Listing.Images").
		Preload("Buyer", func(tx *gorm.DB) *gorm.DB { return tx.Unscoped() }).
		Preload("Seller", func(tx *gorm.DB) *gorm.DB { return tx.Unscoped() })
}

// loadConversation loads conversation id with its relations. It writes 404 and
// returns nil when it does not exist.
func (h *handler) loadConversation(c *gin.Context, db *gorm.DB, id uint) *models.Conversation {
	var conv models.Conversation
	if err := preloadConversation(db).First(&conv, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httpx.NotFound(c, "Conversația nu a fost găsită")
		} else {
			httpx.Internal(c, err)
		}
		return nil
	}
	return &conv
}

// notBlockedConversation is participantConversation plus a 403 "blocked"
// when the two participants blocked each other (either direction).
func (h *handler) notBlockedConversation(c *gin.Context, db *gorm.DB) *models.Conversation {
	conv := h.participantConversation(c, db)
	if conv == nil {
		return nil
	}
	if blocks.Exists(db, conv.BuyerID, conv.SellerID) {
		blocks.Abort(c)
		return nil
	}
	return conv
}

// participantConversation loads :id and checks the caller is buyer or seller
// (403 otherwise).
func (h *handler) participantConversation(c *gin.Context, db *gorm.DB) *models.Conversation {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return nil
	}
	conv := h.loadConversation(c, db, id)
	if conv == nil {
		return nil
	}
	if !isParticipant(conv, auth.UserID(c)) {
		httpx.Forbidden(c, "Nu participi la această conversație")
		return nil
	}
	return conv
}

func isParticipant(conv *models.Conversation, uid uint) bool {
	return uid != 0 && (conv.BuyerID == uid || conv.SellerID == uid)
}

// Shared state transitions (internal/chatcore, also used by the seed).
var (
	otherParticipant = chatcore.OtherParticipant
	participantName  = chatcore.ParticipantName
	appendMessage    = chatcore.AppendMessage
)

// expirePending lazily marks pending offers whose expires_at has passed as
// expired. scope restricts the offers (e.g. by conversation or user).
func expirePending(db *gorm.DB, scope func(*gorm.DB) *gorm.DB) error {
	q := db.Model(&models.Offer{}).Where("status = ? AND expires_at < ?", models.OfferStatusPending, now())
	if scope != nil {
		q = scope(q)
	}
	return q.Update("status", models.OfferStatusExpired).Error
}

func expireConversationOffers(db *gorm.DB, convID uint) error {
	return expirePending(db, func(q *gorm.DB) *gorm.DB { return q.Where("conversation_id = ?", convID) })
}

// conversationJSON serializes conv for viewer with its last message and last
// offer. withStats loads buyer/seller statistics (rating, response time).
func conversationJSON(db *gorm.DB, conv *models.Conversation, viewer uint, withStats bool) gin.H {
	var last *models.Message
	var m models.Message
	if err := db.Preload("Offer").Where("conversation_id = ?", conv.ID).Order("id DESC").Limit(1).Find(&m).Error; err == nil && m.ID != 0 {
		last = &m
	}
	var lastOffer *models.Offer
	var o models.Offer
	if err := db.Where("conversation_id = ?", conv.ID).Order("id DESC").Limit(1).Find(&o).Error; err == nil && o.ID != 0 {
		lastOffer = &o
	}
	var stats map[uint]*serialize.UserStats
	if withStats {
		bs := serialize.LoadUserStats(db, conv.BuyerID)
		ss := serialize.LoadUserStats(db, conv.SellerID)
		stats = map[uint]*serialize.UserStats{conv.BuyerID: &bs, conv.SellerID: &ss}
	}
	out := serialize.Conversation(conv, viewer, last, lastOffer, stats)
	other := otherParticipant(conv, viewer)
	out["is_blocked"] = blocks.Has(db, viewer, other)
	out["blocked_by_other"] = blocks.Has(db, other, viewer)
	return out
}
