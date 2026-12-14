package server

import (
	"log/slog"
	"net/http"
	"testing"
	"time"
)

// TestMCPSessionRateLimitDefaultZeroUses240 pins the production default
// (openspec fix-test-mechanics-batch-5, Item 3) at a frozen clock: both
// MCPSessionRatePerMin == 0 and negative values fail safely to mcpPerMin
// (240/min), allowing 240 calls for session:a at a single instant, denying
// the 241st with retryAfter > 0, and leaving session:b untouched.
func TestMCPSessionRateLimitDefaultZeroUses240(t *testing.T) {
	t.Parallel()
	if mcpPerMin != 240 {
		t.Fatalf("mcpPerMin = %d, want 240", mcpPerMin)
	}
	frozen := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name string
		opt  int
	}{
		{"zero_default", 0},
		{"negative_failsafe", -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := &Server{
				log: slog.Default(),
				opt: Options{MCPSessionRatePerMin: tc.opt},
			}
			s.routesMCP(http.NewServeMux())
			if s.mcp == nil || s.mcp.limiter == nil {
				t.Fatal("routesMCP left mcp plane or limiter nil")
			}
			if s.mcp.perMin != 240 {
				t.Fatalf("s.mcp.perMin = %d, want 240", s.mcp.perMin)
			}
			for i := range 240 {
				if ok, wait := s.mcp.limiter.Allow("session:a", frozen); !ok {
					t.Fatalf("call %d/240 denied at frozen clock (wait=%v)", i+1, wait)
				}
			}
			if ok, wait := s.mcp.limiter.Allow("session:a", frozen); ok || wait <= 0 {
				t.Fatalf("call 241/240 = (ok=%v, wait=%v), want denied with retryAfter > 0", ok, wait)
			}
			if ok, wait := s.mcp.limiter.Allow("session:b", frozen); !ok {
				t.Fatalf("sibling session:b denied while session:a exhausted (wait=%v)", wait)
			}
		})
	}
}
