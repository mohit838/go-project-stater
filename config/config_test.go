package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigFromEnvFile(t *testing.T) {
	t.Setenv("APP_NAME", "")
	t.Setenv("APP_DEBUG", "")
	t.Setenv("POSTGRES_PORT", "")
	t.Setenv("POSTGRES_TIMEZONE", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("REDIS_DB", "")
	t.Setenv("S3_ENDPOINT", "")

	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := "APP_NAME=Auth API\nAPP_DEBUG=true\nPOSTGRES_HOST=localhost\nPOSTGRES_PORT=1234\nPOSTGRES_USER=admin_user\nPOSTGRES_PASSWORD=secret\nPOSTGRES_DB=appdb\nPOSTGRES_TIMEZONE=Asia/Dhaka\nDATABASE_URL=postgres://admin_user:secret@localhost:1234/appdb?sslmode=disable\nREDIS_DB=2\nS3_ENDPOINT=http://localhost:9000\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AppName != "Auth API" {
		t.Fatalf("AppName = %q", cfg.AppName)
	}
	if !cfg.AppDebug {
		t.Fatal("AppDebug = false")
	}
	if cfg.PostgresPort != 1234 {
		t.Fatalf("PostgresPort = %d", cfg.PostgresPort)
	}
	if cfg.DBURL == "" || cfg.PostgresURL == "" {
		t.Fatalf("database urls not loaded: %#v", cfg)
	}
	if cfg.PostgresTimeZone != "Asia/Dhaka" {
		t.Fatalf("PostgresTimeZone = %q", cfg.PostgresTimeZone)
	}
	if cfg.RedisDB != 2 {
		t.Fatalf("RedisDB = %d", cfg.RedisDB)
	}
	if cfg.S3Endpoint != "http://localhost:9000" {
		t.Fatalf("S3Endpoint = %q", cfg.S3Endpoint)
	}
}

func TestLoadConfigParsesQuotedEnvValues(t *testing.T) {
	t.Setenv("APP_NAME", "")
	t.Setenv("APP_ENV", "")

	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	if err := os.WriteFile(path, []byte("APP_NAME=\"Starter API\"\nexport APP_ENV=testing\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AppName != "Starter API" {
		t.Fatalf("AppName = %q", cfg.AppName)
	}
	if cfg.AppEnv != "testing" {
		t.Fatalf("AppEnv = %q", cfg.AppEnv)
	}
}

func TestLoadConfigOverride(t *testing.T) {
	t.Setenv("APP_NAME", "from-existing-env")
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	if err := os.WriteFile(path, []byte("APP_NAME=from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfigOverride(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AppName != "from-file" {
		t.Fatalf("AppName = %q", cfg.AppName)
	}
}

func TestLoadConfigMissingFileUsesDefaults(t *testing.T) {
	cfg, err := LoadConfig(filepath.Join(t.TempDir(), "missing.env"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AppEnv == "" || cfg.PostgresHost == "" {
		t.Fatalf("defaults not loaded: %#v", cfg)
	}
}
