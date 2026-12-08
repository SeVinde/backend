package source_test

import (
	"testing"

	"sevinde/internal/handlers/source"
	"sevinde/internal/testutil"
)

func TestSource(t *testing.T) {
	r, _ := testutil.NewTestServer(t)
	w := testutil.DoJSON(t, r, "GET", "/api/v1/source", nil, "")
	if w.Code != 200 {
		t.Fatalf("source = %d %s", w.Code, w.Body.String())
	}
	m := testutil.Decode(t, w)
	if m["license"] != "AGPL-3.0-only" ||
		m["attribution"] != "Based on SeVinde — https://sevinde.app" ||
		m["attribution_ro"] != "Bazat pe SeVinde — https://sevinde.app" {
		t.Fatalf("source body: %v", m)
	}
	if m["project_url"] != "https://sevinde.app" {
		t.Fatalf("project_url: %v", m["project_url"])
	}
	src, _ := m["source"].(map[string]any)
	if src["backend"] != "https://github.com/SeVinde/backend" ||
		src["admin"] != "https://github.com/SeVinde/admin" ||
		src["mobile"] != "https://github.com/SeVinde/mobile" {
		t.Fatalf("source links: %v", src)
	}
	if got := w.Header().Get(source.HeaderName); got != source.BackendRepo {
		t.Fatalf("%s = %q", source.HeaderName, got)
	}
}

func TestSourceHeaderOnAPIResponses(t *testing.T) {
	r, _ := testutil.NewTestServer(t)
	for _, p := range []string{"/api/v1/cities", "/api/v1/captcha", "/api/v1/pages/missing"} {
		w := testutil.DoJSON(t, r, "GET", p, nil, "")
		if got := w.Header().Get("X-Source-Code"); got != "https://github.com/SeVinde/backend" {
			t.Fatalf("%s: X-Source-Code = %q (status %d)", p, got, w.Code)
		}
	}
}
