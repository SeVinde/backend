package favorites_test

import (
	"fmt"
	"testing"
	"time"

	"gorm.io/gorm"

	"sevinde/internal/models"
	"sevinde/internal/testutil"
)

func mkListing(t *testing.T, db *gorm.DB, userID uint, title string, price float64) models.Listing {
	t.Helper()
	cat := models.Category{Name: "Cat " + title, Slug: fmt.Sprintf("cat-%d", time.Now().UnixNano()), IsActive: true}
	if err := db.Create(&cat).Error; err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	exp := now.Add(models.ListingLifetime)
	l := models.Listing{UserID: userID, CategoryID: cat.ID, Title: title, Description: "Descriere suficient de lungă.",
		Price: price, Currency: "RON", Condition: "used", Status: models.ListingStatusActive, City: "Cluj-Napoca",
		Lat: 46.77, Lng: 23.62, PublishedAt: &now, ExpiresAt: &exp, Ref: fmt.Sprintf("SV-%07d", time.Now().UnixNano()%10000000)}
	if err := db.Create(&l).Error; err != nil {
		t.Fatal(err)
	}
	return l
}

func TestFavorites(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	_, seller := testutil.RegisterAndLogin(t, r, "seller@example.com")
	token, _ := testutil.RegisterAndLogin(t, r, "fan@example.com")
	a := mkListing(t, deps.DB, seller.ID, "Bicicletă de oraș Pegas cadru 52", 850)
	b := mkListing(t, deps.DB, seller.ID, "Canapea extensibilă trei locuri", 1350)

	if w := testutil.DoJSON(t, r, "GET", "/api/v1/favorites", nil, ""); w.Code != 401 {
		t.Fatalf("anon: %d", w.Code)
	}
	for i := 0; i < 2; i++ { // idempotent
		w := testutil.DoJSON(t, r, "POST", fmt.Sprintf("/api/v1/favorites/%d", a.ID), nil, token)
		m := testutil.Decode(t, w)
		if w.Code != 200 || m["is_favorite"] != true || m["favorites_count"].(float64) != 1 {
			t.Fatalf("add #%d: %d %v", i, w.Code, m)
		}
	}
	time.Sleep(5 * time.Millisecond)
	testutil.DoJSON(t, r, "POST", fmt.Sprintf("/api/v1/favorites/%d", b.ID), nil, token)
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/favorites/9999", nil, token); w.Code != 404 {
		t.Fatalf("missing listing: %d", w.Code)
	}

	// Price drop on b.
	if err := deps.DB.Model(&models.Listing{}).Where("id = ?", b.ID).Update("price", 1200).Error; err != nil {
		t.Fatal(err)
	}
	w := testutil.DoJSON(t, r, "GET", "/api/v1/favorites", nil, token)
	m := testutil.Decode(t, w)
	list := m["items"].([]any)
	if w.Code != 200 || len(list) != 2 || m["total"].(float64) != 2 {
		t.Fatalf("list: %d %v", w.Code, m)
	}
	first := list[0].(map[string]any)
	if uint(first["id"].(float64)) != b.ID {
		t.Fatalf("order: newest first expected, got %v", first["title"])
	}
	if first["price_drop_label"] != "Preț redus cu 150 lei" || first["old_price_label"] != "1 350 lei" || first["is_favorite"] != true {
		t.Fatalf("price drop: %v", first)
	}
	if second := list[1].(map[string]any); second["price_drop_label"] != nil {
		t.Fatalf("no drop expected: %v", second["price_drop_label"])
	}

	// Remove (twice: idempotent).
	for i := 0; i < 2; i++ {
		w = testutil.DoJSON(t, r, "DELETE", fmt.Sprintf("/api/v1/favorites/%d", a.ID), nil, token)
		m = testutil.Decode(t, w)
		if w.Code != 200 || m["is_favorite"] != false || m["favorites_count"].(float64) != 0 {
			t.Fatalf("remove #%d: %d %v", i, w.Code, m)
		}
	}
	// Deleted listings disappear from the list.
	deps.DB.Delete(&models.Listing{}, b.ID)
	m = testutil.Decode(t, testutil.DoJSON(t, r, "GET", "/api/v1/favorites", nil, token))
	if len(m["items"].([]any)) != 0 {
		t.Fatalf("deleted listing still listed: %v", m)
	}
}
