package config

import (
	"strings"
	"testing"
)

// TESTORAMA_API_VERSION (spec 10 project default): unknown versions fail
// startup loudly; removed/supported/empty pass.
func TestAPIVersionEnvValidation(t *testing.T) {
	t.Setenv("TESTORAMA_API_VERSION", "1999-01-01")
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "TESTORAMA_API_VERSION") {
		t.Fatalf("unknown version must fail loudly, got %v", err)
	}

	t.Setenv("TESTORAMA_API_VERSION", "latest")
	c, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if c.APIVersion != "latest" {
		t.Fatalf("APIVersion = %q", c.APIVersion)
	}

	t.Setenv("TESTORAMA_API_VERSION", "")
	c, err = FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if c.APIVersion != "" {
		t.Fatalf("default should be empty (= serve latest), got %q", c.APIVersion)
	}
}
