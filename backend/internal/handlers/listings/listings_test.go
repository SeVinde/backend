package listings_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"sevinde/internal/app"
	"sevinde/internal/captcha"
	"sevinde/internal/handlers/listings"
	"sevinde/internal/models"
	"sevinde/internal/testutil"
)

type cats struct{ root, phones, laptops, other models.Category }

func seedCats(t *testing.T, db *gorm.DB) cats {
	t.Helper()
	var c cats
	c.root = models.Category{Name: "Electronice", Slug: "electronice", IsActive: true}
	must(t, db.Create(&c.root).Error)
	c.phones = models.Category{Name: "Telefoane", Slug: "telefoane", ParentID: &c.root.ID, IsActive: true}
	must(t, db.Create(&c.phones).Error)
	c.laptops = models.Category{Name: "Laptopuri", Slug: "laptopuri", ParentID: &c.root.ID, IsActive: true}
	must(t, db.Create(&c.laptops).Error)
	c.other = models.Category{Name: "Mobilier", Slug: "mobilier", IsActive: true}
	must(t, db.Create(&c.other).Error)
	return c
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func body(catID uint, title string, price float64, extra map[string]any) map[string]any {
	b := map[string]any{
		"title":          title,
		"description":    "Descriere suficient de lungă pentru anunț.",
		"category_id":    catID,
		"price":          price,
		"condition":      "used",
		"accepts_offers": true,
		"city":           "Cluj-Napoca",
		"captcha_token":  "ok",
		"specs":          []map[string]string{{"key": "Marcă", "value": "Pegas"}, {"key": "Roți", "value": "28\""}},
	}
	for k, v := range extra {
		b[k] = v
	}
	return b
}

func create(t *testing.T, r http.Handler, token string, b map[string]any) map[string]any {
	t.Helper()
	w := testutil.DoJSON(t, r, "POST", "/api/v1/listings", b, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	return testutil.Decode(t, w)
}

func id(m map[string]any) uint { return uint(m["id"].(float64)) }

func items(t *testing.T, w *httptest.ResponseRecorder) []map[string]any {
	t.Helper()
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	m := testutil.Decode(t, w)
	raw := m["items"].([]any)
	out := make([]map[string]any, len(raw))
	for i, x := range raw {
		out[i] = x.(map[string]any)
	}
	return out
}

func titles(list []map[string]any) []string {
	var out []string
	for _, x := range list {
		out = append(out, x["title"].(string))
	}
	return out
}

func TestCreateAndGet(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	c := seedCats(t, deps.DB)
	token, user := testutil.RegisterAndLogin(t, r, "ioana@example.com")

	m := create(t, r, token, body(c.phones.ID, "iPhone 13, 128 GB, baterie 89%", 2100, nil))
	ref := m["ref"].(string)
	if !strings.HasPrefix(ref, "SV-") || len(ref) != 10 {
		t.Fatalf("ref = %q", ref)
	}
	if m["status"] != "active" || m["published_at"] == nil || m["expires_at"] == nil {
		t.Fatalf("not published: %v", m)
	}
	if m["lat"].(float64) == 0 || m["price_label"] != "2 100 lei" {
		t.Fatalf("lat/price_label: %v %v", m["lat"], m["price_label"])
	}
	if specs := m["specs"].([]any); len(specs) != 2 || specs[0].(map[string]any)["key"] != "Marcă" {
		t.Fatalf("specs = %v", specs)
	}
	var l models.Listing
	must(t, deps.DB.First(&l, id(m)).Error)
	if l.UserID != user.ID || l.ExpiresAt.Sub(*l.PublishedAt) != models.ListingLifetime {
		t.Fatalf("row = %+v", l)
	}

	// Owner view does not count; anonymous does.
	path := fmt.Sprintf("/api/v1/listings/%d", l.ID)
	testutil.DoJSON(t, r, "GET", path, nil, token)
	w := testutil.DoJSON(t, r, "GET", path+"?lat=46.77&lng=23.60", nil, "")
	got := testutil.Decode(t, w)
	if w.Code != 200 || got["views_count"].(float64) != 1 || got["distance_km"] == nil {
		t.Fatalf("get: %d %v", w.Code, got)
	}
	if _, ok := got["is_favorite"]; ok {
		t.Fatal("is_favorite must be absent for anonymous")
	}
	if got["seller"].(map[string]any)["stats"].(map[string]any)["active_listings"].(float64) != 1 {
		t.Fatalf("seller stats: %v", got["seller"])
	}
}

func TestGetSellerPhoneOnlyForSignedIn(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	c := seedCats(t, deps.DB)
	token, seller := testutil.RegisterAndLogin(t, r, "seller@example.com")
	must(t, deps.DB.Model(&models.User{}).Where("id = ?", seller.ID).Update("phone", "0722 123 456").Error)
	m := create(t, r, token, body(c.phones.ID, "iPhone 13, 128 GB, baterie 89%", 2100, nil))
	path := fmt.Sprintf("/api/v1/listings/%d", id(m))

	anon := testutil.Decode(t, testutil.DoJSON(t, r, "GET", path, nil, ""))
	if _, ok := anon["seller"].(map[string]any)["phone"]; ok {
		t.Fatalf("phone must be absent for anonymous: %v", anon["seller"])
	}
	viewer, _ := testutil.RegisterAndLogin(t, r, "buyer@example.com")
	got := testutil.Decode(t, testutil.DoJSON(t, r, "GET", path, nil, viewer))
	if got["seller"].(map[string]any)["phone"] != "0722 123 456" {
		t.Fatalf("phone for signed-in viewer: %v", got["seller"])
	}
}

func TestCreateValidationAndCaptcha(t *testing.T) {
	r, deps := testutil.NewTestServerWith(t, func(d *app.Deps) { d.Captcha = captcha.Static{Result: false} })
	c := seedCats(t, deps.DB)
	token, _ := testutil.RegisterAndLogin(t, r, "a@example.com")

	w := testutil.DoJSON(t, r, "POST", "/api/v1/listings", map[string]any{
		"title": "Scurt", "description": "prea scurt", "price": -1, "condition": "broken", "category_id": 999,
	}, token)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("validation: %d %s", w.Code, w.Body.String())
	}
	fields := testutil.Decode(t, w)["error"].(map[string]any)["fields"].(map[string]any)
	for _, f := range []string{"title", "description", "price", "condition", "category_id", "city"} {
		if fields[f] == nil {
			t.Errorf("missing field error %q in %v", f, fields)
		}
	}
	if !strings.Contains(fields["title"].(string), "minim 16") {
		t.Errorf("title message = %v", fields["title"])
	}

	// Inactive category.
	inactive := models.Category{Name: "Vechi", Slug: "vechi", IsActive: true}
	must(t, deps.DB.Create(&inactive).Error)
	must(t, deps.DB.Model(&inactive).Update("is_active", false).Error)
	w = testutil.DoJSON(t, r, "POST", "/api/v1/listings", body(inactive.ID, "Titlu suficient de lung aici", 10, nil), token)
	if w.Code != 422 {
		t.Fatalf("inactive category: %d", w.Code)
	}

	// Valid data but captcha fails -> 400 captcha_failed.
	w = testutil.DoJSON(t, r, "POST", "/api/v1/listings", body(c.phones.ID, "Titlu suficient de lung aici", 10, nil), token)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "captcha_failed") {
		t.Fatalf("captcha: %d %s", w.Code, w.Body.String())
	}
	// Drafts skip the captcha.
	m := create(t, r, token, body(c.phones.ID, "Titlu suficient de lung aici", 10, map[string]any{"status": "draft"}))
	if m["status"] != "draft" || m["published_at"] != nil {
		t.Fatalf("draft: %v", m)
	}
	// Publishing the draft later requires the captcha too.
	w = testutil.DoJSON(t, r, "PATCH", fmt.Sprintf("/api/v1/listings/%d/status", id(m)), map[string]any{"status": "active"}, token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("publish draft without captcha: %d %s", w.Code, w.Body.String())
	}
	// Unknown city without coordinates.
	w = testutil.DoJSON(t, r, "POST", "/api/v1/listings", body(c.phones.ID, "Titlu suficient de lung aici", 10, map[string]any{"city": "Satul Meu", "status": "draft"}), token)
	if w.Code != 422 || !strings.Contains(w.Body.String(), "city") {
		t.Fatalf("unknown city: %d %s", w.Code, w.Body.String())
	}
	// ...but fine with explicit coordinates.
	create(t, r, token, body(c.phones.ID, "Titlu suficient de lung aici", 10, map[string]any{"city": "Satul Meu", "status": "draft", "lat": 46.5, "lng": 23.5}))
}

