package config

import (
	"os"
	"strings"
	"testing"
)

func TestValidateProduction_PassesInDebugModeRegardlessOfDefaults(t *testing.T) {
	cfg := &Config{
		Server:   ServerConfig{GinMode: "debug"},
		JWT:      JWTConfig{Secret: defaultJWTSecret},
		Database: DatabaseConfig{Password: defaultDBPassword},
		CORS:     CORSConfig{Origins: "http://localhost:5173"},
	}
	if err := cfg.ValidateProduction(); err != nil {
		t.Fatalf("debug mode must never fail validation, got: %v", err)
	}
}

func TestValidateProduction_RefusesDefaultJWTSecretInRelease(t *testing.T) {
	cfg := &Config{
		Server:   ServerConfig{GinMode: "release"},
		JWT:      JWTConfig{Secret: defaultJWTSecret},
		Database: DatabaseConfig{Password: "a-real-password"},
		CORS:     CORSConfig{Origins: "https://codeiro.com.br"},
	}
	err := cfg.ValidateProduction()
	if err == nil {
		t.Fatal("expected an error for default JWT secret in release mode, got nil")
	}
	if strings.Contains(err.Error(), defaultJWTSecret) {
		t.Fatalf("error must not echo the secret value, got: %v", err)
	}
}

func TestValidateProduction_RefusesExampleJWTSecretInRelease(t *testing.T) {
	// exampleJWTSecret is the publicly-documented placeholder shipped in
	// .env.example and docker-compose.yml — distinct from defaultJWTSecret,
	// which only covers the in-code getEnv fallback. An operator who copies
	// .env.example, flips to release, and sets a real DB password/CORS but
	// forgets to touch JWT_SECRET must still be refused.
	cfg := &Config{
		Server:   ServerConfig{GinMode: "release"},
		JWT:      JWTConfig{Secret: exampleJWTSecret},
		Database: DatabaseConfig{Password: "a-real-password"},
		CORS:     CORSConfig{Origins: "https://codeiro.com.br"},
	}
	err := cfg.ValidateProduction()
	if err == nil {
		t.Fatal("expected an error for the shipped .env.example JWT secret in release mode, got nil")
	}
	if strings.Contains(err.Error(), exampleJWTSecret) {
		t.Fatalf("error must not echo the secret value, got: %v", err)
	}
}

