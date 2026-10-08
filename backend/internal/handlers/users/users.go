// Package users implements the /users routes (docs/SPEC.md §3.1): own
// listings, stats and transactions, public profiles, listings and reviews.
package users

import (
	"errors"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/app"
	"sevinde/internal/auth"
	"sevinde/internal/httpx"
	"sevinde/internal/models"
	"sevinde/internal/search"
	"sevinde/internal/serialize"
)

// Register mounts the /users routes.
func Register(api *gin.RouterGroup, deps app.Deps) {
	h := &handler{deps: deps}
	required := auth.RequireAuth(deps.DB)
	optional := auth.OptionalAuth(deps.DB)

	g := api.Group("/users")
	g.GET("/me/listings", required, h.myListings)
	g.GET("/me/stats", required, h.myStats)
	g.GET("/me/transactions", required, h.myTransactions)
	g.GET("/me/blocks", required, h.myBlocks)
	g.GET("/:id", h.profile)
	g.GET("/:id/listings", optional, h.listings)
	g.GET("/:id/reviews", h.reviews)
	g.POST("/:id/reviews", required, h.createReview)
	g.POST("/:id/block", required, h.blockUser)
	g.DELETE("/:id/block", required, h.unblockUser)
	g.POST("/:id/report", required, h.reportUser)
}

type handler struct{ deps app.Deps }

func (h *handler) db(c *gin.Context) *gorm.DB { return h.deps.DB.WithContext(c.Request.Context()) }

func summaries(db *gorm.DB, ls []models.Listing, viewer uint) []gin.H {
	ids := make([]uint, 0, len(ls))
	for _, l := range ls {
		ids = append(ids, l.ID)
	}
	fav := map[uint]bool{}
	if len(ids) > 0 {
		fav = serialize.FavoriteSet(db, viewer, ids)
	}
	items := make([]gin.H, 0, len(ls))
	for i := range ls {
		items = append(items, serialize.ListingSummary(&ls[i], viewer, fav, nil))
	}
	return items
}

// ---- /users/me ----------------------------------------------------------------

func (h *handler) myListings(c *gin.Context) {
	db := h.db(c)
	me := auth.UserID(c)
	if err := search.ExpireDue(db); err != nil {
		httpx.Internal(c, err)
		return
	}
	status := strings.TrimSpace(c.Query("status"))
	if status != "" && !models.In(status, models.ListingStatuses) {
		httpx.ValidationError(c, map[string]string{"status": "Status invalid"})
		return
	}
	page, perPage := httpx.Paginate(c)
	q := db.Model(&models.Listing{}).Where("user_id = ?", me)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q = q.Session(&gorm.Session{})
	var total int64
	if err := q.Count(&total).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	var ls []models.Listing
	if err := search.Preload(q).Order("updated_at DESC, id DESC").
		Offset(httpx.Offset(page, perPage)).Limit(perPage).Find(&ls).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	// Per-status counts (for the filter chips of "Anunțurile mele").
	type cnt struct {
		Status string
		N      int64
	}
	var rows []cnt
	db.Model(&models.Listing{}).Select("status, COUNT(*) AS n").Where("user_id = ?", me).Group("status").Scan(&rows)
	counts := gin.H{}
	for _, s := range models.ListingStatuses {
		counts[s] = int64(0)
	}
	for _, r := range rows {
		counts[r.Status] = r.N
	}
	resp := httpx.Paged(summaries(db, ls, me), total, page, perPage)
	resp["counts"] = counts
	httpx.OK(c, http.StatusOK, resp)
}

// MyStats are the statistics of GET /users/me/stats.
type MyStats struct {
	serialize.UserStats
	TotalViews            int64 `json:"total_views"`
	OffersReceivedPending int64 `json:"offers_received_pending"`
	UnreadMessages        int64 `json:"unread_messages"`
}

// LoadMyStats computes the private statistics of userID.
func LoadMyStats(db *gorm.DB, userID uint) (MyStats, error) {
	s := MyStats{UserStats: serialize.LoadUserStats(db, userID)}
	if err := db.Model(&models.Listing{}).Select("COALESCE(SUM(views_count), 0)").
		Where("user_id = ?", userID).Scan(&s.TotalViews).Error; err != nil {
		return s, err
	}
	if err := db.Model(&models.Offer{}).
		Where("to_user_id = ? AND status = ? AND expires_at > ?", userID, models.OfferStatusPending, time.Now().UTC()).
		Count(&s.OffersReceivedPending).Error; err != nil {
		return s, err
	}
	var asSeller, asBuyer int64
	if err := db.Model(&models.Conversation{}).Select("COALESCE(SUM(seller_unread), 0)").
		Where("seller_id = ?", userID).Scan(&asSeller).Error; err != nil {
		return s, err
	}
	if err := db.Model(&models.Conversation{}).Select("COALESCE(SUM(buyer_unread), 0)").
		Where("buyer_id = ?", userID).Scan(&asBuyer).Error; err != nil {
		return s, err
	}
	s.UnreadMessages = asSeller + asBuyer
	return s, nil
}

