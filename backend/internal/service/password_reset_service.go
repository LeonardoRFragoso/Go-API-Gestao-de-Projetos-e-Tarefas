package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"strings"
	"time"

	"github.com/taskmanager/backend/internal/mailer"
	"github.com/taskmanager/backend/internal/models"
	"github.com/taskmanager/backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

const passwordResetTokenTTL = time.Hour

type PasswordResetService interface {
	// RequestReset always returns nil so callers cannot tell whether the
	// email belongs to an account (uniform response).
	RequestReset(email string) error
	ResetPassword(rawToken, newPassword string) error
}

type passwordResetService struct {
	userRepo  repository.UserRepository
	resetRepo repository.PasswordResetRepository
	tokenRepo repository.TokenRepository
	mailer    mailer.Mailer
	appBaseURL string
}

func NewPasswordResetService(
	userRepo repository.UserRepository,
	resetRepo repository.PasswordResetRepository,
	tokenRepo repository.TokenRepository,
	m mailer.Mailer,
	appBaseURL string,
) PasswordResetService {
	return &passwordResetService{
		userRepo:   userRepo,
		resetRepo:  resetRepo,
		tokenRepo:  tokenRepo,
		mailer:     m,
		appBaseURL: strings.TrimRight(appBaseURL, "/"),
	}
}

func hashResetToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (s *passwordResetService) RequestReset(email string) error {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil || user == nil {
		// Unknown email: behave exactly like success (no account enumeration).
		return nil
	}

	rawBytes := make([]byte, 32)
	if _, err := rand.Read(rawBytes); err != nil {
		log.Printf("[password-reset] failed to generate token for user %s: %v", user.ID, err)
		return nil
	}
	rawToken := hex.EncodeToString(rawBytes)

	// A new request invalidates any previous tokens for this user.
	if err := s.resetRepo.DeleteByUserID(user.ID); err != nil {
		log.Printf("[password-reset] failed to clear previous tokens for user %s: %v", user.ID, err)
	}

	record := &models.PasswordResetToken{
		TokenHash: hashResetToken(rawToken),
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(passwordResetTokenTTL),
	}
	if err := s.resetRepo.Create(record); err != nil {
		log.Printf("[password-reset] failed to store token for user %s: %v", user.ID, err)
		return nil
	}

	resetLink := s.appBaseURL + "/reset-password?token=" + rawToken
	if err := s.mailer.SendPasswordResetEmail(user.Email, resetLink); err != nil {
		// Do not leak delivery failures to the caller (uniform response).
		log.Printf("[password-reset] failed to send reset email to %s: %v", user.Email, err)
		return nil
	}

	log.Printf("[password-reset] reset email dispatched for user %s", user.ID)
	return nil
}

func (s *passwordResetService) ResetPassword(rawToken, newPassword string) error {
	record, err := s.resetRepo.FindByHash(hashResetToken(rawToken))
	if err != nil || record == nil {
		return ErrInvalidToken
	}

	if record.IsUsed() {
		return ErrInvalidToken
	}

	if record.IsExpired() {
		return ErrTokenExpired
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := record.User
	user.Password = string(hashedPassword)
	if err := s.userRepo.Update(&user); err != nil {
		return err
	}

	if err := s.resetRepo.MarkUsed(record.ID, time.Now()); err != nil {
		return err
	}

	// Revoke every existing session: all refresh tokens stop working.
	if err := s.tokenRepo.DeleteByUserID(user.ID); err != nil {
		log.Printf("[password-reset] failed to revoke refresh tokens for user %s: %v", user.ID, err)
	}

	return nil
}
