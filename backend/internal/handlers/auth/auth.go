// Package auth implements the /auth/* routes (docs/SPEC.md §3.1).
package auth

import (
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/app"
	"sevinde/internal/auth"
	"sevinde/internal/httpx"
	"sevinde/internal/models"
	"sevinde/internal/ratelimit"
	"sevinde/internal/serialize"
	"sevinde/internal/storage"
)

// PasswordResetTTL is the lifetime of a password reset token.
const PasswordResetTTL = time.Hour

// Register mounts the /auth routes. POST /auth/* are rate limited per IP
// (cfg.AuthRateLimit per minute, default 10).
func Register(api *gin.RouterGroup, deps app.Deps) {
	h := &handler{deps: deps, db: deps.DB}
	limit := deps.Cfg.AuthRateLimit
	if limit == 0 {
		limit = 10
	}
	rl := ratelimit.Middleware(ratelimit.New(limit, time.Minute), ratelimit.ByIP)
	requireAuth := auth.RequireAuth(deps.DB)

	g := api.Group("/auth")
	g.POST("/register", rl, h.register)
	g.POST("/login", rl, h.login)
	g.POST("/refresh", rl, h.refresh)
	g.POST("/logout", rl, requireAuth, h.logout)
	g.GET("/me", requireAuth, h.me)
	g.PATCH("/me", requireAuth, h.updateMe)
	g.POST("/me/avatar", rl, requireAuth, h.avatar)
	g.POST("/change-password", rl, requireAuth, h.changePassword)
	g.POST("/forgot-password", rl, h.forgotPassword)
	g.POST("/reset-password", rl, h.resetPassword)
	g.POST("/verify-email", rl, requireAuth, h.verifyEmail)
	g.POST("/resend-verification", rl, requireAuth, h.resendVerification)
}

type handler struct {
	deps app.Deps
	db   *gorm.DB
}

// ---- validation helpers -----------------------------------------------------

// NormalizeEmail trims and lowercases an email address.
func NormalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// ValidEmail performs a pragmatic email syntax check.
func ValidEmail(s string) bool {
	if len(s) > 255 || strings.ContainsAny(s, " <>") {
		return false
	}
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s {
		return false
	}
	at := strings.LastIndexByte(s, '@')
	return at > 0 && strings.Contains(s[at+1:], ".") && !strings.HasSuffix(s, ".")
}

func validName(s string) bool {
	n := utf8.RuneCountInString(strings.TrimSpace(s))
	return n >= 2 && n <= 60
}

func validPassword(s string) bool { return utf8.RuneCountInString(s) >= 8 && len(s) <= 72 }

const (
	msgEmail    = "Adresă de email invalidă"
	msgPassword = "Parola trebuie să aibă minim 8 caractere"
	msgName     = "Numele trebuie să aibă între 2 și 60 de caractere"
)

func (h *handler) authResponse(c *gin.Context, status int, u *models.User, pair auth.TokenPair) {
	c.JSON(status, gin.H{
		"user":          serialize.UserPrivate(u),
		"access_token":  pair.AccessToken,
		"refresh_token": pair.RefreshToken,
		"expires_in":    pair.ExpiresIn,
		"token_type":    "Bearer",
	})
}

// ---- handlers ---------------------------------------------------------------

type registerReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
}

func (h *handler) register(c *gin.Context) {
	var req registerReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	req.Email = NormalizeEmail(req.Email)
	req.Name = strings.TrimSpace(req.Name)
	req.Phone = strings.TrimSpace(req.Phone)
	fields := map[string]string{}
	if !ValidEmail(req.Email) {
		fields["email"] = msgEmail
	}
	if !validPassword(req.Password) {
		fields["password"] = msgPassword
	}
	if !validName(req.Name) {
		fields["name"] = msgName
	}
	if len(req.Phone) > 30 {
		fields["phone"] = "Număr de telefon invalid"
	}
	if len(fields) > 0 {
		httpx.ValidationError(c, fields)
		return
	}
	db := h.db.WithContext(c.Request.Context())
	var count int64
	db.Unscoped().Model(&models.User{}).Where("email = ?", req.Email).Count(&count)
	if count > 0 {
		httpx.Conflict(c, "Există deja un cont cu acest email")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	now := time.Now().UTC()
	u := models.User{
		Email: req.Email, PasswordHash: hash, Name: req.Name, Phone: req.Phone,
		Role: models.RoleUser, Status: models.UserStatusActive, LastLoginAt: &now,
	}
	if err := db.Create(&u).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	if err := h.issueVerification(db, &u); err != nil {
		httpx.Internal(c, err)
		return
	}
	pair, err := auth.IssueTokens(db, &u, c.Request.UserAgent())
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	h.authResponse(c, http.StatusCreated, &u, pair)
}

type loginReq struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *handler) login(c *gin.Context) {
	var req loginReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	db := h.db.WithContext(c.Request.Context())
	var u models.User
	if err := db.Where("email = ?", NormalizeEmail(req.Email)).First(&u).Error; err != nil || !auth.CheckPassword(u.PasswordHash, req.Password) {
		httpx.Unauthorized(c, "Email sau parolă incorecte")
		return
	}
	if u.IsBanned() {
		httpx.Forbidden(c, "Contul tău a fost suspendat")
		return
	}
	now := time.Now().UTC()
	u.LastLoginAt = &now
	db.Model(&u).UpdateColumn("last_login_at", now)
	pair, err := auth.IssueTokens(db, &u, c.Request.UserAgent())
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	h.authResponse(c, http.StatusOK, &u, pair)
}