func TestSearchFiltersSortAndRadius(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	c := seedCats(t, deps.DB)
	token, _ := testutil.RegisterAndLogin(t, r, "s@example.com")
	other, _ := testutil.RegisterAndLogin(t, r, "o@example.com")

	// Cluj center 46.7712, 23.6236.
	a := create(t, r, token, body(c.phones.ID, "Telefon Samsung Galaxy S21 negru", 1500, map[string]any{"lat": 46.7712, "lng": 23.6236, "condition": "like_new"}))
	b := create(t, r, token, body(c.laptops.ID, "Laptop Lenovo ThinkPad T14 i5", 2500, map[string]any{"lat": 46.7800, "lng": 23.6300, "accepts_offers": false}))
	cc := create(t, r, other, body(c.other.ID, "Canapea extensibilă trei locuri gri", 900, map[string]any{"lat": 46.5667, "lng": 23.7833, "description": "Canapea în stare bună, ridicare din Turda."}))
	draft := create(t, r, other, body(c.phones.ID, "Telefon ascuns care este ciornă", 100, map[string]any{"status": "draft"}))
	_ = draft

	get := func(q string) []map[string]any {
		return items(t, testutil.DoJSON(t, r, "GET", "/api/v1/listings"+q, nil, ""))
	}
	if got := get(""); len(got) != 3 {
		t.Fatalf("all active: %v", titles(got))
	}
	// q matches title/description, case and diacritics insensitive.
	if got := get("?q=SAMSUNG"); len(got) != 1 || id(got[0]) != id(a) {
		t.Fatalf("q: %v", titles(got))
	}
	if got := get("?q=extensibila"); len(got) != 1 || id(got[0]) != id(cc) {
		t.Fatalf("q diacritics: %v", titles(got))
	}
	if got := get("?q=turda"); len(got) != 1 {
		t.Fatalf("q description: %v", titles(got))
	}
	// category includes subcategories.
	if got := get(fmt.Sprintf("?category_id=%d", c.root.ID)); len(got) != 2 {
		t.Fatalf("category tree: %v", titles(got))
	}
	if got := get(fmt.Sprintf("?category_id=%d", c.phones.ID)); len(got) != 1 {
		t.Fatalf("subcategory: %v", titles(got))
	}
	if got := get("?min_price=1000&max_price=2000"); len(got) != 1 || id(got[0]) != id(a) {
		t.Fatalf("price: %v", titles(got))
	}
	if got := get("?condition=like_new"); len(got) != 1 {
		t.Fatalf("condition: %v", titles(got))
	}
	if got := get("?accepts_offers=false"); len(got) != 1 || id(got[0]) != id(b) {
		t.Fatalf("accepts_offers: %v", titles(got))
	}
	// sorting
	if got := get("?sort=price_asc"); id(got[0]) != id(cc) || id(got[2]) != id(b) {
		t.Fatalf("price_asc: %v", titles(got))
	}
	if got := get("?sort=price_desc"); id(got[0]) != id(b) {
		t.Fatalf("price_desc: %v", titles(got))
	}
	if got := get("?sort=newest"); id(got[0]) != id(cc) {
		t.Fatalf("newest: %v", titles(got))
	}
	must(t, deps.DB.Model(&models.Listing{}).Where("id = ?", id(b)).Update("views_count", 50).Error)
	if got := get("?sort=popular"); id(got[0]) != id(b) {
		t.Fatalf("popular: %v", titles(got))
	}
	// radius: 5 km around Cluj center excludes Turda (~25 km).
	got := get("?lat=46.7712&lng=23.6236&radius_km=5&sort=nearest")
	if len(got) != 2 || id(got[0]) != id(a) || got[0]["distance_km"].(float64) != 0 {
		t.Fatalf("radius: %v", got)
	}
	if got[1]["distance_km"].(float64) <= 0 {
		t.Fatalf("distance: %v", got[1]["distance_km"])
	}
	if got := get("?lat=46.7712&lng=23.6236&radius_km=50&sort=nearest"); len(got) != 3 || id(got[2]) != id(cc) {
		t.Fatalf("radius 50: %v", titles(got))
	}
	// city + radius uses the city's center.
	if got := get("?city=cluj-napoca&radius_km=5"); len(got) != 2 {
		t.Fatalf("city radius: %v", titles(got))
	}
	// city alone: equality.
	if got := get("?city=Cluj-Napoca"); len(got) != 3 {
		t.Fatalf("city: %v", titles(got))
	}
	// pagination with radius (Go-side).
	w := testutil.DoJSON(t, r, "GET", "/api/v1/listings?lat=46.7712&lng=23.6236&radius_km=50&per_page=2&page=2", nil, "")
	m := testutil.Decode(t, w)
	if m["total"].(float64) != 3 || len(m["items"].([]any)) != 1 {
		t.Fatalf("geo page: %v", m)
	}
	// promoted + user_id
	must(t, deps.DB.Model(&models.Listing{}).Where("id = ?", id(cc)).Update("is_promoted", true).Error)
	if got := get("?promoted=1"); len(got) != 1 || id(got[0]) != id(cc) {
		t.Fatalf("promoted: %v", titles(got))
	}
	if got := get(fmt.Sprintf("?user_id=%d", uint(cc["user_id"].(float64)))); len(got) != 1 {
		t.Fatalf("user_id: %v", titles(got))
	}
	// invalid params -> 422
	if w := testutil.DoJSON(t, r, "GET", "/api/v1/listings?sort=bogus", nil, ""); w.Code != 422 {
		t.Fatalf("bad sort: %d", w.Code)
	}
	// is_favorite for authenticated viewers
	w = testutil.DoJSON(t, r, "GET", "/api/v1/listings", nil, other)
	if _, ok := items(t, w)[0]["is_favorite"]; !ok {
		t.Fatal("is_favorite missing for authenticated viewer")
	}
}

