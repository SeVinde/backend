// Package search builds the listing search query shared by GET /listings and
// the saved searches (new_count). Text, category, price, condition, offers,
// city and promotion filters run in SQL; the radius filter uses a SQL
// bounding box and an exact Haversine check in Go (identical on SQLite and
// Postgres). Only active listings are ever matched.
package search

import (
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"sevinde/internal/geo"
	"sevinde/internal/handlers/categories"
	"sevinde/internal/jobs"
	"sevinde/internal/models"
)

// Sort orders accepted by ?sort=.
const (
	SortNewest    = "newest"
	SortPriceAsc  = "price_asc"
	SortPriceDesc = "price_desc"
	SortNearest   = "nearest"
	SortPopular   = "popular"
)

// Sorts lists the accepted sort values.
var Sorts = []string{SortNewest, SortPriceAsc, SortPriceDesc, SortNearest, SortPopular}

// MaxGeoScan caps the number of bounding-box candidates checked in Go for
// radius / nearest queries.
const MaxGeoScan = 5000

// MaxRadiusKm is the largest accepted radius.
const MaxRadiusKm = 1000

// maxQueryWords limits the number of words of ?q= used for matching.
const maxQueryWords = 8

// Filters is a listing search. Zero values / nil pointers mean "no filter".
type Filters struct {
	Query          string
	CategoryID     *uint
	MinPrice       *float64
	MaxPrice       *float64
	Condition      string
	AcceptsOffers  *bool
	City           string
	Lat, Lng       *float64
	RadiusKm       *float64
	UserID         *uint
	Promoted       *bool
	PublishedAfter *time.Time
	ExcludeIDs     []uint
}

// Center returns the reference point of the search: the explicit lat/lng, or
// the coordinates of City (when it is a known city).
func (f Filters) Center() (lat, lng float64, ok bool) {
	if f.Lat != nil && f.Lng != nil {
		return *f.Lat, *f.Lng, true
	}
	if f.City != "" {
		if c, found := geo.FindCity(f.City); found {
			return c.Lat, c.Lng, true
		}
	}
	return 0, 0, false
}

// RadiusActive reports whether the radius filter applies (radius + a center).
// When it does, City is not used as an equality filter (a 25 km radius around
// Cluj-Napoca also matches Florești or Turda).
func (f Filters) RadiusActive() bool {
	if f.RadiusKm == nil || *f.RadiusKm <= 0 {
		return false
	}
	_, _, ok := f.Center()
	return ok
}

// FromSaved converts a saved search into Filters.
func FromSaved(s *models.SavedSearch) Filters {
	f := Filters{
		Query:         s.Query,
		CategoryID:    s.CategoryID,
		MinPrice:      s.MinPrice,
		MaxPrice:      s.MaxPrice,
		AcceptsOffers: s.AcceptsOffers,
		City:          s.City,
		Lat:           s.Lat,
		Lng:           s.Lng,
		RadiusKm:      s.RadiusKm,
	}
	if s.Condition != nil {
		f.Condition = *s.Condition
	}
	return f
}

// CanonicalCity returns the canonical spelling of a known city ("cluj-napoca"
// -> "Cluj-Napoca"), or the trimmed input.
func CanonicalCity(name string) string {
	name = strings.TrimSpace(name)
	if c, ok := geo.FindCity(name); ok {
		return c.Name
	}
	return name
}

// diacritic replacements applied in SQL (LOWER() in SQLite only folds ASCII).
var foldPairs = [][2]string{
	{"ă", "a"}, {"Ă", "a"}, {"â", "a"}, {"Â", "a"}, {"î", "i"}, {"Î", "i"},
	{"ș", "s"}, {"Ș", "s"}, {"ş", "s"}, {"Ş", "s"}, {"ț", "t"}, {"Ț", "t"}, {"ţ", "t"}, {"Ţ", "t"},
}

// textExpr is LOWER(title || ' ' || description) without Romanian diacritics.
var textExpr = func() string {
	e := "LOWER(listings.title || ' ' || listings.description)"
	for _, p := range foldPairs {
		e = "REPLACE(" + e + ", '" + p[0] + "', '" + p[1] + "')"
	}
	return e
}()

func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