func TestValidateProduction_RefusesDefaultDBPasswordInRelease(t *testing.T) {
	cfg := &Config{
		Server:   ServerConfig{GinMode: "release"},
		JWT:      JWTConfig{Secret: "a-real-64-char-secret-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
		Database: DatabaseConfig{Password: defaultDBPassword},
		CORS:     CORSConfig{Origins: "https://codeiro.com.br"},
	}
	err := cfg.ValidateProduction()
	if err == nil {
		t.Fatal("expected an error for default DB password in release mode, got nil")
	}
	if strings.Contains(err.Error(), defaultDBPassword) {
		t.Fatalf("error must not echo the password value, got: %v", err)
	}
}

func TestValidateProduction_RefusesLocalhostInCORSOriginsInRelease(t *testing.T) {
	cfg := &Config{
		Server:   ServerConfig{GinMode: "release"},
		JWT:      JWTConfig{Secret: "a-real-64-char-secret-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
		Database: DatabaseConfig{Password: "a-real-password"},
		CORS:     CORSConfig{Origins: "https://codeiro.com.br,http://localhost:5173"},
	}
	err := cfg.ValidateProduction()
	if err == nil {
		t.Fatal("expected an error for a localhost CORS origin in release mode, got nil")
	}
}

func TestValidateProduction_PassesWithRealValuesInRelease(t *testing.T) {
	cfg := &Config{
		Server:   ServerConfig{GinMode: "release"},
		JWT:      JWTConfig{Secret: "a-real-64-char-secret-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
		Database: DatabaseConfig{Password: "a-real-password"},
		CORS:     CORSConfig{Origins: "https://tarefas.codeiro.com.br"},
	}
	if err := cfg.ValidateProduction(); err != nil {
		t.Fatalf("expected no error with real production values, got: %v", err)
	}
}

func TestParseDatabaseURL_SupabasePoolerStyleURL(t *testing.T) {
	db, err := parseDatabaseURL("postgres://postgres.myrefabcd:S3cr3t@aws-0-sa-east-1.pooler.supabase.com:6543/postgres?sslmode=require")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if db.Host != "aws-0-sa-east-1.pooler.supabase.com" {
		t.Errorf("Host = %q", db.Host)
	}
	if db.Port != "6543" {
		t.Errorf("Port = %q", db.Port)
	}
	if db.User != "postgres.myrefabcd" {
		t.Errorf("User = %q", db.User)
	}
	if db.Password != "S3cr3t" {
		t.Errorf("Password = %q", db.Password)
	}
	if db.DBName != "postgres" {
		t.Errorf("DBName = %q", db.DBName)
	}
	if db.SSLMode != "require" {
		t.Errorf("SSLMode = %q", db.SSLMode)
	}
}

func TestParseDatabaseURL_ReadsCredentialsFromQueryStringWhenUserinfoAbsent(t *testing.T) {
	db, err := parseDatabaseURL("postgres://db.example.com/app?user=app&password=real-password&sslmode=require")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if db.User != "app" {
		t.Errorf("User = %q, want %q (from query string)", db.User, "app")
	}
	if db.Password != "real-password" {
		t.Errorf("Password = %q, want %q (from query string)", db.Password, "real-password")
	}
	if _, ok := db.ExtraParams["user"]; ok {
		t.Error("ExtraParams should not duplicate the query-string user")
	}
	if _, ok := db.ExtraParams["password"]; ok {
		t.Error("ExtraParams should not duplicate the query-string password")
	}
}

func TestParseDatabaseURL_UserinfoCredentialsTakePrecedenceOverQueryString(t *testing.T) {
	db, err := parseDatabaseURL("postgres://user:pass@db.example.com/app?password=ignored-should-not-win")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if db.Password != "pass" {
		t.Errorf("Password = %q, want userinfo password %q to take precedence", db.Password, "pass")
	}
}

func TestParseDatabaseURL_DefaultsSSLModeToRequireWhenAbsent(t *testing.T) {
	db, err := parseDatabaseURL("postgres://user:pass@db.example.com:5432/taskmanager")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if db.SSLMode != "require" {
		t.Errorf("SSLMode = %q, want %q (safe default for a connection string)", db.SSLMode, "require")
	}
}

func TestParseDatabaseURL_RejectsWrongScheme(t *testing.T) {
	if _, err := parseDatabaseURL("mysql://user:pass@host:3306/db"); err == nil {
		t.Fatal("expected an error for a non-postgres scheme, got nil")
	}
}

func TestParseDatabaseURL_PreservesExtraOptionsBeyondSSLMode(t *testing.T) {
	db, err := parseDatabaseURL("postgres://user:pass@host:5432/db?sslmode=verify-full&sslrootcert=%2Frun%2Fsecrets%2Fdb-ca.pem&connect_timeout=10")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if db.SSLMode != "verify-full" {
		t.Errorf("SSLMode = %q, want %q", db.SSLMode, "verify-full")
	}
	if db.ExtraParams["sslmode"] != "" {
		t.Errorf("ExtraParams must not duplicate sslmode, got %q", db.ExtraParams["sslmode"])
	}
	if got := db.ExtraParams["sslrootcert"]; got != "/run/secrets/db-ca.pem" {
		t.Errorf("ExtraParams[sslrootcert] = %q, want %q", got, "/run/secrets/db-ca.pem")
	}
	if got := db.ExtraParams["connect_timeout"]; got != "10" {
		t.Errorf("ExtraParams[connect_timeout] = %q, want %q", got, "10")
	}
}

func TestParseDatabaseURL_NoExtraParamsWhenOnlySSLModeGiven(t *testing.T) {
	db, err := parseDatabaseURL("postgres://user:pass@host:5432/db?sslmode=require")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(db.ExtraParams) != 0 {
		t.Errorf("expected no ExtraParams, got %v", db.ExtraParams)
	}
}

func TestParseDatabaseURL_RejectsMissingDatabaseName(t *testing.T) {
	if _, err := parseDatabaseURL("postgres://user:pass@host:5432/"); err == nil {
		t.Fatal("expected an error for a missing database name, got nil")
	}
}

func TestParseDatabaseURL_MalformedURLErrorNeverEchoesTheRawString(t *testing.T) {
	const secret = "S3cr3tPassword"
	// Invalid percent-encoding in the path ("%zz") makes url.Parse fail
	// during its eager path-unescaping; its *url.Error message embeds the
	// raw input (credentials included), so the wrapped error must not pass
	// that raw string through to the caller/log.
	raw := "postgres://user:" + secret + "@host:5432/db%zz"
	_, err := parseDatabaseURL(raw)
	if err == nil {
		t.Fatal("expected an error for malformed percent-encoding, got nil")
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatalf("error must not echo the password from a malformed DATABASE_URL, got: %v", err)
	}
	if strings.Contains(err.Error(), raw) {
		t.Fatalf("error must not echo the raw DATABASE_URL, got: %v", err)
	}
}

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"GIN_MODE", "JWT_SECRET", "DB_PASSWORD", "DB_HOST", "DB_PORT",
		"DB_USER", "DB_NAME", "DB_SSLMODE", "CORS_ORIGINS", "PORT",
		"JWT_ACCESS_EXPIRY", "JWT_REFRESH_EXPIRY", "DATABASE_URL",
		"REGISTRATION_OPEN",
	} {
		os.Unsetenv(k)
	}
}

func TestLoad_DebugModeUsesDefaults(t *testing.T) {
	clearEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Server.GinMode != "debug" {
		t.Errorf("expected GinMode=debug, got %s", cfg.Server.GinMode)
	}
	if cfg.JWT.Secret != "default-secret-change-me" {
		t.Errorf("expected default JWT secret in debug mode")
	}
}

func TestLoad_ReleaseMode_FailsOnInsecureJWTSecret(t *testing.T) {
	clearEnv(t)
	os.Setenv("GIN_MODE", "release")
	os.Setenv("DB_PASSWORD", "secure-pass-123")
	os.Setenv("CORS_ORIGINS", "https://app.example.com")
	defer clearEnv(t)

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for insecure JWT_SECRET in release mode")
	}
}

