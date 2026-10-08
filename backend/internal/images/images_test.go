package images

import (
	"bytes"
	"context"
	"errors"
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

	"gorm.io/gorm"

	"sevinde/internal/db"
	"sevinde/internal/models"
	"sevinde/internal/storage"
)

func newDB(t *testing.T) *gorm.DB {
	t.Helper()
	gdb, err := db.OpenSQLite(fmt.Sprintf("file:images_%s?mode=memory&cache=shared", t.Name()), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(gdb); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if s, err := gdb.DB(); err == nil {
			_ = s.Close()
		}
	})
	return gdb
}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{G: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func fileHeaders(t *testing.T, files ...[]byte) []*multipart.FileHeader {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for i, f := range files {
		fw, err := mw.CreateFormFile("files[]", fmt.Sprintf("f%d.png", i))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = fw.Write(f)
	}
	_ = mw.Close()
	req := httptest.NewRequest("POST", "/", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if err := req.ParseMultipartForm(32 << 20); err != nil {
		t.Fatal(err)
	}
	return Files(req.MultipartForm)
}

func setup(t *testing.T) (*gorm.DB, *storage.LocalStorage, string, uint) {
	t.Helper()
	gdb := newDB(t)
	dir := t.TempDir()
	st, err := storage.NewLocal(dir)
	if err != nil {
		t.Fatal(err)
	}
	u := models.User{Email: "a@example.com", Name: "A", PasswordHash: "x"}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	c := models.Category{Name: "C", Slug: "c"}
	if err := gdb.Create(&c).Error; err != nil {
		t.Fatal(err)
	}
	l := models.Listing{UserID: u.ID, CategoryID: c.ID, Title: "Titlu de test suficient", Description: "Descriere",
		Currency: "RON", Condition: models.ConditionUsed, Status: models.ListingStatusActive, City: "Cluj", Ref: "SV-1"}
	if err := gdb.Create(&l).Error; err != nil {
		t.Fatal(err)
	}
	return gdb, st, dir, l.ID
}

func TestUploadDeleteReorder(t *testing.T) {
	gdb, st, dir, lid := setup(t)
	ctx := context.Background()

	saved, err := Upload(ctx, gdb, st, lid, fileHeaders(t, pngBytes(t, 40, 30), pngBytes(t, 8, 6)))
	if err != nil || len(saved) != 2 {
		t.Fatalf("upload: %v %v", saved, err)
	}
	if saved[0].Width != 40 || saved[0].Height != 30 || saved[1].SortOrder != 1 {
		t.Fatalf("saved: %+v", saved)
	}
	more, err := Upload(ctx, gdb, st, lid, fileHeaders(t, pngBytes(t, 2, 2)))
	if err != nil || more[0].SortOrder != 2 {
		t.Fatalf("append: %+v %v", more, err)
	}

	// unsupported type → FieldError, nothing stored
	_, err = Upload(ctx, gdb, st, lid, fileHeaders(t, pngBytes(t, 2, 2), []byte("not an image at all")))
	var fe *FieldError
	if !errors.As(err, &fe) || fe.Field != "files" {
		t.Fatalf("bad type: %v", err)
	}
	if imgs, _ := List(gdb, lid); len(imgs) != 3 {
		t.Fatalf("rollback: %d images", len(imgs))
	}
	entries, _ := os.ReadDir(filepath.Join(dir, "listings", fmt.Sprint(lid)))
	if len(entries) != 3 {
		t.Fatalf("files on disk: %d", len(entries))
	}

	// limit
	many := make([][]byte, models.MaxListingImages-2)
	for i := range many {
		many[i] = pngBytes(t, 1, 1)
	}
	if _, err := Upload(ctx, gdb, st, lid, fileHeaders(t, many...)); !errors.As(err, &fe) || !strings.Contains(fe.Message, "maxim") {
		t.Fatalf("limit: %v", err)
	}

	// reorder
	ids := []uint{more[0].ID, saved[1].ID, saved[0].ID}
	if err := Reorder(gdb, lid, ids); err != nil {
		t.Fatal(err)
	}
	imgs, _ := List(gdb, lid)
	for i, img := range imgs {
		if img.ID != ids[i] {
			t.Fatalf("order: %+v", imgs)
		}
	}
	if err := Reorder(gdb, lid, ids[:2]); !errors.As(err, &fe) || fe.Field != "image_ids" {
		t.Fatalf("partial reorder: %v", err)
	}
	if err := Reorder(gdb, lid, []uint{ids[0], ids[0], ids[1]}); !errors.As(err, &fe) {
		t.Fatalf("duplicate reorder: %v", err)
	}

	// delete removes the file
	file := filepath.Join(dir, strings.TrimPrefix(saved[0].URL, storage.URLPrefix))
	if _, err := os.Stat(file); err != nil {
		t.Fatal(err)
	}
	if err := Delete(gdb, st, lid, saved[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("file still exists: %v", err)
	}
	if err := Delete(gdb, st, lid, saved[0].ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete: %v", err)
	}
	if err := Delete(gdb, st, lid+1, saved[1].ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other listing: %v", err)
	}
}

func TestSizeWebP(t *testing.T) {
	b := make([]byte, 30)
	copy(b, "RIFF")
	copy(b[8:], "WEBPVP8X")
	w, h := 799, 599
	b[24], b[25], b[26] = byte(w), byte(w>>8), byte(w>>16)
	b[27], b[28], b[29] = byte(h), byte(h>>8), byte(h>>16)
	if gw, gh := Size(b); gw != 800 || gh != 600 {
		t.Fatalf("webp size = %dx%d", gw, gh)
	}
	if gw, gh := Size([]byte("nope")); gw != 0 || gh != 0 {
		t.Fatal("unknown format")
	}
}
