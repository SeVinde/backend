package chat

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/auth"
	"sevinde/internal/blocks"
	"sevinde/internal/chatcore"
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

// placeOffer creates a pending offer from -> to in conv now (see chatcore.PlaceOffer).
func placeOffer(tx *gorm.DB, conv *models.Conversation, from, to uint, amount float64, counter bool) (*models.Offer, *models.Message, error) {
	return chatcore.PlaceOffer(tx, conv, from, to, amount, counter, now())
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
	conv := h.notBlockedConversation(c, db)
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

var claimOffer = chatcore.ClaimOffer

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
	var msg models.Message
	err := db.Transaction(func(tx *gorm.DB) error {
		ok, err := claimOffer(tx, offer, models.OfferStatusAccepted)
		if err != nil {
			return err
		}
		if !ok {
			httpx.Conflict(c, "Oferta nu mai este în așteptare")
			return errHandled
		}
		return chatcore.ApplyAccepted(tx, conv, offer, uid, &msg)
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
	if blocks.Exists(db, conv.BuyerID, conv.SellerID) {
		blocks.Abort(c)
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
