// Thin alias shim: the shared HTTP client moved to internal/apiclient
// (openspec add-mcp-server — the `testo mcp` server package wraps the SAME
// client instead of duplicating the transport). The aliases keep every
// existing call site in package main compiling unchanged: `client` IS
// apiclient.Client, method sets included.
package main

import (
	"time"

	"github.com/burgdev/testorama/internal/apiclient"
)

type (
	client      = apiclient.Client
	apiError    = apiclient.APIError
	counts      = apiclient.Counts
	testRunView = apiclient.TestRunView
	batchResult = apiclient.BatchResult
)

const maxResponseBytes = apiclient.MaxResponseBytes

// newClient builds the shared client for one server origin.
func newClient(base, apiKey string, timeout time.Duration) *client {
	return apiclient.New(base, apiKey, timeout)
}
