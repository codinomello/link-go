package config

import "testing"

func TestGetEnv(t *testing.T) {
	t.Setenv("TEST_PORT", "9090")

	if got := getEnv("TEST_PORT", "8080"); got != "9090" {
		t.Errorf("got %q, want %q", got, "9090")
	}

	t.Setenv("TEST_PORT", "")

	if got := getEnv("TEST_PORT", "8080"); got != "8080" {
		t.Errorf("got %q, want %q", got, "8080")
	}
}
