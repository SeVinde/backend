package admin

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/httpx"
	"sevinde/internal/images"
	"sevinde/internal/models"
)

// adminListingID resolves :id to an existing listing (soft-deleted included);
// writes 404 otherwise.
func (h *handler) adminListingID(c *gin.Context) (uint, bool) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return 0, false
	}
	var l models.Listing
	if err := h.db(c).Unscoped().Select("id").First(&l, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httpx.NotFound(c, "Anunțul nu a fost găsit")
		} else {
			httpx.Internal(c, err)
		}
		return 0, false
	}
	return l.ID, true
}

// POST /admin/listings/:id/images (multipart files[]) → 201 {images}.
func (h *handler) listingImagesUpload(c *gin.Context) {
	id, ok := h.adminListingID(c)
	if !ok {
		return
	}
	files, err := images.FormFiles(c)
	if err != nil {
		images.WriteError(c, err)
		return
	}
	db := h.db(c)
	if _, err := images.Upload(c.Request.Context(), db, h.deps.Storage, id, files); err != nil {
		images.WriteError(c, err)
		return
	}
	images.Respond(c, db, http.StatusCreated, id)
}

// DELETE /admin/listings/:id/images/:imageId → {images}.
func (h *handler) listingImagesDelete(c *gin.Context) {
	id, ok := h.adminListingID(c)
	if !ok {
		return
	}
	imgID, ok := httpx.ParseID(c, "imageId")
	if !ok {
		return
	}
	db := h.db(c)
	if err := images.Delete(db, h.deps.Storage, id, imgID); err != nil {
		images.WriteError(c, err)
		return
	}
	images.Respond(c, db, http.StatusOK, id)
}

// PUT /admin/listings/:id/images/order {image_ids:[...]} → {images}.
func (h *handler) listingImagesOrder(c *gin.Context) {
	id, ok := h.adminListingID(c)
	if !ok {
		return
	}
	var req struct {
		ImageIDs []uint `json:"image_ids"`
	}
	if !httpx.BindJSON(c, &req) {
		return
	}
	db := h.db(c)
	if err := images.Reorder(db, id, req.ImageIDs); err != nil {
		images.WriteError(c, err)
		return
	}
	images.Respond(c, db, http.StatusOK, id)
}
