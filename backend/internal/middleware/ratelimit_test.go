package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRateLimitMiddleware_BlocksAfterLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.POST("/limited", RateLimitMiddleware(3, time.Minute), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	for i := 1; i <= 3; i++ {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/limited", nil)
		req.RemoteAddr = "203.0.113.10:1234"
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("request %d: expected 200, got %d", i, w.Code)
		}
	}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/limited", nil)
	req.RemoteAddr = "203.0.113.10:1234"
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Errorf("request beyond limit: expected 429, got %d", w.Code)
	}
}

func TestRateLimitMiddleware_PerIPIsolation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.POST("/limited", RateLimitMiddleware(1, time.Minute), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	do := func(ip string) int {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/limited", nil)
		req.RemoteAddr = ip + ":1234"
		r.ServeHTTP(w, req)
		return w.Code
	}

	if code := do("203.0.113.1"); code != http.StatusOK {
		t.Fatalf("first IP first request: expected 200, got %d", code)
	}
	if code := do("203.0.113.1"); code != http.StatusTooManyRequests {
		t.Fatalf("first IP second request: expected 429, got %d", code)
	}
	if code := do("203.0.113.2"); code != http.StatusOK {
		t.Fatalf("second IP first request: expected 200, got %d", code)
	}
}
