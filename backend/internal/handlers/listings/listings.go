// Package listings implements the /listings routes (docs/SPEC.md §3.1):
// search, detail, similar, create/update/delete, images, status and reports.
package listings

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/app"
	"sevinde/internal/auth"
	"sevinde/internal/geo"
	"sevinde/internal/httpx"
	"sevinde/internal/models"
	"sevinde/internal/ratelimit"
	"sevinde/internal/search"
	"sevinde/internal/serialize"
)

// CreateRateLimit is the number of POST /listings allowed per user per hour.
const CreateRateLimit = 20

// SimilarCount is the number of listings returned by /listings/:id/similar.
const SimilarCount = 6

// Register mounts the /listings routes.
func Register(api *gin.RouterGroup, deps app.Deps) {
	h := &handler{deps: deps}
	optional := auth.OptionalAuth(deps.DB)
	required := auth.RequireAuth(deps.DB)
	createRL := ratelimit.Middleware(ratelimit.New(CreateRateLimit, time.Hour), ratelimit.ByUser)

	g := api.Group("/listings")
	g.GET("", optional, h.search)
	g.GET("/:id", optional, h.get)
	g.GET("/:id/similar", optional, h.similar)
	g.POST("", required, createRL, h.create)
	g.PUT("/:id", required, h.update)
	g.DELETE("/:id", required, h.delete)
	g.POST("/:id/images", required, h.uploadImages)
	g.PUT("/:id/images/order", required, h.reorderImages)
	g.DELETE("/:id/images/:imageId", required, h.deleteImage)
	g.PATCH("/:id/status", required, h.setStatus)
	g.POST("/:id/report", required, h.report)
}

type handler struct {
	deps app.Deps
}

func (h *handler) db(c *gin.Context) *gorm.DB { return h.deps.DB.WithContext(c.Request.Context()) }

// ExpireDue is search.ExpireDue (lazy expiration of active listings).
func ExpireDue(db *gorm.DB) error { return search.ExpireDue(db) }

// load loads a (non-deleted) listing with the serializer relations; writes 404.
func (h *handler) load(c *gin.Context, id uint) (*models.Listing, bool) {
	var l models.Listing
	err := search.Preload(h.db(c)).First(&l, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		httpx.NotFound(c, "Anunțul nu a fost găsit")
		return nil, false
	}
	if err != nil {
		httpx.Internal(c, err)
		return nil, false
	}
	return &l, true
}

// loadOwned loads the listing and checks the caller is its owner (or an
// admin when allowAdmin). Writes 404/403.
func (h *handler) loadOwned(c *gin.Context, allowAdmin bool) (*models.Listing, bool) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return nil, false
	}
	l, ok := h.load(c, id)
	if !ok {
		return nil, false
	}
	if l.UserID != auth.UserID(c) && !(allowAdmin && auth.IsAdmin(c)) {
		httpx.Forbidden(c, "Doar proprietarul anunțului poate face această acțiune")
		return nil, false
	}
	return l, true
}

func (h *handler) search(c *gin.Context) {
	f, sortBy, errs := search.ParseValues(c.Request.URL.Query())
	if len(errs) > 0 {
		httpx.ValidationError(c, errs)
		return
	}
	page, perPage := httpx.Paginate(c)
	db := h.db(c)
	if err := search.ExpireDue(db); err != nil {
		httpx.Internal(c, err)
		return
	}
	res, err := search.Find(db, f, sortBy, page, perPage)
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	viewer := auth.UserID(c)
	ids := make([]uint, 0, len(res.Listings))
	for _, l := range res.Listings {
		ids = append(ids, l.ID)
	}
	fav := map[uint]bool{}
	if len(ids) > 0 {
		fav = serialize.FavoriteSet(db, viewer, ids)
	}
	items := make([]gin.H, 0, len(res.Listings))
	for i := range res.Listings {
		l := &res.Listings[i]
		var dist *float64
		if d, ok := res.Distances[l.ID]; ok {
			dist = &d
		}
		items = append(items, serialize.ListingSummary(l, viewer, fav, dist))
	}
	httpx.OK(c, http.StatusOK, httpx.Paged(items, res.Total, page, perPage))
}

// distanceFromQuery returns the distance between ?lat=&lng= and l, if sent.
func distanceFromQuery(c *gin.Context, l *models.Listing) *float64 {
	f, _, errs := search.ParseValues(c.Request.URL.Query())
	if len(errs) > 0 || f.Lat == nil || f.Lng == nil {
		return nil
	}
	d := geo.Haversine(*f.Lat, *f.Lng, l.Lat, l.Lng)
	return &d
}

