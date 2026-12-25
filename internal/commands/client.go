// Thin alias shim: the shared HTTP client moved to internal/apiclient
// (package commands since add-thin-client)
// (openspec add-mcp-server — the `testo mcp` server package wraps the SAME
// client instead of duplicating the transport). The aliases keep every
// existing call site in package commands compiling unchanged: `client` IS
// apiclient.Client, method sets included.
package commands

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

// newClient builds the shared client for one server origin. The
// DebugTransport rides every client (add-cli-verbosity): below -vv its
// RoundTrip cost is one level check per request.
func newClient(base, apiKey string, timeout time.Duration) *client {
	c := apiclient.New(base, apiKey, timeout)
	c.SetTransport(DebugTransport{})
	return c
}

// Exported spellings for the fat-only command package (the query family
// and the URL-source lane build their own clients through the same
// factory) — thin-call-site code inside this package keeps the
// lowercase aliases above, byte-identical with the pre-split bodies.
type (
	Client      = apiclient.Client
	APIError    = apiclient.APIError
	Counts      = apiclient.Counts
	TestRunView = apiclient.TestRunView
	BatchResult = apiclient.BatchResult
	PinOutcome  = apiclient.PinOutcome
)

// NewClient is the exported factory (see newClient).
func NewClient(base, apiKey string, timeout time.Duration) *Client {
	c := apiclient.New(base, apiKey, timeout)
	c.SetTransport(DebugTransport{})
	return c
}
