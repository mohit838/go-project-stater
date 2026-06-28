package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"time"

	"github.com/mohit838/go-project-stater/config"

	_ "github.com/go-sql-driver/mysql"
)

type Config struct {
	DSN             string
	Host            string
	Port            int
	Database        string
	User            string
	Password        string
	ParseTime       bool
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	PingTimeout     time.Duration
}

func FromConfig(cfg config.Cfg) Config {
	return Config{
		DSN:             cfg.MySQLDSN,
		Host:            cfg.MySQLHost,
		Port:            cfg.MySQLPort,
		Database:        cfg.MySQLDB,
		User:            cfg.MySQLUser,
		Password:        cfg.MySQLPassword,
		ParseTime:       config.Bool("MYSQL_PARSE_TIME", true),
		MaxOpenConns:    config.Int("MYSQL_MAX_OPEN_CONNS", 25),
		MaxIdleConns:    config.Int("MYSQL_MAX_IDLE_CONNS", 5),
		ConnMaxLifetime: time.Duration(config.Int("MYSQL_CONN_MAX_LIFETIME_SECONDS", 300)) * time.Second,
		PingTimeout:     time.Duration(config.Int("MYSQL_PING_TIMEOUT_SECONDS", 5)) * time.Second,
	}
}

func FromEnv() Config {
	return Config{
		DSN:             config.String("MYSQL_DSN", ""),
		Host:            config.String("MYSQL_HOST", "localhost"),
		Port:            config.Int("MYSQL_PORT", 3306),
		Database:        config.String("MYSQL_DB", "appdb"),
		User:            config.String("MYSQL_USER", "root"),
		Password:        config.String("MYSQL_PASSWORD", ""),
		ParseTime:       config.Bool("MYSQL_PARSE_TIME", true),
		MaxOpenConns:    config.Int("MYSQL_MAX_OPEN_CONNS", 25),
		MaxIdleConns:    config.Int("MYSQL_MAX_IDLE_CONNS", 5),
		ConnMaxLifetime: time.Duration(config.Int("MYSQL_CONN_MAX_LIFETIME_SECONDS", 300)) * time.Second,
		PingTimeout:     time.Duration(config.Int("MYSQL_PING_TIMEOUT_SECONDS", 5)) * time.Second,
	}
}

func (c Config) ConnectionString() string {
	if c.DSN != "" {
		return c.DSN
	}
	values := url.Values{}
	values.Set("parseTime", fmt.Sprintf("%t", c.ParseTime))
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?%s", c.User, c.Password, c.Host, c.Port, c.Database, values.Encode())
}

func ConnectConfig(ctx context.Context, cfg config.Cfg) (*sql.DB, error) {
	return Open(ctx, FromConfig(cfg))
}

func Open(ctx context.Context, cfg Config) (*sql.DB, error) {
	db, err := sql.Open("mysql", cfg.ConnectionString())
	if err != nil {
		return nil, fmt.Errorf("mysql open failed: %w", err)
	}
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	if err := Ping(ctx, db, cfg.PingTimeout); err != nil {
		db.Close()
		return nil, err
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

func Ping(ctx context.Context, db *sql.DB, timeout time.Duration) error {
	if db == nil {
		return fmt.Errorf("mysql ping failed: db is nil")
	}
	if timeout <= 0 {
		if err := db.PingContext(ctx); err != nil {
			return fmt.Errorf("mysql ping failed: %w", err)
		}
		return nil
	}
	pingCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		return fmt.Errorf("mysql ping failed: %w", err)
	}
	return nil
}

func Health(ctx context.Context, db *sql.DB) error {
	return Ping(ctx, db, FromEnv().PingTimeout)
}
