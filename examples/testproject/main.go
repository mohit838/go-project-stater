package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/mohit838/go-project-stater/config"
	"github.com/mohit838/go-project-stater/minio"
	"github.com/mohit838/go-project-stater/mongo"
	"github.com/mohit838/go-project-stater/mysql"
	"github.com/mohit838/go-project-stater/postgres"
	"github.com/mohit838/go-project-stater/rabbitmq"
	"github.com/mohit838/go-project-stater/redis"
	"github.com/mohit838/go-project-stater/response"
)

type User struct {
	ID       int64  `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

func main() {
	cfg, err := config.LoadConfig("./.env")
	if err != nil {
		panic(err)
	}

	user := User{ID: 1, Email: "demo@example.com", Username: "demo"}
	ok := response.OK(user, "user loaded")
	notFoundStatus, notFound := response.Fail[any]("USER_NOT_FOUND", "user was not found", http.StatusNotFound, nil)

	body, _ := json.MarshalIndent(map[string]any{
		"postgres_host":    postgres.FromEnv().Host,
		"mysql_configured": mysql.FromEnv().ConnectionString() != "",
		"redis_addr":       redis.FromEnv().Host,
		"mongo_db":         mongo.FromEnv().Database,
		"loaded_app_name":  cfg.AppName,
		"s3_bucket":        minio.FromEnv().Bucket,
		"rabbitmq_host":    rabbitmq.FromEnv().Host,
		"ok_response":      ok,
		"error_status":     notFoundStatus,
		"error_response":   notFound,
		"postgres_db":      postgres.FromConfig(cfg).Database,
	}, "", "  ")
	fmt.Println(string(body))
}
