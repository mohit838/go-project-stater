package rabbitmq

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/mohit838/go-project-stater/config"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Config struct {
	URL         string
	Host        string
	Port        int
	User        string
	Password    string
	VHost       string
	DialTimeout time.Duration
}

func FromConfig(cfg config.Cfg) Config {
	return Config{
		URL:         cfg.RabbitMQURL,
		Host:        cfg.RabbitMQHost,
		Port:        cfg.RabbitMQPort,
		User:        cfg.RabbitMQUser,
		Password:    cfg.RabbitMQPassword,
		VHost:       cfg.RabbitMQVHost,
		DialTimeout: time.Duration(config.Int("RABBITMQ_DIAL_TIMEOUT_SECONDS", 5)) * time.Second,
	}
}

func FromEnv() Config {
	return Config{
		URL:         config.String("RABBITMQ_URL", ""),
		Host:        config.String("RABBITMQ_HOST", "localhost"),
		Port:        config.Int("RABBITMQ_PORT", 5672),
		User:        config.String("RABBITMQ_USER", "guest"),
		Password:    config.String("RABBITMQ_PASSWORD", "guest"),
		VHost:       config.String("RABBITMQ_VHOST", "/"),
		DialTimeout: time.Duration(config.Int("RABBITMQ_DIAL_TIMEOUT_SECONDS", 5)) * time.Second,
	}
}

func ConnectConfig(ctx context.Context, cfg config.Cfg) (*amqp.Connection, error) {
	return Dial(ctx, FromConfig(cfg))
}

func (c Config) DSN() string {
	if c.URL != "" {
		return c.URL
	}
	u := &url.URL{
		Scheme: "amqp",
		User:   url.UserPassword(c.User, c.Password),
		Host:   fmt.Sprintf("%s:%d", c.Host, c.Port),
		Path:   c.VHost,
	}
	return u.String()
}

func Dial(ctx context.Context, cfg Config) (*amqp.Connection, error) {
	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("rabbitmq dial canceled: %w", ctx.Err())
	default:
	}
	timeout := cfg.DialTimeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	conn, err := amqp.DialConfig(cfg.DSN(), amqp.Config{
		Dial:      amqp.DefaultDial(timeout),
		Heartbeat: 10 * time.Second,
		Locale:    "en_US",
	})
	if err != nil {
		return nil, fmt.Errorf("rabbitmq dial failed: %w", err)
	}
	return conn, nil
}

func DialFromEnv(ctx context.Context) (*amqp.Connection, error) {
	return Dial(ctx, FromEnv())
}

func ConnectFromEnv(ctx context.Context) (*amqp.Connection, error) {
	return DialFromEnv(ctx)
}

func MustDial(ctx context.Context, cfg Config) *amqp.Connection {
	conn, err := Dial(ctx, cfg)
	if err != nil {
		panic(err)
	}
	return conn
}

func Ping(ctx context.Context, conn *amqp.Connection) error {
	select {
	case <-ctx.Done():
		return fmt.Errorf("rabbitmq ping canceled: %w", ctx.Err())
	default:
	}
	if conn == nil {
		return fmt.Errorf("rabbitmq ping failed: connection is nil")
	}
	if conn.IsClosed() {
		return fmt.Errorf("rabbitmq ping failed: connection is closed")
	}
	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("rabbitmq ping failed: %w", err)
	}
	if err := ch.Close(); err != nil {
		return fmt.Errorf("rabbitmq ping close channel failed: %w", err)
	}
	return nil
}

func Health(ctx context.Context, conn *amqp.Connection) error {
	return Ping(ctx, conn)
}
