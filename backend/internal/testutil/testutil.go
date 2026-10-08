// Package testutil provides an in-memory SQLite DB and a fully wired test
// server for handler tests. Use it from external test packages
// (package xxx_test) to avoid import cycles with internal/server.
package testutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"sevinde/internal/app"
	"sevinde/internal/auth"
	"sevinde/internal/captcha"
	"sevinde/internal/config"
	"sevinde/internal/db"
	"sevinde/internal/models"
	"sevinde/internal/server"
	"sevinde/internal/storage"
)

// TestBaseURL is the PUBLIC_BASE_URL used by NewTestServer.
const TestBaseURL = "http://test.local"

// TestPassword is the password used by RegisterAndLogin.
const TestPassword = "Parola123!"

var dbCounter atomic.Int64

func init() {
	gin.SetMode(gin.TestMode)
	auth.BcryptCost = bcrypt.MinCost
}

// NewTestDB opens a fresh, migrated in-memory SQLite database unique to t.
func NewTestDB(t testing.TB) *gorm.DB {
	t.Helper()
	name := fmt.Sprintf("file:sevinde_test_%d?mode=memory&cache=shared", dbCounter.Add(1))
	gdb, err := db.OpenSQLite(name, &gorm.Config{
		NowFunc: func() time.Time { return time.Now().UTC() },
		Logger:  logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(gdb); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := gdb.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return gdb
}

// TestConfig returns a config suitable for tests (captcha enabled with the
// Google test keys, high auth rate limit, uploads in uploadDir).
func TestConfig(uploadDir string) *config.Config {
	return &config.Config{
		Env:                "test",
		Port:               "0",
		DBDriver:           "sqlite",
		JWTSecret:          "test-secret",
		PublicBaseURL:      TestBaseURL,
		UploadDir:          uploadDir,
		RecaptchaSiteKey:   captcha.TestSiteKey,
		RecaptchaSecretKey: captcha.TestSecretKey,
		CaptchaEnabled:     true,
		CORSOrigins:        []string{"*"},
		AuthRateLimit:      10000,
	}
}

// NewTestServer returns a router wired with a fresh DB, a fake captcha
// (always true) and LocalStorage in t.TempDir().
func NewTestServer(t testing.TB) (*gin.Engine, app.Deps) {
	t.Helper()
	return NewTestServerWith(t, nil)
}

// NewTestServerWith is NewTestServer with a hook to adjust deps (e.g. a
// captcha.Static{Result:false} verifier or a different config) before the
// router is built.
func NewTestServerWith(t testing.TB, mutate func(*app.Deps)) (*gin.Engine, app.Deps) {
	t.Helper()
	dir := t.TempDir()
	st, err := storage.NewLocal(dir)
	if err != nil {
		t.Fatal(err)
	}
	deps := app.Deps{
		DB:      NewTestDB(t),
		Cfg:     TestConfig(dir),
		Storage: st,
		Captcha: captcha.Static{Result: true},
	}
	if mutate != nil {
		mutate(&deps)
	}
	return server.New(deps), deps
}

// DoJSON performs a request with an optional JSON body (string, []byte or any
// value marshalled to JSON) and bearer token.
func DoJSON(t testing.TB, r http.Handler, method, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()
	var rd io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		rd = strings.NewReader(b)
	case []byte:
		rd = bytes.NewReader(b)
	default:
		buf, err := json.Marshal(b)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rd = bytes.NewReader(buf)
	}
	req := httptest.NewRequest(method, path, rd)
	if rd != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// Decode unmarshals the recorder body into a map (fails the test on error).
func Decode(t testing.TB, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode %q: %v", w.Body.String(), err)
	}
	return m
}

// RegisterAndLogin registers a user via POST /api/v1/auth/register (name
// derived from the email, password TestPassword) and returns its access
// token and DB row. If the email already exists it logs in instead.
func RegisterAndLogin(t testing.TB, r http.Handler, email string) (string, models.User) {
	t.Helper()
	name := strings.SplitN(email, "@", 2)[0]
	if len([]rune(name)) < 2 {
		name += " test"
	}
	w := DoJSON(t, r, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": email, "password": TestPassword, "name": name,
	}, "")
	if w.Code == http.StatusConflict {
		w = DoJSON(t, r, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": email, "password": TestPassword}, "")
	}
	if w.Code != http.StatusOK && w.Code != http.StatusCreated {
		t.Fatalf("register/login %s: %d %s", email, w.Code, w.Body.String())
	}
	var resp struct {
		AccessToken string      `json:"access_token"`
		User        models.User `json:"user"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode auth response: %v", err)
	}
	return resp.AccessToken, resp.User
}

// MakeAdmin promotes a user to admin directly in the DB.
func MakeAdmin(t testing.TB, gdb *gorm.DB, userID uint) {
	t.Helper()
	if err := gdb.Model(&models.User{}).Where("id = ?", userID).Update("role", models.RoleAdmin).Error; err != nil {
		t.Fatal(err)
	}
}
