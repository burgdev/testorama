package full

import (
	"testing"
)

// TESTORAMA_IP_RATE_PER_MIN plumbs auth.IPRatePerMin (the pre-auth
// per-IP cap) through Serve: unset = 0 (default 120/min), negative =
// off, integer = that cap, garbage = fail loud (openspec
// add-test-strategy layer 1 — the journey suite is a busy loopback
// client and needs the off switch; production sizing stays in config).
func TestIPRatePerMinFromEnv(t *testing.T) {
	cases := []struct {
		name string
		val  string
		want int
		err  bool
	}{
		{"unset → default", "", 0, false},
		{"explicit cap", "600", 600, false},
		{"negative = off", "-1", -1, false},
		{"spaces trim", " 300 ", 300, false},
		{"garbage fails loud", "lots", 0, true},
		{"float fails loud", "1.5", 0, true},
	}
	t.Setenv("TESTORAMA_IP_RATE_PER_MIN", "0") // neutral start; every case overrides
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TESTORAMA_IP_RATE_PER_MIN", tc.val)
			got, err := ipRatePerMinFromEnv()
			if tc.err {
				if err == nil {
					t.Fatalf("val %q: expected an error, got %d", tc.val, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("val %q: unexpected error: %v", tc.val, err)
			}
			if got != tc.want {
				t.Fatalf("val %q: got %d, want %d", tc.val, got, tc.want)
			}
		})
	}
}
