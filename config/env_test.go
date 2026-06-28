package config

import "testing"

func TestEnvHelpers(t *testing.T) {
	t.Setenv("APP_STRING", " value ")
	t.Setenv("APP_INT", "42")
	t.Setenv("APP_BOOL", "true")
	t.Setenv("APP_BAD_INT", "nope")

	if got := String("APP_STRING", "fallback"); got != "value" {
		t.Fatalf("String() = %q", got)
	}
	if got := Int("APP_INT", 1); got != 42 {
		t.Fatalf("Int() = %d", got)
	}
	if got := Bool("APP_BOOL", false); !got {
		t.Fatalf("Bool() = false")
	}
	if got := Int("APP_BAD_INT", 7); got != 7 {
		t.Fatalf("bad Int() fallback = %d", got)
	}
}
