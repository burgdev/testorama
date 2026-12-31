// Package units parses human-readable byte sizes for import limits
// (openspec add-remote-import D4).
//
// Grammar: an optional decimal number (integer or fraction), optional
// whitespace, then an optional unit — b, kb, mb, gb, tb (case-insensitive,
// IEC 1024 steps; kib/mib/gib/tib accepted as aliases). A bare number means
// megabytes. "512kb" = 524288, "10" = 10485760, "2 GB" = 2147483648.
//
// RateTenth (rate.go) prints a pass rate for the readers outside the web.
package units

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Unit multipliers (IEC 1024). Order matters for Format.
var unitSteps = []struct {
	suffix string
	mul    int64
}{
	{"b", 1},
	{"kb", 1 << 10},
	{"mb", 1 << 20},
	{"gb", 1 << 30},
	{"tb", 1 << 40},
}

// ParseBytes parses a human byte size. Clean errors name the offending
// input; overflow is an error, never a wrapped negative value.
func ParseBytes(s string) (int64, error) {
	orig := s
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("invalid size %q: empty", orig)
	}
	num, rest := splitNumber(s)
	if num == "" {
		return 0, fmt.Errorf("invalid size %q: no number", orig)
	}
	unit := strings.ToLower(strings.TrimSpace(rest))
	mul := int64(1 << 20) // bare number = MB (spec)
	if unit != "" {
		mul = 0
		for _, u := range unitSteps {
			if unit == u.suffix || unit == u.suffix[:1]+"ib" { // kb | kib, mb | mib, …
				mul = u.mul
				break
			}
		}
		if mul == 0 {
			return 0, fmt.Errorf("invalid size %q: unknown unit %q (want b, kb, mb, gb or tb)", orig, rest)
		}
	}
	// Integer part and fraction are handled separately so large integer
	// inputs (e.g. MaxInt64 bytes) stay exact; only the fraction goes
	// through float64.
	intPart, fracPart, _ := strings.Cut(num, ".")
	n, err := strconv.ParseUint(intPart, 10, 64)
	if err != nil {
		if strings.Contains(err.Error(), "out of range") {
			return 0, fmt.Errorf("invalid size %q: overflows 64-bit", orig)
		}
		return 0, fmt.Errorf("invalid size %q: bad number %q", orig, num)
	}
	if fracPart != "" && strings.Trim(fracPart, "0") != "" {
		frac, ferr := strconv.ParseFloat("0."+fracPart, 64)
		if ferr != nil || frac < 0 || frac >= 1 {
			return 0, fmt.Errorf("invalid size %q: bad number %q", orig, num)
		}
		total := float64(n)*float64(mul) + frac*float64(mul)
		// float64(math.MaxInt64) rounds up to 2^63 in IEEE-754, so `>=`
		// refuses every value that would wrap int64(total) to MinInt64
		// (fix-codeql-first-sweep R5).
		if math.IsInf(total, 0) || total >= float64(math.MaxInt64) {
			return 0, fmt.Errorf("invalid size %q: overflows 64-bit", orig)
		}
		return int64(total), nil
	}
	if n > math.MaxInt64 || n > uint64(math.MaxInt64/int64(mul)) { //nolint:gosec // G115: mul is positive by the mul == 0 refusal above (a bare number is 1<<20, a unit one of the unitSteps constants), so the quotient is positive and fits, and n <= MaxInt64 is explicit ahead of it (fix-lint-gosec, R-LG-1; fix-codeql-first-sweep R5)
		return 0, fmt.Errorf("invalid size %q: overflows 64-bit", orig)
	}
	return int64(n) * mul, nil
}

// splitNumber splits leading digits (with at most one '.') from the rest.
func splitNumber(s string) (num, rest string) {
	i := 0
	for i < len(s) && (s[i] >= '0' && s[i] <= '9') {
		i++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && (s[i] >= '0' && s[i] <= '9') {
			i++
		}
	}
	return s[:i], s[i:]
}

// Format renders n in the largest unit that divides it exactly (bytes when
// nothing fits), so Format/Parse round-trip: ParseBytes(Format(n)) == n.
func Format(n int64) string {
	if n < 0 {
		return strconv.FormatInt(n, 10)
	}
	for i := len(unitSteps) - 1; i > 0; i-- {
		u := unitSteps[i]
		if n >= u.mul && n%u.mul == 0 {
			return strconv.FormatInt(n/u.mul, 10) + u.suffix
		}
	}
	return strconv.FormatInt(n, 10) + "b"
}
