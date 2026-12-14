package apiversion

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"
)

func testRegistry() *Registry {
	// A forward-looking registry: two dated versions, a deprecated one
	// mid-window, a removed one — enough to exercise every policy.
	return New(
		[]Version{
			{Code: "2024-03-01", Released: "2024-03-01"},
			{Code: "2024-09-01", Released: "2024-09-01", Deprecated: true, Sunset: "2025-09-01"},
		},
		[]Version{{Code: "2023-06-01", Released: "2023-06-01"}},
	)
}

func TestRegistryBasics(t *testing.T) {
	r := testRegistry()
	want := []string{"2024-03-01", "2024-09-01", "latest"}
	if got := r.Codes(); !reflect.DeepEqual(got, want) {
		t.Fatalf("codes = %v, want %v", got, want)
	}
	if r.Latest().Code != LatestCode {
		t.Fatalf("latest = %q", r.Latest().Code)
	}
	if r.Oldest().Code != "2024-03-01" {
		t.Fatalf("oldest = %q", r.Oldest().Code)
	}
	if !r.IsSupported("2024-09-01") || r.IsSupported("2023-06-01") || r.IsSupported("nope") {
		t.Fatal("IsSupported misbehaves")
	}
	if !r.IsRemoved("2023-06-01") || r.IsRemoved("2024-03-01") {
		t.Fatal("IsRemoved misbehaves")
	}
}

func TestDefaultRegistryCarriesFirstDatedVersion(t *testing.T) {
	r := Default()
	// The first dated version (2026-11-09, the milestone block) sits
	// before the rolling latest edge.
	if got := r.Codes(); !reflect.DeepEqual(got, []string{"2026-11-09", LatestCode}) {
		t.Fatalf("default registry = %v, want [2026-11-09 latest]", got)
	}
	if err := r.ValidateDefault(""); err != nil {
		t.Fatalf("empty default: %v", err)
	}
	if err := r.ValidateDefault("2026-11-09"); err != nil {
		t.Fatalf("dated default must validate: %v", err)
	}
	if err := r.ValidateDefault("2024-03-01"); err == nil {
		t.Fatal("unknown default should fail startup validation")
	}
	// The changelog names the change the version was cut for.
	v, ok := r.Get("2026-11-09")
	if !ok || len(v.Changelog) != 1 || v.Changelog[0].Kind != ChangeAdded {
		t.Fatalf("dated entry changelog = %+v", v)
	}
}

func TestResolveOrderMatrix(t *testing.T) {
	r := testRegistry()

	// header > default
	res, err := r.Resolve("2024-09-01", "2024-03-01")
	if err != nil || res.Version.Code != "2024-09-01" || res.Floored {
		t.Fatalf("header beats default: %+v err=%v", res, err)
	}
	// default when no header
	res, err = r.Resolve("", "2024-03-01")
	if err != nil || res.Version.Code != "2024-03-01" {
		t.Fatalf("default applies: %+v err=%v", res, err)
	}
	// latest when neither
	res, err = r.Resolve("", "")
	if err != nil || res.Version.Code != LatestCode {
		t.Fatalf("latest fallback: %+v err=%v", res, err)
	}
	// unknown header → 400-class error with the supported list (no floor)
	_, err = r.Resolve("1999-01-01", "")
	var uns *UnsupportedError
	if ok := errors.As(err, &uns); !ok { // Resolve answers the typed error bare
		t.Fatalf("want UnsupportedError, got %T %v", err, err)
	}
	if uns.Requested != "1999-01-01" || !reflect.DeepEqual(uns.Supported, []string{"2024-03-01", "2024-09-01", "latest"}) {
		t.Fatalf("unsupported error = %+v", uns)
	}
	// header naming a removed version is also rejected (explicit = no floor)
	_, err = r.Resolve("2023-06-01", "")
	if ok := errors.As(err, &uns); !ok || !uns.Removed {
		t.Fatalf("removed header: want UnsupportedError{Removed}, got %v", err)
	}
}

func TestResolveDefaultFloorsRemoved(t *testing.T) {
	r := testRegistry()
	res, err := r.Resolve("", "2023-06-01")
	if err != nil {
		t.Fatalf("removed default must floor, not error: %v", err)
	}
	if res.Version.Code != "2024-03-01" || !res.Floored || res.Pin != "2023-06-01" {
		t.Fatalf("floor = %+v, want oldest supported + floored pin", res)
	}
	// a default that never existed is a startup misconfiguration
	if err := r.ValidateDefault("1999-01-01"); err == nil {
		t.Fatal("never-existed default should fail validation")
	}
	if err := r.ValidateDefault("2023-06-01"); err != nil {
		t.Fatalf("removed default is valid (floors): %v", err)
	}
}

