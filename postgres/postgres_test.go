package postgres

import (
	"context"
	"testing"
)

func TestDSNFromConfig(t *testing.T) {
	cfg := Config{Host: "localhost", Port: 5432, Database: "appdb", User: "user", Password: "pass", SSLMode: "disable"}
	if got := cfg.DSN(); got != "postgres://user:pass@localhost:5432/appdb?sslmode=disable" {
		t.Fatalf("DSN() = %q", got)
	}
	cfg.URL = "postgres://custom"
	if got := cfg.DSN(); got != cfg.URL {
		t.Fatalf("URL DSN() = %q", got)
	}
}

func TestPingNilDB(t *testing.T) {
	if err := Ping(context.Background(), nil, 0); err == nil {
		t.Fatal("expected ping error for nil db")
	}
}
