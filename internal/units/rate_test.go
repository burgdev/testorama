package units

import (
	"strconv"
	"testing"
)

// TestRateTenth: rounded down, never to the nearest (openspec
// fix-rounding-csv-tui).
func TestRateTenth(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		passed, total float64
		want          string
	}{
		{1999, 2000, "99.9"},
		{9999, 10000, "99.9"},
		{2000, 2000, "100.0"},
		{57, 100, "57.0"},
		{0, 1000, "0.0"},
	} {
		if got := RateTenth(tc.passed / tc.total); got != tc.want {
			t.Errorf("RateTenth(%v/%v) = %q, want %q", tc.passed, tc.total, got, tc.want)
		}
	}
}

// TestRateTenthExactTenths: a ratio that is exactly a tenth of a percent
// prints as itself, which is why no epsilon rides the floor (R2).
func TestRateTenthExactTenths(t *testing.T) {
	t.Parallel()
	for m := range 1001 {
		want := strconv.Itoa(m/10) + "." + strconv.Itoa(m%10)
		if got := RateTenth(float64(m) / 1000); got != want {
			t.Errorf("RateTenth(%d/1000) = %q, want %q", m, got, want)
		}
	}
}
