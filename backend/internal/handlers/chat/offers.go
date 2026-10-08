package chat

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/auth"
	"sevinde/internal/httpx"
	"sevinde/internal/models"
	"sevinde/internal/notify"
	"sevinde/internal/serialize"
)

type amountRequest struct {
	Amount *float64 `json:"amount"`
}

// bindAmount reads {amount} and requires amount > 0 (422 otherwise).
func bindAmount(c *gin.Context) (float64, bool) {
	var req amountRequest
	if !httpx.BindJSON(c, &req) {
		return 0, false
	}
	if req.Amount == nil {
		httpx.ValidationError(c, map[string]string{"amount": "Câmp obligatoriu"})
		return 0, false
	}
	if *req.Amount <= 0 || *req.Amount > 1e12 {
		httpx.ValidationError(c, map[string]string{"amount": "Suma trebuie să fie mai mare decât 0"})
		return 0, false
	}
	return *req.Amount, true
}

// offersAllowed checks that the conversation's listing accepts offers and is
// active or reserved; it writes 422 otherwise.
func offersAllowed(c *gin.Context, conv *models.Conversation) bool {
	l := &conv.Listing
	if l.ID == 0 || l.DeletedAt.Valid ||
		(l.Status != models.ListingStatusActive && l.Status != models.ListingStatusReserved) {
		httpx.ValidationError(c, map[string]string{"listing_id": "Anunțul nu mai este disponibil pentru oferte"})
		return false
	}
	if !l.AcceptsOffers {
		httpx.ValidationError(c, map[string]string{"listing_id": "Vânzătorul nu acceptă oferte pentru acest anunț"})
		return false
	}
	return true
}

// placeOffer creates a pending offer from -> to in conv (plus its "offer"
// message and a notification for `to`). Previous pending offers of `from` in
// the conversation become countered.
func placeOffer(tx *gorm.DB, conv *models.Conversation, from, to uint, amount float64, counter bool) (*models.Offer, *models.Message, error) {
	if err := tx.Model(&models.Offer{}).
		Where("conversation_id = ? AND from_user_id = ? AND status = ?", conv.ID, from, models.OfferStatusPending).
		Update("status", models.OfferStatusCountered).Error; err != nil {
		return nil, nil, err
	}
	currency := conv.Listing.Currency
	if currency == "" {
		currency = models.CurrencyRON
	}
	t := now()
	offer := models.Offer{
		ConversationID: conv.ID, ListingID: conv.ListingID, FromUserID: from, ToUserID: to,
		Amount: amount, Currency: currency, Status: models.OfferStatusPending,
		ExpiresAt: t.Add(models.OfferLifetime),
	}
	if err := tx.Create(&offer).Error; err != nil {
		return nil, nil, err
	}
	label := serialize.PriceLabel(amount, currency)
	text, title := "Ofertă: "+label, "Ofertă nouă: "+label
	if counter {
		text, title = "Contraofertă: "+label, "Contraofertă: "+label
	}
	msg := models.Message{SenderID: &from, Type: models.MessageTypeOffer, Text: text, OfferID: &offer.ID}
	if err := appendMessage(tx, conv, &msg, to); err != nil {
		return nil, nil, err
	}
	if err := tx.Model(&offer).Update("message_id", msg.ID).Error; err != nil {
		return nil, nil, err
	}
	offer.MessageID = &msg.ID
	msg.Offer = &offer
	err := notify.Create(tx, to, models.NotificationTypeOffer, title,
		participantName(conv, from)+" · "+conv.Listing.Title,
		map[string]any{"conversation_id": conv.ID, "listing_id": conv.ListingID, "offer_id": offer.ID, "message_id": msg.ID})
	return &offer, &msg, err
}

// offerJSON is the Offer object plus the related "message" (from viewer's
// perspective) and the conversation status.
func offerJSON(o *models.Offer, msg *models.Message, conv *models.Conversation, viewer uint) gin.H {
	h := serialize.Offer(o)
	h["message"] = serialize.Message(msg, viewer)
	h["conversation_status"] = conv.Status
	return h
}

// createOffer: POST /conversations/:id/offers {amount} → 201 Offer.
func (h *handler) createOffer(c *gin.Context) {
	db := h.db.WithContext(c.Request.Context())
	conv := h.participantConversation(c, db)
	if conv == nil {
		return
	}
	amount, ok := bindAmount(c)
	if !ok || !offersAllowed(c, conv) {
		return
	}
	uid := auth.UserID(c)
	var offer *models.Offer
	var msg *models.Message
	err := db.Transaction(func(tx *gorm.DB) error {
		var err error
		offer, msg, err = placeOffer(tx, conv, uid, otherParticipant(conv, uid), amount, false)
		return err
	})
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	httpx.OK(c, http.StatusCreated, offerJSON(offer, msg, conv, uid))
}

// loadOfferForRecipient loads offer :id and its conversation, and checks that
// the caller is the recipient (403) and the offer is still pending (409;
// overdue pending offers are marked expired first).
func (h *handler) loadOfferForRecipient(c *gin.Context, db *gorm.DB) (*models.Offer, *models.Conversation) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return nil, nil
	}
	var offer models.Offer
	if err := db.First(&offer, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httpx.NotFound(c, "Oferta nu a fost găsită")
		} else {
			httpx.Internal(c, err)
		}
		return nil, nil
	}
	uid := auth.UserID(c)
	if offer.ToUserID != uid {
		httpx.Forbidden(c, "Doar destinatarul poate răspunde la această ofertă")
		return nil, nil
	}
	if offer.Status == models.OfferStatusPending && offer.ExpiresAt.Before(now()) {
		if err := expireConversationOffers(db, offer.ConversationID); err != nil {
			httpx.Internal(c, err)
			return nil, nil
		}
		httpx.Conflict(c, "Oferta a expirat")
		return nil, nil
	}
	if offer.Status != models.OfferStatusPending {
		httpx.Conflict(c, "Oferta nu mai este în așteptare")
		return nil, nil
	}
	conv := h.loadConversation(c, db, offer.ConversationID)
	if conv == nil {
		return nil, nil
	}
	return &offer, conv
}

