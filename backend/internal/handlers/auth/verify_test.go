package auth_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"sevinde/internal/app"
	"sevinde/internal/mailer"
	"sevinde/internal/models"
	"sevinde/internal/testutil"
)

var codeRe = regexp.MustCompile(`\b(\d{6})\b`)

func mailServer(t *testing.T) (*gin.Engine, app.Deps, *mailer.Recorder) {
	rec := &mailer.Recorder{}
	r, deps := testutil.NewTestServerWith(t, func(d *app.Deps) { d.Mailer = rec })
	return r, deps, rec
}

func lastCode(t *testing.T, rec *mailer.Recorder, to string) string {
	t.Helper()
	m, ok := rec.Last(to)
	if !ok {
		t.Fatalf("no e-mail sent to %s", to)
	}
	c := codeRe.FindString(m.Body)
	if c == "" {
		t.Fatalf("no code in %q", m.Body)
	}
	return c
}

func wrongCode(code string) string {
	if code == "000000" {
		return "111111"
	}
	return "000000"
}

func TestRegisterSendsVerificationCode(t *testing.T) {
	r, deps, rec := mailServer(t)
	token, user := testutil.RegisterAndLogin(t, r, "ioana@example.com")
	if user.EmailVerified {
		t.Fatal("new user must not be verified")
	}
	code := lastCode(t, rec, "ioana@example.com")
	var ev models.EmailVerification
	if err := deps.DB.Where("user_id = ?", user.ID).First(&ev).Error; err != nil {
		t.Fatal(err)
	}
	if ev.CodeHash == code || strings.Contains(ev.CodeHash, code) || time.Until(ev.ExpiresAt) < 14*time.Minute {
		t.Fatalf("verification row = %+v", ev)
	}

	// anonymous → 401
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/verify-email", map[string]any{"code": code}, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("anon: %d", w.Code)
	}
	// wrong code → 422 fields.code
	w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/verify-email", map[string]any{"code": wrongCode(code)}, token)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("wrong code: %d %s", w.Code, w.Body.String())
	}
	if f := testutil.Decode(t, w)["error"].(map[string]any)["fields"].(map[string]any); f["code"] != "Cod invalid sau expirat" {
		t.Fatalf("fields = %v", f)
	}
	// right code → 200
	w = testutil.DoJSON(t, r, "POST", "/api/v1/auth/verify-email", map[string]any{"code": code}, token)
	if w.Code != http.StatusOK {
		t.Fatalf("verify: %d %s", w.Code, w.Body.String())
	}
	body := testutil.Decode(t, w)
	if body["email_verified"] != true || body["user"].(map[string]any)["email_verified"] != true {
		t.Fatalf("verify body = %v", body)
	}
	me := testutil.Decode(t, testutil.DoJSON(t, r, "GET", "/api/v1/auth/me", nil, token))
	if me["email_verified"] != true {
		t.Fatalf("me = %v", me)
	}
	var n int64
	deps.DB.Model(&models.EmailVerification{}).Count(&n)
	if n != 0 {
		t.Fatal("verification row must be deleted")
	}
	// already verified: verify → 200, resend → 200 without e-mail
	sent := len(rec.Sent)
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/resend-verification", nil, token); w.Code != http.StatusOK {
		t.Fatalf("resend verified: %d", w.Code)
	}
	if len(rec.Sent) != sent {
		t.Fatal("no e-mail expected for a verified user")
	}
}

