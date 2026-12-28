package service

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/taskmanager/backend/internal/models"
	"github.com/taskmanager/backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

// --- in-memory fakes -------------------------------------------------------

type fakeUserRepo struct {
	users map[string]*models.User // by email
}

func newFakeUserRepo() *fakeUserRepo { return &fakeUserRepo{users: map[string]*models.User{}} }

func (r *fakeUserRepo) Create(user *models.User) error {
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}
	r.users[user.Email] = user
	return nil
}

func (r *fakeUserRepo) FindByID(id uuid.UUID) (*models.User, error) {
	for _, u := range r.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, errors.New("not found")
}

func (r *fakeUserRepo) FindByEmail(email string) (*models.User, error) {
	if u, ok := r.users[email]; ok {
		return u, nil
	}
	return nil, errors.New("not found")
}

func (r *fakeUserRepo) Update(user *models.User) error {
	r.users[user.Email] = user
	return nil
}

func (r *fakeUserRepo) Delete(id uuid.UUID) error {
	for email, u := range r.users {
		if u.ID == id {
			delete(r.users, email)
		}
	}
	return nil
}

func (r *fakeUserRepo) List(page, limit int) ([]models.User, int64, error) {
	var out []models.User
	for _, u := range r.users {
		out = append(out, *u)
	}
	return out, int64(len(out)), nil
}

type fakeResetRepo struct {
	byHash map[string]*models.PasswordResetToken
	users  *fakeUserRepo // simulates the GORM Preload("User")
}

func newFakeResetRepo() *fakeResetRepo {
	return &fakeResetRepo{byHash: map[string]*models.PasswordResetToken{}}
}

func (r *fakeResetRepo) Create(token *models.PasswordResetToken) error {
	if token.ID == uuid.Nil {
		token.ID = uuid.New()
	}
	r.byHash[token.TokenHash] = token
	return nil
}

func (r *fakeResetRepo) FindByHash(hash string) (*models.PasswordResetToken, error) {
	if t, ok := r.byHash[hash]; ok {
		if r.users != nil {
			if u, err := r.users.FindByID(t.UserID); err == nil {
				t.User = *u
			}
		}
		return t, nil
	}
	return nil, errors.New("not found")
}

func (r *fakeResetRepo) MarkUsed(id uuid.UUID, usedAt time.Time) error {
	for _, t := range r.byHash {
		if t.ID == id {
			t.UsedAt = &usedAt
			return nil
		}
	}
	return errors.New("not found")
}

func (r *fakeResetRepo) DeleteByUserID(userID uuid.UUID) error {
	for hash, t := range r.byHash {
		if t.UserID == userID {
			delete(r.byHash, hash)
		}
	}
	return nil
}

func (r *fakeResetRepo) DeleteExpired() error { return nil }

type fakeTokenRepo struct {
	deletedByUser []uuid.UUID
}

func (r *fakeTokenRepo) Create(token *models.RefreshToken) error { return nil }
func (r *fakeTokenRepo) FindByToken(token string) (*models.RefreshToken, error) {
	return nil, errors.New("not found")
}
func (r *fakeTokenRepo) Delete(id uuid.UUID) error { return nil }
func (r *fakeTokenRepo) DeleteByUserID(userID uuid.UUID) error {
	r.deletedByUser = append(r.deletedByUser, userID)
	return nil
}
func (r *fakeTokenRepo) DeleteExpired() error { return nil }

type captureMailer struct {
	sent []struct{ to, link string }
}

func (m *captureMailer) SendPasswordResetEmail(to string, resetLink string) error {
	m.sent = append(m.sent, struct{ to, link string }{to, resetLink})
	return nil
}

// --- helpers ---------------------------------------------------------------

type resetFixture struct {
	svc       PasswordResetService
	users     *fakeUserRepo
	resets    *fakeResetRepo
	tokens    *fakeTokenRepo
	mailer    *captureMailer
	user      *models.User
}

