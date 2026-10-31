package triage

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// The normalizer's own fixture suite (spec 12: "This is the knob that
// decides auto-match quality — it owns a config surface and its own test
// fixtures"). testdata/fingerprints.json carries multi-language failure
// signatures; these tests pin the conservative contract: same root cause
// under noise → same fingerprint; different root cause / case / status →
// different fingerprint (over-split beats over-merge).
type fpInput struct {
	Message string `json:"message"`
	Trace   string `json:"trace"`
}

type fpGroup struct {
	Name      string    `json:"name"`
	Lang      string    `json:"lang"`
	StableKey string    `json:"stable_key"`
	Status    string    `json:"status"`
	Inputs    []fpInput `json:"inputs"`
}

type fpDistinct struct {
	Comment    string  `json:"comment"`
	StableKey  string  `json:"stable_key"`
	StableKeyB string  `json:"stable_key_b"`
	Status     string  `json:"status"`
	StatusB    string  `json:"status_b"`
	A          fpInput `json:"a"`
	B          fpInput `json:"b"`
}

type fpConfigCase struct {
	Comment    string   `json:"comment"`
	TraceLines int      `json:"trace_lines"`
	Exclude    []string `json:"exclude"`
	StableKey  string   `json:"stable_key"`
	Status     string   `json:"status"`
	A          fpInput  `json:"a"`
	B          fpInput  `json:"b"`
	Match      bool     `json:"match"`
}

type fpFixtures struct {
	Groups        []fpGroup      `json:"groups"`
	DistinctPairs []fpDistinct   `json:"distinct_pairs"`
	ConfigCases   []fpConfigCase `json:"config_cases"`
}

func loadFixtures(t *testing.T) fpFixtures {
	t.Helper()
	raw, err := os.ReadFile("testdata/fingerprints.json")
	if err != nil {
		t.Fatalf("read fixtures: %v", err)
	}
	var f fpFixtures
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("parse fixtures: %v", err)
	}
	return f
}

func TestFingerprintSameGroupSameHash(t *testing.T) {
	f := loadFixtures(t)
	if len(f.Groups) < 6 {
		t.Fatalf("fixture suite shrank: %d groups (want the multi-language set)", len(f.Groups))
	}
	cfg := DefaultSettings().Fingerprint
	for _, g := range f.Groups {
		want := Fingerprint(cfg, g.StableKey, g.Status, g.Inputs[0].Message, g.Inputs[0].Trace)
		if want == "" {
			t.Fatalf("%s: empty fingerprint", g.Name)
		}
		for i, in := range g.Inputs[1:] {
			got := Fingerprint(cfg, g.StableKey, g.Status, in.Message, in.Trace)
			if got != want {
				t.Errorf("%s [%s]: input %d produced %s, want %s\n  message: %q\n  trace:\n%s",
					g.Name, g.Lang, i+1, got, want, in.Message, in.Trace)
			}
		}
	}
}

func TestFingerprintDistinctPairsDiffer(t *testing.T) {
	f := loadFixtures(t)
	cfg := DefaultSettings().Fingerprint
	for _, d := range f.DistinctPairs {
		keyB, statusB := d.StableKeyB, d.StatusB
		if keyB == "" {
			keyB = d.StableKey
		}
		if statusB == "" {
			statusB = d.Status
		}
		a := Fingerprint(cfg, d.StableKey, d.Status, d.A.Message, d.A.Trace)
		b := Fingerprint(cfg, keyB, statusB, d.B.Message, d.B.Trace)
		if a == b {
			t.Errorf("%s: fingerprints identical (%s) but the pair must split", d.Comment, a)
		}
	}
}

func TestFingerprintConfigKnobs(t *testing.T) {
	f := loadFixtures(t)
	for _, c := range f.ConfigCases {
		cfg := FingerprintConfig{TraceLines: c.TraceLines}
		if len(c.Exclude) > 0 {
			var pats []*regexp.Regexp
			for _, p := range c.Exclude {
				re, err := regexp.Compile(p)
				if err != nil {
					t.Fatalf("%s: bad exclude pattern %q: %v", c.Comment, p, err)
				}
				pats = append(pats, re)
			}
			cfg.Exclude = pats
		}
		a := Fingerprint(cfg, c.StableKey, c.Status, c.A.Message, c.A.Trace)
		b := Fingerprint(cfg, c.StableKey, c.Status, c.B.Message, c.B.Trace)
		if (a == b) != c.Match {
			t.Errorf("%s: match=%v want %v (a=%s b=%s)", c.Comment, a == b, c.Match, a, b)
		}
	}
}

