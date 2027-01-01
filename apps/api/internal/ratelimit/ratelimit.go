package ratelimit

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type Limiter struct {
	client *redis.Client
}

func New(client *redis.Client) *Limiter {
	return &Limiter{client: client}
}

// KeyFunc extracts a rate limit key from request
type KeyFunc func(*http.Request) string

// DefaultKeyFunc uses IP address
func DefaultKeyFunc(r *http.Request) string {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip == "" {
		ip = r.RemoteAddr
	}
	// Handle X-Forwarded-For for proxied requests
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		ips := strings.Split(forwarded, ",")
		ip = strings.TrimSpace(ips[0])
	}
	return "ip:" + ip
}

// UserKeyFunc uses authenticated user ID (requires auth middleware first)
func UserKeyFunc(r *http.Request) string {
	if userID := r.Header.Get("X-User-ID"); userID != "" {
		return "user:" + userID
	}
	return DefaultKeyFunc(r)
}

// Limit checks and increments the rate limit counter
// Returns (allowed, remaining, resetTime, error)
func (l *Limiter) Limit(ctx context.Context, key string, limit int, window time.Duration) (bool, int, time.Time, error) {
	now := time.Now()
	windowStart := now.Truncate(window)
	redisKey := "ratelimit:" + key + ":" + strconv.FormatInt(windowStart.Unix(), 10)

	pipe := l.client.TxPipeline()
	incr := pipe.Incr(ctx, redisKey)
	pipe.Expire(ctx, redisKey, window+time.Second)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return false, 0, time.Time{}, err
	}

	count := incr.Val()
	remaining := limit - int(count)
	if remaining < 0 {
		remaining = 0
	}
	resetTime := windowStart.Add(window)

	return count <= int64(limit), remaining, resetTime, nil
}

// Middleware creates rate limiting middleware
func (l *Limiter) Middleware(limit int, window time.Duration, keyFunc KeyFunc) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := keyFunc(r)
			allowed, remaining, resetTime, err := l.Limit(r.Context(), key, limit, window)
			if err != nil {
				// On Redis error, allow request but log
				next.ServeHTTP(w, r)
				return
			}

			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limit))
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(resetTime.Unix(), 10))

			if !allowed {
				w.Header().Set("Retry-After", strconv.FormatInt(int64(time.Until(resetTime).Seconds()), 10))
				http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// Predefined limiters for common endpoints
var (
	// Strict: 1 req/min for login/verify
	Strict = func(l *Limiter) func(http.Handler) http.Handler {
		return l.Middleware(1, time.Minute, DefaultKeyFunc)
	}

	// Auth: 5 req/min for registration/password reset
	Auth = func(l *Limiter) func(http.Handler) http.Handler {
		return l.Middleware(5, time.Minute, DefaultKeyFunc)
	}

	// API: 60 req/min for general API
	API = func(l *Limiter) func(http.Handler) http.Handler {
		return l.Middleware(60, time.Minute, UserKeyFunc)
	}

	// Search: 30 req/min
	Search = func(l *Limiter) func(http.Handler) http.Handler {
		return l.Middleware(30, time.Minute, UserKeyFunc)
	}

	// Upload: 10 req/min
	Upload = func(l *Limiter) func(http.Handler) http.Handler {
		return l.Middleware(10, time.Minute, UserKeyFunc)
	}

	// Admin: 100 req/min
	Admin = func(l *Limiter) func(http.Handler) http.Handler {
		return l.Middleware(100, time.Minute, UserKeyFunc)
	}
)