func newResetFixture(t *testing.T) *resetFixture {
	t.Helper()

	hashed, err := bcrypt.GenerateFromPassword([]byte("old-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}

	users := newFakeUserRepo()
	user := &models.User{Email: "person@example.com", Password: string(hashed), Name: "Person"}
	if err := users.Create(user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	resets := newFakeResetRepo()
	resets.users = users
	tokens := &fakeTokenRepo{}
	m := &captureMailer{}

	svc := NewPasswordResetService(users, resets, tokens, m, "https://app.example.com/")

	return &resetFixture{svc: svc, users: users, resets: resets, tokens: tokens, mailer: m, user: user}
}

func (f *resetFixture) requestAndExtractToken(t *testing.T) string {
	t.Helper()
	if err := f.svc.RequestReset(f.user.Email); err != nil {
		t.Fatalf("RequestReset: %v", err)
	}
	if len(f.mailer.sent) != 1 {
		t.Fatalf("expected 1 email sent, got %d", len(f.mailer.sent))
	}
	link := f.mailer.sent[0].link
	const marker = "/reset-password?token="
	idx := strings.Index(link, marker)
	if idx < 0 {
		t.Fatalf("link %q does not contain %q", link, marker)
	}
	return link[idx+len(marker):]
}

var (
	_ repository.UserRepository          = (*fakeUserRepo)(nil)
	_ repository.PasswordResetRepository = (*fakeResetRepo)(nil)
	_ repository.TokenRepository         = (*fakeTokenRepo)(nil)
)

// --- tests -----------------------------------------------------------------

func TestRequestReset_KnownEmail_SendsEmailAndStoresOnlyHash(t *testing.T) {
	f := newResetFixture(t)
	raw := f.requestAndExtractToken(t)

	if f.mailer.sent[0].to != f.user.Email {
		t.Errorf("email sent to %q, want %q", f.mailer.sent[0].to, f.user.Email)
	}
	if !strings.HasPrefix(f.mailer.sent[0].link, "https://app.example.com/reset-password?token=") {
		t.Errorf("unexpected link format: %q", f.mailer.sent[0].link)
	}
	if len(raw) != 64 {
		t.Errorf("raw token length = %d, want 64 hex chars", len(raw))
	}

	if len(f.resets.byHash) != 1 {
		t.Fatalf("expected 1 stored token, got %d", len(f.resets.byHash))
	}
	for hash, record := range f.resets.byHash {
		if hash == raw {
			t.Error("raw token must never be stored, only its hash")
		}
		if hash != hashResetToken(raw) {
			t.Error("stored value is not the SHA-256 hash of the raw token")
		}
		if record.UserID != f.user.ID {
			t.Error("stored token bound to the wrong user")
		}
		if record.IsUsed() {
			t.Error("fresh token must not be marked used")
		}
		if ttl := time.Until(record.ExpiresAt); ttl < 55*time.Minute || ttl > 65*time.Minute {
			t.Errorf("token TTL = %v, want ~1h", ttl)
		}
	}
}

func TestRequestReset_UnknownEmail_UniformAndSilent(t *testing.T) {
	f := newResetFixture(t)

	if err := f.svc.RequestReset("ghost@example.com"); err != nil {
		t.Fatalf("RequestReset for unknown email must return nil (uniform), got %v", err)
	}
	if len(f.mailer.sent) != 0 {
		t.Errorf("no email may be sent for unknown accounts, got %d", len(f.mailer.sent))
	}
	if len(f.resets.byHash) != 0 {
		t.Errorf("no token may be stored for unknown accounts, got %d", len(f.resets.byHash))
	}
}

func TestResetPassword_Success(t *testing.T) {
	f := newResetFixture(t)
	raw := f.requestAndExtractToken(t)

	if err := f.svc.ResetPassword(raw, "new-password-1"); err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}

	updated, err := f.users.FindByEmail(f.user.Email)
	if err != nil {
		t.Fatalf("reload user: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(updated.Password), []byte("new-password-1")); err != nil {
		t.Error("user password was not updated to the new password")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(updated.Password), []byte("old-password")); err == nil {
		t.Error("old password must no longer match")
	}

	record := f.resets.byHash[hashResetToken(raw)]
	if record == nil || !record.IsUsed() {
		t.Error("token must be marked as used after a successful reset")
	}

	if len(f.tokens.deletedByUser) != 1 || f.tokens.deletedByUser[0] != f.user.ID {
		t.Error("all refresh tokens of the user must be revoked after a reset")
	}
}

func TestResetPassword_InvalidToken(t *testing.T) {
	f := newResetFixture(t)

	err := f.svc.ResetPassword("0000000000000000000000000000000000000000000000000000000000000000", "whatever-1")
	if err != ErrInvalidToken {
		t.Errorf("expected ErrInvalidToken, got %v", err)
	}
}

func TestResetPassword_ExpiredToken(t *testing.T) {
	f := newResetFixture(t)

	raw := "expired-token-value"
	record := &models.PasswordResetToken{
		TokenHash: hashResetToken(raw),
		UserID:    f.user.ID,
		ExpiresAt: time.Now().Add(-time.Minute),
		User:      *f.user,
	}
	if err := f.resets.Create(record); err != nil {
		t.Fatalf("seed token: %v", err)
	}

	err := f.svc.ResetPassword(raw, "new-password-1")
	if err != ErrTokenExpired {
		t.Errorf("expected ErrTokenExpired, got %v", err)
	}
}

func TestResetPassword_ReusedToken(t *testing.T) {
	f := newResetFixture(t)
	raw := f.requestAndExtractToken(t)

	if err := f.svc.ResetPassword(raw, "new-password-1"); err != nil {
		t.Fatalf("first reset: %v", err)
	}
	if err := f.svc.ResetPassword(raw, "another-password"); err != ErrInvalidToken {
		t.Errorf("reused token: expected ErrInvalidToken, got %v", err)
	}
}

func TestRequestReset_NewRequestInvalidatesPreviousToken(t *testing.T) {
	f := newResetFixture(t)

	first := f.requestAndExtractToken(t)

	f.mailer.sent = nil
	second := f.requestAndExtractToken(t)

	if first == second {
		t.Fatal("each request must generate a fresh token")
	}
	if err := f.svc.ResetPassword(first, "new-password-1"); err != ErrInvalidToken {
		t.Errorf("superseded token: expected ErrInvalidToken, got %v", err)
	}
	if err := f.svc.ResetPassword(second, "new-password-1"); err != nil {
		t.Errorf("latest token must work, got %v", err)
	}
}
