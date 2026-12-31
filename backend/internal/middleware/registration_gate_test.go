package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRegistrationGate_AllowsRequestWhenOpen(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	reached := false
	engine.POST("/auth/register", RegistrationGate(true), func(c *gin.Context) {
		reached = true
		c.Status(http.StatusCreated)
	})

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/auth/register", nil))

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if !reached {
		t.Error("the wrapped handler was not reached while registration is open")
	}
}

func TestRegistrationGate_BlocksRequestWhenClosed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	reached := false
	engine.POST("/auth/register", RegistrationGate(false), func(c *gin.Context) {
		reached = true
		c.Status(http.StatusCreated)
	})

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/auth/register", nil))

	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
	if reached {
		t.Error("the wrapped handler must not run while registration is closed")
	}
}
