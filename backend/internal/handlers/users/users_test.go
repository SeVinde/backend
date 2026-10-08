package users_test

import (
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"gorm.io/gorm"

	"sevinde/internal/models"
	"sevinde/internal/testutil"
)

var refN atomic.Int64

func mkListing(t *testing.T, db *gorm.DB, userID uint, status string, views int) models.Listing {
	t.Helper()
	var cat models.Category
	if err := db.Where("slug = ?", "c").FirstOrCreate(&cat, models.Category{Name: "C", Slug: "c", IsActive: true}).Error; err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	exp := now.Add(models.ListingLifetime)
	l := models.Listing{UserID: userID, CategoryID: cat.ID, Title: "Anunț de test pentru utilizatori", Description: "Descriere suficient de lungă.",
		Price: 100, Currency: "RON", Condition: "used", Status: status, City: "Cluj-Napoca", Lat: 46.77, Lng: 23.62,
		PublishedAt: &now, ExpiresAt: &exp, ViewsCount: views, Ref: fmt.Sprintf("SV-%07d", refN.Add(1))}
	if err := db.Create(&l).Error; err != nil {
		t.Fatal(err)
	}
	return l
}

func TestMeListingsStatsTransactions(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	db := deps.DB
	token, me := testutil.RegisterAndLogin(t, r, "me@example.com")
	_, buyer := testutil.RegisterAndLogin(t, r, "buyer@example.com")

	a := mkListing(t, db, me.ID, models.ListingStatusActive, 10)
	mkListing(t, db, me.ID, models.ListingStatusDraft, 0)
	s := mkListing(t, db, me.ID, models.ListingStatusSold, 5)
	mkListing(t, db, buyer.ID, models.ListingStatusActive, 99)

	w := testutil.DoJSON(t, r, "GET", "/api/v1/users/me/listings", nil, token)
	m := testutil.Decode(t, w)
	if w.Code != 200 || m["total"].(float64) != 3 || m["counts"].(map[string]any)["draft"].(float64) != 1 {
		t.Fatalf("me/listings: %d %v", w.Code, m)
	}
	m = testutil.Decode(t, testutil.DoJSON(t, r, "GET", "/api/v1/users/me/listings?status=draft", nil, token))
	if m["total"].(float64) != 1 {
		t.Fatalf("status filter: %v", m)
	}
	if w := testutil.DoJSON(t, r, "GET", "/api/v1/users/me/listings?status=x", nil, token); w.Code != 422 {
		t.Fatalf("bad status: %d", w.Code)
	}

	// Conversations / offers for the stats.
	conv := models.Conversation{ListingID: a.ID, BuyerID: buyer.ID, SellerID: me.ID, SellerUnread: 3, BuyerUnread: 1}
	db.Create(&conv)
	other := mkListing(t, db, buyer.ID, models.ListingStatusActive, 0)
	conv2 := models.Conversation{ListingID: other.ID, BuyerID: me.ID, SellerID: buyer.ID, BuyerUnread: 2}
	db.Create(&conv2)
	db.Create(&models.Offer{ConversationID: conv.ID, ListingID: a.ID, FromUserID: buyer.ID, ToUserID: me.ID, Amount: 90,
		Status: models.OfferStatusPending, ExpiresAt: time.Now().UTC().Add(time.Hour)})
	db.Create(&models.Offer{ConversationID: conv.ID, ListingID: a.ID, FromUserID: buyer.ID, ToUserID: me.ID, Amount: 80,
		Status: models.OfferStatusPending, ExpiresAt: time.Now().UTC().Add(-time.Hour)}) // expired
	db.Create(&models.Review{SellerID: me.ID, ReviewerID: buyer.ID, Rating: 4})
	bid := buyer.ID
	db.Create(&models.Transaction{ListingID: s.ID, SellerID: me.ID, BuyerID: &bid, Amount: 95, Currency: "RON"})

	w = testutil.DoJSON(t, r, "GET", "/api/v1/users/me/stats", nil, token)
	st := testutil.Decode(t, w)
	want := map[string]float64{"active_listings": 1, "sold": 1, "rating": 4, "reviews_count": 1, "total_views": 15,
		"offers_received_pending": 1, "unread_messages": 5}
	for k, v := range want {
		if st[k].(float64) != v {
			t.Errorf("stats[%s] = %v, want %v", k, st[k], v)
		}
	}

	w = testutil.DoJSON(t, r, "GET", "/api/v1/users/me/transactions", nil, token)
	tx := testutil.Decode(t, w)["items"].([]any)
	if w.Code != 200 || len(tx) != 1 {
		t.Fatalf("transactions: %d %s", w.Code, w.Body.String())
	}
	t0 := tx[0].(map[string]any)
	if t0["role"] != "sell" || t0["amount_label"] != "95 lei" || t0["other_user"].(map[string]any)["name"] != "buyer" ||
		t0["listing"].(map[string]any)["id"].(float64) != float64(s.ID) {
		t.Fatalf("transaction: %v", t0)
	}
	btok, _ := testutil.RegisterAndLogin(t, r, "buyer@example.com")
	bt := testutil.Decode(t, testutil.DoJSON(t, r, "GET", "/api/v1/users/me/transactions", nil, btok))["items"].([]any)
	if len(bt) != 1 || bt[0].(map[string]any)["role"] != "buy" {
		t.Fatalf("buyer transactions: %v", bt)
	}

	// Public profile + listings.
	w = testutil.DoJSON(t, r, "GET", fmt.Sprintf("/api/v1/users/%d", me.ID), nil, "")
	p := testutil.Decode(t, w)
	if w.Code != 200 || p["stats"].(map[string]any)["sold"].(float64) != 1 || p["email"] != nil {
		t.Fatalf("profile: %d %v", w.Code, p)
	}
	pl := testutil.Decode(t, testutil.DoJSON(t, r, "GET", fmt.Sprintf("/api/v1/users/%d/listings", me.ID), nil, ""))
	if pl["total"].(float64) != 1 {
		t.Fatalf("public listings (active only): %v", pl)
	}
	if w := testutil.DoJSON(t, r, "GET", "/api/v1/users/9999", nil, ""); w.Code != 404 {
		t.Fatalf("missing user: %d", w.Code)
	}
}