func TestVerifyMaxAttemptsAndExpiry(t *testing.T) {
	r, deps, rec := mailServer(t)
	token, user := testutil.RegisterAndLogin(t, r, "radu@example.com")
	code := lastCode(t, rec, "radu@example.com")
	for i := 0; i < 5; i++ {
		if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/verify-email", map[string]any{"code": wrongCode(code)}, token); w.Code != http.StatusUnprocessableEntity {
			t.Fatalf("attempt %d: %d", i, w.Code)
		}
	}
	// 6th attempt with the right code is rejected (max 5 attempts)
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/verify-email", map[string]any{"code": code}, token); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("after max attempts: %d %s", w.Code, w.Body.String())
	}

	// resend is rate limited (code was sent < 1 min ago)
	w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/resend-verification", nil, token)
	if w.Code != http.StatusTooManyRequests || errCode(t, testutil.Decode(t, w)) != "rate_limited" || w.Header().Get("Retry-After") == "" {
		t.Fatalf("resend: %d %s", w.Code, w.Body.String())
	}
	// one minute later a new code is sent, attempts reset
	deps.DB.Model(&models.EmailVerification{}).Where("user_id = ?", user.ID).Update("sent_at", time.Now().UTC().Add(-2*time.Minute))
	w = testutil.DoJSON(t, r, "POST", "/api/v1/auth/resend-verification", nil, token)
	if w.Code != http.StatusOK || testutil.Decode(t, w)["ok"] != true {
		t.Fatalf("resend: %d %s", w.Code, w.Body.String())
	}
	code2 := lastCode(t, rec, "radu@example.com")
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/resend-verification", nil, token); w.Code != http.StatusTooManyRequests {
		t.Fatalf("second resend: %d", w.Code)
	}

	// expired code → 422
	deps.DB.Model(&models.EmailVerification{}).Where("user_id = ?", user.ID).Update("expires_at", time.Now().UTC().Add(-time.Minute))
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/verify-email", map[string]any{"code": code2}, token); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expired: %d", w.Code)
	}
	deps.DB.Model(&models.EmailVerification{}).Where("user_id = ?", user.ID).Update("expires_at", time.Now().UTC().Add(time.Minute))
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/verify-email", map[string]any{"code": " " + code2 + " "}, token); w.Code != http.StatusOK {
		t.Fatalf("verify code2: %d %s", w.Code, w.Body.String())
	}
}

func TestForgotPasswordSendsEmail(t *testing.T) {
	r, _, rec := mailServer(t)
	testutil.RegisterAndLogin(t, r, "ana@example.com")
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/forgot-password", map[string]any{"email": "ANA@example.com"}, ""); w.Code != http.StatusOK {
		t.Fatalf("forgot: %d", w.Code)
	}
	m, ok := rec.Last("ana@example.com")
	if !ok || m.Subject != "Resetarea parolei SeVinde" {
		t.Fatalf("mail = %+v", m)
	}
	lines := strings.Split(m.Body, "\n")
	token := ""
	for i, l := range lines {
		if strings.HasPrefix(l, "Codul de resetare este:") && i+1 < len(lines) {
			token = strings.TrimSpace(lines[i+1])
		}
	}
	if token == "" {
		t.Fatalf("no token in %q", m.Body)
	}
	w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/reset-password", map[string]any{"token": token, "new_password": "ParolaNoua1!"}, "")
	if w.Code != http.StatusOK {
		t.Fatalf("reset with e-mailed token: %d %s", w.Code, w.Body.String())
	}
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/login", map[string]any{"email": "ana@example.com", "password": "ParolaNoua1!"}, ""); w.Code != http.StatusOK {
		t.Fatalf("login new password: %d", w.Code)
	}
	// unknown e-mail: still 200, nothing sent
	sent := len(rec.Sent)
	testutil.DoJSON(t, r, "POST", "/api/v1/auth/forgot-password", map[string]any{"email": "nobody@example.com"}, "")
	if len(rec.Sent) != sent {
		t.Fatal("no e-mail expected for unknown address")
	}
}

func TestRegisterSurvivesMailFailure(t *testing.T) {
	rec := &mailer.Recorder{Err: http.ErrHandlerTimeout}
	r, _ := testutil.NewTestServerWith(t, func(d *app.Deps) { d.Mailer = rec })
	if w := testutil.DoJSON(t, r, "POST", "/api/v1/auth/register", map[string]any{
		"email": "elena@example.com", "password": "secret123", "name": "Elena"}, ""); w.Code != http.StatusCreated {
		t.Fatalf("register: %d %s", w.Code, w.Body.String())
	}
}
