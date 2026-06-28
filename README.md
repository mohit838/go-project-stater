# Go Project Stater

Small Go utility packages for service startup work: config loading, database clients, storage clients, common queries, and API responses.

This is one repo with many separate Go packages. Users install only the utility package they need:

```bash
go get github.com/mohit838/go-project-stater/config
go get github.com/mohit838/go-project-stater/postgres
go get github.com/mohit838/go-project-stater/redis
```

You do not need to use everything together.

## 1. Config Loader

Use this when your app has one `.env` file and you want one `cfg` object like your auth service.

### Step 1: Install

```bash
go get github.com/mohit838/go-project-stater/config
```

### Step 2: Add env

```env
APP_NAME=auth-service
APP_ENV=local
APP_PORT=8080
APP_DEBUG=true
GRPC_PORT=8584

DATABASE_URL=postgres://user:password@localhost:5432/appdb?sslmode=disable
REDIS_URL=redis://user:password@localhost:6379/0
MONGO_URL=mongodb://user:password@localhost:27017/auth_log_db?authSource=admin
MONGO_DB=auth_log_db

S3_ENDPOINT=http://localhost:9000
S3_BUCKET=app-bucket
S3_ACCESS_KEY=minio-user
S3_SECRET_KEY=minio-password
S3_REGION=us-east-1
```

### Step 3: Load config

```go
package main

import (
	"log"

	"github.com/mohit838/go-project-stater/config"
)

func main() {
	cfg, err := config.LoadConfig("./.env")
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("App: %s | Env: %s | Port: %s", cfg.AppName, cfg.AppEnv, cfg.AppPort)
}
```

If the file is missing, defaults are still returned. If the file exists but cannot be parsed, an error is returned.

By default, existing OS environment variables win over file values. If you want the file to override existing values:

```go
cfg, err := config.LoadConfigOverride("./.env")
```

## 2. Postgres Only

### Step 1: Install

```bash
go get github.com/mohit838/go-project-stater/postgres
```

### Step 2: Import

```go
import "github.com/mohit838/go-project-stater/config"
import "github.com/mohit838/go-project-stater/postgres"
```

### Step 3: Add env

```env
DATABASE_URL=postgres://user:password@localhost:5432/appdb?sslmode=disable
POSTGRES_TIMEZONE=UTC
```

### Step 4: Use loaded config

```go
cfg, err := config.LoadConfig("./.env")
if err != nil {
	log.Fatal(err)
}

db, err := postgres.ConnectConfig(context.Background(), cfg)
if err != nil {
	log.Fatal(err)
}
defer db.Close()

if err := postgres.Ping(context.Background(), db, 5*time.Second); err != nil {
	log.Fatal(err)
}
```

### Step 5: Or use env directly

```go
db, err := postgres.ConnectFromEnv(context.Background())
```

Postgres also sets the session timezone. Default is `UTC`; override with:

```env
POSTGRES_TIMEZONE=UTC
```

## 3. MySQL Only

### Step 1: Install

```bash
go get github.com/mohit838/go-project-stater/mysql
```

### Step 2: Import

```go
import "github.com/mohit838/go-project-stater/config"
import "github.com/mohit838/go-project-stater/mysql"
```

### Step 3: Add env

```env
MYSQL_DSN=user:password@tcp(localhost:3306)/appdb?parseTime=true
```

### Step 4: Use loaded config

```go
cfg, err := config.LoadConfig("./.env")
if err != nil {
	log.Fatal(err)
}

db, err := mysql.ConnectConfig(context.Background(), cfg)
if err != nil {
	log.Fatal(err)
}
defer db.Close()
```

Or use env directly:

```go
db, err := mysql.ConnectFromEnv(context.Background())
```

## 4. Redis Only

### Step 1: Install

```bash
go get github.com/mohit838/go-project-stater/redis
```

### Step 2: Import

```go
import "github.com/mohit838/go-project-stater/config"
import "github.com/mohit838/go-project-stater/redis"
```

### Step 3: Add env

```env
REDIS_URL=redis://user:password@localhost:6379/0
```

### Step 4: Use loaded config

```go
cfg, err := config.LoadConfig("./.env")
if err != nil {
	log.Fatal(err)
}

rdb, err := redis.ConnectConfig(context.Background(), cfg)
if err != nil {
	log.Fatal(err)
}
defer rdb.Close()

if err := redis.Ping(context.Background(), rdb, 5*time.Second); err != nil {
	log.Fatal(err)
}
```

Or use env directly:

```go
rdb, err := redis.ConnectFromEnv(context.Background())
```

## 5. MongoDB Only

### Step 1: Install

```bash
go get github.com/mohit838/go-project-stater/mongo
```

### Step 2: Import

```go
import "github.com/mohit838/go-project-stater/config"
import "github.com/mohit838/go-project-stater/mongo"
```

### Step 3: Add env

```env
MONGO_URL=mongodb://user:password@localhost:27017/auth_log_db?authSource=admin
MONGO_DB=auth_log_db
```

### Step 4: Use loaded config

```go
cfg, err := config.LoadConfig("./.env")
if err != nil {
	log.Fatal(err)
}

client, mongoDB, err := mongo.ConnectConfig(context.Background(), cfg)
if err != nil {
	log.Fatal(err)
}
defer client.Disconnect(context.Background())

logs := mongoDB.Collection("auth_logs")
_ = logs
```

Or use env directly:

