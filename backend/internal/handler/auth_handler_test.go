package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestRegister_ClosedRegistration(t *testing.T) {
	h := &AuthHandler{registrationOpen: false}

	r := gin.New()
	r.POST("/register", h.Register)

	body, _ := json.Marshal(map[string]string{
		"email":    "test@example.com",
		"password": "secret123",
		"name":     "Test User",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403 when registration closed, got %d", w.Code)
	}

	var resp Response
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Error != "Public registration is closed" {
		t.Errorf("unexpected error message: %s", resp.Error)
	}
}

func TestRegister_OpenRegistration_ReachesValidation(t *testing.T) {
	h := &AuthHandler{registrationOpen: true}

	r := gin.New()
	r.POST("/register", h.Register)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/register", bytes.NewBufferString("{}"))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing fields when open, got %d", w.Code)
	}
}
