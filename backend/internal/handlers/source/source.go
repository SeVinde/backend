// Package source implements the AGPL-3.0 section 13 offer for the API:
// GET /source (license, attribution notice and links to the Corresponding
// Source) and the X-Source-Code response header on every /api/v1 response.
// The additional terms (section 7(b)) are in the NOTICE file at the repo root.
package source

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sevinde/internal/app"
	"sevinde/internal/httpx"
)

const (
	// License is the SPDX identifier of the project license.
	License = "AGPL-3.0-only"
	// ProjectURL is the SeVinde platform, the link required by the attribution notice.
	ProjectURL = "https://sevinde.app"
	// Attribution is the notice that must be preserved (NOTICE, term 1).
	Attribution = "Based on SeVinde — " + ProjectURL
	// AttributionRO is the Romanian form of the attribution notice.
	AttributionRO = "Bazat pe SeVinde — " + ProjectURL
	// BackendRepo is the source code of this API.
	BackendRepo = "https://github.com/SeVinde/backend"
	// AdminRepo is the source code of the admin panel.
	AdminRepo = "https://github.com/SeVinde/admin"
	// MobileRepo is the source code of the mobile app.
	MobileRepo = "https://github.com/SeVinde/mobile"
	// HeaderName is the response header that points to the source code.
	HeaderName = "X-Source-Code"
)

// Register mounts GET /source (public).
func Register(api *gin.RouterGroup, _ app.Deps) {
	api.GET("/source", get)
}

// Header adds "X-Source-Code: <backend repo>" to every response of the group.
func Header() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header(HeaderName, BackendRepo)
		c.Next()
	}
}

func get(c *gin.Context) {
	httpx.OK(c, http.StatusOK, gin.H{
		"license":        License,
		"license_url":    BackendRepo + "/blob/main/LICENSE",
		"notice_url":     BackendRepo + "/blob/main/NOTICE",
		"attribution":    Attribution,
		"attribution_ro": AttributionRO,
		"project_url":    ProjectURL,
		"source": gin.H{
			"backend": BackendRepo,
			"admin":   AdminRepo,
			"mobile":  MobileRepo,
		},
	})
}
