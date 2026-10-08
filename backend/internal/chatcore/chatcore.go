// Package chatcore holds the Gin-free chat/offer state transitions shared by
// the chat handlers (internal/handlers/chat) and the demo seed
// (internal/seed). Every function works on the given *gorm.DB, so pass the
// transaction (tx) when called inside db.Transaction.
//
// The conversation passed in must have Listing, Buyer and Seller loaded
// (names and the listing title/currency are used in texts/notifications).
package chatcore

import (
	"strings"
	"time"

	"gorm.io/gorm"

	"sevinde/internal/models"
	"sevinde/internal/notify"
	"sevinde/internal/serialize"
)

// PreviewRunes is the maximum length of last_message_preview and of the
// notification body of a text message.
const PreviewRunes = 120

// OtherParticipant returns the id of the participant that is not uid.
func OtherParticipant(conv *models.Conversation, uid uint) uint {
	if conv.BuyerID == uid {
		return conv.SellerID
	}
	return conv.BuyerID
}

// ParticipantName returns the display name of a participant.
func ParticipantName(conv *models.Conversation, uid uint) string {
	if conv.BuyerID == uid {
		return conv.Buyer.Name
	}
	return conv.Seller.Name
}

// AppendMessage stores msg in conv, updates last_message_at/preview and
// increments the unread counter of recipientID (0 = nobody). A preset
// msg.CreatedAt is kept (used by the seed), otherwise GORM sets it to now.
func AppendMessage(tx *gorm.DB, conv *models.Conversation, msg *models.Message, recipientID uint) error {
	msg.ConversationID = conv.ID
	if err := tx.Create(msg).Error; err != nil {
		return err
	}
	at := msg.CreatedAt
	updates := map[string]any{
		"last_message_at":      at,
		"last_message_preview": serialize.Truncate(strings.Join(strings.Fields(msg.Text), " "), PreviewRunes),
	}
	switch recipientID {
	case 0:
	case conv.BuyerID:
		updates["buyer_unread"] = gorm.Expr("buyer_unread + 1")
		conv.BuyerUnread++
	case conv.SellerID:
		updates["seller_unread"] = gorm.Expr("seller_unread + 1")
		conv.SellerUnread++
	}
	if err := tx.Model(&models.Conversation{}).Where("id = ?", conv.ID).Updates(updates).Error; err != nil {
		return err
	}
	conv.LastMessageAt = &at
	conv.LastMessagePreview = updates["last_message_preview"].(string)
	return nil
}

// SendText stores a text message from `from` (created at `at`; zero = now),
// increments the other participant's unread counter and notifies them.
func SendText(tx *gorm.DB, conv *models.Conversation, from uint, text string, at time.Time) (*models.Message, error) {
	other := OtherParticipant(conv, from)
	msg := models.Message{SenderID: &from, Type: models.MessageTypeText, Text: text, CreatedAt: at, UpdatedAt: at}
	if err := AppendMessage(tx, conv, &msg, other); err != nil {
		return nil, err
	}
	err := notify.Create(tx, other, models.NotificationTypeMessage,
		"Mesaj nou de la "+ParticipantName(conv, from),
		serialize.Truncate(text, PreviewRunes),
		map[string]any{"conversation_id": conv.ID, "listing_id": conv.ListingID, "message_id": msg.ID})
	return &msg, err
}

