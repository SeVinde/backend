package serialize

import (
	"github.com/gin-gonic/gin"

	"sevinde/internal/models"
)

// Offer serializes an offer: id, conversation_id, listing_id, from_user_id,
// to_user_id, amount, currency, amount_label, status, expires_at, created_at.
func Offer(o *models.Offer) gin.H {
	if o == nil || o.ID == 0 {
		return nil
	}
	return gin.H{
		"id":              o.ID,
		"conversation_id": o.ConversationID,
		"listing_id":      o.ListingID,
		"from_user_id":    o.FromUserID,
		"to_user_id":      o.ToUserID,
		"amount":          o.Amount,
		"currency":        o.Currency,
		"amount_label":    PriceLabel(o.Amount, o.Currency),
		"status":          o.Status,
		"message_id":      o.MessageID,
		"expires_at":      Time(o.ExpiresAt),
		"created_at":      Time(o.CreatedAt),
	}
}

// Message serializes a message from viewerID's perspective. Preload Offer for
// offer messages. is_mine is false for system messages (sender_id null).
func Message(m *models.Message, viewerID uint) gin.H {
	if m == nil || m.ID == 0 {
		return nil
	}
	return gin.H{
		"id":              m.ID,
		"conversation_id": m.ConversationID,
		"sender_id":       m.SenderID,
		"type":            m.Type,
		"text":            m.Text,
		"offer":           Offer(m.Offer),
		"created_at":      Time(m.CreatedAt),
		"read_at":         TimePtr(m.ReadAt),
		"is_mine":         m.SenderID != nil && *m.SenderID == viewerID,
	}
}

// ConversationRole returns "buy" when viewerID is the buyer, else "sell".
func ConversationRole(c *models.Conversation, viewerID uint) string {
	if c.BuyerID == viewerID {
		return "buy"
	}
	return "sell"
}

// UnreadCount returns the unread counter of viewerID in c.
func UnreadCount(c *models.Conversation, viewerID uint) int {
	if c.BuyerID == viewerID {
		return c.BuyerUnread
	}
	if c.SellerID == viewerID {
		return c.SellerUnread
	}
	return 0
}

// Conversation serializes a conversation from viewerID's perspective.
// Preload: Listing.Images, Buyer, Seller. last / lastOffer are optional
// (last.Offer should be preloaded for offer messages). stats optionally maps
// user id -> stats for buyer/seller/other_user (nil = zeroed stats).
func Conversation(c *models.Conversation, viewerID uint, last *models.Message, lastOffer *models.Offer, stats map[uint]*UserStats) gin.H {
	buyer := User(&c.Buyer, stats[c.BuyerID])
	seller := User(&c.Seller, stats[c.SellerID])
	other := seller
	if viewerID == c.SellerID {
		other = buyer
	}
	return gin.H{
		"id":                   c.ID,
		"listing_id":           c.ListingID,
		"listing":              ListingShort(&c.Listing),
		"buyer":                buyer,
		"seller":               seller,
		"other_user":           other,
		"role":                 ConversationRole(c, viewerID),
		"status":               c.Status,
		"unread_count":         UnreadCount(c, viewerID),
		"last_message":         Message(last, viewerID),
		"last_offer":           Offer(lastOffer),
		"last_message_preview": c.LastMessagePreview,
		"last_message_at":      TimePtr(c.LastMessageAt),
		"created_at":           Time(c.CreatedAt),
	}
}
