package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// rateLimitWindow is a fixed-window counter per client key.
type rateLimitWindow struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string]*rateLimitEntry
}

type rateLimitEntry struct {
	count     int
	windowEnd time.Time
}

func newRateLimitWindow(limit int, window time.Duration) *rateLimitWindow {
	return &rateLimitWindow{
		limit:  limit,
		window: window,
		hits:   make(map[string]*rateLimitEntry),
	}
}

func (w *rateLimitWindow) allow(key string) bool {
	now := time.Now()

	w.mu.Lock()
	defer w.mu.Unlock()

	entry, ok := w.hits[key]
	if !ok || now.After(entry.windowEnd) {
		w.hits[key] = &rateLimitEntry{count: 1, windowEnd: now.Add(w.window)}
		return true
	}

	if entry.count >= w.limit {
		return false
	}

	entry.count++
	return true
}

// RateLimitMiddleware limits requests per client IP using a fixed window.
// When the limit is exceeded it answers 429 with the standard error body.
func RateLimitMiddleware(limit int, window time.Duration) gin.HandlerFunc {
	w := newRateLimitWindow(limit, window)

	return func(c *gin.Context) {
		if !w.allow(c.ClientIP()) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"error":   "Too many requests. Please try again later.",
			})
			return
		}
		c.Next()
	}
}