func TestLoad_ReleaseMode_FailsOnInsecureDBPassword(t *testing.T) {
	clearEnv(t)
	os.Setenv("GIN_MODE", "release")
	os.Setenv("JWT_SECRET", "a-very-secure-secret-32chars!!")
	os.Setenv("CORS_ORIGINS", "https://app.example.com")
	defer clearEnv(t)

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for insecure DB_PASSWORD in release mode")
	}
}

func TestLoad_ReleaseMode_FailsOnMissingCORSOrigins(t *testing.T) {
	clearEnv(t)
	os.Setenv("GIN_MODE", "release")
	os.Setenv("JWT_SECRET", "a-very-secure-secret-32chars!!")
	os.Setenv("DB_PASSWORD", "secure-pass-123")
	defer clearEnv(t)

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for missing CORS_ORIGINS in release mode")
	}
}

func TestLoad_ReleaseMode_AllSecureSucceeds(t *testing.T) {
	clearEnv(t)
	os.Setenv("GIN_MODE", "release")
	os.Setenv("JWT_SECRET", "a-very-secure-secret-32chars!!")
	os.Setenv("DB_PASSWORD", "secure-pass-123")
	os.Setenv("CORS_ORIGINS", "https://app.example.com")
	defer clearEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Server.GinMode != "release" {
		t.Errorf("expected GinMode=release, got %s", cfg.Server.GinMode)
	}
}