func (h *handler) get(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	db := h.db(c)
	if err := search.ExpireDue(db); err != nil {
		httpx.Internal(c, err)
		return
	}
	l, ok := h.load(c, id)
	if !ok {
		return
	}
	viewer := auth.UserID(c)
	isOwner := viewer != 0 && viewer == l.UserID
	if l.Status != models.ListingStatusActive && !isOwner && !auth.IsAdmin(c) {
		// reserved / sold listings stay visible (shared links, conversations).
		if l.Status != models.ListingStatusReserved && l.Status != models.ListingStatusSold {
			httpx.NotFound(c, "Anunțul nu a fost găsit")
			return
		}
	}
	if !isOwner {
		if err := db.Model(&models.Listing{}).Where("id = ?", l.ID).
			UpdateColumn("views_count", gorm.Expr("views_count + 1")).Error; err != nil {
			httpx.Internal(c, err)
			return
		}
		l.ViewsCount++
	}
	fav := serialize.FavoriteSet(db, viewer, []uint{l.ID})
	resp := serialize.ListingWithSellerStats(db, l, viewer, fav, distanceFromQuery(c, l))
	// The seller's phone is shown only to signed-in viewers (SPEC §5.4).
	if seller, ok := resp["seller"].(gin.H); ok && viewer != 0 {
		seller["phone"] = l.User.Phone
	}
	httpx.OK(c, http.StatusOK, resp)
}

func (h *handler) similar(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	db := h.db(c)
	if err := search.ExpireDue(db); err != nil {
		httpx.Internal(c, err)
		return
	}
	l, ok := h.load(c, id)
	if !ok {
		return
	}
	catID := l.CategoryID
	f := search.Filters{CategoryID: &catID, ExcludeIDs: []uint{l.ID}}
	res, err := search.Find(db, f, search.SortNewest, 1, SimilarCount)
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	found := res.Listings
	// Not enough in the same category: complete from the parent category.
	if len(found) < SimilarCount && l.Category.ParentID != nil {
		exclude := []uint{l.ID}
		for _, x := range found {
			exclude = append(exclude, x.ID)
		}
		pf := search.Filters{CategoryID: l.Category.ParentID, ExcludeIDs: exclude}
		more, err := search.Find(db, pf, search.SortNewest, 1, SimilarCount-len(found))
		if err != nil {
			httpx.Internal(c, err)
			return
		}
		found = append(found, more.Listings...)
	}
	viewer := auth.UserID(c)
	ids := make([]uint, 0, len(found))
	for _, x := range found {
		ids = append(ids, x.ID)
	}
	fav := map[uint]bool{}
	if len(ids) > 0 {
		fav = serialize.FavoriteSet(db, viewer, ids)
	}
	items := make([]gin.H, 0, len(found))
	for i := range found {
		items = append(items, serialize.ListingSummary(&found[i], viewer, fav, distanceFromQuery(c, &found[i])))
	}
	httpx.OK(c, http.StatusOK, gin.H{"items": items})
}

// ---- report -------------------------------------------------------------------

func (h *handler) report(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	l, ok := h.load(c, id)
	if !ok {
		return
	}
	var req struct {
		Reason  string `json:"reason"`
		Details string `json:"details"`
	}
	if !httpx.BindJSON(c, &req) {
		return
	}
	req.Reason = strings.TrimSpace(req.Reason)
	req.Details = strings.TrimSpace(req.Details)
	errs := map[string]string{}
	if !models.In(req.Reason, models.ReportReasons) {
		errs["reason"] = "Alege un motiv (scam, prohibited, duplicate, wrong_category, spam, fake, other)"
	}
	if len([]rune(req.Details)) > 1000 {
		errs["details"] = "Maxim 1000 de caractere"
	}
	if len(errs) > 0 {
		httpx.ValidationError(c, errs)
		return
	}
	me := auth.UserID(c)
	if l.UserID == me {
		httpx.Forbidden(c, "Nu îți poți raporta propriul anunț")
		return
	}
	db := h.db(c)
	var n int64
	if err := db.Model(&models.Report{}).Where("listing_id = ? AND reporter_id = ?", l.ID, me).Count(&n).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	if n > 0 {
		httpx.Conflict(c, "Ai raportat deja acest anunț")
		return
	}
	lid := l.ID
	r := models.Report{ListingID: &lid, ReporterID: me, Reason: req.Reason, Details: req.Details, Status: models.ReportStatusOpen}
	if err := db.Create(&r).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	httpx.OK(c, http.StatusCreated, gin.H{
		"id": r.ID, "listing_id": r.ListingID, "reason": r.Reason, "details": r.Details,
		"status": r.Status, "created_at": serialize.Time(r.CreatedAt),
	})
}
