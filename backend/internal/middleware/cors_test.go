package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func newCORSTestEngine(origins string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(CORSMiddleware(origins))
	engine.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })
	return engine
}

func performCORSRequest(engine *gin.Engine, origin string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func TestCORSMiddleware_AllowsExactOriginWithCredentials(t *testing.T) {
	engine := newCORSTestEngine("https://tarefas.codeiro.com.br")
	rec := performCORSRequest(engine, "https://tarefas.codeiro.com.br")

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://tarefas.codeiro.com.br" {
		t.Errorf("Access-Control-Allow-Origin = %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Errorf("Access-Control-Allow-Credentials = %q, want %q", got, "true")
	}
}

func TestCORSMiddleware_RejectsOriginNotInAllowlist(t *testing.T) {
	engine := newCORSTestEngine("https://tarefas.codeiro.com.br")
	rec := performCORSRequest(engine, "https://evil.example.com")

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("Access-Control-Allow-Origin = %q, want empty for a disallowed origin", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "" {
		t.Errorf("Access-Control-Allow-Credentials = %q, want empty for a disallowed origin", got)
	}
}

func TestCORSMiddleware_TrimsWhitespaceAroundAllowlistEntries(t *testing.T) {
	engine := newCORSTestEngine(" https://tarefas.codeiro.com.br , https://api-tarefas.codeiro.com.br ")
	rec := performCORSRequest(engine, "https://api-tarefas.codeiro.com.br")

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://api-tarefas.codeiro.com.br" {
		t.Errorf("Access-Control-Allow-Origin = %q", got)
	}
}

func TestCORSMiddleware_WildcardNeverSetsCredentialsHeader(t *testing.T) {
	engine := newCORSTestEngine("*")
	rec := performCORSRequest(engine, "https://anything.example.com")

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, "*")
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "" {
		t.Errorf("Access-Control-Allow-Credentials = %q, want empty when the match is a wildcard", got)
	}
}

func init() {
	gin.SetMode(gin.TestMode)
}

func setupRouter(origins string) *gin.Engine {
	r := gin.New()
	r.Use(CORSMiddleware(origins))
	r.GET("/test", func(c *gin.Context) {
		c.String(200, "ok")
	})
	return r
}

func TestCORS_AllowedOrigin(t *testing.T) {
	r := setupRouter("http://localhost:5173,http://localhost:3000")
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	r.ServeHTTP(w, req)

	got := w.Header().Get("Access-Control-Allow-Origin")
	if got != "http://localhost:5173" {
		t.Errorf("expected origin http://localhost:5173, got %q", got)
	}
	if w.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Error("expected credentials=true for non-wildcard")
	}
}

func TestCORS_DeniedOrigin(t *testing.T) {
	r := setupRouter("http://localhost:5173")
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "http://evil.com")
	r.ServeHTTP(w, req)

	got := w.Header().Get("Access-Control-Allow-Origin")
	if got != "" {
		t.Errorf("expected no Allow-Origin for denied origin, got %q", got)
	}
}

func TestCORS_TrimSpaces(t *testing.T) {
	r := setupRouter("  http://localhost:5173 , http://localhost:3000  ")
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	r.ServeHTTP(w, req)

	got := w.Header().Get("Access-Control-Allow-Origin")
	if got != "http://localhost:3000" {
		t.Errorf("expected trimmed origin match, got %q", got)
	}
}

func TestCORS_IgnoreEmpty(t *testing.T) {
	r := setupRouter("http://localhost:5173,,http://localhost:3000")
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	r.ServeHTTP(w, req)

	got := w.Header().Get("Access-Control-Allow-Origin")
	if got != "http://localhost:3000" {
		t.Errorf("expected match ignoring empty segments, got %q", got)
	}
}

func TestCORS_WildcardNoCredentials(t *testing.T) {
	r := setupRouter("*")
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "http://anything.com")
	r.ServeHTTP(w, req)

	got := w.Header().Get("Access-Control-Allow-Origin")
	if got != "*" {
		t.Errorf("expected wildcard origin, got %q", got)
	}
	if cred := w.Header().Get("Access-Control-Allow-Credentials"); cred != "" {
		t.Errorf("expected no credentials with wildcard, got %q", cred)
	}
}

func TestCORS_Preflight(t *testing.T) {
	r := setupRouter("http://localhost:5173")
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("OPTIONS", "/test", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	r.ServeHTTP(w, req)

	if w.Code != 204 {
		t.Errorf("expected 204 for preflight, got %d", w.Code)
	}
}
