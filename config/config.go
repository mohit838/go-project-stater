package config

import (
	"errors"
	"os"
)

type Cfg struct {
	AppEnv     string
	AppName    string
	AppVersion string
	AppPort    string
	AppDebug   bool
	GRPCPort   string
	LogLevel   string

	JWTSecret          string
	JWTIssuer          string
	AccessTokenMinutes int
	RefreshTokenHours  int

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBURL      string

	PostgresHost     string
	PostgresPort     int
	PostgresUser     string
	PostgresPassword string
	PostgresDB       string
	PostgresURL      string
	PostgresSSLMode  string
	PostgresTimeZone string

	MySQLHost     string
	MySQLPort     int
	MySQLUser     string
	MySQLPassword string
	MySQLDB       string
	MySQLDSN      string

	RedisHost     string
	RedisPort     string
	RedisUser     string
	RedisPassword string
	RedisDB       int
	RedisURL      string

	MongoHost     string
	MongoPort     string
	MongoUser     string
	MongoPassword string
	MongoDB       string
	MongoURL      string

	MinIOEndpoint  string
	MinIOAccessKey string
	MinIOSecretKey string
	MinIOBucket    string
	MinIORegion    string
	MinIOUseSSL    bool

	S3Endpoint       string
	S3AccessKey      string
	S3SecretKey      string
	S3Bucket         string
	S3Region         string
	S3ForcePathStyle bool
	S3EnsureBucket   bool

	RabbitMQURL      string
	RabbitMQHost     string
	RabbitMQPort     int
	RabbitMQUser     string
	RabbitMQPassword string
	RabbitMQVHost    string
}

func LoadConfig(path string) (Cfg, error) {
	return loadConfig(path, false)
}

func LoadConfigOverride(path string) (Cfg, error) {
	return loadConfig(path, true)
}

func loadConfig(path string, override bool) (Cfg, error) {
	if path != "" {
		if err := loadEnvFile(path, override); err != nil && !errors.Is(err, os.ErrNotExist) {
			return Cfg{}, err
		}
	}

	cfg := Cfg{
		AppEnv:     String("APP_ENV", "development"),
		AppName:    String("APP_NAME", "go-service"),
		AppVersion: String("APP_VERSION", ""),
		AppPort:    String("APP_PORT", "8080"),
		AppDebug:   Bool("APP_DEBUG", false),
		GRPCPort:   String("GRPC_PORT", "8584"),
		LogLevel:   String("APP_LOG_LEVEL", String("LOG_LEVEL", "info")),

		JWTSecret:          String("JWT_SECRET", "local-dev-secret-change-me"),
		JWTIssuer:          String("JWT_ISSUER", String("APP_NAME", "go-service")),
		AccessTokenMinutes: Int("ACCESS_TOKEN_MINUTES", 15),
		RefreshTokenHours:  Int("REFRESH_TOKEN_HOURS", 168),

		DBHost:     String("DB_HOST", String("POSTGRES_HOST", "")),
		DBPort:     String("DB_PORT", String("POSTGRES_PORT", "")),
		DBUser:     String("DB_USER", String("POSTGRES_USER", "")),
		DBPassword: String("DB_PASSWORD", String("POSTGRES_PASSWORD", "")),
		DBName:     String("DB_NAME", String("POSTGRES_DB", "")),
		DBURL:      String("DATABASE_URL", String("DB_URL", "")),

		PostgresHost:     String("POSTGRES_HOST", String("DB_HOST", "localhost")),
		PostgresPort:     Int("POSTGRES_PORT", Int("DB_PORT", 5432)),
		PostgresUser:     String("POSTGRES_USER", String("DB_USER", "postgres")),
		PostgresPassword: String("POSTGRES_PASSWORD", String("DB_PASSWORD", "")),
		PostgresDB:       String("POSTGRES_DB", String("DB_NAME", "appdb")),
		PostgresURL:      String("DATABASE_URL", String("POSTGRES_URL", "")),
		PostgresSSLMode:  String("POSTGRES_SSLMODE", "disable"),
		PostgresTimeZone: String("POSTGRES_TIMEZONE", "UTC"),

		MySQLHost:     String("MYSQL_HOST", "localhost"),
		MySQLPort:     Int("MYSQL_PORT", 3306),
		MySQLUser:     String("MYSQL_USER", "root"),
		MySQLPassword: String("MYSQL_PASSWORD", ""),
		MySQLDB:       String("MYSQL_DB", "appdb"),
		MySQLDSN:      String("MYSQL_DSN", ""),

		RedisHost:     String("REDIS_HOST", "localhost"),
		RedisPort:     String("REDIS_PORT", "6379"),
		RedisUser:     String("REDIS_USER", ""),
		RedisPassword: String("REDIS_PASSWORD", ""),
		RedisDB:       Int("REDIS_DB", 0),
		RedisURL:      String("REDIS_URL", ""),

		MongoHost:     String("MONGO_HOST", "localhost"),
		MongoPort:     String("MONGO_PORT", "27017"),
		MongoUser:     String("MONGO_USER", ""),
		MongoPassword: String("MONGO_PASSWORD", ""),
		MongoDB:       String("MONGO_DB", "appdb"),
		MongoURL:      String("MONGO_URL", "mongodb://localhost:27017/appdb"),

		MinIOEndpoint:  String("MINIO_ENDPOINT", String("S3_ENDPOINT", "")),
		MinIOAccessKey: String("MINIO_ACCESS_KEY", String("S3_ACCESS_KEY", "")),
		MinIOSecretKey: String("MINIO_SECRET_KEY", String("S3_SECRET_KEY", "")),
		MinIOBucket:    String("MINIO_BUCKET", String("S3_BUCKET", "")),
		MinIORegion:    String("MINIO_REGION", String("S3_REGION", "us-east-1")),
		MinIOUseSSL:    Bool("MINIO_USE_SSL", Bool("S3_USE_SSL", false)),

		S3Endpoint:       String("S3_ENDPOINT", String("MINIO_ENDPOINT", "")),
		S3AccessKey:      String("S3_ACCESS_KEY", String("MINIO_ACCESS_KEY", "")),
		S3SecretKey:      String("S3_SECRET_KEY", String("MINIO_SECRET_KEY", "")),
		S3Bucket:         String("S3_BUCKET", String("MINIO_BUCKET", "")),
		S3Region:         String("S3_REGION", String("MINIO_REGION", "us-east-1")),
		S3ForcePathStyle: Bool("S3_FORCE_PATH_STYLE", true),
		S3EnsureBucket:   Bool("S3_ENSURE_BUCKET", false),

		RabbitMQURL:      String("RABBITMQ_URL", ""),
		RabbitMQHost:     String("RABBITMQ_HOST", "localhost"),
		RabbitMQPort:     Int("RABBITMQ_PORT", 5672),
		RabbitMQUser:     String("RABBITMQ_USER", "guest"),
		RabbitMQPassword: String("RABBITMQ_PASSWORD", "guest"),
		RabbitMQVHost:    String("RABBITMQ_VHOST", "/"),
	}

	if cfg.DBURL == "" {
		cfg.DBURL = cfg.PostgresURL
	}
	return cfg, nil
}

func MustLoadConfig(path string) Cfg {
	cfg, err := LoadConfig(path)
	if err != nil {
		panic(err)
	}
	return cfg
}

func MustLoadConfigOverride(path string) Cfg {
	cfg, err := LoadConfigOverride(path)
	if err != nil {
		panic(err)
	}
	return cfg
}