```go
client, mongoDB, err := mongo.ConnectFromEnv(context.Background())
```

## 6. MinIO / S3 Only

### Step 1: Install

```bash
go get github.com/mohit838/go-project-stater/minio
```

### Step 2: Import

```go
import "github.com/mohit838/go-project-stater/config"
import "github.com/mohit838/go-project-stater/minio"
```

### Step 3: Add env

```env
S3_ENDPOINT=http://localhost:9000
S3_BUCKET=app-bucket
S3_ACCESS_KEY=minio-user
S3_SECRET_KEY=minio-password
S3_REGION=us-east-1
S3_FORCE_PATH_STYLE=true
S3_ENSURE_BUCKET=false
```

### Step 4: Use loaded config

```go
cfg, err := config.LoadConfig("./.env")
if err != nil {
	log.Fatal(err)
}

s3, err := minio.ConnectConfig(context.Background(), cfg)
if err != nil {
	log.Fatal(err)
}

if err := minio.Ping(context.Background(), s3, cfg.S3Bucket); err != nil {
	log.Fatal(err)
}
```

Create bucket only when the service has permission:

```env
S3_ENSURE_BUCKET=true
```

Or use env directly:

```go
s3, err := minio.ConnectFromEnv(context.Background())
```

## 7. RabbitMQ Only

### Step 1: Install

```bash
go get github.com/mohit838/go-project-stater/rabbitmq
```

### Step 2: Import

```go
import "github.com/mohit838/go-project-stater/config"
import "github.com/mohit838/go-project-stater/rabbitmq"
```

### Step 3: Add env

```env
RABBITMQ_URL=amqp://guest:guest@localhost:5672/
```

### Step 4: Use loaded config

```go
cfg, err := config.LoadConfig("./.env")
if err != nil {
	log.Fatal(err)
}

conn, err := rabbitmq.ConnectConfig(context.Background(), cfg)
if err != nil {
	log.Fatal(err)
}
defer conn.Close()

if err := rabbitmq.Ping(context.Background(), conn); err != nil {
	log.Fatal(err)
}
```

Or use env directly:

```go
conn, err := rabbitmq.ConnectFromEnv(context.Background())
```

## 8. Common SQL Queries

### Step 1: Install

```bash
go get github.com/mohit838/go-project-stater/query
```

### Step 2: Import

```go
import "github.com/mohit838/go-project-stater/query"
```

### Step 3: Use

```go
type User struct {
	ID       int64
	Email    string
	Username string
}

users, err := query.NewSQLRepository(db, "users", []string{"id", "email", "username"}, func(rows *sql.Rows) (User, error) {
	var user User
	err := rows.Scan(&user.ID, &user.Email, &user.Username)
	return user, err
})
if err != nil {
	log.Fatal(err)
}

all, err := users.GetAll(ctx)
byID, err := users.GetByID(ctx, 1)
byEmail, err := users.GetByEmail(ctx, "demo@example.com")
byUsername, err := users.GetByUsername(ctx, "demo")
byField, err := users.GetByField(ctx, "phone", "+8801000000000")
```

For MySQL:

```go
users.Dialect = query.DialectMySQL
```

## 9. Common Mongo Queries

### Step 1: Install

```bash
go get github.com/mohit838/go-project-stater/query
```

### Step 2: Use

```go
type User struct {
	ID       primitive.ObjectID `bson:"_id" json:"id"`
	Email    string             `bson:"email" json:"email"`
	Username string             `bson:"username" json:"username"`
}

users, err := query.NewMongoRepository[User](mongoDB.Collection("users"))
if err != nil {
	log.Fatal(err)
}

all, err := users.GetAll(ctx)
byID, err := users.GetByID(ctx, id)
byEmail, err := users.GetByEmail(ctx, "demo@example.com")
byUsername, err := users.GetByUsername(ctx, "demo")
byField, err := users.GetByField(ctx, "phone", "+8801000000000")
```

## 10. HTTP Response Helpers

### Step 1: Install

```bash
go get github.com/mohit838/go-project-stater/response
```

### Step 2: Import

```go
import "github.com/mohit838/go-project-stater/response"
```

### Step 3: Success response

```go
response.Success(w, http.StatusOK, "user loaded", user)
```

### Step 4: Error response

```go
response.Error(w, http.StatusBadRequest, "invalid request", err.Error())
```

### Step 5: Generic response value

```go
res := response.OK(user, "user loaded")

status, fail := response.Fail[any](
	"USER_NOT_FOUND",
	"user was not found",
	http.StatusNotFound,
	nil,
)
```

## 11. Auth-Service Style Startup

This matches the pattern from your auth service: load config once, then use only the utils you need.

```go
func main() {
	ctx := context.Background()

	cfg, err := config.LoadConfig("./.env")
	if err != nil {
		log.Fatal(err)
	}

	db, err := postgres.ConnectConfig(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	log.Println("PostgreSQL connected")

	mongoClient, mongoDB, err := mongo.ConnectConfig(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer mongoClient.Disconnect(ctx)
	log.Println("MongoDB connected:", mongoDB.Name())

	redisClient, err := redis.ConnectConfig(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer redisClient.Close()
	log.Println("Redis connected")

	minioClient, err := minio.ConnectConfig(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	_ = minioClient
	log.Println("MinIO connected:", cfg.S3Bucket)
}
```

## Development

```bash
go test ./...
go run ./examples/testproject
```
