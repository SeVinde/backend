package searches_test

import (
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"gorm.io/gorm"

	"sevinde/internal/handlers/searches"
	"sevinde/internal/models"
	"sevinde/internal/search"
	"sevinde/internal/testutil"
)

var refN atomic.Int64

func mkListing(t *testing.T, db *gorm.DB, userID, catID uint, title string, price, lat, lng float64, published time.Time) models.Listing {
	t.Helper()
	exp := published.Add(models.ListingLifetime)
	l := models.Listing{UserID: userID, CategoryID: catID, Title: title, Description: "Descriere suficient de lungă.",
		Price: price, Currency: "RON", Condition: "used", Status: models.ListingStatusActive, City: "Cluj-Napoca",
		Lat: lat, Lng: lng, PublishedAt: &published, ExpiresAt: &exp, Ref: fmt.Sprintf("SV-%07d", refN.Add(1))}
	if err := db.Create(&l).Error; err != nil {
		t.Fatal(err)
	}
	return l
}

func TestLabel(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	cases := []struct {
		in   search.Filters
		want string
	}{
		{search.Filters{MaxPrice: f(1500), RadiusKm: f(5), City: "cluj-napoca"}, "Sub 1 500 lei · până la 5 km · Cluj-Napoca"},
		{search.Filters{}, "Toată țara · orice preț"},
		{search.Filters{MinPrice: f(500), MaxPrice: f(2000), City: "Iasi", Condition: "used"}, "500 – 2 000 lei · Iași · Utilizat"},
		{search.Filters{MinPrice: f(100)}, "Toată țara · Peste 100 lei"},
	}
	for _, c := range cases {
		if got := search.Label(c.in, ""); got != c.want {
			t.Errorf("Label = %q, want %q", got, c.want)
		}
	}
	if got := search.Label(search.Filters{}, "Telefoane"); got != "Toată țara · orice preț · Telefoane" {
		t.Errorf("with category: %q", got)
	}
}

func TestSavedSearches(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	db := deps.DB
	token, me := testutil.RegisterAndLogin(t, r, "ioana@example.com")
	_, seller := testutil.RegisterAndLogin(t, r, "seller@example.com")
	root := models.Category{Name: "Sport", Slug: "sport", IsActive: true}
	db.Create(&root)
	bikes := models.Category{Name: "Biciclete", Slug: "biciclete", ParentID: &root.ID, IsActive: true}
	db.Create(&bikes)

	// validation
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/saved-searches", map[string]any{"min_price": 10, "max_price": 5, "condition": "x"}, token); w.Code != 422 {
		t.Fatalf("validation: %d %s", w.Code, w.Body.String())
	}
	w := testutil.DoJSON(t, r, "POST", "/api/v1/saved-searches", map[string]any{
		"query": "bicicleta", "category_id": root.ID, "max_price": 1500, "city": "Cluj-Napoca", "radius_km": 5, "alerts_enabled": true,
	}, token)
	if w.Code != 201 {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	s := testutil.Decode(t, w)
	sid := uint(s["id"].(float64))
	if s["filters_label"] != "Sub 1 500 lei · până la 5 km · Cluj-Napoca · Sport" || s["new_count"].(float64) != 0 || s["last_seen_at"] == nil {
		t.Fatalf("created: %v", s)
	}

	// Push last_seen_at back, then add listings.
	seen := time.Now().UTC().Add(-time.Hour)
	db.Model(&models.SavedSearch{}).Where("id = ?", sid).Update("last_seen_at", seen)
	now := time.Now().UTC()
	mkListing(t, db, seller.ID, bikes.ID, "Bicicletă de oraș Pegas cadru 52", 850, 46.7712, 23.6236, now)                   // match
	mkListing(t, db, seller.ID, bikes.ID, "Bicicletă cursieră foarte scumpă", 5000, 46.7712, 23.6236, now)                  // too expensive
	mkListing(t, db, seller.ID, bikes.ID, "Bicicletă MTB în Turda, aproape nouă", 700, 46.5667, 23.7833, now)               // too far
	mkListing(t, db, seller.ID, bikes.ID, "Bicicletă veche publicată de mult", 300, 46.7712, 23.6236, seen.Add(-time.Hour)) // old
	mkListing(t, db, me.ID, bikes.ID, "Bicicletă proprie care nu contează", 300, 46.7712, 23.6236, now)                     // own

	w = testutil.DoJSON(t, r, "GET", "/api/v1/saved-searches", nil, token)
	m := testutil.Decode(t, w)
	list := m["items"].([]any)
	if w.Code != 200 || len(list) != 1 {
		t.Fatalf("list: %d %v", w.Code, m)
	}
	if got := list[0].(map[string]any)["new_count"].(float64); got != 1 {
		t.Fatalf("new_count = %v", got)
	}
	if m["new_total"].(float64) != 1 {
		t.Fatalf("new_total = %v", m["new_total"])
	}

	// ApplyFilters is reusable (SQL part, bounding box only).
	var ss models.SavedSearch
	db.First(&ss, sid)
	q, err := searches.ApplyFilters(db, &ss)
	if err != nil {
		t.Fatal(err)
	}
	var n int64
	q.Count(&n)
	if n != 3 { // match + old + own (all within bbox, price ok)
		t.Fatalf("ApplyFilters count = %d", n)
	}

	// seen resets new_count.
	w = testutil.DoJSON(t, r, "POST", fmt.Sprintf("/api/v1/saved-searches/%d/seen", sid), nil, token)
	if w.Code != 200 || testutil.Decode(t, w)["new_count"].(float64) != 0 {
		t.Fatalf("seen: %d %s", w.Code, w.Body.String())
	}

	// PATCH: toggle alerts and clear filters with null.
	w = testutil.DoJSON(t, r, "PATCH", fmt.Sprintf("/api/v1/saved-searches/%d", sid), map[string]any{
		"alerts_enabled": false, "max_price": nil, "radius_km": nil, "city": "", "category_id": nil,
	}, token)
	p := testutil.Decode(t, w)
	if w.Code != 200 || p["alerts_enabled"] != false || p["max_price"] != nil || p["filters_label"] != "Toată țara · orice preț" {
		t.Fatalf("patch: %d %v", w.Code, p)
	}
	if p["query"] != "bicicleta" {
		t.Fatalf("query must be kept: %v", p["query"])
	}

	// Other users cannot touch it.
	other, _ := testutil.RegisterAndLogin(t, r, "other@example.com")
	if w := testutil.DoJSON(t, r, "DELETE", fmt.Sprintf("/api/v1/saved-searches/%d", sid), nil, other); w.Code != 404 {
		t.Fatalf("other delete: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "DELETE", fmt.Sprintf("/api/v1/saved-searches/%d", sid), nil, token); w.Code != 200 {
		t.Fatalf("delete: %d", w.Code)
	}
	if m := testutil.Decode(t, testutil.DoJSON(t, r, "GET", "/api/v1/saved-searches", nil, token)); len(m["items"].([]any)) != 0 {
		t.Fatalf("after delete: %v", m)
	}
}