func TestSignatureDedupesRepeatedFrames(t *testing.T) {
	cfg := DefaultSettings().Fingerprint
	trace := "at own.A (a.ts:1)\nat own.A (a.ts:1)\nat own.A (a.ts:1)\nat own.B (b.ts:2)\nat own.C (c.ts:3)\nat own.D (d.ts:4)\nat own.E (e.ts:5)"
	sig := Signature(cfg, "failed", "boom", trace)
	// status + message + first N distinct frames — repetition never burns the budget
	if len(sig) != 2+cfg.lines() {
		t.Fatalf("signature length %d, want %d (%v)", len(sig), 2+cfg.lines(), sig)
	}
	last := sig[len(sig)-1]
	if !strings.Contains(last, "own.c") {
		t.Fatalf("third distinct frame should cap the signature, got %q", last)
	}
}

func TestSignatureEmptyTraceAndMessage(t *testing.T) {
	cfg := DefaultSettings().Fingerprint
	sig := Signature(cfg, "failed", "", "\n\n  \n")
	if len(sig) != 2 || sig[0] != "failed" || sig[1] != "" {
		t.Fatalf("empty-input signature = %v", sig)
	}
	a := Fingerprint(cfg, "k", "failed", "", "")
	b := Fingerprint(cfg, "k", "failed", "", "")
	if a != b || a == "" {
		t.Fatalf("empty-input fingerprint unstable: %q vs %q", a, b)
	}
}

func TestDefaultExcludeDropsVendorFrames(t *testing.T) {
	for _, line := range []string{
		"at Object.run (/repo/node_modules/playwright/index.js:881)",
		"File \"/usr/lib/python3.11/site-packages/requests/sessions.py\", line 701",
		"at java.base/jdk.internal.reflect.DirectMethodHandleAccessor.invoke(X.java:103)",
		"goroutine 42 [running]:",
	} {
		if !isExcluded(DefaultSettings().Fingerprint, line) {
			t.Errorf("default exclude missed vendor frame: %q", line)
		}
	}
	for _, line := range []string{
		"at ShopTests.checkout (shop.spec.ts:42)",
		"at com.acme.shop.CartTest.checkoutTotal(CartTest.java:88)",
		"testorama/shop.TestPay(0xc0000a6010)",
	} {
		if isExcluded(DefaultSettings().Fingerprint, line) {
			t.Errorf("default exclude dropped a project frame: %q", line)
		}
	}
}

func TestSettingsResolve(t *testing.T) {
	t.Setenv("TESTORAMA_TRIAGE_FP_LINES", "5")
	t.Setenv("TESTORAMA_TRIAGE_FP_EXCLUDE", "myvendor\\.internal; /build/ ")
	t.Setenv("TESTORAMA_TRIAGE_VERIFY_DAYS", "3")
	t.Setenv("TESTORAMA_TRIAGE_AUTO_MUTE", "0")
	t.Setenv("TESTORAMA_TRIAGE_POLL_MS", "150")
	s, err := LoadSettings("")
	if err != nil {
		t.Fatalf("LoadSettings: %v", err)
	}
	if s.Fingerprint.TraceLines != 5 {
		t.Errorf("trace lines = %d, want 5", s.Fingerprint.TraceLines)
	}
	if len(s.Fingerprint.Exclude) != 2 {
		t.Errorf("exclude = %v, want 2 compiled patterns", s.Fingerprint.Exclude)
	}
	if s.VerifyWindow != 3*24*time.Hour {
		t.Errorf("verify window = %v, want 72h", s.VerifyWindow)
	}
	if s.AutoMuteKnown {
		t.Error("auto mute should be off via env")
	}
	if s.PollInterval != 150*time.Millisecond {
		t.Errorf("poll = %v, want 150ms", s.PollInterval)
	}
}

func TestSettingsValidateRejectsHugeN(t *testing.T) {
	t.Setenv("TESTORAMA_TRIAGE_FP_LINES", "99")
	if _, err := LoadSettings(""); err == nil {
		t.Fatal("expected validation error for trace_lines > 32")
	}
}

func ExampleFingerprint() {
	cfg := DefaultSettings().Fingerprint
	a := Fingerprint(cfg, "tc-1", "failed", "expected 'OK' got 'NO'", "at Shop.checkout (shop.spec.ts:42)")
	b := Fingerprint(cfg, "tc-1", "failed", "expected 'OK' got 'NO'", "at Shop.checkout (shop.spec.ts:99)")
	fmt.Println(a == b)
	// Output: true
}
