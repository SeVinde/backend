package notify_test

import (
	"encoding/json"
	"testing"

	"sevinde/internal/models"
	"sevinde/internal/notify"
	"sevinde/internal/testutil"
)

func TestCreate(t *testing.T) {
	db := testutil.NewTestDB(t)
	u := models.User{Email: "a@example.com", PasswordHash: "x", Name: "Ana"}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	if err := notify.Create(db, u.ID, models.NotificationTypeOffer, "Ofertă nouă", "1 900 lei", map[string]any{"offer_id": 3}); err != nil {
		t.Fatal(err)
	}
	if err := notify.Create(db, u.ID, "bogus", "x", "", nil); err == nil {
		t.Fatal("expected error for invalid type")
	}
	if err := notify.Create(db, 0, models.NotificationTypeSystem, "x", "", nil); err != nil {
		t.Fatal("userID 0 must be a no-op")
	}
	var n models.Notification
	if err := db.First(&n).Error; err != nil {
		t.Fatal(err)
	}
	var data map[string]any
	if err := json.Unmarshal([]byte(n.Data), &data); err != nil || data["offer_id"] != float64(3) {
		t.Fatalf("bad data %q", n.Data)
	}
	if notify.UnreadCount(db, u.ID) != 1 {
		t.Fatal("unread count")
	}
}
