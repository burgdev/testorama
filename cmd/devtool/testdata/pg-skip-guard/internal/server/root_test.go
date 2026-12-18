package server

import (
	"context"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// postgresRunForTest is the server package's root.
func postgresRunForTest() (*postgres.PostgresContainer, error) {
	return postgres.Run(context.Background(), "postgres:17-alpine")
}