func (h *handler) myStats(c *gin.Context) {
	db := h.db(c)
	if err := search.ExpireDue(db); err != nil {
		httpx.Internal(c, err)
		return
	}
	s, err := LoadMyStats(db, auth.UserID(c))
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, gin.H{
		"active_listings":         s.ActiveListings,
		"sold":                    s.Sold,
		"rating":                  s.Rating,
		"reviews_count":           s.ReviewsCount,
		"response_time_label":     s.ResponseTimeLabel,
		"total_views":             s.TotalViews,
		"offers_received_pending": s.OffersReceivedPending,
		"unread_messages":         s.UnreadMessages,
	})
}

func (h *handler) myTransactions(c *gin.Context) {
	db := h.db(c)
	me := auth.UserID(c)
	page, perPage := httpx.Paginate(c)
	q := db.Model(&models.Transaction{}).Where("seller_id = ? OR buyer_id = ?", me, me).Session(&gorm.Session{})
	var total int64
	if err := q.Count(&total).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	var txs []models.Transaction
	unscoped := func(d *gorm.DB) *gorm.DB { return d.Unscoped() }
	if err := q.Preload("Listing", unscoped).Preload("Listing.Images").
		Preload("Seller", unscoped).Preload("Buyer", unscoped).
		Order("created_at DESC, id DESC").Offset(httpx.Offset(page, perPage)).Limit(perPage).
		Find(&txs).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	items := make([]gin.H, 0, len(txs))
	for i := range txs {
		t := &txs[i]
		role := "sell"
		other := t.Buyer
		if t.SellerID != me {
			role = "buy"
			other = t.Seller
		}
		items = append(items, gin.H{
			"id":           t.ID,
			"listing":      serialize.ListingShort(t.Listing),
			"role":         role,
			"amount":       t.Amount,
			"currency":     t.Currency,
			"amount_label": serialize.PriceLabel(t.Amount, t.Currency),
			"other_user":   serialize.User(other, nil),
			"created_at":   serialize.Time(t.CreatedAt),
		})
	}
	httpx.OK(c, http.StatusOK, httpx.Paged(items, total, page, perPage))
}

// ---- public -------------------------------------------------------------------

// loadUser loads a visible (non-deleted, non-banned) user; writes 404.
func (h *handler) loadUser(c *gin.Context) (*models.User, bool) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return nil, false
	}
	var u models.User
	err := h.db(c).First(&u, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && u.IsBanned()) {
		httpx.NotFound(c, "Utilizatorul nu a fost găsit")
		return nil, false
	}
	if err != nil {
		httpx.Internal(c, err)
		return nil, false
	}
	return &u, true
}

func (h *handler) profile(c *gin.Context) {
	u, ok := h.loadUser(c)
	if !ok {
		return
	}
	db := h.db(c)
	if err := search.ExpireDue(db); err != nil {
		httpx.Internal(c, err)
		return
	}
	st := serialize.LoadUserStats(db, u.ID)
	httpx.OK(c, http.StatusOK, serialize.User(u, &st))
}

func (h *handler) listings(c *gin.Context) {
	u, ok := h.loadUser(c)
	if !ok {
		return
	}
	db := h.db(c)
	if err := search.ExpireDue(db); err != nil {
		httpx.Internal(c, err)
		return
	}
	page, perPage := httpx.Paginate(c)
	uid := u.ID
	res, err := search.Find(db, search.Filters{UserID: &uid}, search.SortNewest, page, perPage)
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, httpx.Paged(summaries(db, res.Listings, auth.UserID(c)), res.Total, page, perPage))
}

func reviewJSON(r *models.Review) gin.H {
	title := ""
	if r.Listing != nil {
		title = r.Listing.Title
	}
	return gin.H{
		"id":            r.ID,
		"rating":        r.Rating,
		"comment":       r.Comment,
		"reviewer":      serialize.User(r.Reviewer, nil),
		"seller_id":     r.SellerID,
		"listing_id":    r.ListingID,
		"listing_title": title,
		"created_at":    serialize.Time(r.CreatedAt),
	}
}

