package auth_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sevinde/internal/app"
	coreauth "sevinde/internal/auth"
	"sevinde/internal/models"
	"sevinde/internal/testutil"
)

func errCode(t *testing.T, m map[string]any) string {
	t.Helper()
	e, ok := m["error"].(map[string]any)
	if !ok {
		t.Fatalf("no error object in %v", m)
	}
	return e["code"].(string)
}

func TestRegisterLoginMe(t *testing.T) {
	r, deps := testutil.NewTestServer(t)

	w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/register", map[string]any{
		"email": "  Ioana@Example.com ", "password": "secret123", "name": "Ioana Pop", "phone": "0740111222",
	}, "")
	if w.Code != http.StatusCreated {
		t.Fatalf("register: %d %s", w.Code, w.Body.String())
	}
	body := testutil.Decode(t, w)
	user := body["user"].(map[string]any)
	if user["email"] != "ioana@example.com" || user["role"] != "user" || user["status"] != "active" {
		t.Fatalf("unexpected user %v", user)
	}
	if body["access_token"] == "" || body["refresh_token"] == "" {
		t.Fatal("missing tokens")
	}
	if _, ok := user["password_hash"]; ok {
		t.Fatal("password hash leaked")
	}

	// duplicate -> 409
	w = testutil.DoJSON(t, r, "POST", "/api/v1/auth/register", map[string]any{
		"email": "ioana@example.com", "password": "secret123", "name": "Ioana",
	}, "")
	if w.Code != http.StatusConflict || errCode(t, testutil.Decode(t, w)) != "conflict" {
		t.Fatalf("duplicate: %d %s", w.Code, w.Body.String())
	}

	// validation
	w = testutil.DoJSON(t, r, "POST", "/api/v1/auth/register", map[string]any{
		"email": "nu-e-email", "password": "123", "name": "X",
	}, "")
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("validation: %d", w.Code)
	}
	fields := testutil.Decode(t, w)["error"].(map[string]any)["fields"].(map[string]any)
	for _, f := range []string{"email", "password", "name"} {
		if _, ok := fields[f]; !ok {
			t.Errorf("missing field error %q in %v", f, fields)
		}
	}

	// login wrong password -> 401
	w = testutil.DoJSON(t, r, "POST", "/api/v1/auth/login", map[string]any{"email": "ioana@example.com", "password": "wrongpass"}, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("bad login: %d", w.Code)
	}
	// login ok (case-insensitive email)
	w = testutil.DoJSON(t, r, "POST", "/api/v1/auth/login", map[string]any{"email": "IOANA@example.com", "password": "secret123"}, "")
	if w.Code != http.StatusOK {
		t.Fatalf("login: %d %s", w.Code, w.Body.String())
	}
	token := testutil.Decode(t, w)["access_token"].(string)

	// me
	w = testutil.DoJSON(t, r, "GET", "/api/v1/auth/me", nil, token)
	if w.Code != http.StatusOK {
		t.Fatalf("me: %d %s", w.Code, w.Body.String())
	}
	me := testutil.Decode(t, w)
	if me["email"] != "ioana@example.com" || me["phone"] != "0740111222" || me["stats"] == nil || me["last_login_at"] == nil {
		t.Fatalf("me = %v", me)
	}
	// unauthenticated
	if w := testutil.DoJSON(t, r, "GET", "/api/v1/auth/me", nil, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("anon me: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "GET", "/api/v1/auth/me", nil, "garbage"); w.Code != http.StatusUnauthorized {
		t.Fatalf("bad token me: %d", w.Code)
	}

	// patch me
	w = testutil.DoJSON(t, r, "PATCH", "/api/v1/auth/me", map[string]any{"name": "Ioana P.", "city": "Cluj-Napoca", "lat": 46.77, "lng": 23.62, "bio": "Salut"}, token)
	if w.Code != http.StatusOK {
		t.Fatalf("patch me: %d %s", w.Code, w.Body.String())
	}
	me = testutil.Decode(t, w)
	if me["name"] != "Ioana P." || me["city"] != "Cluj-Napoca" || me["lat"].(float64) != 46.77 {
		t.Fatalf("patched = %v", me)
	}
	if w := testutil.DoJSON(t, r, "PATCH", "/api/v1/auth/me", map[string]any{"name": "I"}, token); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("patch invalid name: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "PATCH", "/api/v1/auth/me", map[string]any{"lat": 123.0}, token); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("patch invalid lat: %d", w.Code)
	}
	var u models.User
	deps.DB.Where("email = ?", "ioana@example.com").First(&u)
	if u.Name != "Ioana P." || u.Bio != "Salut" {
		t.Fatalf("db not updated: %+v", u)
	}
}

