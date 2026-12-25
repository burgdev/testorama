package ops

// access_retention_test.go — the access grace's ladder and resolution
// pins (openspec add-access-aware-retention, design §3.1, tasks 4.1/4.2):
// the default (14, the owner's "2 weeks"), 0 legal and OFF, negative
// refused, the env knob's own set flag (0 is an effective value, not
// "unset" — the config delta's scenario: retention.yaml 30, env 0 → the
// age-only ladder), and the per-project shorten-only clamp.

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
)

func TestAccessGraceLadderLaw(t *testing.T) {
	// The default is 14 (R5: the owner's "blob not accessed for 2 weeks",
	// the passed-raw rung's own number).
	if d := DefaultLadder(); d.AccessGraceDays != 14 {
		t.Fatalf("default access_grace_days = %d, want 14", d.AccessGraceDays)
	}
	// 0 is legal (OFF — the age-only ladder): the whole default ladder
	// validates with the grace zeroed.
	off := DefaultLadder()
	off.AccessGraceDays = 0
	if err := off.Validate(); err != nil {
		t.Fatalf("the grace at 0 must be legal (off): %v", err)
	}
	// Negative is refused — the non-negative law, the only one the grace
	// joins (no monotonic nesting: it is a hold, not a rung).
	neg := DefaultLadder()
	neg.AccessGraceDays = -1
	if err := neg.Validate(); err == nil {
		t.Fatal("a negative access_grace_days must be refused")
	}
	// The wire contract: the JSON tag is snake_case like every rung (the
	// usage envelope's Ladder serialization rides it).
	b, err := json.Marshal(DefaultLadder())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"access_grace_days":14`) {
		t.Fatalf("the ladder's grace key on the wire = %s, want access_grace_days", b)
	}
}

func TestAccessGraceShortenOnly(t *testing.T) {
	base := DefaultLadder() // grace 14
	// A project may SHORTEN or disable (0): no violation.
	for _, days := range []int{7, 0} {
		l := base
		l.AccessGraceDays = days
		if v := l.ShortenOnly(base); len(v) != 0 {
			t.Fatalf("a grace of %d must not be a violation, got %v", days, v)
		}
	}
	// A LONGER grace holds more data — it extends retention: a violation,
	// clamped to the org default with the loud warning (every other
	// rung's law).
	l := base
	l.AccessGraceDays = 30
	if v := l.ShortenOnly(base); len(v) != 1 {
		t.Fatalf("a longer grace must be exactly one violation, got %v", v)
	}
}

func TestAccessGraceEnvKnob(t *testing.T) {
	// 0 is legal AND set (the age-only ladder — an effective value, not
	// "unset").
	env, err := RetentionFromEnv(envMap(map[string]string{
		"TESTORAMA_RETENTION_ACCESS_GRACE_DAYS": "0",
	}))
	if err != nil {
		t.Fatalf("env grace 0: %v", err)
	}
	if !env.AccessGraceSet || env.AccessGraceDays != 0 {
		t.Fatalf("env grace 0 parsed %+v, want set and 0", env)
	}
	// Positive parses.
	env, err = RetentionFromEnv(envMap(map[string]string{
		"TESTORAMA_RETENTION_ACCESS_GRACE_DAYS": "3",
	}))
	if err != nil || !env.AccessGraceSet || env.AccessGraceDays != 3 {
		t.Fatalf("env grace 3: %+v %v", env, err)
	}
	// Negative and non-integer are refused loudly.
	for _, v := range []string{"-1", "two"} {
		if _, err := RetentionFromEnv(envMap(map[string]string{
			"TESTORAMA_RETENTION_ACCESS_GRACE_DAYS": v,
		})); err == nil {
			t.Errorf("env grace %q must be refused", v)
		}
	}
	// Unset: not set, the default applies.
	env, err = RetentionFromEnv(envMap(nil))
	if err != nil || env.AccessGraceSet {
		t.Fatalf("unset env grace: %+v %v", env, err)
	}
}

func TestAccessGraceResolution(t *testing.T) {
	// The config delta's scenario: retention.yaml sets 30, the env
	// carries 0 — the env WINS (the grace off, the age-only ladder).
	thirty := 30
	dir := &config.DirConfig{Retention: &config.RetentionFile{AccessGraceDays: &thirty}}
	env, err := RetentionFromEnv(envMap(map[string]string{
		"TESTORAMA_RETENTION_ACCESS_GRACE_DAYS": "0",
	}))
	if err != nil {
		t.Fatal(err)
	}
	view, err := ResolveRetention(env, dir)
	if err != nil {
		t.Fatal(err)
	}
	if view.Global.AccessGraceDays != 0 {
		t.Fatalf("the env's 0 must win over the file's 30, got %d", view.Global.AccessGraceDays)
	}
	// No env: the file's key applies.
	view2, err := ResolveRetention(EnvLadder{}, dir)
	if err != nil {
		t.Fatal(err)
	}
	if view2.Global.AccessGraceDays != 30 {
		t.Fatalf("the file's grace must apply, got %d", view2.Global.AccessGraceDays)
	}
	// Nothing set: the default 14.
	view3, err := ResolveRetention(EnvLadder{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if view3.Global.AccessGraceDays != 14 {
		t.Fatalf("the default grace must be 14, got %d", view3.Global.AccessGraceDays)
	}
	// A negative file value fails the resolution (the load's own law).
	bad := -1
	if _, err := ResolveRetention(EnvLadder{}, &config.DirConfig{
		Retention: &config.RetentionFile{AccessGraceDays: &bad},
	}); err == nil {
		t.Fatal("a negative file grace must fail the resolution")
	}
}

func TestAccessGraceProjectOverride(t *testing.T) {
	seven := 7
	dir := &config.DirConfig{Projects: map[string]config.ProjectFile{
		"short": {Retention: config.ProjectRetentionFile{AccessGraceDays: &seven}},
	}}
	view, err := ResolveRetention(EnvLadder{}, dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := view.LadderFor("short"); got.AccessGraceDays != 7 {
		t.Fatalf("the project's shorter grace must apply, got %d", got.AccessGraceDays)
	}
	if view.LadderFor("other").AccessGraceDays != 14 {
		t.Fatal("unknown project falls back to the org default")
	}
	// A LONGER project grace clamps to the org default, whole ladder with
	// the warning (the ShortenOnly law rides the same clamp path).
	thirty := 30
	dir2 := &config.DirConfig{Projects: map[string]config.ProjectFile{
		"longer": {Retention: config.ProjectRetentionFile{AccessGraceDays: &thirty}},
	}}
	view2, err := ResolveRetention(EnvLadder{}, dir2)
	if err != nil {
		t.Fatal(err)
	}
	if got := view2.LadderFor("longer"); got.AccessGraceDays != 14 {
		t.Fatalf("a longer project grace must clamp to the org default 14, got %d", got.AccessGraceDays)
	}
}
