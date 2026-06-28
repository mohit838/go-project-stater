package mongo

import (
	"context"
	"fmt"
	"time"

	"github.com/mohit838/go-project-stater/config"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Config struct {
	URL         string
	Database    string
	PingTimeout time.Duration
}

func FromConfig(cfg config.Cfg) Config {
	return Config{
		URL:         cfg.MongoURL,
		Database:    cfg.MongoDB,
		PingTimeout: time.Duration(config.Int("MONGO_PING_TIMEOUT_SECONDS", 5)) * time.Second,
	}
}

func FromEnv() Config {
	return Config{
		URL:         config.String("MONGO_URL", "mongodb://localhost:27017/appdb"),
		Database:    config.String("MONGO_DB", "appdb"),
		PingTimeout: time.Duration(config.Int("MONGO_PING_TIMEOUT_SECONDS", 5)) * time.Second,
	}
}

func ConnectConfig(ctx context.Context, cfg config.Cfg) (*mongo.Client, *mongo.Database, error) {
	return Connect(ctx, FromConfig(cfg))
}

func Connect(ctx context.Context, cfg Config) (*mongo.Client, *mongo.Database, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(cfg.URL))
	if err != nil {
		return nil, nil, fmt.Errorf("mongo connect failed: %w", err)
	}
	if err := Ping(ctx, client, cfg.PingTimeout); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, nil, err
	}
	return client, client.Database(cfg.Database), nil
}

func ConnectFromEnv(ctx context.Context) (*mongo.Client, *mongo.Database, error) {
	return Connect(ctx, FromEnv())
}

func MustConnect(ctx context.Context, cfg Config) (*mongo.Client, *mongo.Database) {
	client, db, err := Connect(ctx, cfg)
	if err != nil {
		panic(err)
	}
	return client, db
}

func Ping(ctx context.Context, client *mongo.Client, timeout time.Duration) error {
	if client == nil {
		return fmt.Errorf("mongo ping failed: client is nil")
	}
	pingCtx := ctx
	cancel := func() {}
	if timeout > 0 {
		pingCtx, cancel = context.WithTimeout(ctx, timeout)
	}
	defer cancel()
	if err := client.Ping(pingCtx, nil); err != nil {
		return fmt.Errorf("mongo ping failed: %w", err)
	}
	return nil
}

func Health(ctx context.Context, client *mongo.Client) error {
	return Ping(ctx, client, FromEnv().PingTimeout)
}