func TestLoad_ReleaseMode_FailsOnLocalhostCORS(t *testing.T) {
	clearEnv(t)
	os.Setenv("GIN_MODE", "release")
	os.Setenv("JWT_SECRET", "a-very-secure-secret-32chars!!")
	os.Setenv("DB_PASSWORD", "secure-pass-123")
	os.Setenv("CORS_ORIGINS", "http://localhost:5173")
	defer clearEnv(t)

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for localhost in CORS_ORIGINS in release mode")
	}
}

func TestLoad_ReleaseMode_FailsOn127001CORS(t *testing.T) {
	clearEnv(t)
	os.Setenv("GIN_MODE", "release")
	os.Setenv("JWT_SECRET", "a-very-secure-secret-32chars!!")
	os.Setenv("DB_PASSWORD", "secure-pass-123")
	os.Setenv("CORS_ORIGINS", "http://127.0.0.1:3000")
	defer clearEnv(t)

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for 127.0.0.1 in CORS_ORIGINS in release mode")
	}
}

func TestLoad_ReleaseMode_RealCORSSucceeds(t *testing.T) {
	clearEnv(t)
	os.Setenv("GIN_MODE", "release")
	os.Setenv("JWT_SECRET", "a-very-secure-secret-32chars!!")
	os.Setenv("DB_PASSWORD", "secure-pass-123")
	os.Setenv("CORS_ORIGINS", "https://app.example.com,https://admin.example.com")
	defer clearEnv(t)

	_, err := Load()
	if err != nil {
		t.Fatalf("unexpected error with real CORS origins: %v", err)
	}
}

func TestLoad_ReleaseMode_DatabaseURL_ExemptsDBPassword(t *testing.T) {
	clearEnv(t)
	os.Setenv("GIN_MODE", "release")
	os.Setenv("JWT_SECRET", "a-very-secure-secret-32chars!!")
	os.Setenv("DATABASE_URL", "postgresql://user:pass@db.supabase.com:5432/postgres?sslmode=require")
	os.Setenv("CORS_ORIGINS", "https://app.example.com")
	defer clearEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error when DATABASE_URL is set without DB_PASSWORD: %v", err)
	}
	if cfg.Database.DatabaseURL == "" {
		t.Error("expected DATABASE_URL to be loaded")
	}
}

func TestLoad_DatabaseURL(t *testing.T) {
	clearEnv(t)
	os.Setenv("DATABASE_URL", "postgresql://user:pass@db.example.com:6543/mydb?sslmode=require")
	defer clearEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Database.DatabaseURL != "postgresql://user:pass@db.example.com:6543/mydb?sslmode=require" {
		t.Errorf("DATABASE_URL not loaded correctly: %s", cfg.Database.DatabaseURL)
	}
}

func TestLoad_RegistrationOpen_Default(t *testing.T) {
	clearEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.Registration.Open {
		t.Error("expected REGISTRATION_OPEN to default to true")
	}
}

func TestLoad_RegistrationOpen_False(t *testing.T) {
	clearEnv(t)
	os.Setenv("REGISTRATION_OPEN", "false")
	defer clearEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Registration.Open {
		t.Error("expected REGISTRATION_OPEN=false to set Open=false")
	}
}

func TestLoad_RegistrationOpen_FailsClosedOnUnrecognizedValue(t *testing.T) {
	clearEnv(t)
	os.Setenv("REGISTRATION_OPEN", "off")
	defer clearEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Registration.Open {
		t.Error("expected an unparseable REGISTRATION_OPEN value (\"off\") to fail closed (Open=false), not silently reopen registration")
	}
}
