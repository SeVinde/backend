package admin_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sevinde/internal/models"
	"sevinde/internal/storage"
	"sevinde/internal/testutil"
)

func TestCategoryFilterIncludesDescendants(t *testing.T) {
	e := setup(t)
	grand := models.Category{Name: "Accesorii telefoane", Slug: "accesorii-telefoane", ParentID: &e.leaf.ID, IsActive: true}
	must(t, e.db.Create(&grand).Error)
	other := models.Category{Name: "Auto", Slug: "auto", IsActive: true}
	must(t, e.db.Create(&other).Error)
	e.listing(t, "Laptop Lenovo ThinkPad T480 i5", models.ListingStatusActive, 2200, e.root.ID)
	e.listing(t, "Telefon Samsung Galaxy S21 impecabil", models.ListingStatusActive, 1500, e.leaf.ID)
	e.listing(t, "Husă silicon pentru iPhone 13 nouă", models.ListingStatusPending, 30, grand.ID)
	e.listing(t, "Dacia Logan 2015 benzină 90 CP", models.ListingStatusActive, 5000, other.ID)

	cases := []struct {
		cat  uint
		want float64
	}{{e.root.ID, 3}, {e.leaf.ID, 2}, {grand.ID, 1}, {other.ID, 1}, {9999, 0}}
	for _, tc := range cases {
		code, body := e.do(t, "GET", fmt.Sprintf("/listings?category_id=%d", tc.cat), nil)
		expect(t, code, 200, body)
		if body["total"] != tc.want || float64(len(items(t, body))) != tc.want {
			t.Fatalf("category %d: total %v, want %v", tc.cat, body["total"], tc.want)
		}
	}
	// combined with other filters
	code, body := e.do(t, "GET", fmt.Sprintf("/listings?category_id=%d&status=active", e.root.ID), nil)
	expect(t, code, 200, body)
	if body["total"] != 2.0 {
		t.Fatalf("category+status: %v", body["total"])
	}
	code, body = e.do(t, "GET", "/listings?category_id=abc", nil)
	expect(t, code, 422, body)
	// other tables keep the exact match
	code, body = e.do(t, "GET", fmt.Sprintf("/categories?parent_id=%d", e.root.ID), nil)
	expect(t, code, 200, body)
	if body["total"] != 1.0 {
		t.Fatalf("categories parent filter: %v", body["total"])
	}
}

func TestPagesTable(t *testing.T) {
	e := setup(t)
	code, body := e.do(t, "GET", "/schema", nil)
	expect(t, code, 200, body)
	pt, ok := body["tables"].(map[string]any)["pages"].(map[string]any)
	if !ok || pt["label"] != "Pagini" || pt["label_field"] != "title" {
		t.Fatalf("pages schema: %v", pt)
	}
	types := map[string]string{}
	for _, c := range pt["columns"].([]any) {
		col := c.(map[string]any)
		types[col["name"].(string)] = col["type"].(string)
	}
	if types["body"] != "text" || types["is_published"] != "bool" || types["slug"] != "string" {
		t.Fatalf("column types: %v", types)
	}

	code, body = e.do(t, "POST", "/pages", map[string]any{"slug": " Cookies ", "title": "Politica cookie", "body": "# Cookie-uri\n\nText", "is_published": false})
	expect(t, code, 201, body)
	if body["slug"] != "cookies" || body["is_published"] != false {
		t.Fatalf("create: %v", body)
	}
	id := body["id"].(float64)
	code, body = e.do(t, "POST", "/pages", map[string]any{"slug": "cu spații", "title": "x", "body": "y"})
	expect(t, code, 422, body)
	fieldErr(t, body, "slug")
	code, body = e.do(t, "POST", "/pages", map[string]any{"slug": "cookies", "title": "x", "body": "y"})
	expect(t, code, 409, body)

	// unpublished → public 404; publish → 200
	if w := testutil.DoJSON(t, e.r, "GET", "/api/v1/pages/cookies", nil, ""); w.Code != 404 {
		t.Fatalf("unpublished visible: %d", w.Code)
	}
	code, body = e.do(t, "PATCH", fmt.Sprintf("/pages/%.0f", id), map[string]any{"is_published": true, "body": "# Nou"})
	expect(t, code, 200, body)
	w := testutil.DoJSON(t, e.r, "GET", "/api/v1/pages/cookies", nil, "")
	if w.Code != 200 || testutil.Decode(t, w)["body"] != "# Nou" {
		t.Fatalf("published: %d %s", w.Code, w.Body.String())
	}
	code, body = e.do(t, "GET", "/pages?q=cookie", nil)
	expect(t, code, 200, body)
	if body["total"] != 1.0 {
		t.Fatalf("search: %v", body)
	}
}

