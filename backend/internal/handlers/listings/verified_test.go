package listings_test

import (
	"net/http"
	"testing"
	"time"

	"sevinde/internal/app"
	"sevinde/internal/models"
	"sevinde/internal/testutil"
)

func TestCreateRequiresVerifiedEmail(t *testing.T) {
	r, deps := testutil.NewTestServerWith(t, func(d *app.Deps) { d.Cfg.RequireVerifiedEmail = true })
	c := seedCats(t, deps.DB)
	token, u := testutil.RegisterAndLogin(t, r, "nou@example.com")
	w := testutil.DoJSON(t, r, "POST", "/api/v1/listings", body(c.phones.ID, "Telefon de la un cont neverificat", 10, nil), token)
	if w.Code != http.StatusForbidden {
		t.Fatalf("unverified: %d %s", w.Code, w.Body.String())
	}
	if e := testutil.Decode(t, w)["error"].(map[string]any); e["code"] != "email_not_verified" {
		t.Fatalf("error = %v", e)
	}
	must(t, deps.DB.Model(&models.User{}).Where("id = ?", u.ID).Update("email_verified", true).Error)
	create(t, r, token, body(c.phones.ID, "Telefon de la un cont verificat", 10, nil))
}

func TestCreateWithoutVerificationByDefault(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	c := seedCats(t, deps.DB)
	token, _ := testutil.RegisterAndLogin(t, r, "nou@example.com")
	create(t, r, token, body(c.phones.ID, "Telefon de la un cont neverificat", 10, nil))
}

func TestLazyExpiryNotifiesOwner(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	c := seedCats(t, deps.DB)
	token, u := testutil.RegisterAndLogin(t, r, "own@example.com")
	a := create(t, r, token, body(c.phones.ID, "Telefon care expiră foarte curând", 10, nil))
	must(t, deps.DB.Model(&models.Listing{}).Where("id = ?", id(a)).Update("expires_at", time.Now().UTC().Add(-time.Hour)).Error)
	for i := 0; i < 2; i++ { // the second search must not notify again
		testutil.DoJSON(t, r, "GET", "/api/v1/listings", nil, "")
	}
	var ns []models.Notification
	must(t, deps.DB.Where("user_id = ? AND type = ?", u.ID, models.NotificationTypeListing).Find(&ns).Error)
	if len(ns) != 1 || ns[0].Title != "Anunțul «Telefon care expiră foarte curând» a expirat" {
		t.Fatalf("notifications = %+v", ns)
	}
}
