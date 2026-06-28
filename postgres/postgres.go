package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"time"

	"github.com/mohit838/go-project-stater/config"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type Config struct {
	URL             string
	Host            string
	Port            int
	Database        string
	User            string
	Password        string
	SSLMode         string
	TimeZone        string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	PingTimeout     time.Duration
}

func FromConfig(cfg config.Cfg) Config {
	return Config{
		URL:             cfg.PostgresURL,
		Host:            cfg.PostgresHost,
		Port:            cfg.PostgresPort,
		Database:        cfg.PostgresDB,
		User:            cfg.PostgresUser,
		Password:        cfg.PostgresPassword,
		SSLMode:         cfg.PostgresSSLMode,
		TimeZone:        cfg.PostgresTimeZone,
		MaxOpenConns:    config.Int("POSTGRES_MAX_OPEN_CONNS", 25),
		MaxIdleConns:    config.Int("POSTGRES_MAX_IDLE_CONNS", 5),
		ConnMaxLifetime: time.Duration(config.Int("POSTGRES_CONN_MAX_LIFETIME_SECONDS", 300)) * time.Second,
		PingTimeout:     time.Duration(config.Int("POSTGRES_PING_TIMEOUT_SECONDS", 5)) * time.Second,
	}
}

func FromEnv() Config {
	return Config{
		URL:             config.String("DATABASE_URL", ""),
		Host:            config.String("POSTGRES_HOST", "localhost"),
		Port:            config.Int("POSTGRES_PORT", 5432),
		Database:        config.String("POSTGRES_DB", "appdb"),
		User:            config.String("POSTGRES_USER", "postgres"),
		Password:        config.String("POSTGRES_PASSWORD", ""),
		SSLMode:         config.String("POSTGRES_SSLMODE", "disable"),
		TimeZone:        config.String("POSTGRES_TIMEZONE", "UTC"),
		MaxOpenConns:    config.Int("POSTGRES_MAX_OPEN_CONNS", 25),
		MaxIdleConns:    config.Int("POSTGRES_MAX_IDLE_CONNS", 5),
		ConnMaxLifetime: time.Duration(config.Int("POSTGRES_CONN_MAX_LIFETIME_SECONDS", 300)) * time.Second,
		PingTimeout:     time.Duration(config.Int("POSTGRES_PING_TIMEOUT_SECONDS", 5)) * time.Second,
	}
}

func (c Config) DSN() string {
	if c.URL != "" {
		return c.URL
	}
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.User, c.Password),
		Host:   fmt.Sprintf("%s:%d", c.Host, c.Port),
		Path:   c.Database,
	}
	q := u.Query()
	q.Set("sslmode", c.SSLMode)
	if c.TimeZone != "" {
		q.Set("timezone", c.TimeZone)
	}
	u.RawQuery = q.Encode()
	return u.String()
}

func ConnectConfig(ctx context.Context, cfg config.Cfg) (*sql.DB, error) {
	return Open(ctx, FromConfig(cfg))
}

func Open(ctx context.Context, cfg Config) (*sql.DB, error) {
	db, err := sql.Open("pgx", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("postgres open failed: %w", err)
	}
	applyPool(db, cfg.MaxOpenConns, cfg.MaxIdleConns, cfg.ConnMaxLifetime)
	if err := Ping(ctx, db, cfg.PingTimeout); err != nil {
		db.Close()
		return nil, err
	}
	if cfg.TimeZone != "" {
		if _, err := db.ExecContext(ctx, "SELECT set_config('TimeZone', $1, false)", cfg.TimeZone); err != nil {
			db.Close()
			return nil, fmt.Errorf("postgres set timezone failed: %w", err)
		}
	}
	return db, nil
}

func OpenFromEnv(ctx context.Context) (*sql.DB, error) {
	return Open(ctx, FromEnv())
}

func ConnectFromEnv(ctx context.Context) (*sql.DB, error) {
	return OpenFromEnv(ctx)
}

func MustOpen(ctx context.Context, cfg Config) *sql.DB {
	db, err := Open(ctx, cfg)
	if err != nil {
		panic(err)
	}
	return db
}

func applyPool(db *sql.DB, maxOpen, maxIdle int, lifetime time.Duration) {
	db.SetMaxOpenConns(maxOpen)
	db.SetMaxIdleConns(maxIdle)
	db.SetConnMaxLifetime(lifetime)
}

func Ping(ctx context.Context, db *sql.DB, timeout time.Duration) error {
	if db == nil {
		return fmt.Errorf("postgres ping failed: db is nil")
	}
	if timeout <= 0 {
		if err := db.PingContext(ctx); err != nil {
			return fmt.Errorf("postgres ping failed: %w", err)
		}
		return nil
	}
	pingCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		return fmt.Errorf("postgres ping failed: %w", err)
	}
	return nil
}

func Health(ctx context.Context, db *sql.DB) error {
	return Ping(ctx, db, FromEnv().PingTimeout)
}
