package query

import (
	"context"
	"database/sql"
	"strings"
	"testing"
)

func TestSQLRepositoryValidation(t *testing.T) {
	_, err := NewSQLRepository[struct{}](nil, "users", []string{"id"}, nil)
	if err == nil {
		t.Fatal("expected error for nil db")
	}
}

func TestSQLPlaceholders(t *testing.T) {
	repo := &SQLRepository[struct{}]{Dialect: DialectPostgres}
	if got := repo.placeholder(2); got != "$2" {
		t.Fatalf("postgres placeholder = %q", got)
	}
	repo.Dialect = DialectMySQL
	if got := repo.placeholder(2); got != "?" {
		t.Fatalf("mysql placeholder = %q", got)
	}
}

func TestGetByFieldRejectsBadColumn(t *testing.T) {
	repo := &SQLRepository[struct{}]{
		DB:       &sql.DB{},
		Table:    "users",
		Columns:  []string{"id"},
		IDColumn: "id",
		Map: func(rows *sql.Rows) (struct{}, error) {
			return struct{}{}, nil
		},
	}
	_, err := repo.GetByField(context.Background(), "bad-column", 1)
	if err == nil || !strings.Contains(err.Error(), "invalid column") {
		t.Fatalf("expected invalid column error, got %v", err)
	}
}
