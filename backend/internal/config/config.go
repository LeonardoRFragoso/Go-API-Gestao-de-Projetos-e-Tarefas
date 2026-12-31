package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server       ServerConfig
	Database     DatabaseConfig
	JWT          JWTConfig
	CORS         CORSConfig
	Registration RegistrationConfig
	Mail         MailConfig
	Auth         AuthConfig
}

type ServerConfig struct {
	Port    string
	GinMode string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
	// DatabaseURL is the raw connection string from the environment;
	// when set it takes precedence over the discrete fields (database.Connect).
	DatabaseURL string
	// ExtraParams carries every DATABASE_URL query parameter other than
	// sslmode (e.g. sslrootcert, sslcert, sslkey, connect_timeout) through
	// to the driver's DSN unchanged, so a verify-full connection pointed at
	// a private CA keeps working instead of silently losing that option.
	ExtraParams map[string]string
}

type JWTConfig struct {
	Secret        string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
}

type CORSConfig struct {
	Origins string
}

type RegistrationConfig struct {
	Open bool
}

type MailConfig struct {
	// ResendAPIKey is the API key for the Resend email provider.
	// When empty, password reset emails are written to the server log
	// instead of being sent (local/dev fallback).
	ResendAPIKey string
	// From is the sender address for transactional email.
	From string
	// AppBaseURL is the public base URL of the frontend, used to build
	// links sent by email (e.g. password reset).
	AppBaseURL string
}

// AuthConfig holds behavior flags unrelated to credential material.
type AuthConfig struct {
	// RegistrationOpen gates POST /auth/register. Default true (local/dev
	// convenience); operators close it (false) once the production team
	// accounts are created, so the board does not stay open to anyone who
	// finds the URL. It always carries the same parsed value as
	// Registration.Open: Load feeds both from the single REGISTRATION_OPEN
	// parse, so the two can never diverge.
	RegistrationOpen bool
}

// defaultJWTSecret and defaultDBPassword are the insecure placeholders
// shipped for local development. exampleJWTSecret is the second,
// publicly-documented placeholder that ships in .env.example and
// docker-compose.yml. ValidateProduction refuses to start the server in
// release mode if any of these is still in effect, instead of silently
// serving traffic with a guessable, publicly-known signing secret.
const (
	defaultJWTSecret  = "default-secret-change-me"
	exampleJWTSecret  = "your-super-secret-key-change-in-production"
	defaultDBPassword = "postgres"
)

