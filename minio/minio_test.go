package minio

import (
	"context"
	"strings"
	"testing"

	"github.com/mohit838/go-project-stater/config"
)

func TestNewClientValidatesRequiredConfig(t *testing.T) {
	_, err := NewClient(context.Background(), Config{})
	if err == nil || !strings.Contains(err.Error(), "endpoint is required") {
		t.Fatalf("expected endpoint error, got %v", err)
	}

	_, err = NewClient(context.Background(), Config{Endpoint: "localhost:9000"})
	if err == nil || !strings.Contains(err.Error(), "access key is required") {
		t.Fatalf("expected access key error, got %v", err)
	}

	_, err = NewClient(context.Background(), Config{Endpoint: "localhost:9000", AccessKey: "user"})
	if err == nil || !strings.Contains(err.Error(), "secret key is required") {
		t.Fatalf("expected secret key error, got %v", err)
	}
}

func TestFromConfigPrefersS3Values(t *testing.T) {
	cfg := FromConfig(testConfig())
	if cfg.Endpoint != "localhost:9000" {
		t.Fatalf("Endpoint = %q", cfg.Endpoint)
	}
	if cfg.AccessKey != "s3-access" {
		t.Fatalf("AccessKey = %q", cfg.AccessKey)
	}
	if !cfg.UseSSL {
		t.Fatal("UseSSL = false")
	}
}

func testConfig() config.Cfg {
	return config.Cfg{
		S3Endpoint:       "https://localhost:9000",
		S3AccessKey:      "s3-access",
		S3SecretKey:      "s3-secret",
		S3Bucket:         "bucket",
		S3Region:         "us-east-1",
		MinIOEndpoint:    "http://localhost:9001",
		MinIOAccessKey:   "minio-access",
		MinIOSecretKey:   "minio-secret",
		MinIOBucket:      "minio-bucket",
		MinIORegion:      "us-east-2",
		S3ForcePathStyle: true,
	}
}
