// Package images contains the listing photo operations shared by the public
// /listings/:id/images routes and the admin /admin/listings/:id/images routes:
// multipart upload (jpg/png/webp, ≤ 8 MB, max models.MaxListingImages per
// listing, stored through storage.Storage, dimensions detected), deletion
// (DB row + file) and reordering. Authorization is the caller's job.
package images

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // register decoders for DecodeConfig
	_ "image/png"
	"io"
	"mime/multipart"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/httpx"
	"sevinde/internal/models"
	"sevinde/internal/serialize"
	"sevinde/internal/storage"
)

// ErrNotFound is returned by Delete when the image does not belong to the listing.
var ErrNotFound = errors.New("images: not found")

// FieldError is a validation error for one request field (written as 422).
type FieldError struct {
	Field   string
	Message string
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }

func fieldErr(field, msg string) error { return &FieldError{Field: field, Message: msg} }

// WriteError writes err as an HTTP error: FieldError → 422, ErrNotFound → 404,
// anything else → 500.
func WriteError(c *gin.Context, err error) {
	var fe *FieldError
	switch {
	case errors.As(err, &fe):
		httpx.ValidationError(c, map[string]string{fe.Field: fe.Message})
	case errors.Is(err, ErrNotFound):
		httpx.NotFound(c, "Imaginea nu a fost găsită")
	default:
		httpx.Internal(c, err)
	}
}

// Size returns the dimensions of a JPEG, PNG or WEBP image (0,0 if unknown).
func Size(data []byte) (int, int) {
	if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
		return cfg.Width, cfg.Height
	}
	return webpSize(data)
}

// webpSize parses the VP8 / VP8L / VP8X headers of a WEBP file.
func webpSize(b []byte) (int, int) {
	if len(b) < 30 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WEBP" {
		return 0, 0
	}
	switch string(b[12:16]) {
	case "VP8 ":
		if b[23] != 0x9d || b[24] != 0x01 || b[25] != 0x2a {
			return 0, 0
		}
		w := int(binary.LittleEndian.Uint16(b[26:28]) & 0x3fff)
		h := int(binary.LittleEndian.Uint16(b[28:30]) & 0x3fff)
		return w, h
	case "VP8L":
		if b[20] != 0x2f {
			return 0, 0
		}
		v := binary.LittleEndian.Uint32(b[21:25])
		return int(v&0x3fff) + 1, int((v>>14)&0x3fff) + 1
	case "VP8X":
		w := int(b[24]) | int(b[25])<<8 | int(b[26])<<16
		h := int(b[27]) | int(b[28])<<8 | int(b[29])<<16
		return w + 1, h + 1
	}
	return 0, 0
}

// List returns the images of a listing ordered by sort_order, id.
func List(db *gorm.DB, listingID uint) ([]models.ListingImage, error) {
	var imgs []models.ListingImage
	err := db.Where("listing_id = ?", listingID).Order("sort_order, id").Find(&imgs).Error
	return imgs, err
}

// Respond writes {"images":[serialize.Image...]} for the listing.
func Respond(c *gin.Context, db *gorm.DB, status int, listingID uint) {
	imgs, err := List(db, listingID)
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	out := make([]gin.H, 0, len(imgs))
	for i := range imgs {
		out = append(out, serialize.Image(&imgs[i]))
	}
	httpx.OK(c, status, gin.H{"images": out})
}

// Files returns the uploaded files of the form (keys files[], files, file).
func Files(form *multipart.Form) []*multipart.FileHeader {
	var files []*multipart.FileHeader
	for _, key := range []string{"files[]", "files", "file"} {
		files = append(files, form.File[key]...)
	}
	return files
}

// FormFiles parses the multipart request and returns its files (FieldError
// when the body is not multipart or contains no file).
func FormFiles(c *gin.Context) ([]*multipart.FileHeader, error) {
	form, err := c.MultipartForm()
	if err != nil {
		return nil, fieldErr("files", "Trimite imaginile ca multipart/form-data în câmpul files[]")
	}
	files := Files(form)
	if len(files) == 0 {
		return nil, fieldErr("files", "Nu ai trimis nicio imagine")
	}
	return files, nil
}

