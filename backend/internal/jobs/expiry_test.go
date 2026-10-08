package jobs_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"sevinde/internal/jobs"
	"sevinde/internal/models"
	"sevinde/internal/testutil"
)

func setup(t *testing.T) (*gorm.DB, models.User, func(title, status string, expires time.Time) models.Listing) {
	t.Helper()
	db := testutil.NewTestDB(t)
	u := models.User{Email: "ioana@example.com", PasswordHash: "x", Name: "Ioana"}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	cat := models.Category{Name: "Diverse", Slug: "diverse"}
	if err := db.Create(&cat).Error; err != nil {
		t.Fatal(err)
	}
	n := 0
	mk := func(title, status string, expires time.Time) models.Listing {
		n++
		l := models.Listing{UserID: u.ID, CategoryID: cat.ID, Title: title, Description: "descriere suficient de lungă",
			Status: status, ExpiresAt: &expires, Ref: fmt.Sprintf("SV-T%d", n)}
		if err := db.Omit("User", "Category", "Buyer").Create(&l).Error; err != nil {
			t.Fatal(err)
		}
		return l
	}
	return db, u, mk
}

func status(t *testing.T, db *gorm.DB, id uint) models.Listing {
	t.Helper()
	var l models.Listing
	if err := db.First(&l, id).Error; err != nil {
		t.Fatal(err)
	}
	return l
}

func notifications(db *gorm.DB, uid uint) []models.Notification {
	var ns []models.Notification
	db.Where("user_id = ?", uid).Order("id").Find(&ns)
	return ns
}

func TestRunExpiry(t *testing.T) {
	db, u, mk := setup(t)
	now := time.Date(2026, 10, 8, 12, 0, 0, 0, time.UTC)
	overdue := mk("Anunț expirat ieri", models.ListingStatusActive, now.Add(-24*time.Hour))
	soon := mk("Anunț care expiră curând", models.ListingStatusActive, now.Add(50*time.Hour)) // 3 days (rounded up)
	tomorrow := mk("Anunț care expiră mâine", models.ListingStatusActive, now.Add(5*time.Hour))
	later := mk("Anunț care expiră peste o săptămână", models.ListingStatusActive, now.Add(7*24*time.Hour))
	soldOverdue := mk("Anunț vândut cu data trecută", models.ListingStatusSold, now.Add(-time.Hour))

	expired, warned, err := jobs.RunExpiryAt(db, now)
	if err != nil || expired != 1 || warned != 2 {
		t.Fatalf("expired=%d warned=%d err=%v", expired, warned, err)
	}
	if l := status(t, db, overdue.ID); l.Status != models.ListingStatusExpired {
		t.Fatalf("overdue status = %s", l.Status)
	}
	if l := status(t, db, soldOverdue.ID); l.Status != models.ListingStatusSold {
		t.Fatalf("sold listing changed: %s", l.Status)
	}
	if l := status(t, db, soon.ID); l.Status != models.ListingStatusActive || l.ExpiryNotifiedAt == nil || !l.ExpiryNotifiedAt.Equal(now) {
		t.Fatalf("soon = %+v", l)
	}
	if l := status(t, db, later.ID); l.ExpiryNotifiedAt != nil {
		t.Fatal("listing expiring in 7 days must not be warned")
	}
	ns := notifications(db, u.ID)
	if len(ns) != 3 {
		t.Fatalf("notifications = %+v", ns)
	}
	if ns[0].Type != models.NotificationTypeListing || ns[0].Title != "Anunțul «Anunț expirat ieri» a expirat" ||
		ns[0].Body != "Îl poți reactiva din Anunțurile mele." || !strings.Contains(ns[0].Data, fmt.Sprintf(`"listing_id":%d`, overdue.ID)) {
		t.Fatalf("expired notification = %+v", ns[0])
	}
	if ns[1].Title != "Anunțul «Anunț care expiră curând» expiră în 3 zile" || ns[2].Title != "Anunțul «Anunț care expiră mâine» expiră în 1 zi" {
		t.Fatalf("warnings = %q / %q", ns[1].Title, ns[2].Title)
	}
	_ = tomorrow

	// Second run one hour later: nothing new.
	expired, warned, err = jobs.RunExpiryAt(db, now.Add(time.Hour))
	if err != nil || expired != 0 || warned != 0 || len(notifications(db, u.ID)) != 3 {
		t.Fatalf("second run: expired=%d warned=%d err=%v", expired, warned, err)
	}

	// Past the expiry date the job expires them.
	expired, _, err = jobs.RunExpiryAt(db, now.Add(8*24*time.Hour))
	if err != nil || expired != 3 { // soon + tomorrow + later
		t.Fatalf("expired = %d err = %v", expired, err)
	}
	// Renewed listing (new expires_at) is warned again in its next window.
	renewed := now.Add(60 * 24 * time.Hour)
	db.Model(&models.Listing{}).Where("id = ?", soon.ID).
		Updates(map[string]any{"expires_at": renewed, "status": models.ListingStatusActive}) // reactivated
	if _, warned, _ = jobs.RunExpiryAt(db, renewed.Add(-48*time.Hour)); warned != 1 {
		t.Fatalf("renewed listing: warned = %d", warned)
	}

}

func TestDaysLeft(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		d    time.Duration
		want int
	}{{time.Minute, 1}, {24 * time.Hour, 1}, {25 * time.Hour, 2}, {72 * time.Hour, 3}} {
		if got := jobs.DaysLeft(now.Add(c.d), now); got != c.want {
			t.Errorf("DaysLeft(%s) = %d, want %d", c.d, got, c.want)
		}
	}
	if jobs.DaysLabel(1) != "1 zi" || jobs.DaysLabel(3) != "3 zile" {
		t.Fatal("labels")
	}
}

func TestStart(t *testing.T) {
	db, _, mk := setup(t)
	l := mk("Anunț expirat pentru job", models.ListingStatusActive, time.Now().UTC().Add(-time.Hour))
	ctx, cancel := context.WithCancel(context.Background())
	done := jobs.Start(ctx, db, time.Hour) // runs once immediately
	deadline := time.Now().Add(5 * time.Second)
	for status(t, db, l.ID).Status != models.ListingStatusExpired {
		if time.Now().After(deadline) {
			t.Fatal("job did not run at start")
		}
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("job did not stop")
	}
	// interval 0 = disabled: closed immediately.
	select {
	case <-jobs.Start(context.Background(), db, 0):
	default:
		t.Fatal("disabled job must return a closed channel")
	}
}
