package chat

import (
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/auth"
	"sevinde/internal/httpx"
	"sevinde/internal/models"
	"sevinde/internal/notify"
	"sevinde/internal/serialize"
)

func queryUint(c *gin.Context, name string) (uint, bool) {
	v := c.Query(name)
	if v == "" {
		return 0, true
	}
	n, err := strconv.ParseUint(v, 10, 64)
	if err != nil {
		httpx.ValidationError(c, map[string]string{name: "Valoare invalidă"})
		return 0, false
	}
	return uint(n), true
}

// listMessages: GET /conversations/:id/messages?after_id&before_id&limit=50 →
// {items (ascending by id), has_more}. With after_id: the first `limit`
// messages newer than after_id (polling). Otherwise: the latest `limit`
// messages (older than before_id when given). has_more says whether more
// messages exist in the requested direction.
func (h *handler) listMessages(c *gin.Context) {
	db := h.db.WithContext(c.Request.Context())
	conv := h.participantConversation(c, db)
	if conv == nil {
		return
	}
	afterID, ok := queryUint(c, "after_id")
	if !ok {
		return
	}
	beforeID, ok := queryUint(c, "before_id")
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	if limit <= 0 {
		limit = DefaultPageLimit
	}
	if limit > MaxPageLimit {
		limit = MaxPageLimit
	}
	if err := expireConversationOffers(db, conv.ID); err != nil {
		httpx.Internal(c, err)
		return
	}

	q := db.Preload("Offer").Where("conversation_id = ?", conv.ID)
	if beforeID > 0 {
		q = q.Where("id < ?", beforeID)
	}
	var msgs []models.Message
	var err error
	if afterID > 0 {
		err = q.Where("id > ?", afterID).Order("id ASC").Limit(limit + 1).Find(&msgs).Error
	} else {
		err = q.Order("id DESC").Limit(limit + 1).Find(&msgs).Error
	}
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	hasMore := len(msgs) > limit
	if hasMore {
		msgs = msgs[:limit]
	}
	if afterID == 0 { // reverse to ascending order
		for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
			msgs[i], msgs[j] = msgs[j], msgs[i]
		}
	}
	uid := auth.UserID(c)
	items := make([]gin.H, 0, len(msgs))
	for i := range msgs {
		items = append(items, serialize.Message(&msgs[i], uid))
	}
	httpx.OK(c, http.StatusOK, gin.H{"items": items, "has_more": hasMore})
}

// sendMessage: POST /conversations/:id/messages {text} → 201 Message.
func (h *handler) sendMessage(c *gin.Context) {
	db := h.db.WithContext(c.Request.Context())
	conv := h.participantConversation(c, db)
	if conv == nil {
		return
	}
	var req struct {
		Text string `json:"text"`
	}
	if !httpx.BindJSON(c, &req) {
		return
	}
	text := strings.TrimSpace(req.Text)
	if n := utf8.RuneCountInString(text); n == 0 || n > MaxMessageRunes {
		httpx.ValidationError(c, map[string]string{"text": "Mesajul trebuie să aibă între 1 și 2000 de caractere"})
		return
	}
	if conv.Status == models.ConversationStatusClosed {
		httpx.Conflict(c, "Conversația este închisă")
		return
	}
	uid := auth.UserID(c)
	other := otherParticipant(conv, uid)
	msg := models.Message{SenderID: &uid, Type: models.MessageTypeText, Text: text}
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := appendMessage(tx, conv, &msg, other); err != nil {
			return err
		}
		return notify.Create(tx, other, models.NotificationTypeMessage,
			"Mesaj nou de la "+participantName(conv, uid),
			serialize.Truncate(text, PreviewRunes),
			map[string]any{"conversation_id": conv.ID, "listing_id": conv.ListingID, "message_id": msg.ID})
	})
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	httpx.OK(c, http.StatusCreated, serialize.Message(&msg, uid))
}

// markRead: POST /conversations/:id/read → resets the caller's unread counter
// and sets read_at on the messages not sent by the caller.
func (h *handler) markRead(c *gin.Context) {
	db := h.db.WithContext(c.Request.Context())
	conv := h.participantConversation(c, db)
	if conv == nil {
		return
	}
	uid := auth.UserID(c)
	col := "seller_unread"
	if conv.BuyerID == uid {
		col = "buyer_unread"
	}
	var marked int64
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Conversation{}).Where("id = ?", conv.ID).Update(col, 0).Error; err != nil {
			return err
		}
		res := tx.Model(&models.Message{}).
			Where("conversation_id = ? AND read_at IS NULL AND (sender_id IS NULL OR sender_id <> ?)", conv.ID, uid).
			Update("read_at", now())
		marked = res.RowsAffected
		return res.Error
	})
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, gin.H{"conversation_id": conv.ID, "unread_count": 0, "marked": marked})
}
