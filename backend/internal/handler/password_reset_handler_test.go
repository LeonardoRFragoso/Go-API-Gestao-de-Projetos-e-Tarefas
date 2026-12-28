package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/taskmanager/backend/internal/service"
)

type fakePasswordResetService struct {
	requestErr  error
	resetErr    error
	lastEmail   string
	lastToken   string
	lastNewPass string
}

func (f *fakePasswordResetService) RequestReset(email string) error {
	f.lastEmail = email
	return f.requestErr
}

func (f *fakePasswordResetService) ResetPassword(token, newPassword string) error {
	f.lastToken = token
	f.lastNewPass = newPassword
	return f.resetErr
}

func setupPasswordResetRouter(svc service.PasswordResetService) *gin.Engine {
	h := &AuthHandler{passwordResetService: svc}
	r := gin.New()
	r.POST("/forgot-password", h.ForgotPassword)
	r.POST("/reset-password", h.ResetPassword)
	return r
}

func postJSON(r *gin.Engine, path string, payload map[string]string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(payload)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", path, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

func TestForgotPassword_UniformSuccessResponse(t *testing.T) {
	svc := &fakePasswordResetService{}
	r := setupPasswordResetRouter(svc)

	w := postJSON(r, "/forgot-password", map[string]string{"email": "person@example.com"})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !resp.Success || resp.Message == "" {
		t.Errorf("expected success with a uniform message, got %+v", resp)
	}
	if svc.lastEmail != "person@example.com" {
		t.Errorf("service received email %q", svc.lastEmail)
	}
}

func TestForgotPassword_InvalidEmail_BadRequest(t *testing.T) {
	svc := &fakePasswordResetService{}
	r := setupPasswordResetRouter(svc)

	w := postJSON(r, "/forgot-password", map[string]string{"email": "not-an-email"})
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for malformed email, got %d", w.Code)
	}
	if svc.lastEmail != "" {
		t.Error("service must not be called when validation fails")
	}
}

func TestResetPassword_Success(t *testing.T) {
	svc := &fakePasswordResetService{}
	r := setupPasswordResetRouter(svc)

	w := postJSON(r, "/reset-password", map[string]string{"token": "abc123", "new_password": "new-password-1"})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if svc.lastToken != "abc123" || svc.lastNewPass != "new-password-1" {
		t.Errorf("service received token=%q password=%q", svc.lastToken, svc.lastNewPass)
	}
}

func TestResetPassword_InvalidToken_Unauthorized(t *testing.T) {
	svc := &fakePasswordResetService{resetErr: service.ErrInvalidToken}
	r := setupPasswordResetRouter(svc)

	w := postJSON(r, "/reset-password", map[string]string{"token": "bad", "new_password": "new-password-1"})
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for invalid token, got %d", w.Code)
	}
}

func TestResetPassword_ExpiredToken_Unauthorized(t *testing.T) {
	svc := &fakePasswordResetService{resetErr: service.ErrTokenExpired}
	r := setupPasswordResetRouter(svc)

	w := postJSON(r, "/reset-password", map[string]string{"token": "old", "new_password": "new-password-1"})
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for expired token, got %d", w.Code)
	}

	var resp Response
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Error != "Reset token has expired. Please request a new one." {
		t.Errorf("unexpected error message: %q", resp.Error)
	}
}

func TestResetPassword_ShortPassword_BadRequest(t *testing.T) {
	svc := &fakePasswordResetService{}
	r := setupPasswordResetRouter(svc)

	w := postJSON(r, "/reset-password", map[string]string{"token": "abc123", "new_password": "123"})
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for short password, got %d", w.Code)
	}
	if svc.lastToken != "" {
		t.Error("service must not be called when validation fails")
	}
}