// claimOffer atomically moves a pending offer to status; false when another
// request changed it first.
func claimOffer(tx *gorm.DB, o *models.Offer, status string) (bool, error) {
	res := tx.Model(&models.Offer{}).Where("id = ? AND status = ?", o.ID, models.OfferStatusPending).Update("status", status)
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 1 {
		o.Status = status
	}
	return res.RowsAffected == 1, nil
}

// acceptOffer: POST /offers/:id/accept (recipient). Offer → accepted, other
// pending offers of the conversation → declined, conversation and listing →
// reserved (listing.buyer_id = conversation buyer), system message
// "Ofertă acceptată · 1 900 lei", notification for the offer's author.
func (h *handler) acceptOffer(c *gin.Context) {
	db := h.db.WithContext(c.Request.Context())
	offer, conv := h.loadOfferForRecipient(c, db)
	if offer == nil {
		return
	}
	l := &conv.Listing
	if l.DeletedAt.Valid || (l.Status != models.ListingStatusActive && l.Status != models.ListingStatusReserved) {
		httpx.Conflict(c, "Anunțul nu mai este disponibil")
		return
	}
	if l.Status == models.ListingStatusReserved && l.BuyerID != nil && *l.BuyerID != conv.BuyerID {
		httpx.Conflict(c, "Anunțul este deja rezervat pentru alt cumpărător")
		return
	}
	uid := auth.UserID(c)
	label := serialize.PriceLabel(offer.Amount, offer.Currency)
	msg := models.Message{Type: models.MessageTypeSystem, Text: "Ofertă acceptată · " + label, OfferID: &offer.ID}
	err := db.Transaction(func(tx *gorm.DB) error {
		ok, err := claimOffer(tx, offer, models.OfferStatusAccepted)
		if err != nil {
			return err
		}
		if !ok {
			httpx.Conflict(c, "Oferta nu mai este în așteptare")
			return errHandled
		}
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
		if err := appendMessage(tx, conv, &msg, offer.FromUserID); err != nil {
			return err
		}
		return notify.Create(tx, offer.FromUserID, models.NotificationTypeOffer,
			"Ofertă acceptată · "+label,
			participantName(conv, uid)+" a acceptat oferta pentru „"+conv.Listing.Title+"”",
			map[string]any{"conversation_id": conv.ID, "listing_id": conv.ListingID, "offer_id": offer.ID, "message_id": msg.ID})
	})
	if errors.Is(err, errHandled) {
		return
	}
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	msg.Offer = offer
	httpx.OK(c, http.StatusOK, offerJSON(offer, &msg, conv, uid))
}

// declineOffer: POST /offers/:id/decline (recipient) → declined + system
// message "Ofertă refuzată" + notification.
func (h *handler) declineOffer(c *gin.Context) {
	db := h.db.WithContext(c.Request.Context())
	offer, conv := h.loadOfferForRecipient(c, db)
	if offer == nil {
		return
	}
	uid := auth.UserID(c)
	label := serialize.PriceLabel(offer.Amount, offer.Currency)
	msg := models.Message{Type: models.MessageTypeSystem, Text: "Ofertă refuzată", OfferID: &offer.ID}
	err := db.Transaction(func(tx *gorm.DB) error {
		ok, err := claimOffer(tx, offer, models.OfferStatusDeclined)
		if err != nil {
			return err
		}
		if !ok {
			httpx.Conflict(c, "Oferta nu mai este în așteptare")
			return errHandled
		}
		if err := appendMessage(tx, conv, &msg, offer.FromUserID); err != nil {
			return err
		}
		return notify.Create(tx, offer.FromUserID, models.NotificationTypeOffer,
			"Ofertă refuzată · "+label,
			participantName(conv, uid)+" a refuzat oferta pentru „"+conv.Listing.Title+"”",
			map[string]any{"conversation_id": conv.ID, "listing_id": conv.ListingID, "offer_id": offer.ID, "message_id": msg.ID})
	})
	if errors.Is(err, errHandled) {
		return
	}
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	msg.Offer = offer
	httpx.OK(c, http.StatusOK, offerJSON(offer, &msg, conv, uid))
}

// counterOffer: POST /offers/:id/counter {amount} (recipient) → the old offer
// becomes countered and a new pending offer from the recipient is created
// (201, with its "offer" message).
func (h *handler) counterOffer(c *gin.Context) {
	db := h.db.WithContext(c.Request.Context())
	amount, ok := bindAmount(c)
	if !ok {
		return
	}
	offer, conv := h.loadOfferForRecipient(c, db)
	if offer == nil || !offersAllowed(c, conv) {
		return
	}
	uid := auth.UserID(c)
	var counter *models.Offer
	var msg *models.Message
	err := db.Transaction(func(tx *gorm.DB) error {
		ok, err := claimOffer(tx, offer, models.OfferStatusCountered)
		if err != nil {
			return err
		}
		if !ok {
			httpx.Conflict(c, "Oferta nu mai este în așteptare")
			return errHandled
		}
		counter, msg, err = placeOffer(tx, conv, uid, offer.FromUserID, amount, true)
		return err
	})
	if errors.Is(err, errHandled) {
		return
	}
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	httpx.OK(c, http.StatusCreated, offerJSON(counter, msg, conv, uid))
}