func TestVisibilityExpiryAndSimilar(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	c := seedCats(t, deps.DB)
	owner, _ := testutil.RegisterAndLogin(t, r, "own@example.com")
	stranger, _ := testutil.RegisterAndLogin(t, r, "str@example.com")
	d := create(t, r, owner, body(c.phones.ID, "Ciornă de telefon nepublicată", 10, map[string]any{"status": "draft"}))
	path := fmt.Sprintf("/api/v1/listings/%d", id(d))
	if w := testutil.DoJSON(t, r, "GET", path, nil, stranger); w.Code != 404 {
		t.Fatalf("draft visible to stranger: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "GET", path, nil, owner); w.Code != 200 {
		t.Fatalf("draft hidden from owner: %d", w.Code)
	}

	// Lazy expiry.
	a := create(t, r, owner, body(c.phones.ID, "Telefon care expiră foarte curând", 10, nil))
	past := time.Now().UTC().Add(-time.Hour)
	must(t, deps.DB.Model(&models.Listing{}).Where("id = ?", id(a)).Update("expires_at", past).Error)
	if got := items(t, testutil.DoJSON(t, r, "GET", "/api/v1/listings", nil, "")); len(got) != 0 {
		t.Fatalf("expired still listed: %v", titles(got))
	}
	var l models.Listing
	must(t, deps.DB.First(&l, id(a)).Error)
	if l.Status != models.ListingStatusExpired {
		t.Fatalf("status = %s", l.Status)
	}
	// Reactivation resets expires_at.
	w := testutil.DoJSON(t, r, "PATCH", fmt.Sprintf("/api/v1/listings/%d/status", id(a)), map[string]any{"status": "active"}, owner)
	if w.Code != 200 {
		t.Fatalf("reactivate: %d %s", w.Code, w.Body.String())
	}
	must(t, deps.DB.First(&l, id(a)).Error)
	if l.Status != "active" || l.ExpiresAt.Before(time.Now().Add(59*24*time.Hour)) {
		t.Fatalf("reactivated: %s %v", l.Status, l.ExpiresAt)
	}

	// Similar: same category first, then the parent category.
	b := create(t, r, owner, body(c.phones.ID, "Alt telefon din aceeași categorie", 10, nil))
	create(t, r, owner, body(c.laptops.ID, "Laptop din categoria soră Electronice", 10, nil))
	create(t, r, owner, body(c.other.ID, "Mobilier fără legătură cu telefoanele", 10, nil))
	got := items(t, testutil.DoJSON(t, r, "GET", fmt.Sprintf("/api/v1/listings/%d/similar", id(a)), nil, ""))
	if len(got) != 2 || id(got[0]) != id(b) {
		t.Fatalf("similar: %v", titles(got))
	}
}

func TestUpdateDeleteAndPermissions(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	c := seedCats(t, deps.DB)
	owner, _ := testutil.RegisterAndLogin(t, r, "own@example.com")
	stranger, _ := testutil.RegisterAndLogin(t, r, "str@example.com")
	m := create(t, r, owner, body(c.phones.ID, "Telefon de actualizat în test", 100, nil))
	path := fmt.Sprintf("/api/v1/listings/%d", id(m))

	if w := testutil.DoJSON(t, r, "PUT", path, map[string]any{"price": 90}, stranger); w.Code != 403 {
		t.Fatalf("stranger update: %d", w.Code)
	}
	w := testutil.DoJSON(t, r, "PUT", path, map[string]any{
		"price": 90, "city": "Turda", "specs": []map[string]string{{"key": "Culoare", "value": "Negru"}},
	}, owner)
	if w.Code != 200 {
		t.Fatalf("update: %d %s", w.Code, w.Body.String())
	}
	u := testutil.Decode(t, w)
	if u["price"].(float64) != 90 || u["city"] != "Turda" || u["lat"].(float64) != 46.5667 {
		t.Fatalf("updated: %v", u)
	}
	if specs := u["specs"].([]any); len(specs) != 1 || specs[0].(map[string]any)["key"] != "Culoare" {
		t.Fatalf("specs replaced: %v", specs)
	}
	if w := testutil.DoJSON(t, r, "PUT", path, map[string]any{"title": "scurt"}, owner); w.Code != 422 {
		t.Fatalf("update validation: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "DELETE", path, nil, stranger); w.Code != 403 {
		t.Fatalf("stranger delete: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "DELETE", path, nil, owner); w.Code != 200 {
		t.Fatalf("delete: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "GET", path, nil, owner); w.Code != 404 {
		t.Fatalf("deleted still visible: %d", w.Code)
	}
	var n int64
	deps.DB.Unscoped().Model(&models.Listing{}).Where("id = ?", id(m)).Count(&n)
	if n != 1 {
		t.Fatal("expected soft delete")
	}

	// Admin can delete.
	m2 := create(t, r, owner, body(c.phones.ID, "Telefon pe care îl șterge adminul", 100, nil))
	admTok, adm := testutil.RegisterAndLogin(t, r, "adm@example.com")
	testutil.MakeAdmin(t, deps.DB, adm.ID)
	if w := testutil.DoJSON(t, r, "DELETE", fmt.Sprintf("/api/v1/listings/%d", id(m2)), nil, admTok); w.Code != 200 {
		t.Fatalf("admin delete: %d", w.Code)
	}
}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(1, 1, color.RGBA{R: 200, A: 255})
	var buf bytes.Buffer
	must(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func upload(t *testing.T, r http.Handler, path, token string, files ...[]byte) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for i, f := range files {
		fw, err := mw.CreateFormFile("files[]", fmt.Sprintf("img%d.png", i))
		must(t, err)
		_, _ = fw.Write(f)
	}
	must(t, mw.Close())
	req := httptest.NewRequest("POST", path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestImages(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	c := seedCats(t, deps.DB)
	owner, _ := testutil.RegisterAndLogin(t, r, "own@example.com")
	stranger, _ := testutil.RegisterAndLogin(t, r, "str@example.com")
	m := create(t, r, owner, body(c.phones.ID, "Telefon cu fotografii multe", 100, nil))
	base := fmt.Sprintf("/api/v1/listings/%d/images", id(m))

	if w := upload(t, r, base, stranger, pngBytes(t, 4, 3)); w.Code != 403 {
		t.Fatalf("stranger upload: %d", w.Code)
	}
	w := upload(t, r, base, owner, pngBytes(t, 40, 30), pngBytes(t, 20, 10))
	if w.Code != http.StatusCreated {
		t.Fatalf("upload: %d %s", w.Code, w.Body.String())
	}
	imgs := testutil.Decode(t, w)["images"].([]any)
	first := imgs[0].(map[string]any)
	if len(imgs) != 2 || first["width"].(float64) != 40 || first["height"].(float64) != 30 || first["sort_order"].(float64) != 0 {
		t.Fatalf("images: %v", imgs)
	}
	if !strings.HasPrefix(first["url"].(string), testutil.TestBaseURL+"/uploads/listings/") {
		t.Fatalf("url: %v", first["url"])
	}
	rel := strings.TrimPrefix(first["url"].(string), testutil.TestBaseURL+"/uploads/")
	file := filepath.Join(deps.Cfg.UploadDir, filepath.FromSlash(rel))
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("file not stored: %v", err)
	}
	// Bad type.
	if w := upload(t, r, base, owner, []byte("not an image at all")); w.Code != 422 {
		t.Fatalf("bad type: %d", w.Code)
	}
	// Max 10 total.
	many := make([][]byte, 9)
	for i := range many {
		many[i] = pngBytes(t, 2, 2)
	}
	if w := upload(t, r, base, owner, many...); w.Code != 422 {
		t.Fatalf("over limit: %d", w.Code)
	}
	w = upload(t, r, base, owner, pngBytes(t, 2, 2))
	imgs = testutil.Decode(t, w)["images"].([]any)
	if len(imgs) != 3 || imgs[2].(map[string]any)["sort_order"].(float64) != 2 {
		t.Fatalf("incremental sort order: %v", imgs)
	}

	// Reorder.
	ids := []uint{id(imgs[2].(map[string]any)), id(imgs[0].(map[string]any)), id(imgs[1].(map[string]any))}
	w = testutil.DoJSON(t, r, "PUT", base+"/order", map[string]any{"image_ids": ids}, owner)
	if w.Code != 200 {
		t.Fatalf("reorder: %d %s", w.Code, w.Body.String())
	}
	re := testutil.Decode(t, w)["images"].([]any)
	if id(re[0].(map[string]any)) != ids[0] {
		t.Fatalf("reordered: %v", re)
	}
	if w := testutil.DoJSON(t, r, "PUT", base+"/order", map[string]any{"image_ids": ids[:2]}, owner); w.Code != 422 {
		t.Fatalf("partial reorder: %d", w.Code)
	}
	got := testutil.Decode(t, testutil.DoJSON(t, r, "GET", fmt.Sprintf("/api/v1/listings/%d", id(m)), nil, ""))
	if !strings.HasSuffix(got["cover_url"].(string), re[0].(map[string]any)["url"].(string)[len(testutil.TestBaseURL):]) {
		t.Fatalf("cover = %v", got["cover_url"])
	}

	// Delete removes the file.
	w = testutil.DoJSON(t, r, "DELETE", fmt.Sprintf("%s/%d", base, id(first)), nil, owner)
	if w.Code != 200 || len(testutil.Decode(t, w)["images"].([]any)) != 2 {
		t.Fatalf("delete image: %d %s", w.Code, w.Body.String())
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("file still exists: %v", err)
	}
}

func TestImageSizeWebP(t *testing.T) {
	// Minimal VP8X header: canvas 800x600.
	b := make([]byte, 30)
	copy(b, "RIFF")
	copy(b[8:], "WEBPVP8X")
	w, h := 799, 599
	b[24], b[25], b[26] = byte(w), byte(w>>8), byte(w>>16)
	b[27], b[28], b[29] = byte(h), byte(h>>8), byte(h>>16)
	if gw, gh := listings.ImageSize(b); gw != 800 || gh != 600 {
		t.Fatalf("webp size = %dx%d", gw, gh)
	}
}

func TestStatusSoldCreatesTransaction(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	c := seedCats(t, deps.DB)
	owner, seller := testutil.RegisterAndLogin(t, r, "own@example.com")
	_, buyer := testutil.RegisterAndLogin(t, r, "buy@example.com")
	m := create(t, r, owner, body(c.phones.ID, "Telefon care va fi vândut azi", 500, nil))
	lid := id(m)
	conv := models.Conversation{ListingID: lid, BuyerID: buyer.ID, SellerID: seller.ID, Status: models.ConversationStatusOpen}
	must(t, deps.DB.Create(&conv).Error)
	off := models.Offer{ConversationID: conv.ID, ListingID: lid, FromUserID: buyer.ID, ToUserID: seller.ID, Amount: 450,
		Currency: "RON", Status: models.OfferStatusAccepted, ExpiresAt: time.Now().Add(time.Hour)}
	must(t, deps.DB.Create(&off).Error)

	path := fmt.Sprintf("/api/v1/listings/%d/status", lid)
	if w := testutil.DoJSON(t, r, "PATCH", path, map[string]any{"status": "bogus"}, owner); w.Code != 422 {
		t.Fatalf("bad status: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "PATCH", path, map[string]any{"status": "reserved"}, owner); w.Code != 200 {
		t.Fatalf("reserve: %d %s", w.Code, w.Body.String())
	}
	w := testutil.DoJSON(t, r, "PATCH", path, map[string]any{"status": "sold", "buyer_id": buyer.ID}, owner)
	if w.Code != 200 {
		t.Fatalf("sold: %d %s", w.Code, w.Body.String())
	}
	res := testutil.Decode(t, w)
	if res["status"] != "sold" || uint(res["buyer_id"].(float64)) != buyer.ID {
		t.Fatalf("sold listing: %v", res)
	}
	var tx models.Transaction
	must(t, deps.DB.Where("listing_id = ?", lid).First(&tx).Error)
	if tx.SellerID != seller.ID || tx.BuyerID == nil || *tx.BuyerID != buyer.ID || tx.Amount != 450 {
		t.Fatalf("transaction: %+v", tx)
	}
	must(t, deps.DB.First(&conv, conv.ID).Error)
	if conv.Status != models.ConversationStatusSold {
		t.Fatalf("conversation status = %s", conv.Status)
	}
	// Sold is final.
	if w := testutil.DoJSON(t, r, "PATCH", path, map[string]any{"status": "active"}, owner); w.Code != 409 {
		t.Fatalf("unsell: %d", w.Code)
	}
	// Sold without buyer: amount = price.
	m2 := create(t, r, owner, body(c.phones.ID, "Al doilea telefon vândut altundeva", 300, nil))
	w = testutil.DoJSON(t, r, "PATCH", fmt.Sprintf("/api/v1/listings/%d/status", id(m2)), map[string]any{"status": "sold"}, owner)
	if w.Code != 200 {
		t.Fatalf("sold w/o buyer: %d", w.Code)
	}
	var tx2 models.Transaction
	must(t, deps.DB.Where("listing_id = ?", id(m2)).First(&tx2).Error)
	if tx2.BuyerID != nil || tx2.Amount != 300 {
		t.Fatalf("tx2: %+v", tx2)
	}
}

func TestReport(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	c := seedCats(t, deps.DB)
	owner, _ := testutil.RegisterAndLogin(t, r, "own@example.com")
	other, _ := testutil.RegisterAndLogin(t, r, "rep@example.com")
	m := create(t, r, owner, body(c.phones.ID, "Telefon suspect de raportat", 1, nil))
	path := fmt.Sprintf("/api/v1/listings/%d/report", id(m))
	if w := testutil.DoJSON(t, r, "POST", path, map[string]any{"reason": "bad"}, other); w.Code != 422 {
		t.Fatalf("bad reason: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "POST", path, map[string]any{"reason": "scam", "details": "Cere avans"}, other); w.Code != 201 {
		t.Fatalf("report: %d %s", w.Code, w.Body.String())
	}
	if w := testutil.DoJSON(t, r, "POST", path, map[string]any{"reason": "other"}, other); w.Code != 409 {
		t.Fatalf("duplicate: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "POST", path, map[string]any{"reason": "scam"}, owner); w.Code != 403 {
		t.Fatalf("own: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "POST", path, map[string]any{"reason": "scam"}, ""); w.Code != 401 {
		t.Fatalf("anon: %d", w.Code)
	}
}

func TestCreateRateLimit(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	c := seedCats(t, deps.DB)
	token, _ := testutil.RegisterAndLogin(t, r, "rl@example.com")
	b := body(c.phones.ID, "Titlu suficient de lung aici", 1, map[string]any{"status": "draft"})
	for i := 0; i < listings.CreateRateLimit; i++ {
		create(t, r, token, b)
	}
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/listings", b, token); w.Code != http.StatusTooManyRequests {
		t.Fatalf("rate limit: %d", w.Code)
	}
}