// Apply adds the SQL part of the filters to a listings query
// (db.Model(&models.Listing{}) is used as base). Status is always "active".
func Apply(db *gorm.DB, f Filters) (*gorm.DB, error) {
	q := db.Model(&models.Listing{}).Where("listings.status = ?", models.ListingStatusActive)
	if words := strings.Fields(geo.Fold(f.Query)); len(words) > 0 {
		if len(words) > maxQueryWords {
			words = words[:maxQueryWords]
		}
		for _, w := range words {
			q = q.Where(textExpr+` LIKE ? ESCAPE '\'`, "%"+escapeLike(w)+"%")
		}
	}
	if f.CategoryID != nil && *f.CategoryID != 0 {
		ids, err := categories.DescendantIDs(db, *f.CategoryID)
		if err != nil {
			return nil, err
		}
		q = q.Where("listings.category_id IN ?", ids)
	}
	if f.MinPrice != nil {
		q = q.Where("listings.price >= ?", *f.MinPrice)
	}
	if f.MaxPrice != nil {
		q = q.Where("listings.price <= ?", *f.MaxPrice)
	}
	if f.Condition != "" {
		q = q.Where("listings.condition = ?", f.Condition)
	}
	if f.AcceptsOffers != nil {
		q = q.Where("listings.accepts_offers = ?", *f.AcceptsOffers)
	}
	if f.UserID != nil {
		q = q.Where("listings.user_id = ?", *f.UserID)
	}
	if f.Promoted != nil {
		q = q.Where("listings.is_promoted = ?", *f.Promoted)
	}
	if f.PublishedAfter != nil {
		q = q.Where("listings.published_at > ?", f.PublishedAfter.UTC())
	}
	if len(f.ExcludeIDs) > 0 {
		q = q.Where("listings.id NOT IN ?", f.ExcludeIDs)
	}
	if f.RadiusActive() {
		lat, lng, _ := f.Center()
		minLat, maxLat, minLng, maxLng := geo.BoundingBox(lat, lng, *f.RadiusKm)
		q = q.Where("listings.lat BETWEEN ? AND ? AND listings.lng BETWEEN ? AND ?", minLat, maxLat, minLng, maxLng)
	} else if f.City != "" {
		q = q.Where("LOWER(listings.city) = ?", strings.ToLower(CanonicalCity(f.City)))
	}
	return q, nil
}

// OrderSQL returns the ORDER BY clause of a sort (nearest is done in Go and
// falls back to newest here).
func OrderSQL(s string) string {
	switch s {
	case SortPriceAsc:
		return "listings.price ASC, listings.id DESC"
	case SortPriceDesc:
		return "listings.price DESC, listings.id DESC"
	case SortPopular:
		return "(listings.views_count + listings.favorites_count) DESC, listings.id DESC"
	default:
		return "listings.published_at DESC, listings.id DESC"
	}
}

// Result is a page of matching listings.
type Result struct {
	Listings  []models.Listing
	Distances map[uint]float64 // set when the search has a center
	Total     int64
}

// Preload loads the relations needed by serialize.Listing.
func Preload(db *gorm.DB) *gorm.DB {
	return db.Preload("Images").Preload("Specs").Preload("Category").Preload("User")
}

type geoRow struct {
	ID       uint
	Lat, Lng float64
}

// geoCandidates returns the ids (in SQL order, or by distance for nearest)
// that pass the exact radius check, with their distances.
func geoCandidates(q *gorm.DB, f Filters, sortBy string) ([]uint, map[uint]float64, error) {
	var rows []geoRow
	if err := q.Select("listings.id, listings.lat, listings.lng").Order(OrderSQL(sortBy)).
		Limit(MaxGeoScan).Scan(&rows).Error; err != nil {
		return nil, nil, err
	}
	lat, lng, _ := f.Center()
	radius := f.RadiusActive()
	ids := make([]uint, 0, len(rows))
	dist := make(map[uint]float64, len(rows))
	for _, r := range rows {
		d := geo.Haversine(lat, lng, r.Lat, r.Lng)
		if radius && d > *f.RadiusKm {
			continue
		}
		ids = append(ids, r.ID)
		dist[r.ID] = d
	}
	if sortBy == SortNearest {
		sort.SliceStable(ids, func(i, j int) bool { return dist[ids[i]] < dist[ids[j]] })
	}
	return ids, dist, nil
}

// Find runs the search and returns one page (relations preloaded).
func Find(db *gorm.DB, f Filters, sortBy string, page, perPage int) (Result, error) {
	res := Result{}
	q, err := Apply(db, f)
	if err != nil {
		return res, err
	}
	q = q.Session(&gorm.Session{})
	lat, lng, hasCenter := f.Center()
	if sortBy == SortNearest && !hasCenter {
		sortBy = SortNewest
	}
	offset := (page - 1) * perPage

	if f.RadiusActive() || sortBy == SortNearest {
		ids, dist, err := geoCandidates(q, f, sortBy)
		if err != nil {
			return res, err
		}
		res.Total = int64(len(ids))
		res.Distances = dist
		if offset >= len(ids) {
			return res, nil
		}
		end := offset + perPage
		if end > len(ids) {
			end = len(ids)
		}
		pageIDs := ids[offset:end]
		var rows []models.Listing
		if err := Preload(db).Where("id IN ?", pageIDs).Find(&rows).Error; err != nil {
			return res, err
		}
		byID := make(map[uint]models.Listing, len(rows))
		for _, l := range rows {
			byID[l.ID] = l
		}
		for _, id := range pageIDs {
			if l, ok := byID[id]; ok {
				res.Listings = append(res.Listings, l)
			}
		}
		return res, nil
	}

	if err := q.Count(&res.Total).Error; err != nil {
		return res, err
	}
	if err := Preload(q).Order(OrderSQL(sortBy)).Offset(offset).Limit(perPage).Find(&res.Listings).Error; err != nil {
		return res, err
	}
	if hasCenter {
		res.Distances = make(map[uint]float64, len(res.Listings))
		for _, l := range res.Listings {
			res.Distances[l.ID] = geo.Haversine(lat, lng, l.Lat, l.Lng)
		}
	}
	return res, nil
}

