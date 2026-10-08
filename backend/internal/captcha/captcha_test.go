package captcha

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGoogleDisabled(t *testing.T) {
	ok, err := NewGoogle("", true).Verify(context.Background(), "", "")
	if !ok || err != nil {
		t.Fatalf("empty secret must pass: %v %v", ok, err)
	}
	ok, _ = NewGoogle("secret", false).Verify(context.Background(), "", "")
	if !ok {
		t.Fatal("disabled must pass")
	}
}

func TestGoogleSiteVerify(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("response") == "good" && r.Form.Get("secret") == "s" {
			_, _ = w.Write([]byte(`{"success":true}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":false,"error-codes":["invalid-input-response"]}`))
	}))
	defer srv.Close()
	g := NewGoogle("s", true)
	g.URL = srv.URL
	if ok, err := g.Verify(context.Background(), "good", "1.2.3.4"); !ok || err != nil {
		t.Fatalf("expected success, got %v %v", ok, err)
	}
	if ok, _ := g.Verify(context.Background(), "bad", ""); ok {
		t.Fatal("expected failure")
	}
	if ok, _ := g.Verify(context.Background(), "", ""); ok {
		t.Fatal("empty token must fail")
	}
}