func TestReviews(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	db := deps.DB
	stok, seller := testutil.RegisterAndLogin(t, r, "seller@example.com")
	btok, buyer := testutil.RegisterAndLogin(t, r, "buyer@example.com")
	stranger, _ := testutil.RegisterAndLogin(t, r, "stranger@example.com")
	l := mkListing(t, db, seller.ID, models.ListingStatusSold, 0)
	bid := buyer.ID
	db.Create(&models.Transaction{ListingID: l.ID, SellerID: seller.ID, BuyerID: &bid, Amount: 100})
	path := fmt.Sprintf("/api/v1/users/%d/reviews", seller.ID)

	if w := testutil.DoJSON(t, r, "POST", path, map[string]any{"rating": 6}, btok); w.Code != 422 {
		t.Fatalf("rating range: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "POST", path, map[string]any{"rating": 5}, stok); w.Code != 403 {
		t.Fatalf("self review: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "POST", path, map[string]any{"rating": 1}, stranger); w.Code != 403 {
		t.Fatalf("stranger review: %d", w.Code)
	}
	w := testutil.DoJSON(t, r, "POST", path, map[string]any{"rating": 5, "comment": "Totul perfect", "listing_id": l.ID}, btok)
	if w.Code != 201 {
		t.Fatalf("review: %d %s", w.Code, w.Body.String())
	}
	rv := testutil.Decode(t, w)
	if rv["listing_title"] != l.Title || rv["reviewer"].(map[string]any)["id"].(float64) != float64(buyer.ID) {
		t.Fatalf("review body: %v", rv)
	}
	if w := testutil.DoJSON(t, r, "POST", path, map[string]any{"rating": 4, "listing_id": l.ID}, btok); w.Code != 409 {
		t.Fatalf("duplicate: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "POST", path, map[string]any{"rating": 3}, btok); w.Code != 201 {
		t.Fatalf("general review: %d %s", w.Code, w.Body.String())
	}
	if w := testutil.DoJSON(t, r, "POST", path, map[string]any{"rating": 3}, btok); w.Code != 409 {
		t.Fatalf("duplicate general: %d", w.Code)
	}

	w = testutil.DoJSON(t, r, "GET", path, nil, "")
	m := testutil.Decode(t, w)
	if w.Code != 200 || m["total"].(float64) != 2 || m["average"].(float64) != 4 || len(m["items"].([]any)) != 2 {
		t.Fatalf("list reviews: %d %v", w.Code, m)
	}
}
