// export_test.go — the bridge between this package's two test packages
// (fix-server-battery-bound R-B3, design 5a): the env boot wrapper and its
// counts live in package server (env_boot_test.go), where the twelve
// in-package roots reach them unexported; the bridge hands them to package
// server_test, whose newEnv and twenty roots call them. A test file of
// package server: no production file is touched.
package server

import (
	"time"

	"github.com/burgdev/testorama/internal/auth"
)

var (
	// OpenEnvDB opens a test environment's SQLite database: a copy of the
	// template on a path that does not exist, the file as it is on one
	// that does (env_boot_test.go).
	OpenEnvDB = openEnvDB
	// EnvBootCounts answers the boots through the wrapper and those that
	// found no schema.
	EnvBootCounts = envBootCounts
	// EnvBootReport is the counts' log line.
	EnvBootReport = envBootReport
	// EnvBootCheck is TestMain's post-run check: an error when a boot
	// through the wrapper found no schema outside the opt-out.
	EnvBootCheck = envBootCheck
	// ShellSkipCheck is TestMain's post-run check for the shell-reading
	// tests (openspec fix-server-red-set-2, R2;
	// it_security_usercontent_test.go, skipWithoutBundle): an error when
	// the bundle is embedded and one skipped for want of it.
	ShellSkipCheck = shellSkipCheck
	// SkipWithoutBundle is the counted skip for a shell-reading test of
	// package server_test (openspec fix-micro-2026-12-06, items 2 and 3):
	// a no-op in a binary that carries the bundle, else one counted skip
	// by the named reason, naming the remedy (skipWithoutBundle).
	SkipWithoutBundle = skipWithoutBundle
	// ShellSkipReport is the clause the counts' line carries for those
	// skips when the bundle is absent (empty when it is embedded).
	ShellSkipReport = shellSkipReport
	// SwapOIDCProvider replaces the server's OIDC relying party with a
	// FRESH one — the two-replica pin (openspec add-oidc-state-store,
	// P13): the second provider, over the same database and pepper, takes
	// the callback the first one's start minted, as another replica would.
	SwapOIDCProvider = swapOIDCProvider
	// ServeUINotBuilt is the build notice's handler: a binary that carries
	// the bundle never routes to it (openspec add-page-titles, its title).
	ServeUINotBuilt = (*Server).serveUINotBuilt
	// SetColdLogClock moves the error writer's minute for a cell (openspec
	// fix-cold-read-503, R5): the clock the writer's cold storage line is
	// rated against (nil: time.Now again). The cell that reads the minute
	// is server_test's (it_cold_test.go, S4); the field is this package's.
	SetColdLogClock = setColdLogClock
)

// setColdLogClock is SetColdLogClock's body: the unexported field is this
// package's alone.
func setColdLogClock(s *Server, now func() time.Time) {
	if now == nil {
		now = time.Now
	}
	s.coldLine.now = now
}

// swapOIDCProvider is SwapOIDCProvider's body: the unexported field is
// this package's alone.
func swapOIDCProvider(s *Server, p *auth.OIDCProvider) { s.oidc = p }
