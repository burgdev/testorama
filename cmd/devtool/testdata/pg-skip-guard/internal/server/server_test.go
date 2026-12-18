package server

import "testing"

// The battery's package: its gated test reaches the root of root_test.go
// through two hops (test -> dbStart -> pgRoot -> postgres.Run).
func TestServerGated(t *testing.T) { dbStart(t) }

func dbStart(t *testing.T) { pgRoot(t) }

func pgRoot(t *testing.T) {
	c, err := postgresRunForTest()
	if err != nil {
		t.Skipf("docker/Postgres unavailable — server leg skipped: %v", err)
	}
	_ = c
}

func TestServerPlain(t *testing.T) {}
