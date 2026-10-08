// Package searches implements /saved-searches (docs/SPEC.md §3.1). Matching
// uses the shared listing search (internal/search).
package searches

import (
	"encoding/json"
	"errors"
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

// MaxPerUser is the maximum number of saved searches per user.
const MaxPerUser = 50

// Register mounts the /saved-searches routes.
func Register(api *gin.RouterGroup, deps app.Deps) {
	h := &handler{deps: deps}
	g := api.Group("/saved-searches", auth.RequireAuth(deps.DB))
	g.GET("", h.list)
	g.POST("", h.create)
	g.PATCH("/:id", h.update)
	g.DELETE("/:id", h.delete)
	g.POST("/:id/seen", h.seen)
}

type handler struct{ deps app.Deps }

func (h *handler) db(c *gin.Context) *gorm.DB { return h.deps.DB.WithContext(c.Request.Context()) }

// ApplyFilters returns a listings query (status active) matching the saved
// search, without the exact radius check (see NewCount / search.Find).
func ApplyFilters(db *gorm.DB, s *models.SavedSearch) (*gorm.DB, error) {
	return search.Apply(db, search.FromSaved(s))
}

// Baseline is the time after which listings count as new for s.
func Baseline(s *models.SavedSearch) time.Time {
	if s.LastSeenAt != nil {
		return *s.LastSeenAt
	}
	return s.CreatedAt
}

// NewCount counts the active listings matching s published after last_seen_at.
func NewCount(db *gorm.DB, s *models.SavedSearch) (int64, error) {
	f := search.FromSaved(s)
	t := Baseline(s)
	f.PublishedAfter = &t
	n, err := search.Count(db, f)
	if err != nil {
		return 0, err
	}
	// Do not count the user's own listings.
	if n > 0 {
		own := f
		uid := s.UserID
		own.UserID = &uid
		m, err := search.Count(db, own)
		if err != nil {
			return 0, err
		}
		n -= m
	}
	return n, nil
}

// Serialize returns the saved search object with filters_label and new_count.
func Serialize(db *gorm.DB, s *models.SavedSearch) (gin.H, error) {
	n, err := NewCount(db, s)
	if err != nil {
		return nil, err
	}
	catName := ""
	var cat any
	if s.Category != nil && s.Category.ID != 0 {
		catName = s.Category.Name
		cat = serialize.Category(s.Category)
	}
	return gin.H{
		"id":             s.ID,
		"query":          s.Query,
		"category_id":    s.CategoryID,
		"category":       cat,
		"min_price":      s.MinPrice,
		"max_price":      s.MaxPrice,
		"condition":      s.Condition,
		"accepts_offers": s.AcceptsOffers,
		"city":           s.City,
		"lat":            s.Lat,
		"lng":            s.Lng,
		"radius_km":      s.RadiusKm,
		"alerts_enabled": s.AlertsEnabled,
		"last_seen_at":   serialize.TimePtr(s.LastSeenAt),
		"created_at":     serialize.Time(s.CreatedAt),
		"updated_at":     serialize.Time(s.UpdatedAt),
		"filters_label":  search.Label(search.FromSaved(s), catName),
		"new_count":      n,
	}, nil
}

func (h *handler) list(c *gin.Context) {
	db := h.db(c)
	if err := search.ExpireDue(db); err != nil {
		httpx.Internal(c, err)
		return
	}
	var rows []models.SavedSearch
	if err := db.Preload("Category").Where("user_id = ?", auth.UserID(c)).
		Order("created_at DESC, id DESC").Find(&rows).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	items := make([]gin.H, 0, len(rows))
	var totalNew int64
	for i := range rows {
		item, err := Serialize(db, &rows[i])
		if err != nil {
			httpx.Internal(c, err)
			return
		}
		totalNew += item["new_count"].(int64)
		items = append(items, item)
	}
	httpx.OK(c, http.StatusOK, gin.H{"items": items, "total": len(items), "new_total": totalNew})
}

// applyPatch applies the JSON fields present in raw to s. JSON null clears a
// nullable field. Returns field errors.
func applyPatch(db *gorm.DB, raw map[string]json.RawMessage, s *models.SavedSearch) map[string]string {
	errs := map[string]string{}
	isNull := func(m json.RawMessage) bool { return strings.TrimSpace(string(m)) == "null" }
	floatPtr := func(key string, dst **float64) {
		m, ok := raw[key]
		if !ok {
			return
		}
		if isNull(m) {
			*dst = nil
			return
		}
		var v float64
		if err := json.Unmarshal(m, &v); err != nil {
			errs[key] = "Valoare numerică invalidă"
			return
		}
		*dst = &v
	}
	str := func(key string) (string, bool, bool) { // value, present, null
		m, ok := raw[key]
		if !ok {
			return "", false, false
		}
		if isNull(m) {
			return "", true, true
		}
		var v string
		if err := json.Unmarshal(m, &v); err != nil {
			errs[key] = "Text invalid"
			return "", false, false
		}
		return strings.TrimSpace(v), true, false
	}
	boolPtr := func(key string, dst **bool) {
		m, ok := raw[key]
		if !ok {
			return
		}
		if isNull(m) {
			*dst = nil
			return
		}
		var v bool
		if err := json.Unmarshal(m, &v); err != nil {
			errs[key] = "Valoare invalidă (true/false)"
			return
		}
		*dst = &v
	}

	if v, ok, _ := str("query"); ok {
		if utf8.RuneCountInString(v) > 200 {
			errs["query"] = "Maxim 200 de caractere"
		}
		s.Query = v
	}
	if v, ok, _ := str("city"); ok {
		s.City = search.CanonicalCity(v)
		if utf8.RuneCountInString(s.City) > 100 {
			errs["city"] = "Maxim 100 de caractere"
		}
	}
	if v, ok, null := str("condition"); ok {
		if null || v == "" {
			s.Condition = nil
		} else if !models.In(v, models.Conditions) {
			errs["condition"] = "Stare invalidă (new, like_new, used)"
		} else {
			s.Condition = &v
		}
	}
	if m, ok := raw["category_id"]; ok {
		if isNull(m) {
			s.CategoryID = nil
			s.Category = nil
		} else {
			var id uint
			if err := json.Unmarshal(m, &id); err != nil {
				errs["category_id"] = "Identificator invalid"
			} else if id == 0 {
				s.CategoryID = nil
				s.Category = nil
			} else {
				var cat models.Category
				if err := db.First(&cat, id).Error; err != nil {
					errs["category_id"] = "Categoria nu există"
				} else {
					s.CategoryID = &id
					s.Category = &cat
				}
			}
		}
	}
	floatPtr("min_price", &s.MinPrice)
	floatPtr("max_price", &s.MaxPrice)
	floatPtr("lat", &s.Lat)
	floatPtr("lng", &s.Lng)
	floatPtr("radius_km", &s.RadiusKm)
	boolPtr("accepts_offers", &s.AcceptsOffers)
	if m, ok := raw["alerts_enabled"]; ok {
		var v bool
		if err := json.Unmarshal(m, &v); err != nil {
			errs["alerts_enabled"] = "Valoare invalidă (true/false)"
		} else {
			s.AlertsEnabled = v
		}
	}
	for k, e := range search.ValidateFilters(search.FromSaved(s)) {
		errs[k] = e
	}
	return errs
}

func bindRaw(c *gin.Context) (map[string]json.RawMessage, bool) {
	raw := map[string]json.RawMessage{}
	if err := c.ShouldBindJSON(&raw); err != nil {
		httpx.ValidationError(c, map[string]string{"body": "JSON invalid"})
		return nil, false
	}
	return raw, true
}

func (h *handler) respond(c *gin.Context, status int, s *models.SavedSearch) {
	db := h.db(c)
	var fresh models.SavedSearch
	if err := db.Preload("Category").First(&fresh, s.ID).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	item, err := Serialize(db, &fresh)
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	httpx.OK(c, status, item)
}

func (h *handler) create(c *gin.Context) {
	raw, ok := bindRaw(c)
	if !ok {
		return
	}
	db := h.db(c)
	me := auth.UserID(c)
	var n int64
	if err := db.Model(&models.SavedSearch{}).Where("user_id = ?", me).Count(&n).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	if n >= MaxPerUser {
		httpx.ValidationError(c, map[string]string{"body": "Ai atins limita de 50 de căutări salvate"})
		return
	}
	now := time.Now().UTC()
	s := models.SavedSearch{UserID: me, AlertsEnabled: true, LastSeenAt: &now}
	if errs := applyPatch(db, raw, &s); len(errs) > 0 {
		httpx.ValidationError(c, errs)
		return
	}
	cat := s.Category
	s.Category = nil
	if err := db.Omit("Category", "User").Create(&s).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	s.Category = cat
	h.respond(c, http.StatusCreated, &s)
}

func (h *handler) loadOwn(c *gin.Context) (*models.SavedSearch, bool) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return nil, false
	}
	var s models.SavedSearch
	err := h.db(c).Preload("Category").Where("id = ? AND user_id = ?", id, auth.UserID(c)).First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		httpx.NotFound(c, "Căutarea salvată nu a fost găsită")
		return nil, false
	}
	if err != nil {
		httpx.Internal(c, err)
		return nil, false
	}
	return &s, true
}

func (h *handler) update(c *gin.Context) {
	s, ok := h.loadOwn(c)
	if !ok {
		return
	}
	raw, ok := bindRaw(c)
	if !ok {
		return
	}
	db := h.db(c)
	if errs := applyPatch(db, raw, s); len(errs) > 0 {
		httpx.ValidationError(c, errs)
		return
	}
	s.Category = nil
	if err := db.Omit("Category", "User").Save(s).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	h.respond(c, http.StatusOK, s)
}

func (h *handler) delete(c *gin.Context) {
	s, ok := h.loadOwn(c)
	if !ok {
		return
	}
	if err := h.db(c).Delete(&models.SavedSearch{}, s.ID).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, gin.H{"ok": true})
}

func (h *handler) seen(c *gin.Context) {
	s, ok := h.loadOwn(c)
	if !ok {
		return
	}
	now := time.Now().UTC()
	if err := h.db(c).Model(&models.SavedSearch{}).Where("id = ?", s.ID).
		Updates(map[string]any{"last_seen_at": now, "updated_at": now}).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	h.respond(c, http.StatusOK, s)
}