func pngData(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{B: 255, A: 255})
	var buf bytes.Buffer
	must(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func (e *env) upload(t *testing.T, path, token string, files ...[]byte) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for i, f := range files {
		fw, err := mw.CreateFormFile("files[]", fmt.Sprintf("img%d.png", i))
		must(t, err)
		_, _ = fw.Write(f)
	}
	must(t, mw.Close())
	req := httptest.NewRequest("POST", "/api/v1/admin"+path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, req)
	return w.Code, testutil.Decode(t, w)
}

func imageIDs(t *testing.T, body map[string]any) []uint {
	t.Helper()
	var out []uint
	for _, it := range body["images"].([]any) {
		out = append(out, uint(it.(map[string]any)["id"].(float64)))
	}
	return out
}

func TestAdminListingImages(t *testing.T) {
	e := setup(t)
	l := e.listing(t, "Telefon cu fotografii din admin", models.ListingStatusActive, 100, e.leaf.ID)
	base := fmt.Sprintf("/listings/%d/images", l.ID)

	// non-admin → 403
	if code, _ := e.upload(t, base, e.userTok, pngData(t, 2, 2)); code != 403 {
		t.Fatalf("non-admin upload: %d", code)
	}
	if code, body := e.upload(t, "/listings/9999/images", e.adminTok, pngData(t, 2, 2)); code != 404 {
		t.Fatalf("missing listing: %d %v", code, body)
	}
	code, body := e.upload(t, base, e.adminTok, pngData(t, 40, 30), pngData(t, 20, 10))
	expect(t, code, 201, body)
	imgs := body["images"].([]any)
	first := imgs[0].(map[string]any)
	if len(imgs) != 2 || first["width"] != 40.0 || first["height"] != 30.0 ||
		!strings.HasPrefix(first["url"].(string), testutil.TestBaseURL+"/uploads/listings/") {
		t.Fatalf("upload: %v", body)
	}
	code, body = e.upload(t, base, e.adminTok, []byte("plain text, not an image"))
	expect(t, code, 422, body)
	fieldErr(t, body, "files")
	code, body = e.upload(t, base, e.adminTok)
	expect(t, code, 422, body)
	many := make([][]byte, models.MaxListingImages-1)
	for i := range many {
		many[i] = pngData(t, 1, 1)
	}
	code, body = e.upload(t, base, e.adminTok, many...)
	expect(t, code, 422, body)

	// works on soft-deleted listings too (admin sees them)
	del := e.listing(t, "Anunț șters cu poze adăugate", models.ListingStatusActive, 10, e.leaf.ID)
	must(t, e.db.Delete(&del).Error)
	code, body = e.upload(t, fmt.Sprintf("/listings/%d/images", del.ID), e.adminTok, pngData(t, 3, 3))
	expect(t, code, 201, body)

	// reorder
	code, body = e.do(t, "GET", fmt.Sprintf("/listings/%d", l.ID), nil)
	expect(t, code, 200, body)
	var ids []uint
	for _, it := range body["images"].([]any) {
		ids = append(ids, uint(it.(map[string]any)["id"].(float64)))
	}
	rev := []uint{ids[1], ids[0]}
	code, body = e.do(t, "PUT", base+"/order", map[string]any{"image_ids": rev})
	expect(t, code, 200, body)
	if got := imageIDs(t, body); got[0] != rev[0] || got[1] != rev[1] {
		t.Fatalf("order: %v", got)
	}
	var cover models.ListingImage
	must(t, e.db.First(&cover, rev[0]).Error)
	code, body = e.do(t, "GET", fmt.Sprintf("/listings?id=%d", l.ID), nil)
	expect(t, code, 200, body)
	if items(t, body)[0]["cover_url"] != testutil.TestBaseURL+cover.URL {
		t.Fatalf("cover after reorder: %v", items(t, body)[0]["cover_url"])
	}
	code, body = e.do(t, "PUT", base+"/order", map[string]any{"image_ids": []uint{ids[0]}})
	expect(t, code, 422, body)
	fieldErr(t, body, "image_ids")

	// delete removes the file
	var img models.ListingImage
	must(t, e.db.First(&img, rev[0]).Error)
	file := filepath.Join(e.deps.Cfg.UploadDir, strings.TrimPrefix(img.URL, storage.URLPrefix))
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("stored file: %v", err)
	}
	code, body = e.do(t, "DELETE", fmt.Sprintf("%s/%d", base, rev[0]), nil)
	expect(t, code, 200, body)
	if got := imageIDs(t, body); len(got) != 1 || got[0] != rev[1] {
		t.Fatalf("after delete: %v", got)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("file still exists: %v", err)
	}
	code, body = e.do(t, "DELETE", fmt.Sprintf("%s/%d", base, rev[0]), nil)
	expect(t, code, 404, body)
	if w := testutil.DoJSON(t, e.r, "DELETE", fmt.Sprintf("/api/v1/admin%s/%d", base, rev[1]), nil, e.userTok); w.Code != 403 {
		t.Fatalf("non-admin delete: %d", w.Code)
	}
}
