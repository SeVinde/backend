package chat

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/auth"
	"sevinde/internal/blocks"
	"sevinde/internal/httpx"
	"sevinde/internal/models"
	"sevinde/internal/serialize"
)

// visibleTo restricts conversations to those uid participates in. The seller
// only sees conversations where the buyer actually wrote something (an empty
// conversation opened by a buyer stays private to the buyer).
// Conversations with users blocked by uid are hidden.
func visibleTo(q *gorm.DB, uid uint, role string) *gorm.DB {
	q = notBlocked(q, uid)
	switch role {
	case "buy":
		return q.Where("buyer_id = ?", uid)
	case "sell":
		return q.Where("seller_id = ? AND last_message_at IS NOT NULL", uid)
	default:
		return q.Where("buyer_id = ? OR (seller_id = ? AND last_message_at IS NOT NULL)", uid, uid)
	}
}

// notBlocked hides the conversations whose other participant was blocked by
// uid (uid itself can never be in user_blocks.blocked_id for its own rows).
func notBlocked(q *gorm.DB, uid uint) *gorm.DB {
	sub := blocks.BlockedBy(q.Session(&gorm.Session{NewDB: true}), uid)
	return q.Where("buyer_id NOT IN (?) AND seller_id NOT IN (?)", sub, sub)
}

// listConversations: GET /conversations?role=buy|sell&page&per_page →
// {items, total, page, per_page, counts:{buy, sell, buy_unread, sell_unread}}
// sorted by last_message_at desc (conversations without messages by created_at).
func (h *handler) listConversations(c *gin.Context) {
	db := h.db.WithContext(c.Request.Context())
	uid := auth.UserID(c)
	role := c.Query("role")
	if role != "" && role != "buy" && role != "sell" {
		httpx.ValidationError(c, map[string]string{"role": "Valoare invalidă (permis: buy, sell)"})
		return
	}
	if err := expirePending(db, func(q *gorm.DB) *gorm.DB {
		return q.Where("from_user_id = ? OR to_user_id = ?", uid, uid)
	}); err != nil {
		httpx.Internal(c, err)
		return
	}
	page, perPage := httpx.Paginate(c)

	var total int64
	if err := visibleTo(db.Model(&models.Conversation{}), uid, role).Count(&total).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	var convs []models.Conversation
	err := preloadConversation(visibleTo(db.Model(&models.Conversation{}), uid, role)).
		Order("COALESCE(last_message_at, created_at) DESC, id DESC").
		Offset(httpx.Offset(page, perPage)).Limit(perPage).Find(&convs).Error
	if err != nil {
		httpx.Internal(c, err)
		return
	}

	ids := make([]uint, 0, len(convs))
	for _, cv := range convs {
		ids = append(ids, cv.ID)
	}
	lastMsg := map[uint]*models.Message{}
	lastOffer := map[uint]*models.Offer{}
	if len(ids) > 0 {
		var msgs []models.Message
		sub := db.Model(&models.Message{}).Select("MAX(id)").Where("conversation_id IN ?", ids).Group("conversation_id")
		if err := db.Preload("Offer").Where("id IN (?)", sub).Find(&msgs).Error; err != nil {
			httpx.Internal(c, err)
			return
		}
		for i := range msgs {
			lastMsg[msgs[i].ConversationID] = &msgs[i]
		}
		var offers []models.Offer
		osub := db.Model(&models.Offer{}).Select("MAX(id)").Where("conversation_id IN ?", ids).Group("conversation_id")
		if err := db.Where("id IN (?)", osub).Find(&offers).Error; err != nil {
			httpx.Internal(c, err)
			return
		}
		for i := range offers {
			lastOffer[offers[i].ConversationID] = &offers[i]
		}
	}
	items := make([]gin.H, 0, len(convs))
	for i := range convs {
		items = append(items, serialize.Conversation(&convs[i], uid, lastMsg[convs[i].ID], lastOffer[convs[i].ID], nil))
	}

	var counts struct {
		Buy, Sell, BuyUnread, SellUnread int64
	}
	convs0 := func() *gorm.DB { return notBlocked(db.Model(&models.Conversation{}), uid) }
	convs0().Where("buyer_id = ?", uid).Count(&counts.Buy)
	convs0().Where("seller_id = ? AND last_message_at IS NOT NULL", uid).Count(&counts.Sell)
	convs0().Where("buyer_id = ? AND buyer_unread > 0", uid).Count(&counts.BuyUnread)
	convs0().Where("seller_id = ? AND seller_unread > 0 AND last_message_at IS NOT NULL", uid).Count(&counts.SellUnread)

	resp := httpx.Paged(items, total, page, perPage)
	resp["counts"] = gin.H{
		"buy": counts.Buy, "sell": counts.Sell,
		"buy_unread": counts.BuyUnread, "sell_unread": counts.SellUnread,
	}
	httpx.OK(c, http.StatusOK, resp)
}

// createConversation: POST /conversations {listing_id} → finds (200) or
// creates (201) the caller's conversation about the listing. The owner cannot
// open a conversation with himself (422); missing listing → 404; a new
// conversation needs an active listing (409).
func (h *handler) createConversation(c *gin.Context) {
	var req struct {
		ListingID uint `json:"listing_id" binding:"required"`
	}
	if !httpx.BindJSON(c, &req) {
		return
	}
	db := h.db.WithContext(c.Request.Context())
	uid := auth.UserID(c)

	var listing models.Listing
	if err := db.First(&listing, req.ListingID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httpx.NotFound(c, "Anunțul nu a fost găsit")
		} else {
			httpx.Internal(c, err)
		}
		return
	}
	if listing.UserID == uid {
		httpx.ValidationError(c, map[string]string{"listing_id": "Nu poți deschide o conversație cu propriul anunț"})
		return
	}
	if blocks.Exists(db, uid, listing.UserID) {
		blocks.Abort(c)
		return
	}

	find := func() (*models.Conversation, error) {
		var conv models.Conversation
		err := db.Where("listing_id = ? AND buyer_id = ?", listing.ID, uid).Limit(1).Find(&conv).Error
		if err != nil || conv.ID == 0 {
			return nil, err
		}
		return &conv, nil
	}
	existing, err := find()
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	status := http.StatusOK
	if existing == nil {
		if listing.Status != models.ListingStatusActive {
			httpx.Conflict(c, "Anunțul nu mai este activ")
			return
		}
		conv := models.Conversation{
			ListingID: listing.ID, BuyerID: uid, SellerID: listing.UserID,
			Status: models.ConversationStatusOpen,
		}
		if err := db.Create(&conv).Error; err != nil {
			// concurrent creation hit the unique (listing_id, buyer_id) index
			if existing, _ = find(); existing == nil {
				httpx.Internal(c, err)
				return
			}
		} else {
			existing = &conv
			status = http.StatusCreated
		}
	}
	conv := h.loadConversation(c, db, existing.ID)
	if conv == nil {
		return
	}
	httpx.OK(c, status, conversationJSON(db, conv, uid, true))
}

// getConversation: GET /conversations/:id (participant).
func (h *handler) getConversation(c *gin.Context) {
	db := h.db.WithContext(c.Request.Context())
	conv := h.participantConversation(c, db)
	if conv == nil {
		return
	}
	if err := expireConversationOffers(db, conv.ID); err != nil {
		httpx.Internal(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, conversationJSON(db, conv, auth.UserID(c), true))
}
