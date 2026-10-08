package listings

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sevinde/internal/httpx"
	"sevinde/internal/images"
)

// ImageSize returns the dimensions of a JPEG, PNG or WEBP image (0,0 if unknown).
// Kept for compatibility; see images.Size.
func ImageSize(data []byte) (int, int) { return images.Size(data) }

func (h *handler) uploadImages(c *gin.Context) {
	l, ok := h.loadOwned(c, false)
	if !ok {
		return
	}
	files, err := images.FormFiles(c)
	if err != nil {
		images.WriteError(c, err)
		return
	}
	db := h.db(c)
	if _, err := images.Upload(c.Request.Context(), db, h.deps.Storage, l.ID, files); err != nil {
		images.WriteError(c, err)
		return
	}
	images.Respond(c, db, http.StatusCreated, l.ID)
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
	if err := images.Delete(db, h.deps.Storage, l.ID, imgID); err != nil {
		images.WriteError(c, err)
		return
	}
	images.Respond(c, db, http.StatusOK, l.ID)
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
	db := h.db(c)
	if err := images.Reorder(db, l.ID, req.ImageIDs); err != nil {
		images.WriteError(c, err)
		return
	}
	images.Respond(c, db, http.StatusOK, l.ID)
}