// Count returns the number of active listings matching f (exact radius check).
func Count(db *gorm.DB, f Filters) (int64, error) {
	q, err := Apply(db, f)
	if err != nil {
		return 0, err
	}
	if f.RadiusActive() {
		ids, _, err := geoCandidates(q, f, SortNewest)
		return int64(len(ids)), err
	}
	var n int64
	err = q.Count(&n).Error
	return n, err
}

// ExpireDue marks active listings whose expires_at has passed as expired.
// Called lazily before reads.
// The owner gets the same "listing" notification as from the periodic job
// (jobs.ExpireDue), so lazily expired listings are not missed by it.
func ExpireDue(db *gorm.DB) error {
	_, err := jobs.ExpireDue(db, time.Now().UTC())
	return err
}

// ---- query string parsing ---------------------------------------------------

// ParseBool accepts 1/0, true/false, yes/no, da/nu.
func ParseBool(s string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "da", "on":
		return true, true
	case "0", "false", "no", "nu", "off":
		return false, true
	}
	return false, false
}

// ParseValues reads the GET /listings query parameters. errs maps a parameter
// to a Romanian message (respond 422 when non-empty).
func ParseValues(v url.Values) (f Filters, sortBy string, errs map[string]string) {
	errs = map[string]string{}
	f.Query = strings.TrimSpace(v.Get("q"))
	if len([]rune(f.Query)) > 200 {
		f.Query = string([]rune(f.Query)[:200])
	}
	num := func(key string) *float64 {
		s := strings.TrimSpace(v.Get(key))
		if s == "" {
			return nil
		}
		x, err := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
		if err != nil {
			errs[key] = "Valoare numerică invalidă"
			return nil
		}
		return &x
	}
	id := func(key string) *uint {
		s := strings.TrimSpace(v.Get(key))
		if s == "" {
			return nil
		}
		n, err := strconv.ParseUint(s, 10, 64)
		if err != nil || n == 0 {
			errs[key] = "Identificator invalid"
			return nil
		}
		u := uint(n)
		return &u
	}
	boolean := func(key string) *bool {
		s := strings.TrimSpace(v.Get(key))
		if s == "" {
			return nil
		}
		b, ok := ParseBool(s)
		if !ok {
			errs[key] = "Valoare invalidă (true/false)"
			return nil
		}
		return &b
	}
	f.CategoryID = id("category_id")
	f.UserID = id("user_id")
	f.MinPrice = num("min_price")
	f.MaxPrice = num("max_price")
	f.Lat = num("lat")
	f.Lng = num("lng")
	f.RadiusKm = num("radius_km")
	f.AcceptsOffers = boolean("accepts_offers")
	f.Promoted = boolean("promoted")
	f.City = strings.TrimSpace(v.Get("city"))
	if c := strings.TrimSpace(v.Get("condition")); c != "" {
		if !models.In(c, models.Conditions) {
			errs["condition"] = "Stare invalidă (new, like_new, used)"
		} else {
			f.Condition = c
		}
	}
	sortBy = strings.TrimSpace(v.Get("sort"))
	if sortBy == "" {
		sortBy = SortNewest
	} else if !models.In(sortBy, Sorts) {
		errs["sort"] = "Sortare invalidă (newest, price_asc, price_desc, nearest, popular)"
		sortBy = SortNewest
	}
	for k, e := range ValidateFilters(f) {
		errs[k] = e
	}
	return f, sortBy, errs
}

// ValidateFilters checks ranges and lat/lng pairing.
func ValidateFilters(f Filters) map[string]string {
	errs := map[string]string{}
	if f.MinPrice != nil && *f.MinPrice < 0 {
		errs["min_price"] = "Prețul minim nu poate fi negativ"
	}
	if f.MaxPrice != nil && *f.MaxPrice < 0 {
		errs["max_price"] = "Prețul maxim nu poate fi negativ"
	}
	if f.MinPrice != nil && f.MaxPrice != nil && *f.MinPrice > *f.MaxPrice {
		errs["max_price"] = "Prețul maxim trebuie să fie mai mare decât cel minim"
	}
	if (f.Lat == nil) != (f.Lng == nil) {
		errs["lat"] = "Trimite atât lat cât și lng"
	}
	if f.Lat != nil && (*f.Lat < -90 || *f.Lat > 90) {
		errs["lat"] = "Latitudine invalidă"
	}
	if f.Lng != nil && (*f.Lng < -180 || *f.Lng > 180) {
		errs["lng"] = "Longitudine invalidă"
	}
	if f.RadiusKm != nil && (*f.RadiusKm <= 0 || *f.RadiusKm > MaxRadiusKm) {
		errs["radius_km"] = "Raza trebuie să fie între 0 și 1000 km"
	}
	if f.Condition != "" && !models.In(f.Condition, models.Conditions) {
		errs["condition"] = "Stare invalidă (new, like_new, used)"
	}
	return errs
}
