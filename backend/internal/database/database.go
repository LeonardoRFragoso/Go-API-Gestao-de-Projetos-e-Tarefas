package database

import (
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/taskmanager/backend/internal/config"
	"github.com/taskmanager/backend/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(cfg *config.DatabaseConfig) (*gorm.DB, error) {
	var dsn string

	if cfg.DatabaseURL != "" {
		// The raw connection string goes to the driver as-is, so every
		// query parameter it carries is preserved — except that an absent
		// sslmode defaults to "require": a connection string is the shape
		// hosted providers hand out, and silently falling back to a weaker
		// mode would be the unsafe default for it (see
		// config.parseDatabaseURL, which applies the same default to the
		// parsed fields).
		dsn = withDefaultSSLMode(cfg.DatabaseURL)
		log.Println("Using DATABASE_URL for connection")
	} else {
		dsn = fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
			escapeDSNValue(cfg.Host), escapeDSNValue(cfg.User), escapeDSNValue(cfg.Password),
			escapeDSNValue(cfg.DBName), escapeDSNValue(cfg.Port), escapeDSNValue(cfg.SSLMode),
		)
		dsn += extraParamsDSNFragment(cfg.ExtraParams)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Database connected successfully")
	return db, nil
}

// withDefaultSSLMode appends sslmode=require to a connection URL that does
// not already carry an sslmode parameter.
func withDefaultSSLMode(rawURL string) string {
	if strings.Contains(rawURL, "sslmode=") {
		return rawURL
	}
	sep := "?"
	if strings.Contains(rawURL, "?") {
		sep = "&"
	}
	return rawURL + sep + "sslmode=require"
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

// extraParamsDSNFragment appends every DATABASE_URL query parameter other
// than sslmode (e.g. sslrootcert, sslcert, sslkey, connect_timeout) as its
// own escaped keyword=value pair. Without this, a verify-full connection
// string pointed at a private CA would have that CA path silently dropped
// when the DSN is rebuilt from the six discrete DatabaseConfig fields, and
// the connection would fail instead of verifying against it. Keys are
// sorted for a stable, testable DSN.
func extraParamsDSNFragment(extra map[string]string) string {
	if len(extra) == 0 {
		return ""
	}

	keys := make([]string, 0, len(extra))
	for key := range extra {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var b strings.Builder
	for _, key := range keys {
		b.WriteByte(' ')
		b.WriteString(escapeDSNValue(key))
		b.WriteByte('=')
		b.WriteString(escapeDSNValue(extra[key]))
	}
	return b.String()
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
		&models.PasswordResetToken{},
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