// Upload validates and stores files for the listing, appends them after the
// existing images and touches listings.updated_at. Either every file is
// saved or none (stored files are removed on failure).
func Upload(ctx context.Context, db *gorm.DB, st storage.Storage, listingID uint, files []*multipart.FileHeader) ([]models.ListingImage, error) {
	if len(files) == 0 {
		return nil, fieldErr("files", "Nu ai trimis nicio imagine")
	}
	var existing int64
	var maxOrder struct{ M *int }
	if err := db.Model(&models.ListingImage{}).Where("listing_id = ?", listingID).Count(&existing).Error; err != nil {
		return nil, err
	}
	if int(existing)+len(files) > models.MaxListingImages {
		return nil, fieldErr("files", fmt.Sprintf(
			"Poți avea maxim %d fotografii (mai poți adăuga %d)", models.MaxListingImages, models.MaxListingImages-int(existing)))
	}
	db.Model(&models.ListingImage{}).Select("MAX(sort_order) AS m").Where("listing_id = ?", listingID).Scan(&maxOrder)
	next := 0
	if maxOrder.M != nil {
		next = *maxOrder.M + 1
	}

	var saved []models.ListingImage
	cleanup := func() {
		for _, s := range saved {
			_ = st.Delete(s.URL)
		}
	}
	for _, fh := range files {
		if fh.Size > storage.MaxFileSize {
			cleanup()
			return nil, fieldErr("files", fmt.Sprintf("%s depășește 8 MB", fh.Filename))
		}
		data, err := readAll(fh)
		if err != nil {
			cleanup()
			return nil, err
		}
		path, err := st.Save(ctx, fmt.Sprintf("listings/%d", listingID), fh.Filename, bytes.NewReader(data))
		if err != nil {
			cleanup()
			switch {
			case errors.Is(err, storage.ErrUnsupportedType):
				return nil, fieldErr("files", "Sunt acceptate doar imagini JPG, PNG sau WEBP")
			case errors.Is(err, storage.ErrTooLarge):
				return nil, fieldErr("files", "Fișierul depășește 8 MB")
			}
			return nil, err
		}
		w, h := Size(data)
		saved = append(saved, models.ListingImage{ListingID: listingID, URL: path, SortOrder: next, Width: w, Height: h})
		next++
	}
	if err := db.Create(&saved).Error; err != nil {
		cleanup()
		return nil, err
	}
	touch(db, listingID)
	return saved, nil
}

func readAll(fh *multipart.FileHeader) ([]byte, error) {
	f, err := fh.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, storage.MaxFileSize+1))
}

// Delete removes image imageID of the listing (row + stored file).
// ErrNotFound when it does not exist or belongs to another listing.
func Delete(db *gorm.DB, st storage.Storage, listingID, imageID uint) error {
	var img models.ListingImage
	if err := db.Where("id = ? AND listing_id = ?", imageID, listingID).First(&img).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if err := db.Delete(&img).Error; err != nil {
		return err
	}
	_ = st.Delete(img.URL)
	return nil
}

// Reorder sets sort_order = position in ids. ids must contain every image of
// the listing exactly once (FieldError on image_ids otherwise).
func Reorder(db *gorm.DB, listingID uint, ids []uint) error {
	imgs, err := List(db, listingID)
	if err != nil {
		return err
	}
	current := map[uint]bool{}
	for _, img := range imgs {
		current[img.ID] = true
	}
	seen := map[uint]bool{}
	for _, id := range ids {
		if !current[id] || seen[id] {
			return fieldErr("image_ids", "Lista conține imagini care nu aparțin anunțului sau duplicate")
		}
		seen[id] = true
	}
	if len(seen) != len(current) {
		return fieldErr("image_ids", "Trimite toate imaginile anunțului, în ordinea dorită")
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for i, id := range ids {
			if err := tx.Model(&models.ListingImage{}).Where("id = ?", id).Update("sort_order", i).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// touch bumps listings.updated_at (soft-deleted listings included).
func touch(db *gorm.DB, listingID uint) {
	db.Unscoped().Model(&models.Listing{}).Where("id = ?", listingID).UpdateColumn("updated_at", time.Now().UTC())
}
