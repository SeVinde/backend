// Package favorites implements /favorites (docs/SPEC.md §3.1).
package favorites

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"sevinde/internal/app"
	"sevinde/internal/auth"
	"sevinde/internal/httpx"
	"sevinde/internal/models"
	"sevinde/internal/search"
	"sevinde/internal/serialize"
)

// Register mounts the /favorites routes.
func Register(api *gin.RouterGroup, deps app.Deps) {
	h := &handler{deps: deps}
	g := api.Group("/favorites", auth.RequireAuth(deps.DB))
	g.GET("", h.list)
	g.POST("/:listingId", h.add)
	g.DELETE("/:listingId", h.remove)
}

type handler struct{ deps app.Deps }

func (h *handler) db(c *gin.Context) *gorm.DB { return h.deps.DB.WithContext(c.Request.Context()) }

// visibleStatuses are the statuses shown in the favorites list (drafts,
// pending and removed listings are hidden).
var visibleStatuses = []string{
	models.ListingStatusActive, models.ListingStatusReserved, models.ListingStatusSold, models.ListingStatusExpired,
}

// PriceDropLabel returns "Preț redus cu 150 lei" when current < saved (saved > 0).
func PriceDropLabel(saved, current float64, currency string) (float64, string) {
	if saved <= 0 || current >= saved {
		return 0, ""
	}
	drop := saved - current
	return drop, "Preț redus cu " + serialize.PriceLabel(drop, currency)
}

func (h *handler) list(c *gin.Context) {
	db := h.db(c)
	me := auth.UserID(c)
	if err := search.ExpireDue(db); err != nil {
		httpx.Internal(c, err)
		return
	}
	page, perPage := httpx.Paginate(c)
	base := db.Model(&models.Favorite{}).
		Joins("JOIN listings ON listings.id = favorites.listing_id AND listings.deleted_at IS NULL").
		Where("favorites.user_id = ? AND listings.status IN ?", me, visibleStatuses).
		Session(&gorm.Session{})
	var total int64
	if err := base.Count(&total).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	var favs []models.Favorite
	if err := base.Select("favorites.*").Order("favorites.created_at DESC, favorites.id DESC").
		Offset(httpx.Offset(page, perPage)).Limit(perPage).Find(&favs).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	ids := make([]uint, 0, len(favs))
	for _, f := range favs {
		ids = append(ids, f.ListingID)
	}
	byID := map[uint]*models.Listing{}
	if len(ids) > 0 {
		var ls []models.Listing
		if err := search.Preload(db).Where("id IN ?", ids).Find(&ls).Error; err != nil {
			httpx.Internal(c, err)
			return
		}
		for i := range ls {
			byID[ls[i].ID] = &ls[i]
		}
	}
	set := map[uint]bool{}
	for _, id := range ids {
		set[id] = true
	}
	items := make([]gin.H, 0, len(favs))
	for _, f := range favs {
		l := byID[f.ListingID]
		if l == nil {
			continue
		}
		item := serialize.ListingSummary(l, me, set, nil)
		item["saved_at"] = serialize.Time(f.CreatedAt)
		item["price_at_save"] = f.PriceAtSave
		drop, label := PriceDropLabel(f.PriceAtSave, l.Price, l.Currency)
		if label != "" {
			item["price_drop"] = drop
			item["price_drop_label"] = label
			item["old_price_label"] = serialize.PriceLabel(f.PriceAtSave, l.Currency)
		} else {
			item["price_drop"] = nil
			item["price_drop_label"] = nil
			item["old_price_label"] = nil
		}
		items = append(items, item)
	}
	httpx.OK(c, http.StatusOK, httpx.Paged(items, total, page, perPage))
}

func (h *handler) loadListing(c *gin.Context) (*models.Listing, bool) {
	id, ok := httpx.ParseID(c, "listingId")
	if !ok {
		return nil, false
	}
	var l models.Listing
	if err := h.db(c).First(&l, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httpx.NotFound(c, "Anunțul nu a fost găsit")
			return nil, false
		}
		httpx.Internal(c, err)
		return nil, false
	}
	return &l, true
}

func (h *handler) state(c *gin.Context, listingID uint, fav bool) {
	var count int
	h.db(c).Model(&models.Listing{}).Where("id = ?", listingID).Pluck("favorites_count", &count)
	httpx.OK(c, http.StatusOK, gin.H{"listing_id": listingID, "is_favorite": fav, "favorites_count": count})
}

func (h *handler) add(c *gin.Context) {
	l, ok := h.loadListing(c)
	if !ok {
		return
	}
	me := auth.UserID(c)
	if l.Status != models.ListingStatusActive && l.Status != models.ListingStatusReserved && l.UserID != me {
		var n int64
		h.db(c).Model(&models.Favorite{}).Where("user_id = ? AND listing_id = ?", me, l.ID).Count(&n)
		if n == 0 {
			httpx.NotFound(c, "Anunțul nu a fost găsit")
			return
		}
	}
	err := h.db(c).Transaction(func(tx *gorm.DB) error {
		f := models.Favorite{UserID: me, ListingID: l.ID, PriceAtSave: l.Price}
		res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&f)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
		return tx.Model(&models.Listing{}).Where("id = ?", l.ID).
			UpdateColumn("favorites_count", gorm.Expr("favorites_count + 1")).Error
	})
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	h.state(c, l.ID, true)
}

func (h *handler) remove(c *gin.Context) {
	id, ok := httpx.ParseID(c, "listingId")
	if !ok {
		return
	}
	me := auth.UserID(c)
	err := h.db(c).Transaction(func(tx *gorm.DB) error {
		res := tx.Where("user_id = ? AND listing_id = ?", me, id).Delete(&models.Favorite{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
		return tx.Unscoped().Model(&models.Listing{}).Where("id = ? AND favorites_count > 0", id).
			UpdateColumn("favorites_count", gorm.Expr("favorites_count - 1")).Error
	})
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	h.state(c, id, false)
}
