package server_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sevinde/internal/app"
	"sevinde/internal/testutil"
)

func TestHealthzAndNotFound(t *testing.T) {
	r, _ := testutil.NewTestServer(t)
	w := testutil.DoJSON(t, r, "GET", "/healthz", nil, "")
	m := testutil.Decode(t, w)
	if w.Code != 200 || m["status"] != "ok" || m["db"] != "ok" {
		t.Fatalf("healthz = %d %v", w.Code, m)
	}
	w = testutil.DoJSON(t, r, "GET", "/api/v1/nope", nil, "")
	if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "not_found") {
		t.Fatalf("404 = %d %s", w.Code, w.Body.String())
	}
}

func TestCORS(t *testing.T) {
	r, _ := testutil.NewTestServer(t)
	req := httptest.NewRequest("OPTIONS", "/api/v1/cities", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "GET")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Fatalf("missing CORS header: %d %v", w.Code, w.Header())
	}
}

func TestAdminSPA(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>admin</html>"), 0o644)
	_ = os.MkdirAll(filepath.Join(dir, "assets"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte("console.log(1)"), 0o644)
	r, _ := testutil.NewTestServerWith(t, func(d *app.Deps) { d.Cfg.AdminDir = dir })

	get := func(p string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		return w
	}
	if w := get("/admin/assets/app.js"); w.Code != 200 || w.Body.String() != "console.log(1)" {
		t.Fatalf("asset: %d %s", w.Code, w.Body.String())
	}
	if w := get("/admin/users/12"); w.Code != 200 || !strings.Contains(w.Body.String(), "admin") {
		t.Fatalf("fallback: %d %s", w.Code, w.Body.String())
	}
	if w := get("/admin/assets/missing-abc123.js"); w.Code != 404 {
		t.Fatalf("missing asset should be 404, got %d", w.Code)
	}
	if w := get("/admin/listings?view=3"); w.Code != 200 || w.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("spa route: %d %q", w.Code, w.Header().Get("Cache-Control"))
	}
	if w := get("/admin"); w.Code != 301 || w.Header().Get("Location") != "/admin/" {
		t.Fatalf("/admin redirect: %d %q", w.Code, w.Header().Get("Location"))
	}
	if w := get("/admin/../../etc/passwd"); strings.Contains(w.Body.String(), "root:") {
		t.Fatalf("traversal served a system file: %d", w.Code)
	}
}
