// Package ratelimit is a simple in-memory sliding-window rate limiter.
package ratelimit

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"sevinde/internal/auth"
	"sevinde/internal/httpx"
)

// Limiter allows at most Limit events per Window for each key.
type Limiter struct {
	Limit  int
	Window time.Duration

	mu      sync.Mutex
	hits    map[string][]time.Time
	lastGC  time.Time
	nowFunc func() time.Time
}

// New creates a limiter of limit events per window.
func New(limit int, window time.Duration) *Limiter {
	return &Limiter{Limit: limit, Window: window, hits: map[string][]time.Time{}, nowFunc: time.Now}
}

// Allow records an event for key and reports whether it is within the limit.
// The second value is the time to wait before retrying when not allowed.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	if l.Limit <= 0 {
		return true, 0
	}
	now := l.nowFunc()
	cutoff := now.Add(-l.Window)
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.lastGC) > l.Window {
		l.gc(cutoff)
		l.lastGC = now
	}
	ts := prune(l.hits[key], cutoff)
	if len(ts) >= l.Limit {
		l.hits[key] = ts
		return false, ts[0].Sub(cutoff)
	}
	l.hits[key] = append(ts, now)
	return true, 0
}

func prune(ts []time.Time, cutoff time.Time) []time.Time {
	i := 0
	for i < len(ts) && !ts[i].After(cutoff) {
		i++
	}
	return ts[i:]
}

func (l *Limiter) gc(cutoff time.Time) {
	for k, ts := range l.hits {
		if ts = prune(ts, cutoff); len(ts) == 0 {
			delete(l.hits, k)
		} else {
			l.hits[k] = ts
		}
	}
}

// KeyFunc derives the rate-limit key from a request ("" = do not limit).
type KeyFunc func(c *gin.Context) string

// ByIP keys by client IP.
func ByIP(c *gin.Context) string { return "ip:" + c.ClientIP() }

// Middleware returns a Gin middleware answering 429 rate_limited when the
// limit is exceeded.
func Middleware(l *Limiter, key KeyFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		k := key(c)
		if k == "" {
			c.Next()
			return
		}
		ok, wait := l.Allow(k)
		if !ok {
			c.Header("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
			httpx.Error(c, http.StatusTooManyRequests, httpx.CodeRateLimited, "Prea multe cereri. Încearcă din nou mai târziu.")
			return
		}
		c.Next()
	}
}

// ByUser keys by authenticated user id (falls back to IP). Use after
// auth.RequireAuth.
func ByUser(c *gin.Context) string {
	if id := auth.UserID(c); id != 0 {
		return "user:" + strconv.FormatUint(uint64(id), 10)
	}
	return ByIP(c)
}