func TestRefreshAndLogout(t *testing.T) {
	r, _ := testutil.NewTestServer(t)
	w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/register", map[string]any{"email": "radu@example.com", "password": "secret123", "name": "Radu"}, "")
	b := testutil.Decode(t, w)
	refresh := b["refresh_token"].(string)
	access := b["access_token"].(string)

	w = testutil.DoJSON(t, r, "POST", "/api/v1/auth/refresh", map[string]any{"refresh_token": refresh}, "")
	if w.Code != http.StatusOK {
		t.Fatalf("refresh: %d %s", w.Code, w.Body.String())
	}
	b2 := testutil.Decode(t, w)
	newRefresh := b2["refresh_token"].(string)
	if newRefresh == refresh || b2["access_token"] == "" {
		t.Fatal("refresh token must rotate")
	}
	// old refresh token is revoked
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/refresh", map[string]any{"refresh_token": refresh}, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("reuse old refresh: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/refresh", map[string]any{}, ""); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("missing refresh: %d", w.Code)
	}
	// logout revokes
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/logout", map[string]any{"refresh_token": newRefresh}, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("logout without auth: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/logout", map[string]any{"refresh_token": newRefresh}, access); w.Code != http.StatusOK {
		t.Fatalf("logout: %d %s", w.Code, w.Body.String())
	}
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/refresh", map[string]any{"refresh_token": newRefresh}, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("refresh after logout: %d", w.Code)
	}
}

func TestChangePassword(t *testing.T) {
	r, _ := testutil.NewTestServer(t)
	token, _ := testutil.RegisterAndLogin(t, r, "andrei@example.com")
	w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/change-password", map[string]any{"current_password": "wrong-one", "new_password": "NouaParola1"}, token)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("wrong current: %d", w.Code)
	}
	w = testutil.DoJSON(t, r, "POST", "/api/v1/auth/change-password", map[string]any{"current_password": testutil.TestPassword, "new_password": "short"}, token)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("short new: %d", w.Code)
	}
	w = testutil.DoJSON(t, r, "POST", "/api/v1/auth/change-password", map[string]any{"current_password": testutil.TestPassword, "new_password": "NouaParola1"}, token)
	if w.Code != http.StatusOK {
		t.Fatalf("change: %d %s", w.Code, w.Body.String())
	}
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/login", map[string]any{"email": "andrei@example.com", "password": testutil.TestPassword}, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("old password still works: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/login", map[string]any{"email": "andrei@example.com", "password": "NouaParola1"}, ""); w.Code != http.StatusOK {
		t.Fatalf("new password: %d", w.Code)
	}
}