func (h *handler) reviews(c *gin.Context) {
	u, ok := h.loadUser(c)
	if !ok {
		return
	}
	db := h.db(c)
	page, perPage := httpx.Paginate(c)
	var agg struct {
		Avg float64
		Cnt int64
	}
	if err := db.Model(&models.Review{}).Select("COALESCE(AVG(rating), 0) AS avg, COUNT(*) AS cnt").
		Where("seller_id = ?", u.ID).Scan(&agg).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	var rows []models.Review
	unscoped := func(d *gorm.DB) *gorm.DB { return d.Unscoped() }
	if err := db.Preload("Reviewer", unscoped).Preload("Listing", unscoped).
		Where("seller_id = ?", u.ID).Order("created_at DESC, id DESC").
		Offset(httpx.Offset(page, perPage)).Limit(perPage).Find(&rows).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	items := make([]gin.H, 0, len(rows))
	for i := range rows {
		items = append(items, reviewJSON(&rows[i]))
	}
	httpx.OK(c, http.StatusOK, gin.H{
		"items": items, "average": math.Round(agg.Avg*10) / 10, "total": agg.Cnt,
		"page": page, "per_page": perPage,
	})
}

func (h *handler) createReview(c *gin.Context) {
	seller, ok := h.loadUser(c)
	if !ok {
		return
	}
	var req struct {
		Rating    int    `json:"rating"`
		Comment   string `json:"comment"`
		ListingID *uint  `json:"listing_id"`
	}
	if !httpx.BindJSON(c, &req) {
		return
	}
	me := auth.UserID(c)
	req.Comment = strings.TrimSpace(req.Comment)
	errs := map[string]string{}
	if req.Rating < 1 || req.Rating > 5 {
		errs["rating"] = "Nota trebuie să fie între 1 și 5"
	}
	if utf8.RuneCountInString(req.Comment) > 1000 {
		errs["comment"] = "Maxim 1000 de caractere"
	}
	if len(errs) > 0 {
		httpx.ValidationError(c, errs)
		return
	}
	if seller.ID == me {
		httpx.Forbidden(c, "Nu îți poți lăsa o evaluare singur")
		return
	}
	db := h.db(c)
	if req.ListingID != nil && *req.ListingID == 0 {
		req.ListingID = nil
	}
	var listing *models.Listing
	if req.ListingID != nil {
		var l models.Listing
		if err := db.Unscoped().First(&l, *req.ListingID).Error; err != nil || l.UserID != seller.ID {
			httpx.ValidationError(c, map[string]string{"listing_id": "Anunțul nu aparține acestui vânzător"})
			return
		}
		listing = &l
	}

	// Only buyers who interacted with the seller (conversation or purchase).
	var n int64
	conv := db.Model(&models.Conversation{}).Where("buyer_id = ? AND seller_id = ?", me, seller.ID)
	txq := db.Model(&models.Transaction{}).Where("buyer_id = ? AND seller_id = ?", me, seller.ID)
	if listing != nil {
		conv = conv.Where("listing_id = ?", listing.ID)
		txq = txq.Where("listing_id = ?", listing.ID)
	}
	if err := conv.Count(&n).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	if n == 0 {
		if err := txq.Count(&n).Error; err != nil {
			httpx.Internal(c, err)
			return
		}
	}
	if n == 0 {
		httpx.Forbidden(c, "Poți evalua doar vânzătorii cu care ai discutat sau de la care ai cumpărat")
		return
	}

	dup := db.Model(&models.Review{}).Where("reviewer_id = ?", me)
	if listing != nil {
		dup = dup.Where("listing_id = ?", listing.ID)
	} else {
		dup = dup.Where("seller_id = ? AND listing_id IS NULL", seller.ID)
	}
	if err := dup.Count(&n).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	if n > 0 {
		httpx.Conflict(c, "Ai lăsat deja o evaluare pentru acest anunț")
		return
	}
	r := models.Review{ListingID: req.ListingID, ReviewerID: me, SellerID: seller.ID, Rating: req.Rating, Comment: req.Comment}
	if err := db.Create(&r).Error; err != nil {
		httpx.Conflict(c, "Ai lăsat deja o evaluare pentru acest anunț")
		return
	}
	r.Reviewer = auth.CurrentUser(c)
	r.Listing = listing
	httpx.OK(c, http.StatusCreated, reviewJSON(&r))
}
