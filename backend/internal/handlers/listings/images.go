package listings

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // register decoders for DecodeConfig
	_ "image/png"
	"io"
	"mime/multipart"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/httpx"
	"sevinde/internal/models"
	"sevinde/internal/serialize"
	"sevinde/internal/storage"
)

// ImageSize returns the dimensions of a JPEG, PNG or WEBP image (0,0 if unknown).
func ImageSize(data []byte) (int, int) {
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

func (h *handler) imagesResponse(c *gin.Context, status int, listingID uint) {
	var imgs []models.ListingImage
	if err := h.db(c).Where("listing_id = ?", listingID).Order("sort_order, id").Find(&imgs).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	out := make([]gin.H, 0, len(imgs))
	for i := range imgs {
		out = append(out, serialize.Image(&imgs[i]))
	}
	httpx.OK(c, status, gin.H{"images": out})
}

func uploadedFiles(form *multipart.Form) []*multipart.FileHeader {
	var files []*multipart.FileHeader
	for _, key := range []string{"files[]", "files", "file"} {
		files = append(files, form.File[key]...)
	}
	return files
}

func (h *handler) uploadImages(c *gin.Context) {
	l, ok := h.loadOwned(c, false)
	if !ok {
		return
	}
	form, err := c.MultipartForm()
	if err != nil {
		httpx.ValidationError(c, map[string]string{"files": "Trimite imaginile ca multipart/form-data în câmpul files[]"})
		return
	}
	files := uploadedFiles(form)
	if len(files) == 0 {
		httpx.ValidationError(c, map[string]string{"files": "Nu ai trimis nicio imagine"})
		return
	}
	db := h.db(c)
	var existing int64
	var maxOrder struct{ M *int }
	if err := db.Model(&models.ListingImage{}).Where("listing_id = ?", l.ID).Count(&existing).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	if int(existing)+len(files) > models.MaxListingImages {
		httpx.ValidationError(c, map[string]string{"files": fmt.Sprintf(
			"Poți avea maxim %d fotografii (mai poți adăuga %d)", models.MaxListingImages, models.MaxListingImages-int(existing))})
		return
	}
	db.Model(&models.ListingImage{}).Select("MAX(sort_order) AS m").Where("listing_id = ?", l.ID).Scan(&maxOrder)
	next := 0
	if maxOrder.M != nil {
		next = *maxOrder.M + 1
	}

	var saved []models.ListingImage
	cleanup := func() {
		for _, s := range saved {
			_ = h.deps.Storage.Delete(s.URL)
		}
	}
	for _, fh := range files {
		if fh.Size > storage.MaxFileSize {
			cleanup()
			httpx.ValidationError(c, map[string]string{"files": fmt.Sprintf("%s depășește 8 MB", fh.Filename)})
			return
		}
		data, err := readAll(fh)
		if err != nil {
			cleanup()
			httpx.Internal(c, err)
			return
		}
		path, err := h.deps.Storage.Save(c.Request.Context(), fmt.Sprintf("listings/%d", l.ID), fh.Filename, bytes.NewReader(data))
		if err != nil {
			cleanup()
			switch {
			case errors.Is(err, storage.ErrUnsupportedType):
				httpx.ValidationError(c, map[string]string{"files": "Sunt acceptate doar imagini JPG, PNG sau WEBP"})
			case errors.Is(err, storage.ErrTooLarge):
				httpx.ValidationError(c, map[string]string{"files": "Fișierul depășește 8 MB"})
			default:
				httpx.Internal(c, err)
			}
			return
		}
		w, hgt := ImageSize(data)
		saved = append(saved, models.ListingImage{ListingID: l.ID, URL: path, SortOrder: next, Width: w, Height: hgt})
		next++
	}
	if err := db.Create(&saved).Error; err != nil {
		cleanup()
		httpx.Internal(c, err)
		return
	}
	db.Model(&models.Listing{}).Where("id = ?", l.ID).UpdateColumn("updated_at", time.Now().UTC())
	h.imagesResponse(c, http.StatusCreated, l.ID)
}

func readAll(fh *multipart.FileHeader) ([]byte, error) {
	f, err := fh.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, storage.MaxFileSize+1))
}

func (h *handler) deleteImage(c *gin.Context) {
	l, ok := h.loadOwned(c, false)
	if !ok {
		return
	}
	imgID, ok := httpx.ParseID(c, "imageId")
	if !ok {
		return
	}
	db := h.db(c)
	var img models.ListingImage
	if err := db.Where("id = ? AND listing_id = ?", imgID, l.ID).First(&img).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httpx.NotFound(c, "Imaginea nu a fost găsită")
			return
		}
		httpx.Internal(c, err)
		return
	}
	if err := db.Delete(&img).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	_ = h.deps.Storage.Delete(img.URL)
	h.imagesResponse(c, http.StatusOK, l.ID)
}

func (h *handler) reorderImages(c *gin.Context) {
	l, ok := h.loadOwned(c, false)
	if !ok {
		return
	}
	var req struct {
		ImageIDs []uint `json:"image_ids"`
	}
	if !httpx.BindJSON(c, &req) {
		return
	}
	current := map[uint]bool{}
	for _, img := range l.Images {
		current[img.ID] = true
	}
	seen := map[uint]bool{}
	for _, id := range req.ImageIDs {
		if !current[id] || seen[id] {
			httpx.ValidationError(c, map[string]string{"image_ids": "Lista conține imagini care nu aparțin anunțului sau duplicate"})
			return
		}
		seen[id] = true
	}
	if len(seen) != len(current) {
		httpx.ValidationError(c, map[string]string{"image_ids": "Trimite toate imaginile anunțului, în ordinea dorită"})
		return
	}
	err := h.db(c).Transaction(func(tx *gorm.DB) error {
		for i, id := range req.ImageIDs {
			if err := tx.Model(&models.ListingImage{}).Where("id = ?", id).Update("sort_order", i).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	h.imagesResponse(c, http.StatusOK, l.ID)
}
