package redis

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/mohit838/go-project-stater/config"
	goredis "github.com/redis/go-redis/v9"
)

type Config struct {
	URL         string
	Host        string
	Port        int
	User        string
	Password    string
	DB          int
	PingTimeout time.Duration
}

func FromConfig(cfg config.Cfg) Config {
	return Config{
		URL:         cfg.RedisURL,
		Host:        cfg.RedisHost,
		Port:        redisPort(cfg.RedisPort),
		User:        cfg.RedisUser,
		Password:    cfg.RedisPassword,
		DB:          cfg.RedisDB,
		PingTimeout: time.Duration(config.Int("REDIS_PING_TIMEOUT_SECONDS", 5)) * time.Second,
	}
}

func redisPort(value string) int {
	if value == "" {
		return 6379
	}
	port, err := strconv.Atoi(value)
	if err != nil {
		return 6379
	}
	return port
}

func FromEnv() Config {
	return Config{
		URL:         config.String("REDIS_URL", ""),
		Host:        config.String("REDIS_HOST", "localhost"),
		Port:        config.Int("REDIS_PORT", 6379),
		User:        config.String("REDIS_USER", ""),
		Password:    config.String("REDIS_PASSWORD", ""),
		DB:          config.Int("REDIS_DB", 0),
		PingTimeout: time.Duration(config.Int("REDIS_PING_TIMEOUT_SECONDS", 5)) * time.Second,
	}
}

func ConnectConfig(ctx context.Context, cfg config.Cfg) (*goredis.Client, error) {
	return NewClient(ctx, FromConfig(cfg))
}

func NewClient(ctx context.Context, cfg Config) (*goredis.Client, error) {
	opts := &goredis.Options{
		Addr:     cfg.Host + ":" + strconv.Itoa(cfg.Port),
		Username: cfg.User,
		Password: cfg.Password,
		DB:       cfg.DB,
	}
	if cfg.URL != "" {
		parsed, err := goredis.ParseURL(cfg.URL)
		if err != nil {
			return nil, fmt.Errorf("redis parse url failed: %w", err)
		}
		opts = parsed
	}
	client := goredis.NewClient(opts)
	if err := Ping(ctx, client, cfg.PingTimeout); err != nil {
		client.Close()
		return nil, err
	}
	return client, nil
}

func NewClientFromEnv(ctx context.Context) (*goredis.Client, error) {
	return NewClient(ctx, FromEnv())
}

func ConnectFromEnv(ctx context.Context) (*goredis.Client, error) {
	return NewClientFromEnv(ctx)
}

func MustClient(ctx context.Context, cfg Config) *goredis.Client {
	client, err := NewClient(ctx, cfg)
	if err != nil {
		panic(err)
	}
	return client
}

func Ping(ctx context.Context, client *goredis.Client, timeout time.Duration) error {
	if client == nil {
		return fmt.Errorf("redis ping failed: client is nil")
	}
	pingCtx := ctx
	cancel := func() {}
	if timeout > 0 {
		pingCtx, cancel = context.WithTimeout(ctx, timeout)
	}
	defer cancel()
	if err := client.Ping(pingCtx).Err(); err != nil {
		return fmt.Errorf("redis ping failed: %w", err)
	}
	return nil
}

func Health(ctx context.Context, client *goredis.Client) error {
	return Ping(ctx, client, FromEnv().PingTimeout)
}
