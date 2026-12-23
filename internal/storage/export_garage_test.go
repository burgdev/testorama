package storage

import "testing"

// export_garage_test.go hands the Garage bootstrap and the counting proxy
// to the external test package (the standard export_test pattern): the pack
// leg's e2e (s3_garage_packs_test.go) ingests through the real service over
// a real Garage, which an internal test file cannot (ingest imports this
// package).

// GarageEndpoint starts a disposable Garage and answers its S3 endpoint
// with the credentials set in the test's env.
func GarageEndpoint(t testing.TB) string { return garageS3(t) }

// NewCountingProxy is the leg's ledger-carrying reverse proxy.
func NewCountingProxy(t testing.TB, target string) *CountingProxy {
	return &CountingProxy{cp: newCountingProxy(t, target)}
}

// CountingProxy exposes the ledger's readings to the external package.
type CountingProxy struct{ cp *countingProxy }

func (c *CountingProxy) URL() string             { return c.cp.srv.URL }
func (c *CountingProxy) Count(method string) int { return c.cp.ledger.count(method) }
func (c *CountingProxy) Responses() []string {
	c.cp.ledger.mu.Lock()
	defer c.cp.ledger.mu.Unlock()
	return append([]string(nil), c.cp.ledger.responses...)
}