func TestResolvePinFloorPolicy(t *testing.T) {
	r := testRegistry()
	res, err := r.ResolvePin("")
	if err != nil || res.Version.Code != LatestCode || res.Floored {
		t.Fatalf("empty pin = latest: %+v err=%v", res, err)
	}
	res, err = r.ResolvePin("2024-09-01")
	if err != nil || res.Version.Code != "2024-09-01" || res.Floored {
		t.Fatalf("supported pin serves itself: %+v err=%v", res, err)
	}
	res, err = r.ResolvePin("2023-06-01")
	if err != nil || !res.Floored || res.Pin != "2023-06-01" || res.Version.Code != "2024-03-01" {
		t.Fatalf("removed pin floors to oldest: %+v err=%v", res, err)
	}
	if _, err = r.ResolvePin("1999-01-01"); err == nil {
		t.Fatal("unknown pin errors")
	}
}

func TestHeaderHelpers(t *testing.T) {
	h := http.Header{}
	SetVersionHeaders(h, Resolution{Version: Version{Code: "2024-09-01"}})
	if h.Get(HeaderVersion) != "2024-09-01" || h.Get(HeaderFloored) != "" {
		t.Fatalf("plain echo headers = %v", h)
	}
	h = http.Header{}
	SetVersionHeaders(h, Resolution{Version: Version{Code: "2024-03-01"}, Floored: true, Pin: "2023-06-01"})
	if h.Get(HeaderFloored) != "2023-06-01" {
		t.Fatalf("floored header = %q", h.Get(HeaderFloored))
	}

	// Deprecation: no-op for live versions, both headers for deprecated ones.
	h = http.Header{}
	SetDeprecationHeaders(h, Version{Code: "2024-03-01"})
	if h.Get(HeaderDeprecated) != "" || h.Get(HeaderSunset) != "" {
		t.Fatalf("live version must not signal deprecation: %v", h)
	}
	h = http.Header{}
	SetDeprecationHeaders(h, Version{Code: "2024-09-01", Deprecated: true, Sunset: "2025-09-01"})
	if h.Get(HeaderDeprecated) != "2024-09-01" || h.Get(HeaderSunset) != "2025-09-01" {
		t.Fatalf("deprecation headers = %v", h)
	}
}

func TestBefore(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"2024-03-01", "2024-09-01", true},
		{"2024-09-01", "2024-03-01", false},
		{"2024-09-01", "latest", true},
		{"latest", "2024-03-01", false},
		{"latest", "latest", false},
		{"2024-03-01", "2024-03-01", false},
	}
	for _, c := range cases {
		if got := (Version{Code: c.a}).Before(Version{Code: c.b}); got != c.want {
			t.Errorf("%s.Before(%s) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestContextRoundTrip(t *testing.T) {
	ctx := context.Background()
	if v := FromContext(ctx); v.Code != "" {
		t.Fatalf("absent version should be zero, got %q", v.Code)
	}
	v := Version{Code: "2024-09-01"}
	if got := FromContext(WithVersion(ctx, v)); got.Code != v.Code {
		t.Fatalf("context round-trip = %q", got.Code)
	}
}

func TestUpgraderShaperHooks(t *testing.T) {
	r := testRegistry()
	if r.UpgraderFor(Version{Code: "2024-03-01"}) != nil || r.ShaperFor(Version{Code: "2024-03-01"}) != nil {
		t.Fatal("v1 world: no hooks registered")
	}
	up := func(b []byte) ([]byte, error) { return append([]byte("u:"), b...), nil }
	sh := func(b []byte) ([]byte, error) { return append([]byte("s:"), b...), nil }
	r.RegisterUpgrader("2024-03-01", up)
	r.RegisterShaper("2024-03-01", sh)
	if got := r.UpgraderFor(Version{Code: "2024-03-01"}); got == nil {
		t.Fatal("upgrader not found after register")
	}
	if got := r.ShaperFor(Version{Code: "2024-09-01"}); got != nil {
		t.Fatal("shaper leaked across versions")
	}
}

func TestNewRejectsBadCodes(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("malformed code must panic at registry construction")
		}
	}()
	New([]Version{{Code: "2024-13-99"}}, nil)
}
