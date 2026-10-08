package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strconv"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"

	"sevinde/internal/config"
	"sevinde/internal/models"
)

// Token lifetimes.
const (
	AccessTokenTTL  = 15 * time.Minute
	RefreshTokenTTL = 30 * 24 * time.Hour
)

// Errors returned by the token functions.
var (
	ErrInvalidToken = errors.New("auth: invalid or expired token")
	ErrBanned       = errors.New("auth: account banned")
)

var (
	secretMu sync.RWMutex
	secret   = []byte(config.DevJWTSecret)
)

// SetSecret configures the HS256 signing key (called by server.New).
func SetSecret(s string) {
	secretMu.Lock()
	defer secretMu.Unlock()
	secret = []byte(s)
}

func getSecret() []byte {
	secretMu.RLock()
	defer secretMu.RUnlock()
	return secret
}

// Claims are the JWT access-token claims: sub = user id, role.
type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// UserID returns the numeric subject.
func (c *Claims) UserID() uint {
	n, _ := strconv.ParseUint(c.Subject, 10, 64)
	return uint(n)
}

// TokenPair is returned by login/register/refresh.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"` // seconds until the access token expires
}

// NewAccessToken signs a 15-minute HS256 JWT for the user.
func NewAccessToken(u *models.User) (string, error) {
	now := time.Now()
	claims := Claims{
		Role: u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(u.ID), 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(AccessTokenTTL)),
			Issuer:    "sevinde",
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(getSecret())
}

// ParseAccessToken validates a JWT and returns its claims.
func ParseAccessToken(token string) (*Claims, error) {
	claims := &Claims{}
	t, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		return getSecret(), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !t.Valid || claims.UserID() == 0 {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

// RandomToken returns n random bytes encoded as URL-safe base64 (no padding).
func RandomToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// HashToken returns the hex sha256 of an opaque token.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// IssueTokens creates an access token and a new refresh token (stored hashed).
func IssueTokens(db *gorm.DB, u *models.User, userAgent string) (TokenPair, error) {
	access, err := NewAccessToken(u)
	if err != nil {
		return TokenPair{}, err
	}
	raw := RandomToken(32)
	if len(userAgent) > 255 {
		userAgent = userAgent[:255]
	}
	rt := models.RefreshToken{
		UserID:    u.ID,
		TokenHash: HashToken(raw),
		ExpiresAt: time.Now().UTC().Add(RefreshTokenTTL),
		UserAgent: userAgent,
	}
	if err := db.Create(&rt).Error; err != nil {
		return TokenPair{}, err
	}
	return TokenPair{AccessToken: access, RefreshToken: raw, ExpiresIn: int(AccessTokenTTL.Seconds())}, nil
}

// RotateRefreshToken validates raw, revokes it and issues a new pair.
// Returns ErrInvalidToken or ErrBanned on failure.
func RotateRefreshToken(db *gorm.DB, raw, userAgent string) (TokenPair, *models.User, error) {
	var pair TokenPair
	var user models.User
	err := db.Transaction(func(tx *gorm.DB) error {
		var rt models.RefreshToken
		if err := tx.Where("token_hash = ?", HashToken(raw)).First(&rt).Error; err != nil {
			return ErrInvalidToken
		}
		if rt.Revoked || time.Now().After(rt.ExpiresAt) {
			return ErrInvalidToken
		}
		if err := tx.First(&user, rt.UserID).Error; err != nil {
			return ErrInvalidToken
		}
		if user.IsBanned() {
			return ErrBanned
		}
		res := tx.Model(&models.RefreshToken{}).Where("id = ? AND revoked = ?", rt.ID, false).Update("revoked", true)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrInvalidToken
		}
		var err error
		pair, err = IssueTokens(tx, &user, userAgent)
		return err
	})
	if err != nil {
		return TokenPair{}, nil, err
	}
	return pair, &user, nil
}

// RevokeRefreshToken revokes one refresh token belonging to userID.
func RevokeRefreshToken(db *gorm.DB, userID uint, raw string) error {
	return db.Model(&models.RefreshToken{}).
		Where("user_id = ? AND token_hash = ?", userID, HashToken(raw)).
		Update("revoked", true).Error
}

// RevokeAllRefreshTokens revokes every refresh token of userID.
func RevokeAllRefreshTokens(db *gorm.DB, userID uint) error {
	return db.Model(&models.RefreshToken{}).
		Where("user_id = ? AND revoked = ?", userID, false).
		Update("revoked", true).Error
}
