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
