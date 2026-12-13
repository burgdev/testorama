package units

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestParseBytesForms(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"1b", 1},
		{"1B", 1},
		{"512kb", 512 << 10},
		{"512KB", 512 << 10},
		{"512Kb", 512 << 10},
		{"512kB", 512 << 10},
		{"2 GB", 2 << 30},
		{"2gb", 2 << 30},
		{" 2GB ", 2 << 30},
		{"10", 10 << 20}, // bare number = MB (spec)
		{"0", 0},
		{"1", 1 << 20},
		{"1.5mb", 3 << 19},
		{"1.5", 3 << 19},             // bare fraction also MB
		{"1kib", 1 << 10},            // alias
		{"8388607tb", 8388607 << 40}, // 2^63 - 2^40: largest tb-exact value
		{"9223372036854775807 b", math.MaxInt64},
	}
	for _, c := range cases {
		t.Run(c.in, func(t *testing.T) {
			got, err := ParseBytes(c.in)
			if err != nil {
				t.Fatalf("ParseBytes(%q): %v", c.in, err)
			}
			if got != c.want {
				t.Fatalf("ParseBytes(%q) = %d, want %d", c.in, got, c.want)
			}
		})
	}
}

func TestParseBytesErrors(t *testing.T) {
	cases := []string{
		"",
		"   ",
		"abc",
		"kb",
		"10xb",
		"10 xb",
		"-5mb",
		"1..2mb",
		"1.2.3mb",
		"1 mb x",
		"9223372036854775808 b", // MaxInt64+1 bytes
		"8388608tb",             // 2^63 → overflow
		"9223372036854775808",   // bare but already > MaxInt64 before MB mul
		"1.5eb",
	}
	for _, c := range cases {
		t.Run(c, func(t *testing.T) {
			got, err := ParseBytes(c)
			if err == nil {
				t.Fatalf("ParseBytes(%q) = %d, want error", c, got)
			}
			if got != 0 {
				t.Fatalf("ParseBytes(%q) returned %d alongside error", c, got)
			}
		})
	}
	// Error text must name the offending input (clean errors, D4).
	_, err := ParseBytes("10xb")
	if err == nil || !strings.Contains(err.Error(), "10xb") {
		t.Fatalf("error should quote the input, got %v", err)
	}
}

func TestFormatRoundTrip(t *testing.T) {
	values := []int64{0, 1, 512, 512 << 10, 524289, 10 << 20, 3 << 19, 2 << 30, 1 << 40, math.MaxInt64}
	for _, v := range values {
		f := Format(v)
		got, err := ParseBytes(f)
		if err != nil {
			t.Fatalf("ParseBytes(Format(%d) = %q): %v", v, f, err)
		}
		if got != v {
			t.Fatalf("round trip %d → %q → %d", v, f, got)
		}
	}
	wants := map[int64]string{0: "0b", 1: "1b", 512 << 10: "512kb", 10 << 20: "10mb", 2 << 30: "2gb"}
	for v, w := range wants {
		if got := Format(v); got != w {
			t.Fatalf("Format(%d) = %q, want %q", v, got, w)
		}
	}
	// Non-divisible values fall back to bytes, never losing information.
	if got := Format(524289); got != "524289b" {
		t.Fatalf("Format(524289) = %q, want 524289b", got)
	}
}

// TestParseBytesFractionalOverflowBoundary pins fix-codeql-first-sweep M6:
// fractional inputs reaching or exceeding float64(math.MaxInt64) (2^63) must
// error rather than wrap to math.MinInt64, while values below 2^63 - 1024 pass.
func TestParseBytesFractionalOverflowBoundary(t *testing.T) {
	overflow := []string{
		"9223372036854775296.5b",
		"9223372036854775807.5b",
		"9223372036854775808.1b",
		"8388607.999999999999999tb",
		"8388608.000000000000001tb",
	}
	for _, in := range overflow {
		got, err := ParseBytes(in)
		if err == nil {
			t.Errorf("ParseBytes(%q) = %d (err=nil), want overflow error", in, got)
		}
		if got != 0 {
			t.Errorf("ParseBytes(%q) returned non-zero %d alongside error %v", in, got, err)
		}
	}
	// Just below the float64 boundary: 2^63 - 1024 = 9223372036854774784.
	got, err := ParseBytes("9223372036854774784.5b")
	if err != nil || got != 9223372036854774784 {
		t.Errorf("ParseBytes(9223372036854774784.5b) = (%d, %v), want (9223372036854774784, nil)", got, err)
	}
}

func ExampleParseBytes() {
	for _, s := range []string{"512kb", "10", "2 GB", "1b"} {
		n, _ := ParseBytes(s)
		fmt.Println(s, "=", n)
	}
	// Output:
	// 512kb = 524288
	// 10 = 10485760
	// 2 GB = 2147483648
	// 1b = 1
}
