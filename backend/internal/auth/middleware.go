package auth

import (
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/httpx"
	"sevinde/internal/models"
)

const (
	ctxUserKey = "sevinde.auth.user"
)

// BearerToken extracts the token from "Authorization: Bearer <token>".
func BearerToken(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	if len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

// authenticate resolves the request's user. status: 0 = no token, 1 = ok,
// 2 = invalid token, 3 = banned.
func authenticate(c *gin.Context, db *gorm.DB) (*models.User, int) {
	raw := BearerToken(c)
	if raw == "" {
		return nil, 0
	}
	claims, err := ParseAccessToken(raw)
	if err != nil {
		return nil, 2
	}
	var u models.User
	if err := db.WithContext(c.Request.Context()).First(&u, claims.UserID()).Error; err != nil {
		return nil, 2
	}
	if u.IsBanned() {
		return &u, 3
	}
	return &u, 1
}

// RequireAuth requires a valid access token. The user is loaded from the DB
// (so role/status changes apply immediately); banned accounts get 403.
func RequireAuth(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, st := authenticate(c, db)
		switch st {
		case 1:
			c.Set(ctxUserKey, u)
			c.Next()
		case 3:
			httpx.Forbidden(c, "Contul tău a fost suspendat")
		default:
			httpx.Unauthorized(c, "")
		}
	}
}

// OptionalAuth sets the user when a valid token is present; invalid tokens and
// banned users are treated as anonymous.
func OptionalAuth(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if u, st := authenticate(c, db); st == 1 {
			c.Set(ctxUserKey, u)
		}
		c.Next()
	}
}

// RequireAdmin must run after RequireAuth; non-admins get 403.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		u := CurrentUser(c)
		if u == nil {
			httpx.Unauthorized(c, "")
			return
		}
		if !u.IsAdmin() {
			httpx.Forbidden(c, "Acces doar pentru administratori")
			return
		}
		c.Next()
	}
}

// CurrentUser returns the authenticated user, or nil.
func CurrentUser(c *gin.Context) *models.User {
	if v, ok := c.Get(ctxUserKey); ok {
		if u, ok := v.(*models.User); ok {
			return u
		}
	}
	return nil
}

// UserID returns the authenticated user's id, or 0 when anonymous.
func UserID(c *gin.Context) uint {
	if u := CurrentUser(c); u != nil {
		return u.ID
	}
	return 0
}

// IsAdmin reports whether the authenticated user is an admin.
func IsAdmin(c *gin.Context) bool { return CurrentUser(c).IsAdmin() }

// SetUser stores u as the current user (useful in custom middlewares/tests).
func SetUser(c *gin.Context, u *models.User) { c.Set(ctxUserKey, u) }
