package listings

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/auth"
	"sevinde/internal/httpx"
	"sevinde/internal/models"
	"sevinde/internal/serialize"
)

// transition changes l.Status to `to` applying the publication rules.
// Returns a Romanian message when the change is not allowed.
//
//	draft    <- active, reserved, expired, pending
//	active   <- draft, reserved, expired (a fresh expires_at when reactivating
//	            an expired listing or publishing for the first time)
//	reserved <- active
//	sold     <- active, reserved
//
// removed (admin) and sold listings cannot be changed by the owner; pending
// listings wait for an admin.
func transition(l *models.Listing, to string, now time.Time) string {
	from := l.Status
	if from == to {
		return ""
	}
	switch from {
	case models.ListingStatusRemoved:
		return "Anunțul a fost eliminat de un administrator"
	case models.ListingStatusSold:
		return "Anunțul este deja vândut"
	}
	switch to {
	case models.ListingStatusDraft:
	case models.ListingStatusActive:
		if from == models.ListingStatusPending {
			return "Anunțul așteaptă aprobarea unui administrator"
		}
		expired := l.ExpiresAt == nil || !l.ExpiresAt.After(now)
		if l.PublishedAt == nil || from == models.ListingStatusExpired || expired {
			publish(l, now)
		}
	case models.ListingStatusReserved:
		if from != models.ListingStatusActive {
			return "Doar un anunț activ poate fi rezervat"
		}
	case models.ListingStatusSold:
		if from != models.ListingStatusActive && from != models.ListingStatusReserved {
			return "Doar un anunț activ sau rezervat poate fi marcat ca vândut"
		}
	default:
		return "Status invalid"
	}
	l.Status = to
	return ""
}

func (h *handler) setStatus(c *gin.Context) {
	l, ok := h.loadOwned(c, false)
	if !ok {
		return
	}
	var req struct {
		Status       string `json:"status"`
		BuyerID      *uint  `json:"buyer_id"`
		CaptchaToken string `json:"captcha_token"`
	}
	if !httpx.BindJSON(c, &req) {
		return
	}
	req.Status = strings.TrimSpace(req.Status)
	allowed := []string{models.ListingStatusActive, models.ListingStatusReserved, models.ListingStatusSold, models.ListingStatusDraft}
	if !models.In(req.Status, allowed) {
		httpx.ValidationError(c, map[string]string{"status": "Status invalid (active, reserved, sold, draft)"})
		return
	}
	db := h.db(c)
	var buyer *models.User
	if req.Status == models.ListingStatusSold && req.BuyerID != nil && *req.BuyerID != 0 {
		if *req.BuyerID == l.UserID {
			httpx.ValidationError(c, map[string]string{"buyer_id": "Cumpărătorul nu poate fi vânzătorul"})
			return
		}
		var u models.User
		if err := db.First(&u, *req.BuyerID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				httpx.ValidationError(c, map[string]string{"buyer_id": "Cumpărătorul nu există"})
				return
			}
			httpx.Internal(c, err)
			return
		}
		buyer = &u
	}
	if l.Status == req.Status {
		fav := serialize.FavoriteSet(db, l.UserID, []uint{l.ID})
		httpx.OK(c, http.StatusOK, serialize.ListingWithSellerStats(db, l, l.UserID, fav, nil))
		return
	}
	neverPublished := l.PublishedAt == nil
	now := time.Now().UTC()
	if msg := transition(l, req.Status, now); msg != "" {
		httpx.Conflict(c, msg)
		return
	}
	if req.Status == models.ListingStatusActive && neverPublished && !h.verifyCaptcha(c, req.CaptchaToken) {
		return
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		updates := map[string]any{
			"status": l.Status, "published_at": l.PublishedAt, "expires_at": l.ExpiresAt, "updated_at": now,
		}
		if req.Status == models.ListingStatusSold {
			var buyerID *uint
			if buyer != nil {
				buyerID = &buyer.ID
			}
			updates["buyer_id"] = buyerID
			l.BuyerID = buyerID
			amount := l.Price
			if buyerID != nil {
				// Use the accepted offer of this buyer, when there is one.
				var off models.Offer
				err := tx.Where("listing_id = ? AND status = ? AND (from_user_id = ? OR to_user_id = ?)",
					l.ID, models.OfferStatusAccepted, *buyerID, *buyerID).Order("id DESC").First(&off).Error
				if err == nil {
					amount = off.Amount
				} else if !errors.Is(err, gorm.ErrRecordNotFound) {
					return err
				}
			}
			t := models.Transaction{ListingID: l.ID, SellerID: l.UserID, BuyerID: buyerID, Amount: amount, Currency: l.Currency}
			if err := tx.Create(&t).Error; err != nil {
				return err
			}
			if err := tx.Model(&models.Conversation{}).Where("listing_id = ?", l.ID).
				Updates(map[string]any{"status": models.ConversationStatusSold, "updated_at": now}).Error; err != nil {
				return err
			}
		}
		return tx.Model(&models.Listing{}).Where("id = ?", l.ID).Updates(updates).Error
	})
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	full, ok := h.load(c, l.ID)
	if !ok {
		return
	}
	fav := serialize.FavoriteSet(db, auth.UserID(c), []uint{l.ID})
	httpx.OK(c, http.StatusOK, serialize.ListingWithSellerStats(db, full, auth.UserID(c), fav, nil))
}
