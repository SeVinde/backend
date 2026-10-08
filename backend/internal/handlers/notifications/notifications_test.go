package notifications_test

import (
	"fmt"
	"net/http"
	"testing"

	"sevinde/internal/models"
	"sevinde/internal/notify"
	"sevinde/internal/testutil"
)

func TestNotifications(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	tok, u := testutil.RegisterAndLogin(t, r, "ioana@example.com")
	otherTok, other := testutil.RegisterAndLogin(t, r, "radu@example.com")
	for i := 0; i < 3; i++ {
		if err := notify.Create(deps.DB, u.ID, models.NotificationTypeMessage, fmt.Sprintf("Mesaj %d", i), "corp", map[string]any{"conversation_id": i + 1}); err != nil {
			t.Fatal(err)
		}
	}
	if err := notify.Create(deps.DB, other.ID, models.NotificationTypeSystem, "Altul", "", nil); err != nil {
		t.Fatal(err)
	}

	w := testutil.DoJSON(t, r, "GET", "/api/v1/notifications?per_page=2", nil, tok)
	if w.Code != http.StatusOK {
		t.Fatal(w.Body.String())
	}
	body := testutil.Decode(t, w)
	items := body["items"].([]any)
	if body["total"] != float64(3) || body["unread_count"] != float64(3) || len(items) != 2 || body["per_page"] != float64(2) {
		t.Fatalf("list %v", body)
	}
	first := items[0].(map[string]any)
	if first["title"] != "Mesaj 2" || first["data"].(map[string]any)["conversation_id"] != float64(3) || first["is_read"] != false {
		t.Fatalf("newest first / data decoded: %v", first)
	}

	// mark one read
	nid := int(first["id"].(float64))
	w = testutil.DoJSON(t, r, "POST", fmt.Sprintf("/api/v1/notifications/%d/read", nid), nil, tok)
	if w.Code != http.StatusOK {
		t.Fatal(w.Body.String())
	}
	if m := testutil.Decode(t, w); m["read_at"] == nil || m["unread_count"] != float64(2) {
		t.Fatalf("read %v", m)
	}
	// someone else's notification -> 404
	w = testutil.DoJSON(t, r, "POST", fmt.Sprintf("/api/v1/notifications/%d/read", nid), nil, otherTok)
	if w.Code != http.StatusNotFound {
		t.Fatalf("foreign read: %d", w.Code)
	}
	// unread filter
	w = testutil.DoJSON(t, r, "GET", "/api/v1/notifications?unread=1", nil, tok)
	if m := testutil.Decode(t, w); m["total"] != float64(2) {
		t.Fatalf("unread filter %v", m)
	}
	// read-all
	w = testutil.DoJSON(t, r, "POST", "/api/v1/notifications/read-all", nil, tok)
	if m := testutil.Decode(t, w); w.Code != http.StatusOK || m["updated"] != float64(2) {
		t.Fatalf("read-all %d %v", w.Code, m)
	}
	w = testutil.DoJSON(t, r, "GET", "/api/v1/notifications", nil, tok)
	if m := testutil.Decode(t, w); m["unread_count"] != float64(0) {
		t.Fatalf("after read-all %v", m)
	}
	// the other user's notification is untouched
	w = testutil.DoJSON(t, r, "GET", "/api/v1/notifications", nil, otherTok)
	if m := testutil.Decode(t, w); m["total"] != float64(1) || m["unread_count"] != float64(1) {
		t.Fatalf("other %v", m)
	}
	// auth required
	if w = testutil.DoJSON(t, r, "GET", "/api/v1/notifications", nil, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("anon %d", w.Code)
	}
}

// End-to-end: a chat message creates a notification visible via the API.
func TestChatCreatesNotification(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	sellerTok, seller := testutil.RegisterAndLogin(t, r, "ioana@example.com")
	buyerTok, _ := testutil.RegisterAndLogin(t, r, "radu@example.com")
	cat := models.Category{Name: "Auto", Slug: "auto", IsActive: true}
	deps.DB.Create(&cat)
	l := models.Listing{UserID: seller.ID, CategoryID: cat.ID, Title: "Dacia Logan 2015 benzină", Description: "Mașină întreținută, acte la zi.",
		Price: 15000, Currency: "RON", Status: models.ListingStatusActive, AcceptsOffers: true, Ref: "SV-N000001"}
	if err := deps.DB.Create(&l).Error; err != nil {
		t.Fatal(err)
	}
	w := testutil.DoJSON(t, r, "POST", "/api/v1/conversations", map[string]any{"listing_id": l.ID}, buyerTok)
	cid := int(testutil.Decode(t, w)["id"].(float64))
	testutil.DoJSON(t, r, "POST", fmt.Sprintf("/api/v1/conversations/%d/offers", cid), map[string]any{"amount": 14000}, buyerTok)

	w = testutil.DoJSON(t, r, "GET", "/api/v1/notifications", nil, sellerTok)
	m := testutil.Decode(t, w)
	items := m["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["type"] != "offer" || items[0].(map[string]any)["title"] != "Ofertă nouă: 14 000 lei" {
		t.Fatalf("notifications %v", m)
	}
}
