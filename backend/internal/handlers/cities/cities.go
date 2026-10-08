// Package cities exposes GET /cities (hardcoded Romanian cities).
package cities

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sevinde/internal/app"
	"sevinde/internal/geo"
)

// Register mounts GET /cities.
func Register(api *gin.RouterGroup, _ app.Deps) {
	api.GET("/cities", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"items": geo.Cities})
	})
}