type refreshReq struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (h *handler) refresh(c *gin.Context) {
	var req refreshReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	pair, u, err := auth.RotateRefreshToken(h.db.WithContext(c.Request.Context()), req.RefreshToken, c.Request.UserAgent())
	switch {
	case errors.Is(err, auth.ErrBanned):
		httpx.Forbidden(c, "Contul tău a fost suspendat")
	case errors.Is(err, auth.ErrInvalidToken):
		httpx.Unauthorized(c, "Sesiune expirată. Autentifică-te din nou.")
	case err != nil:
		httpx.Internal(c, err)
	default:
		h.authResponse(c, http.StatusOK, u, pair)
	}
}

type logoutReq struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *handler) logout(c *gin.Context) {
	var req logoutReq
	_ = c.ShouldBindJSON(&req) // body is optional
	if req.RefreshToken != "" {
		if err := auth.RevokeRefreshToken(h.db.WithContext(c.Request.Context()), auth.UserID(c), req.RefreshToken); err != nil {
			httpx.Internal(c, err)
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *handler) me(c *gin.Context) {
	u := auth.CurrentUser(c)
	out := serialize.UserPrivate(u)
	st := serialize.LoadUserStats(h.db.WithContext(c.Request.Context()), u.ID)
	out["stats"] = st.ToMap()
	c.JSON(http.StatusOK, out)
}

type updateMeReq struct {
	Name  *string  `json:"name"`
	Phone *string  `json:"phone"`
	City  *string  `json:"city"`
	Lat   *float64 `json:"lat"`
	Lng   *float64 `json:"lng"`
	Bio   *string  `json:"bio"`
}

func (h *handler) updateMe(c *gin.Context) {
	var req updateMeReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	u := auth.CurrentUser(c)
	fields := map[string]string{}
	updates := map[string]any{}
	if req.Name != nil {
		if n := strings.TrimSpace(*req.Name); !validName(n) {
			fields["name"] = msgName
		} else {
			updates["name"] = n
		}
	}
	if req.Phone != nil {
		if p := strings.TrimSpace(*req.Phone); len(p) > 30 {
			fields["phone"] = "Număr de telefon invalid"
		} else {
			updates["phone"] = p
		}
	}
	if req.City != nil {
		if ct := strings.TrimSpace(*req.City); utf8.RuneCountInString(ct) > 100 {
			fields["city"] = "Maxim 100 de caractere"
		} else {
			updates["city"] = ct
		}
	}
	if req.Bio != nil {
		if b := strings.TrimSpace(*req.Bio); utf8.RuneCountInString(b) > 1000 {
			fields["bio"] = "Maxim 1000 de caractere"
		} else {
			updates["bio"] = b
		}
	}
	if req.Lat != nil {
		if math.IsNaN(*req.Lat) || *req.Lat < -90 || *req.Lat > 90 {
			fields["lat"] = "Latitudine invalidă"
		} else {
			updates["lat"] = *req.Lat
		}
	}
	if req.Lng != nil {
		if math.IsNaN(*req.Lng) || *req.Lng < -180 || *req.Lng > 180 {
			fields["lng"] = "Longitudine invalidă"
		} else {
			updates["lng"] = *req.Lng
		}
	}
	if len(fields) > 0 {
		httpx.ValidationError(c, fields)
		return
	}
	db := h.db.WithContext(c.Request.Context())
	if len(updates) > 0 {
		if err := db.Model(u).Updates(updates).Error; err != nil {
			httpx.Internal(c, err)
			return
		}
	}
	var fresh models.User
	if err := db.First(&fresh, u.ID).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	out := serialize.UserPrivate(&fresh)
	st := serialize.LoadUserStats(db, fresh.ID)
	out["stats"] = st.ToMap()
	c.JSON(http.StatusOK, out)
}

func (h *handler) avatar(c *gin.Context) {
	fh, err := c.FormFile("file")
	if err != nil {
		httpx.ValidationError(c, map[string]string{"file": "Fișierul lipsește"})
		return
	}
	if fh.Size > storage.MaxFileSize {
		httpx.ValidationError(c, map[string]string{"file": "Fișierul depășește 8 MB"})
		return
	}
	f, err := fh.Open()
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	defer f.Close()
	path, err := h.deps.Storage.Save(c.Request.Context(), "avatars", fh.Filename, f)
	switch {
	case errors.Is(err, storage.ErrUnsupportedType):
		httpx.ValidationError(c, map[string]string{"file": "Sunt acceptate doar imagini JPG, PNG sau WEBP"})
		return
	case errors.Is(err, storage.ErrTooLarge):
		httpx.ValidationError(c, map[string]string{"file": "Fișierul depășește 8 MB"})
		return
	case err != nil:
		httpx.Internal(c, err)
		return
	}
	u := auth.CurrentUser(c)
	old := u.AvatarURL
	if err := h.db.WithContext(c.Request.Context()).Model(u).Update("avatar_url", path).Error; err != nil {
		_ = h.deps.Storage.Delete(path)
		httpx.Internal(c, err)
		return
	}
	if storage.IsLocal(old) {
		_ = h.deps.Storage.Delete(old)
	}
	c.JSON(http.StatusOK, gin.H{"avatar_url": serialize.AbsURL(path)})
}

type changePasswordReq struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
}

func (h *handler) changePassword(c *gin.Context) {
	var req changePasswordReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	u := auth.CurrentUser(c)
	if !auth.CheckPassword(u.PasswordHash, req.CurrentPassword) {
		httpx.ValidationError(c, map[string]string{"current_password": "Parola curentă este greșită"})
		return
	}
	if !validPassword(req.NewPassword) {
		httpx.ValidationError(c, map[string]string{"new_password": msgPassword})
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	var pair auth.TokenPair
	err = h.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(u).Update("password_hash", hash).Error; err != nil {
			return err
		}
		// Sign out every other session, then issue a fresh pair for this one.
		if err := auth.RevokeAllRefreshTokens(tx, u.ID); err != nil {
			return err
		}
		var err error
		pair, err = auth.IssueTokens(tx, u, c.Request.UserAgent())
		return err
	})
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "access_token": pair.AccessToken, "refresh_token": pair.RefreshToken, "expires_in": pair.ExpiresIn})
}