// PlaceOffer creates a pending offer from -> to in conv at time `at` (expires
// at+48h), plus its "offer" message and a notification for `to`. Previous
// pending offers of `from` in the conversation become countered.
func PlaceOffer(tx *gorm.DB, conv *models.Conversation, from, to uint, amount float64, counter bool, at time.Time) (*models.Offer, *models.Message, error) {
	if err := tx.Model(&models.Offer{}).
		Where("conversation_id = ? AND from_user_id = ? AND status = ?", conv.ID, from, models.OfferStatusPending).
		Update("status", models.OfferStatusCountered).Error; err != nil {
		return nil, nil, err
	}
	currency := conv.Listing.Currency
	if currency == "" {
		currency = models.CurrencyRON
	}
	offer := models.Offer{
		ConversationID: conv.ID, ListingID: conv.ListingID, FromUserID: from, ToUserID: to,
		Amount: amount, Currency: currency, Status: models.OfferStatusPending,
		ExpiresAt: at.Add(models.OfferLifetime), CreatedAt: at, UpdatedAt: at,
	}
	if err := tx.Create(&offer).Error; err != nil {
		return nil, nil, err
	}
	label := serialize.PriceLabel(amount, currency)
	text, title := "Ofertă: "+label, "Ofertă nouă: "+label
	if counter {
		text, title = "Contraofertă: "+label, "Contraofertă: "+label
	}
	msg := models.Message{SenderID: &from, Type: models.MessageTypeOffer, Text: text, OfferID: &offer.ID, CreatedAt: at, UpdatedAt: at}
	if err := AppendMessage(tx, conv, &msg, to); err != nil {
		return nil, nil, err
	}
	if err := tx.Model(&offer).Update("message_id", msg.ID).Error; err != nil {
		return nil, nil, err
	}
	offer.MessageID = &msg.ID
	msg.Offer = &offer
	err := notify.Create(tx, to, models.NotificationTypeOffer, title,
		ParticipantName(conv, from)+" · "+conv.Listing.Title,
		map[string]any{"conversation_id": conv.ID, "listing_id": conv.ListingID, "offer_id": offer.ID, "message_id": msg.ID})
	return &offer, &msg, err
}

// ClaimOffer atomically moves a pending offer to status; false when another
// request changed it first.
func ClaimOffer(tx *gorm.DB, o *models.Offer, status string) (bool, error) {
	res := tx.Model(&models.Offer{}).Where("id = ? AND status = ?", o.ID, models.OfferStatusPending).Update("status", status)
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 1 {
		o.Status = status
	}
	return res.RowsAffected == 1, nil
}

// ApplyAccepted runs the effects of an offer that was just claimed as
// accepted by `by` (its recipient): the other pending offers of the
// conversation → declined, conversation and listing → reserved (listing
// buyer_id = conversation buyer), system message "Ofertă acceptată · …"
// (msg, CreatedAt optional) and a notification for the offer's author.
func ApplyAccepted(tx *gorm.DB, conv *models.Conversation, offer *models.Offer, by uint, msg *models.Message) error {
	label := serialize.PriceLabel(offer.Amount, offer.Currency)
	msg.Type = models.MessageTypeSystem
	msg.Text = "Ofertă acceptată · " + label
	msg.OfferID = &offer.ID
	if err := tx.Model(&models.Offer{}).
		Where("conversation_id = ? AND status = ? AND id <> ?", conv.ID, models.OfferStatusPending, offer.ID).
		Update("status", models.OfferStatusDeclined).Error; err != nil {
		return err
	}
	if err := tx.Model(&models.Conversation{}).Where("id = ?", conv.ID).
		Update("status", models.ConversationStatusReserved).Error; err != nil {
		return err
	}
	conv.Status = models.ConversationStatusReserved
	if err := tx.Model(&models.Listing{}).Where("id = ?", conv.ListingID).
		Updates(map[string]any{"status": models.ListingStatusReserved, "buyer_id": conv.BuyerID}).Error; err != nil {
		return err
	}
	if err := AppendMessage(tx, conv, msg, offer.FromUserID); err != nil {
		return err
	}
	return notify.Create(tx, offer.FromUserID, models.NotificationTypeOffer,
		"Ofertă acceptată · "+label,
		ParticipantName(conv, by)+" a acceptat oferta pentru „"+conv.Listing.Title+"”",
		map[string]any{"conversation_id": conv.ID, "listing_id": conv.ListingID, "offer_id": offer.ID, "message_id": msg.ID})
}

// MarkRead resets uid's unread counter in conv and sets read_at on the
// messages uid did not send. Returns the number of messages marked.
func MarkRead(tx *gorm.DB, conv *models.Conversation, uid uint, at time.Time) (int64, error) {
	col := "seller_unread"
	if conv.BuyerID == uid {
		col = "buyer_unread"
		conv.BuyerUnread = 0
	} else {
		conv.SellerUnread = 0
	}
	if err := tx.Model(&models.Conversation{}).Where("id = ?", conv.ID).Update(col, 0).Error; err != nil {
		return 0, err
	}
	res := tx.Model(&models.Message{}).
		Where("conversation_id = ? AND read_at IS NULL AND (sender_id IS NULL OR sender_id <> ?)", conv.ID, uid).
		Update("read_at", at)
	return res.RowsAffected, res.Error
}
