package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"frame3/internal/config"
)

type limiterBucket struct {
	ResetAt time.Time
	Counts  map[string]int
}

type RateLimiter struct {
	mu     sync.Mutex
	store  map[string]*limiterBucket
	limits config.Config
}

func NewRateLimiter(cfg config.Config) *RateLimiter {
	return &RateLimiter{
		store:  make(map[string]*limiterBucket),
		limits: cfg,
	}
}

func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}

		class, threshold, limited := rl.classify(r)
		if !limited {
			next.ServeHTTP(w, r)
			return
		}

		if !rl.allow(clientIP(r), class, threshold) {
			http.Error(w, "Слишком много запросов", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (rl *RateLimiter) classify(r *http.Request) (class string, threshold int, limited bool) {
	isItemsRead := r.Method == http.MethodGet &&
		(r.URL.Path == "/api/items" || strings.HasPrefix(r.URL.Path, "/api/items/by-id/"))
	isItemsWrite := r.Method == http.MethodPost && r.URL.Path == "/api/items"
	isGeneralRead := r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/")

	switch {
	case isItemsWrite:
		return "items_write", rl.limits.EffectiveItemsWriteLimit(), true
	case isItemsRead:
		return "items_read", rl.limits.EffectiveItemsReadLimit(), true
	case isGeneralRead:
		return "read", rl.limits.App.RateLimits.ReadPerMinute, true
	default:
		return "", 0, false
	}
}

func (rl *RateLimiter) allow(ip string, class string, threshold int) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	bucket := rl.store[ip]
	if bucket == nil || now.After(bucket.ResetAt) {
		bucket = &limiterBucket{
			ResetAt: now.Add(time.Minute),
			Counts:  map[string]int{},
		}
		rl.store[ip] = bucket
	}

	bucket.Counts[class]++
	return bucket.Counts[class] <= threshold
}

func clientIP(r *http.Request) string {
	forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
	if forwarded != "" {
		chunks := strings.Split(forwarded, ",")
		return strings.TrimSpace(chunks[0])
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
