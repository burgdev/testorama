package db

import (
	"context"
	"testing"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// startPG is the package's one root: its body calls postgres.Run.
func startPG(t *testing.T) *postgres.PostgresContainer {
	c, err := postgres.Run(context.Background(), "postgres:17-alpine")
	if err != nil {
		t.Skipf("docker/Postgres unavailable — skipped: %v", err)
	}
	return c
}

type env struct{}

// boot reaches the root through one call: a method is a call too.
func (e *env) boot(t *testing.T) { startPG(t) }

// TestPGParity is gated through the helper; gofmt keeps it on one line.
func TestPGParity(t *testing.T)  { startPG(t) }
func TestViaMethod(t *testing.T) { (&env{}).boot(t) }
func TestPlain(t *testing.T)     {}
