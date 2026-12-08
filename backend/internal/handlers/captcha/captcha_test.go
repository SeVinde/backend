package captcha_test

import (
	"net/http"
	"strings"
	"testing"

	"sevinde/internal/app"
	"sevinde/internal/captcha"
	"sevinde/internal/testutil"
)

func TestCaptchaConfig(t *testing.T) {
	r, _ := testutil.NewTestServer(t)
	w := testutil.DoJSON(t, r, "GET", "/api/v1/captcha/config", nil, "")
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	m := testutil.Decode(t, w)
	if m["enabled"] != true || m["site_key"] != captcha.TestSiteKey {
		t.Fatalf("config = %v", m)
	}

	r2, _ := testutil.NewTestServerWith(t, func(d *app.Deps) { d.Cfg.CaptchaEnabled = false })
	m = testutil.Decode(t, testutil.DoJSON(t, r2, "GET", "/api/v1/captcha/config", nil, ""))
	if m["enabled"] != false {
		t.Fatalf("disabled config = %v", m)
	}
}

func TestCaptchaPage(t *testing.T) {
	r, _ := testutil.NewTestServer(t)
	w := testutil.DoJSON(t, r, "GET", "/api/v1/captcha", nil, "")
	if w.Code != http.StatusOK || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("status %d %s", w.Code, w.Header().Get("Content-Type"))
	}
	body := w.Body.String()
	for _, want := range []string{"Confirmă că nu ești robot", captcha.TestSiteKey, "window.Captcha.postMessage", `id="token"`, "#0B7A55", "render=explicit", "Bazat pe SeVinde", `href="https://github.com/SeVinde"`} {
		if !strings.Contains(body, want) {
			t.Errorf("page missing %q", want)
		}
	}
}
