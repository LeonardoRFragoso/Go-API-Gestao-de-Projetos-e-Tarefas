package repository

import (
	"time"

	"github.com/google/uuid"
	"github.com/taskmanager/backend/internal/models"
	"gorm.io/gorm"
)

type PasswordResetRepository interface {
	Create(token *models.PasswordResetToken) error
	FindByHash(tokenHash string) (*models.PasswordResetToken, error)
	MarkUsed(id uuid.UUID, usedAt time.Time) error
	DeleteByUserID(userID uuid.UUID) error
	DeleteExpired() error
}

type passwordResetRepository struct {
	db *gorm.DB
}

func NewPasswordResetRepository(db *gorm.DB) PasswordResetRepository {
	return &passwordResetRepository{db: db}
}

func (r *passwordResetRepository) Create(token *models.PasswordResetToken) error {
	return r.db.Create(token).Error
}

func (r *passwordResetRepository) FindByHash(tokenHash string) (*models.PasswordResetToken, error) {
	var token models.PasswordResetToken
	err := r.db.Preload("User").First(&token, "token_hash = ?", tokenHash).Error
	if err != nil {
		return nil, err
	}
	return &token, nil
}

func (r *passwordResetRepository) MarkUsed(id uuid.UUID, usedAt time.Time) error {
	return r.db.Model(&models.PasswordResetToken{}).Where("id = ?", id).Update("used_at", usedAt).Error
}

func (r *passwordResetRepository) DeleteByUserID(userID uuid.UUID) error {
	return r.db.Unscoped().Delete(&models.PasswordResetToken{}, "user_id = ?", userID).Error
}

func (r *passwordResetRepository) DeleteExpired() error {
	return r.db.Unscoped().Delete(&models.PasswordResetToken{}, "expires_at < NOW()").Error
}
