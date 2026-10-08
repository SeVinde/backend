// Package serialize converts models into the JSON objects of docs/SPEC.md §3.
// Functions are pure (except UserStats, which queries the DB) and expect the
// needed relations to be preloaded (documented on each function).
//
// URLs: image/avatar URLs are stored relative ("/uploads/...") and made
// absolute with the base URL configured by SetBaseURL (server.New calls it
// with PUBLIC_BASE_URL).
package serialize

import (
	"math"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"sevinde/internal/config"
)

var (
	baseMu  sync.RWMutex
	baseURL = "http://localhost:8080"
)

// SetBaseURL sets the public base URL used by AbsURL.
func SetBaseURL(u string) {
	baseMu.Lock()
	defer baseMu.Unlock()
	baseURL = strings.TrimRight(u, "/")
}

// BaseURL returns the configured public base URL.
func BaseURL() string {
	baseMu.RLock()
	defer baseMu.RUnlock()
	return baseURL
}

// ImageURL returns the absolute URL of a stored path using cfg.PublicBaseURL.
func ImageURL(cfg *config.Config, path string) string {
	return absWith(strings.TrimRight(cfg.PublicBaseURL, "/"), path)
}

// AbsURL returns the absolute URL of path using the configured base URL.
// Empty paths stay empty; absolute URLs (http/https/data) are returned as is.
func AbsURL(path string) string { return absWith(BaseURL(), path) }

func absWith(base, path string) string {
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") || strings.HasPrefix(path, "data:") {
		return path
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return base + path
}

// PriceLabel formats an amount: 1200 RON -> "1 200 lei", 85 -> "85 lei",
// EUR -> "1 200 €", other currencies -> "1 200 USD". Non-integer amounts
// get two decimals with a comma ("85,50 lei").
func PriceLabel(amount float64, currency string) string {
	n := FormatNumber(amount)
	switch strings.ToUpper(currency) {
	case "", "RON", "LEI":
		return n + " lei"
	case "EUR":
		return n + " €"
	default:
		return n + " " + strings.ToUpper(currency)
	}
}

// FormatNumber formats a number with a space as thousands separator and a
// comma for decimals (only when not an integer).
func FormatNumber(amount float64) string {
	neg := amount < 0
	if neg {
		amount = -amount
	}
	cents := int64(math.Round(amount * 100))
	whole, frac := cents/100, cents%100
	s := strconv.FormatInt(whole, 10)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	out := b.String()
	if frac != 0 {
		out += "," + strconv.FormatInt(100+frac, 10)[1:]
	}
	if neg {
		out = "-" + out
	}
	return out
}

// Time formats t as ISO-8601 UTC (RFC 3339).
func Time(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// TimePtr formats an optional time (nil -> nil).
func TimePtr(t *time.Time) any {
	if t == nil {
		return nil
	}
	return Time(*t)
}

// Truncate shortens s to max runes, adding "…" when cut.
func Truncate(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return strings.TrimRight(string(r[:max]), " ") + "…"
}
