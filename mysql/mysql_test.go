package mysql

import (
	"context"
	"strings"
	"testing"
)

func TestConnectionString(t *testing.T) {
	cfg := Config{Host: "localhost", Port: 3306, Database: "appdb", User: "user", Password: "pass", ParseTime: true}
	got := cfg.ConnectionString()
	if !strings.Contains(got, "user:pass@tcp(localhost:3306)/appdb") {
		t.Fatalf("ConnectionString() = %q", got)
	}
	if !strings.Contains(got, "parseTime=true") {
		t.Fatalf("ConnectionString() missing parseTime: %q", got)
	}
}

func TestPingNilDB(t *testing.T) {
	if err := Ping(context.Background(), nil, 0); err == nil {
		t.Fatal("expected ping error for nil db")
	}
}