type forgotReq struct {
	Email string `json:"email" binding:"required"`
}

func (h *handler) forgotPassword(c *gin.Context) {
	var req forgotReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	db := h.db.WithContext(c.Request.Context())
	var u models.User
	if err := db.Where("email = ?", NormalizeEmail(req.Email)).First(&u).Error; err == nil && !u.IsBanned() {
		raw := auth.RandomToken(32)
		pr := models.PasswordReset{UserID: u.ID, TokenHash: auth.HashToken(raw), ExpiresAt: time.Now().UTC().Add(PasswordResetTTL)}
		if err := db.Create(&pr).Error; err != nil {
			httpx.Internal(c, err)
			return
		}
		body := fmt.Sprintf("Bună, %s!\n\nAm primit o cerere de resetare a parolei contului tău SeVinde.\n\n"+
			"Codul de resetare este:\n%s\n\nIntrodu-l în aplicație împreună cu parola nouă. Codul este valabil %d minute.\n"+
			"Dacă nu ai cerut resetarea, ignoră acest mesaj – parola ta rămâne neschimbată.\n",
			u.Name, raw, int(PasswordResetTTL.Minutes()))
		if err := h.deps.Mail().Send(u.Email, "Resetarea parolei SeVinde", body); err != nil {
			log.Printf("[auth] send password reset e-mail to %s: %v", u.Email, err)
		}
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "message": "Dacă adresa există, vei primi instrucțiuni de resetare."})
}

type resetReq struct {
	Token       string `json:"token" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

func (h *handler) resetPassword(c *gin.Context) {
	var req resetReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	if !validPassword(req.NewPassword) {
		httpx.ValidationError(c, map[string]string{"new_password": msgPassword})
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	errInvalid := errors.New("invalid reset token")
	err = h.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		var pr models.PasswordReset
		if err := tx.Where("token_hash = ?", auth.HashToken(strings.TrimSpace(req.Token))).First(&pr).Error; err != nil {
			return errInvalid
		}
		if pr.UsedAt != nil || time.Now().After(pr.ExpiresAt) {
			return errInvalid
		}
		now := time.Now().UTC()
		res := tx.Model(&models.PasswordReset{}).Where("id = ? AND used_at IS NULL", pr.ID).Update("used_at", now)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errInvalid
		}
		if err := tx.Model(&models.User{}).Where("id = ?", pr.UserID).Update("password_hash", hash).Error; err != nil {
			return err
		}
		return auth.RevokeAllRefreshTokens(tx, pr.UserID)
	})
	if errors.Is(err, errInvalid) {
		httpx.ValidationError(c, map[string]string{"token": "Link de resetare invalid sau expirat"})
		return
	}
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
