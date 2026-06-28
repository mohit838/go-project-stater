package minio

import (
	"context"
	"fmt"
	"strings"

	miniogo "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/mohit838/go-project-stater/config"
)

type Config struct {
	Endpoint       string
	AccessKey      string
	SecretKey      string
	Bucket         string
	Region         string
	UseSSL         bool
	EnsureBucket   bool
	ForcePathStyle bool
}

func FromConfig(cfg config.Cfg) Config {
	endpoint := cfg.S3Endpoint
	if endpoint == "" {
		endpoint = cfg.MinIOEndpoint
	}
	return Config{
		Endpoint:       strings.TrimPrefix(strings.TrimPrefix(endpoint, "http://"), "https://"),
		AccessKey:      first(cfg.S3AccessKey, cfg.MinIOAccessKey),
		SecretKey:      first(cfg.S3SecretKey, cfg.MinIOSecretKey),
		Bucket:         first(cfg.S3Bucket, cfg.MinIOBucket),
		Region:         first(cfg.S3Region, cfg.MinIORegion),
		UseSSL:         strings.HasPrefix(endpoint, "https://") || cfg.MinIOUseSSL,
		EnsureBucket:   cfg.S3EnsureBucket,
		ForcePathStyle: cfg.S3ForcePathStyle,
	}
}

func FromEnv() Config {
	endpoint := config.String("S3_ENDPOINT", "localhost:9000")
	return Config{
		Endpoint:       strings.TrimPrefix(strings.TrimPrefix(endpoint, "http://"), "https://"),
		AccessKey:      config.String("S3_ACCESS_KEY", ""),
		SecretKey:      config.String("S3_SECRET_KEY", ""),
		Bucket:         config.String("S3_BUCKET", "app-bucket"),
		Region:         config.String("S3_REGION", "us-east-1"),
		UseSSL:         strings.HasPrefix(endpoint, "https://") || config.Bool("S3_USE_SSL", false),
		EnsureBucket:   config.Bool("S3_ENSURE_BUCKET", false),
		ForcePathStyle: config.Bool("S3_FORCE_PATH_STYLE", true),
	}
}

func ConnectConfig(ctx context.Context, cfg config.Cfg) (*miniogo.Client, error) {
	return NewClient(ctx, FromConfig(cfg))
}

func NewClient(ctx context.Context, cfg Config) (*miniogo.Client, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	client, err := miniogo.New(cfg.Endpoint, &miniogo.Options{
		Creds:        credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure:       cfg.UseSSL,
		Region:       cfg.Region,
		BucketLookup: bucketLookup(cfg.ForcePathStyle),
	})
	if err != nil {
		return nil, fmt.Errorf("minio client create failed: %w", err)
	}
	if cfg.EnsureBucket && cfg.Bucket != "" {
		if err := EnsureBucket(ctx, client, cfg.Bucket, cfg.Region); err != nil {
			return nil, err
		}
	}
	return client, nil
}

func (c Config) validate() error {
	if strings.TrimSpace(c.Endpoint) == "" {
		return fmt.Errorf("minio endpoint is required")
	}
	if strings.TrimSpace(c.AccessKey) == "" {
		return fmt.Errorf("minio access key is required")
	}
	if strings.TrimSpace(c.SecretKey) == "" {
		return fmt.Errorf("minio secret key is required")
	}
	return nil
}

func NewClientFromEnv(ctx context.Context) (*miniogo.Client, error) {
	return NewClient(ctx, FromEnv())
}

func ConnectFromEnv(ctx context.Context) (*miniogo.Client, error) {
	return NewClientFromEnv(ctx)
}

func MustClient(ctx context.Context, cfg Config) *miniogo.Client {
	client, err := NewClient(ctx, cfg)
	if err != nil {
		panic(err)
	}
	return client
}

func Ping(ctx context.Context, client *miniogo.Client, bucket string) error {
	if client == nil {
		return fmt.Errorf("minio ping failed: client is nil")
	}
	if bucket == "" {
		if _, err := client.ListBuckets(ctx); err != nil {
			return fmt.Errorf("minio ping failed: %w", err)
		}
		return nil
	}
	if _, err := client.BucketExists(ctx, bucket); err != nil {
		return fmt.Errorf("minio bucket check failed for %q: %w", bucket, err)
	}
	return nil
}

func Health(ctx context.Context, client *miniogo.Client) error {
	return Ping(ctx, client, FromEnv().Bucket)
}

func EnsureBucket(ctx context.Context, client *miniogo.Client, bucket, region string) error {
	if client == nil {
		return fmt.Errorf("minio ensure bucket failed: client is nil")
	}
	if bucket == "" {
		return fmt.Errorf("minio ensure bucket failed: bucket is empty")
	}
	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return fmt.Errorf("minio bucket check failed for %q: %w", bucket, err)
	}
	if exists {
		return nil
	}
	if err := client.MakeBucket(ctx, bucket, miniogo.MakeBucketOptions{Region: region}); err != nil {
		return fmt.Errorf("minio make bucket failed for %q: %w", bucket, err)
	}
	return nil
}

func bucketLookup(forcePathStyle bool) miniogo.BucketLookupType {
	if forcePathStyle {
		return miniogo.BucketLookupPath
	}
	return miniogo.BucketLookupAuto
}

func first(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
