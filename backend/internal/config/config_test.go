package config

import (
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
