package query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var identifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

type RowMapper[T any] func(*sql.Rows) (T, error)

type SQLRepository[T any] struct {
	DB        *sql.DB
	Table     string
	Columns   []string
	IDColumn  string
	Map       RowMapper[T]
	Limit     int
	SortBy    string
	SortOrder string
	Dialect   SQLDialect
}

type SQLDialect string

const (
	DialectMySQL    SQLDialect = "mysql"
	DialectPostgres SQLDialect = "postgres"
)

func NewSQLRepository[T any](db *sql.DB, table string, columns []string, mapper RowMapper[T]) (*SQLRepository[T], error) {
	repo := &SQLRepository[T]{
		DB:        db,
		Table:     table,
		Columns:   columns,
		IDColumn:  "id",
		Map:       mapper,
		Limit:     100,
		SortBy:    "id",
		SortOrder: "ASC",
		Dialect:   DialectPostgres,
	}
	return repo, repo.validate()
}

func (r *SQLRepository[T]) GetAll(ctx context.Context) ([]T, error) {
	if err := r.validate(); err != nil {
		return nil, err
	}
	query := fmt.Sprintf("SELECT %s FROM %s ORDER BY %s %s LIMIT %s", strings.Join(r.Columns, ", "), r.Table, r.SortBy, r.sortOrder(), r.placeholder(1))
	rows, err := r.DB.QueryContext(ctx, query, r.Limit)
	if err != nil {
		return nil, fmt.Errorf("query %s get all failed: %w", r.Table, err)
	}
	defer rows.Close()
	return scanRows(rows, r.Map)
}

func (r *SQLRepository[T]) GetByID(ctx context.Context, id any) (T, error) {
	return r.getOne(ctx, r.IDColumn, id)
}

func (r *SQLRepository[T]) GetByUsername(ctx context.Context, username string) (T, error) {
	return r.getOne(ctx, "username", username)
}

func (r *SQLRepository[T]) GetByEmail(ctx context.Context, email string) (T, error) {
	return r.getOne(ctx, "email", email)
}

func (r *SQLRepository[T]) GetByField(ctx context.Context, column string, value any) (T, error) {
	return r.getOne(ctx, column, value)
}

func (r *SQLRepository[T]) getOne(ctx context.Context, column string, value any) (T, error) {
	var zero T
	if err := r.validate(); err != nil {
		return zero, err
	}
	if !identifierPattern.MatchString(column) {
		return zero, fmt.Errorf("invalid column %q", column)
	}
	query := fmt.Sprintf("SELECT %s FROM %s WHERE %s = %s LIMIT 1", strings.Join(r.Columns, ", "), r.Table, column, r.placeholder(1))
	rows, err := r.DB.QueryContext(ctx, query, value)
	if err != nil {
		return zero, fmt.Errorf("query %s by %s failed: %w", r.Table, column, err)
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return zero, fmt.Errorf("query %s by %s rows failed: %w", r.Table, column, err)
		}
		return zero, sql.ErrNoRows
	}
	item, err := r.Map(rows)
	if err != nil {
		return zero, fmt.Errorf("query %s map row failed: %w", r.Table, err)
	}
	if rows.Next() {
		return zero, errors.New("query returned more than one row")
	}
	if err := rows.Err(); err != nil {
		return zero, fmt.Errorf("query %s by %s rows failed: %w", r.Table, column, err)
	}
	return item, nil
}

func (r *SQLRepository[T]) validate() error {
	if r.DB == nil {
		return errors.New("query: DB is nil")
	}
	if r.Map == nil {
		return errors.New("query: mapper is nil")
	}
	if !identifierPattern.MatchString(r.Table) {
		return fmt.Errorf("invalid table %q", r.Table)
	}
	if len(r.Columns) == 0 {
		return errors.New("query: at least one column is required")
	}
	for _, column := range r.Columns {
		if !identifierPattern.MatchString(column) {
			return fmt.Errorf("invalid column %q", column)
		}
	}
	if r.IDColumn == "" {
		r.IDColumn = "id"
	}
	if !identifierPattern.MatchString(r.IDColumn) {
		return fmt.Errorf("invalid id column %q", r.IDColumn)
	}
	if r.Limit <= 0 {
		r.Limit = 100
	}
	if r.SortBy == "" {
		r.SortBy = r.IDColumn
	}
	if !identifierPattern.MatchString(r.SortBy) {
		return fmt.Errorf("invalid sort column %q", r.SortBy)
	}
	return nil
}

func (r *SQLRepository[T]) sortOrder() string {
	if strings.EqualFold(r.SortOrder, "DESC") {
		return "DESC"
	}
	return "ASC"
}

func (r *SQLRepository[T]) placeholder(position int) string {
	if r.Dialect == DialectMySQL {
		return "?"
	}
	return fmt.Sprintf("$%d", position)
}

func scanRows[T any](rows *sql.Rows, mapper RowMapper[T]) ([]T, error) {
	items := make([]T, 0)
	for rows.Next() {
		item, err := mapper(rows)
		if err != nil {
			return nil, fmt.Errorf("query map rows failed: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("query scan rows failed: %w", err)
	}
	return items, nil
}
