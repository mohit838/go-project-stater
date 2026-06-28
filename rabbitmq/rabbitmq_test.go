package rabbitmq

import "testing"

func TestDSN(t *testing.T) {
	cfg := Config{Host: "localhost", Port: 5672, User: "guest", Password: "guest", VHost: "/"}
	if got := cfg.DSN(); got != "amqp://guest:guest@localhost:5672/" {
		t.Fatalf("DSN() = %q", got)
	}
	cfg.URL = "amqp://custom"
	if got := cfg.DSN(); got != cfg.URL {
		t.Fatalf("URL DSN() = %q", got)
	}
}