func Load() (*Config, error) {
	_ = godotenv.Load()

	accessExpiry, err := time.ParseDuration(getEnv("JWT_ACCESS_EXPIRY", "15m"))
	if err != nil {
		accessExpiry = 15 * time.Minute
	}

	refreshExpiry, err := time.ParseDuration(getEnv("JWT_REFRESH_EXPIRY", "168h"))
	if err != nil {
		refreshExpiry = 168 * time.Hour
	}

	db, err := loadDatabaseConfig()
	if err != nil {
		return nil, err
	}

	registrationOpen := getEnvBool("REGISTRATION_OPEN", true)

	cfg := &Config{
		Server: ServerConfig{
			Port:    getEnv("PORT", "8080"),
			GinMode: getEnv("GIN_MODE", "debug"),
		},
		Database: db,
		JWT: JWTConfig{
			Secret:        getEnv("JWT_SECRET", defaultJWTSecret),
			AccessExpiry:  accessExpiry,
			RefreshExpiry: refreshExpiry,
		},
		CORS: CORSConfig{
			Origins: getEnv("CORS_ORIGINS", "http://localhost:5173"),
		},
		Registration: RegistrationConfig{
			Open: registrationOpen,
		},
		Mail: MailConfig{
			ResendAPIKey: os.Getenv("RESEND_API_KEY"),
			From:         getEnv("MAIL_FROM", "TaskFlow <contato@codeiro.com.br>"),
			AppBaseURL:   getEnv("APP_BASE_URL", "https://tarefas.codeiro.com.br"),
		},
		Auth: AuthConfig{
			RegistrationOpen: registrationOpen,
		},
	}

	if err := cfg.ValidateProduction(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// loadDatabaseConfig builds the database connection settings. DATABASE_URL,
// when set, takes precedence over the discrete DB_* variables (hosted
// providers such as Supabase hand out one connection URL, not six separate
// values). The discrete DB_* variables keep working unchanged for local
// development with no DATABASE_URL set.
func loadDatabaseConfig() (DatabaseConfig, error) {
	raw := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if raw == "" {
		return DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", defaultDBPassword),
			DBName:   getEnv("DB_NAME", "taskmanager"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		}, nil
	}

	db, err := parseDatabaseURL(raw)
	if err != nil {
		return DatabaseConfig{}, err
	}
	db.DatabaseURL = raw
	return db, nil
}

// parseDatabaseURL parses a postgres://user:password@host:port/dbname?sslmode=...
// connection string. If the URL carries no sslmode, it defaults to "require"
// rather than "disable": a connection string is the shape hosted providers
// (Supabase's pooler included) hand out, and defaulting it to an unencrypted
// connection would be the unsafe choice for that case.
func parseDatabaseURL(raw string) (DatabaseConfig, error) {
	u, err := url.Parse(raw)
	if err != nil {
		// url.Error.Error() embeds the original URL (credentials included),
		// so it is never wrapped as-is: a malformed DATABASE_URL would
		// otherwise leak the database password into the fatal startup log.
		return DatabaseConfig{}, fmt.Errorf("invalid DATABASE_URL: could not parse connection string (check for a malformed scheme, host, port or percent-encoding)")
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return DatabaseConfig{}, fmt.Errorf("invalid DATABASE_URL: scheme must be postgres:// or postgresql://, got %q", u.Scheme)
	}

	host := u.Hostname()
	if host == "" {
		return DatabaseConfig{}, fmt.Errorf("invalid DATABASE_URL: missing host")
	}

	port := u.Port()
	if port == "" {
		port = "5432"
	}

	user := u.User.Username()
	password, _ := u.User.Password()

	dbName := strings.TrimPrefix(u.Path, "/")
	if dbName == "" {
		return DatabaseConfig{}, fmt.Errorf("invalid DATABASE_URL: missing database name")
	}

	query := u.Query()

	// libpq connection URIs also accept user/password as query-string
	// keyword=value pairs (e.g. ?user=app&password=...), not only as URL
	// userinfo — and database.Connect passes the raw URL straight to the
	// driver, which honors that form. Falling back to the URL's own
	// userinfo-only reading here would leave Database.Password empty for a
	// valid, working connection string, making ValidateProduction reject a
	// deployment that would otherwise connect fine.
	if user == "" {
		user = query.Get("user")
	}
	if password == "" {
		password = query.Get("password")
	}
	query.Del("user")
	query.Del("password")

	sslMode := query.Get("sslmode")
	if sslMode == "" {
		sslMode = "require"
	}
	query.Del("sslmode")

	var extraParams map[string]string
	if len(query) > 0 {
		extraParams = make(map[string]string, len(query))
		for key := range query {
			extraParams[key] = query.Get(key)
		}
	}

	return DatabaseConfig{
		Host:        host,
		Port:        port,
		User:        user,
		Password:    password,
		DBName:      dbName,
		SSLMode:     sslMode,
		ExtraParams: extraParams,
	}, nil
}

// ValidateProduction fails fast when GIN_MODE=release is about to serve
// traffic with a left-over development default or with a CORS allowlist
// that still includes localhost. It intentionally never echoes the secret
// values themselves, only that they are unset/default.
func (c *Config) ValidateProduction() error {
	if c.Server.GinMode != "release" {
		return nil
	}

	var problems []string

	if c.JWT.Secret == "" || c.JWT.Secret == defaultJWTSecret || c.JWT.Secret == exampleJWTSecret {
		problems = append(problems, "JWT_SECRET is empty or still one of the shipped placeholders — set a real secret (64+ random chars)")
	}

	if c.Database.Password == "" || c.Database.Password == defaultDBPassword {
		problems = append(problems, "DB_PASSWORD (or the password in DATABASE_URL) is empty or still the development default — set the real database password")
	}

	for _, origin := range strings.Split(c.CORS.Origins, ",") {
		o := strings.ToLower(strings.TrimSpace(origin))
		if strings.Contains(o, "localhost") || strings.Contains(o, "127.0.0.1") {
			problems = append(problems, fmt.Sprintf("CORS_ORIGINS includes a local origin (%q) — remove it from the production allowlist", strings.TrimSpace(origin)))
			break
		}
	}

	if len(problems) > 0 {
		return fmt.Errorf("refusing to start in production (GIN_MODE=release) with unsafe configuration:\n  - %s", strings.Join(problems, "\n  - "))
	}

	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvBool fails closed: an unset/empty variable uses defaultValue, but a
// nonempty value that strconv.ParseBool cannot parse is treated as false
// rather than silently falling back to defaultValue. For REGISTRATION_OPEN
// this preserves the prior behavior (any value other than a recognized
// "true" closed registration) — returning defaultValue (true) here would
// silently reopen public registration on an existing deployment that was
// relying on an unrecognized value such as "off" or "no" to keep it closed.
func getEnvBool(key string, defaultValue bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return defaultValue
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false
	}
	return parsed
}