func TestForgotResetPassword(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	testutil.RegisterAndLogin(t, r, "ana@example.com")
	// unknown email still 200
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/forgot-password", map[string]any{"email": "nobody@example.com"}, ""); w.Code != http.StatusOK {
		t.Fatalf("forgot unknown: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/forgot-password", map[string]any{"email": "ana@example.com"}, ""); w.Code != http.StatusOK {
		t.Fatalf("forgot: %d", w.Code)
	}
	var count int64
	deps.DB.Model(&models.PasswordReset{}).Count(&count)
	if count != 1 {
		t.Fatalf("expected 1 reset row, got %d", count)
	}
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/reset-password", map[string]any{"token": "invalid", "new_password": "NouaParola1"}, ""); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid reset token: %d", w.Code)
	}
	// full flow with a known token
	var u models.User
	deps.DB.Where("email = ?", "ana@example.com").First(&u)
	deps.DB.Create(&models.PasswordReset{UserID: u.ID, TokenHash: coreauth.HashToken("known-token"), ExpiresAt: time.Now().Add(time.Hour)})
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/reset-password", map[string]any{"token": "known-token", "new_password": "NouaParola1"}, ""); w.Code != http.StatusOK {
		t.Fatalf("reset: %d %s", w.Code, w.Body.String())
	}
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/reset-password", map[string]any{"token": "known-token", "new_password": "AltaParola1"}, ""); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("token reuse: %d", w.Code)
	}
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/login", map[string]any{"email": "ana@example.com", "password": "NouaParola1"}, ""); w.Code != http.StatusOK {
		t.Fatalf("login after reset: %d", w.Code)
	}
}

func TestBannedUser(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/register", map[string]any{"email": "mihai@example.com", "password": "secret123", "name": "Mihai"}, "")
	b := testutil.Decode(t, w)
	token := b["access_token"].(string)
	refresh := b["refresh_token"].(string)
	deps.DB.Model(&models.User{}).Where("email = ?", "mihai@example.com").Update("status", models.UserStatusBanned)

	if w := testutil.DoJSON(t, r, "GET", "/api/v1/auth/me", nil, token); w.Code != http.StatusForbidden {
		t.Fatalf("banned me: %d", w.Code)
	}
	w = testutil.DoJSON(t, r, "POST", "/api/v1/auth/login", map[string]any{"email": "mihai@example.com", "password": "secret123"}, "")
	if w.Code != http.StatusForbidden || errCode(t, testutil.Decode(t, w)) != "forbidden" {
		t.Fatalf("banned login: %d %s", w.Code, w.Body.String())
	}
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/refresh", map[string]any{"refresh_token": refresh}, ""); w.Code != http.StatusForbidden {
		t.Fatalf("banned refresh: %d", w.Code)
	}
}

func TestAuthRateLimit(t *testing.T) {
	r, _ := testutil.NewTestServerWith(t, func(d *app.Deps) { d.Cfg.AuthRateLimit = 10 })
	var last int
	for i := 0; i < 11; i++ {
		w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/login", map[string]any{"email": "x@example.com", "password": "whatever1"}, "")
		last = w.Code
		if i < 10 && w.Code != http.StatusUnauthorized {
			t.Fatalf("request %d: %d", i, w.Code)
		}
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("11th request: %d", last)
	}
}

func TestAvatarUpload(t *testing.T) {
	r, _ := testutil.NewTestServer(t)
	token, _ := testutil.RegisterAndLogin(t, r, "elena@example.com")

	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(1, 1, color.RGBA{11, 122, 85, 255})
	var pngBuf bytes.Buffer
	_ = png.Encode(&pngBuf, img)

	upload := func(content []byte) *httptest.ResponseRecorder {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		fw, _ := mw.CreateFormFile("file", "a.png")
		_, _ = fw.Write(content)
		_ = mw.Close()
		req := httptest.NewRequest("POST", "/api/v1/auth/me/avatar", &body)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	w := upload(pngBuf.Bytes())
	if w.Code != http.StatusOK {
		t.Fatalf("avatar: %d %s", w.Code, w.Body.String())
	}
	url := testutil.Decode(t, w)["avatar_url"].(string)
	if !strings.HasPrefix(url, testutil.TestBaseURL+"/uploads/avatars/") || !strings.HasSuffix(url, ".png") {
		t.Fatalf("avatar url = %s", url)
	}
	// served statically
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, httptest.NewRequest("GET", strings.TrimPrefix(url, testutil.TestBaseURL), nil))
	if w2.Code != http.StatusOK {
		t.Fatalf("static avatar: %d", w2.Code)
	}
	if w := upload([]byte("not an image at all")); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bad type: %d", w.Code)
	}
}
