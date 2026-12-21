package database

import (
	"fmt"
	"log"
	"strings"

	"github.com/taskmanager/backend/internal/config"
	"github.com/taskmanager/backend/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(cfg *config.DatabaseConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=America/Sao_Paulo",
		escapeDSNValue(cfg.Host), escapeDSNValue(cfg.User), escapeDSNValue(cfg.Password),
		escapeDSNValue(cfg.DBName), escapeDSNValue(cfg.Port), escapeDSNValue(cfg.SSLMode),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Database connected successfully")
	return db, nil
}

// escapeDSNValue quotes a libpq keyword/value DSN field when it is empty or
// contains a character (single quote, backslash, or whitespace) that would
// otherwise end the field early or be misread. Without this, a
// DATABASE_URL-derived password containing a decoded space, apostrophe or
// backslash is silently truncated or rejected by the driver instead of
// connecting as the URL intended.
func escapeDSNValue(value string) string {
	needsQuoting := value == ""
	for _, r := range value {
		if r == '\'' || r == '\\' || r == ' ' || r == '\t' || r == '\n' {
			needsQuoting = true
			break
		}
	}
	if !needsQuoting {
		return value
	}

	escaped := strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(value)
	return "'" + escaped + "'"
}

func Migrate(db *gorm.DB) error {
	log.Println("Running database migrations...")

	err := db.AutoMigrate(
		&models.User{},
		&models.Project{},
		&models.ProjectMember{},
		&models.Board{},
		&models.List{},
		&models.Task{},
		&models.TaskAssignee{},
		&models.Comment{},
		&models.Label{},
		&models.TaskLabel{},
		&models.RefreshToken{},
		&models.Team{},
		&models.TeamMember{},
		&models.TeamProject{},
		&models.Notification{},
		&models.ActivityLog{},
	)
	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Println("Migrations completed successfully")
	return nil
}
