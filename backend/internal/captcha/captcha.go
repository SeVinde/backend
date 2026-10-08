// Package captcha verifies Google reCAPTCHA tokens (siteverify).
package captcha

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// SiteVerifyURL is Google's verification endpoint.
const SiteVerifyURL = "https://www.google.com/recaptcha/api/siteverify"

// Google's public test keys (always pass).
const (
	TestSiteKey   = "6LeIxAcTAAAAAJcZVRqyHh71UMIEGNQ_MXjiZKhI"
	TestSecretKey = "6LeIxAcTAAAAAGG-vFI1TnRWxMZNFuojJ4WifJWe"
)

// Verifier checks a captcha token. Implementations must be safe for concurrent use.
type Verifier interface {
	Verify(ctx context.Context, token, remoteIP string) (bool, error)
}

// Google verifies tokens against reCAPTCHA siteverify.
type Google struct {
	Secret  string
	Enabled bool
	URL     string // defaults to SiteVerifyURL
	Client  *http.Client
}

// NewGoogle creates a Google verifier.
func NewGoogle(secret string, enabled bool) *Google {
	return &Google{Secret: secret, Enabled: enabled, URL: SiteVerifyURL, Client: &http.Client{Timeout: 10 * time.Second}}
}

// Verify returns true when captcha is disabled or the secret is empty;
// otherwise it asks Google. An empty token is always rejected when enabled.
func (g *Google) Verify(ctx context.Context, token, remoteIP string) (bool, error) {
	if !g.Enabled || g.Secret == "" {
		return true, nil
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return false, nil
	}
	form := url.Values{"secret": {g.Secret}, "response": {token}}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	endpoint := g.URL
	if endpoint == "" {
		endpoint = SiteVerifyURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := g.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return false, fmt.Errorf("captcha: siteverify: %w", err)
	}
	defer resp.Body.Close()
	var out struct {
		Success    bool     `json:"success"`
		ErrorCodes []string `json:"error-codes"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return false, fmt.Errorf("captcha: decode: %w", err)
	}
	return out.Success, nil
}

// Static is a fake verifier that always returns Result (for tests).
type Static struct{ Result bool }

// Verify implements Verifier.
func (s Static) Verify(context.Context, string, string) (bool, error) { return s.Result, nil }
