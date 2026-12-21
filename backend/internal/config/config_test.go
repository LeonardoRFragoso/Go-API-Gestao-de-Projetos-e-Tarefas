package config

import (
	"os"
	"testing"
)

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
