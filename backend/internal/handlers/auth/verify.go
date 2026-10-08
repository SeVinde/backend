package auth

import (
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/auth"
	"sevinde/internal/httpx"
	"sevinde/internal/models"
	"sevinde/internal/serialize"
)

// E-mail verification settings.
const (
	VerificationCodeTTL     = 15 * time.Minute
	VerificationMaxAttempts = 5
	VerificationResendEvery = time.Minute
)

const msgInvalidCode = "Cod invalid sau expirat"

// NewVerificationCode returns a random 6-digit code ("000000"–"999999").
func NewVerificationCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%06d", n.Int64())
}

func hashCode(userID uint, code string) string {
	return auth.HashToken(strconv.FormatUint(uint64(userID), 10) + ":" + code)
}

// issueVerification stores a fresh code for u (replacing the previous one,
// attempts reset) and e-mails it. A mail failure is logged, not returned:
// the user can ask for a new code with POST /auth/resend-verification.
func (h *handler) issueVerification(db *gorm.DB, u *models.User) error {
	code := NewVerificationCode()
	now := time.Now().UTC()
	ev := models.EmailVerification{UserID: u.ID}
	if err := db.Where("user_id = ?", u.ID).Limit(1).Find(&ev).Error; err != nil {
		return err
	}
	ev.UserID = u.ID
	ev.CodeHash = hashCode(u.ID, code)
	ev.ExpiresAt = now.Add(VerificationCodeTTL)
	ev.Attempts = 0
	ev.SentAt = now
	if err := db.Save(&ev).Error; err != nil {
		return err
	}
	body := fmt.Sprintf("Bună, %s!\n\nCodul tău de verificare SeVinde este: %s\n\n"+
		"Codul este valabil %d minute. Dacă nu ți-ai creat un cont SeVinde, ignoră acest mesaj.\n",
		u.Name, code, int(VerificationCodeTTL.Minutes()))
	if err := h.deps.Mail().Send(u.Email, "Codul tău de verificare SeVinde: "+code, body); err != nil {
		log.Printf("[auth] send verification e-mail to %s: %v", u.Email, err)
	}
	return nil
}

type verifyReq struct {
	Code string `json:"code"`
}

// verifyEmail: POST /auth/verify-email {code} → 200 {email_verified:true, user}
// or 422 fields.code. At most VerificationMaxAttempts wrong codes per issued code.
func (h *handler) verifyEmail(c *gin.Context) {
	var req verifyReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	u := auth.CurrentUser(c)
	db := h.db.WithContext(c.Request.Context())
	if u.EmailVerified {
		c.JSON(http.StatusOK, gin.H{"email_verified": true, "user": serialize.UserPrivate(u)})
		return
	}
	code := strings.TrimSpace(req.Code)
	invalid := func() { httpx.ValidationError(c, map[string]string{"code": msgInvalidCode}) }
	var ev models.EmailVerification
	if err := db.Where("user_id = ?", u.ID).Limit(1).Find(&ev).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	if ev.ID == 0 || time.Now().After(ev.ExpiresAt) {
		invalid()
		return
	}
	// Consume one attempt atomically before comparing (race-safe limit).
	res := db.Model(&models.EmailVerification{}).Where("id = ? AND attempts < ?", ev.ID, VerificationMaxAttempts).
		UpdateColumn("attempts", gorm.Expr("attempts + 1"))
	if res.Error != nil {
		httpx.Internal(c, res.Error)
		return
	}
	if res.RowsAffected == 0 || len(code) != 6 || hashCode(u.ID, code) != ev.CodeHash {
		invalid()
		return
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.User{}).Where("id = ?", u.ID).Update("email_verified", true).Error; err != nil {
			return err
		}
		return tx.Delete(&models.EmailVerification{}, ev.ID).Error
	})
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	var fresh models.User
	if err := db.First(&fresh, u.ID).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"email_verified": true, "user": serialize.UserPrivate(&fresh)})
}

// resendVerification: POST /auth/resend-verification → 200 {ok, email_verified,
// expires_in}; a new code at most once per minute per user (429 rate_limited
// with Retry-After). Already verified → 200 {ok, email_verified:true}, no e-mail.
func (h *handler) resendVerification(c *gin.Context) {
	u := auth.CurrentUser(c)
	if u.EmailVerified {
		c.JSON(http.StatusOK, gin.H{"ok": true, "email_verified": true})
		return
	}
	db := h.db.WithContext(c.Request.Context())
	var ev models.EmailVerification
	if err := db.Where("user_id = ?", u.ID).Limit(1).Find(&ev).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	if ev.ID != 0 {
		if wait := VerificationResendEvery - time.Since(ev.SentAt); wait > 0 {
			c.Header("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
			httpx.Error(c, http.StatusTooManyRequests, httpx.CodeRateLimited,
				"Poți cere un cod nou o dată pe minut. Încearcă din nou în curând.")
			return
		}
	}
	if err := h.issueVerification(db, u); err != nil {
		httpx.Internal(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "email_verified": false, "expires_in": int(VerificationCodeTTL.Seconds())})
}
