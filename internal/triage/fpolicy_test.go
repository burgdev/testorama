package triage

// fpolicy_test.go — the fingerprint knob planes' unit gates: strict
// parse (unknown keys and bad anchors refuse), the boot seed's
// once-only mapping (an admin-set row always wins), and the per-project
// resolver's plane precedence (the e2e paths live in
// matcher_knobs_test.go).

import (
	"context"
	"log/slog"
	"testing"
	"time"
)

func TestParseFingerprintPolicy(t *testing.T) {
	t.Run("empty and null are unset", func(t *testing.T) {
		for _, raw := range []string{"", "null", "{}"} {
			if _, set, err := ParseFingerprintPolicy([]byte(raw)); err != nil || set {
				t.Errorf("%q: set=%v err=%v, want unset with no error", raw, set, err)
			}
		}
	})
	t.Run("partial fields parse", func(t *testing.T) {
		p, set, err := ParseFingerprintPolicy([]byte(`{"signature_anchor":"bottom"}`))
		if err != nil || !set || p.SignatureAnchor != AnchorBottom || p.CaseScoped != nil {
			t.Fatalf("partial parse: %+v set=%v err=%v", p, set, err)
		}
	})
	t.Run("unknown fields refuse", func(t *testing.T) {
		if _, _, err := ParseFingerprintPolicy([]byte(`{"case_scooped":true}`)); err == nil {
			t.Fatal("a typo'd field must never read as not-set (the config-loader posture)")
		}
	})
	t.Run("bad anchor refuses with the vocabulary", func(t *testing.T) {
		_, _, err := ParseFingerprintPolicy([]byte(`{"signature_anchor":"middle"}`))
		if err == nil {
			t.Fatal("an unknown anchor must refuse")
		}
	})
	t.Run("wrong type refuses", func(t *testing.T) {
		if _, _, err := ParseFingerprintPolicy([]byte(`{"case_scoped":"junk"}`)); err == nil {
			t.Fatal("a non-boolean case_scoped must refuse")
		}
	})
}

func TestSetGlobalFingerprintPolicyValidation(t *testing.T) {
	e := newKnobsEnv(t)
	if _, err := e.svc.SetGlobalFingerprintPolicy(context.Background(), "t",
		FingerprintPolicy{SignatureAnchor: "sideways"}); err == nil {
		t.Fatal("the validated write must refuse a bad anchor")
	}
}

func TestSeedGlobalFingerprintFromConfig(t *testing.T) {
	t.Run("unconfigured writes no row", func(t *testing.T) {
		e := newKnobsEnv(t)
		if err := e.svc.SeedGlobalFingerprintFromConfig(context.Background()); err != nil {
			t.Fatal(err)
		}
		if _, set, _ := e.svc.GlobalFingerprintPolicy(context.Background()); set {
			t.Fatal("an unconfigured boot must not write the global row (the default answers)")
		}
	})
	t.Run("explicit triage.yaml maps once; an admin row wins", func(t *testing.T) {
		e := newKnobsEnv(t)
		cs := true
		e.svc.cfg.Fingerprint.CaseScoped = cs
		e.svc.cfg.FingerprintCaseScopedExplicit = true
		e.svc.cfg.Fingerprint.SignatureAnchor = AnchorAuto
		e.svc.cfg.FingerprintAnchorExplicit = true
		if err := e.svc.SeedGlobalFingerprintFromConfig(context.Background()); err != nil {
			t.Fatal(err)
		}
		p, set, err := e.svc.GlobalFingerprintPolicy(context.Background())
		if err != nil || !set {
			t.Fatalf("the explicit boot must seed the row (set=%v err=%v)", set, err)
		}
		if p.CaseScoped == nil || !*p.CaseScoped || p.SignatureAnchor != AnchorAuto {
			t.Fatalf("seeded row = %+v, want case_scoped=true + anchor auto", p)
		}
		// an admin rewrite survives the restart-seed (once-only mapping)
		admin := false
		if _, err := e.svc.SetGlobalFingerprintPolicy(context.Background(), "admin",
			FingerprintPolicy{CaseScoped: &admin}); err != nil {
			t.Fatal(err)
		}
		if err := e.svc.SeedGlobalFingerprintFromConfig(context.Background()); err != nil {
			t.Fatal(err)
		}
		p2, _, _ := e.svc.GlobalFingerprintPolicy(context.Background())
		if p2.CaseScoped == nil || *p2.CaseScoped {
			t.Fatalf("the admin row must win over the boot seed, got %+v", p2)
		}
	})
}

// TestSettingsFingerprintKnobsEnvLoudly: malformed env values fail the
// load naming the variable; the explicit markers ride the settings.
func TestSettingsFingerprintKnobsEnvLoudly(t *testing.T) {
	t.Setenv("TESTORAMA_TRIAGE_FP_CASE_SCOPED", "1")
	t.Setenv("TESTORAMA_TRIAGE_FP_SIGNATURE_ANCHOR", "auto")
	s, err := LoadSettings("")
	if err != nil {
		t.Fatal(err)
	}
	if !s.Fingerprint.CaseScoped || s.Fingerprint.SignatureAnchor != AnchorAuto {
		t.Fatalf("knobs = %+v, want case_scoped=true anchor=auto", s.Fingerprint)
	}
	if !s.FingerprintCaseScopedExplicit || !s.FingerprintAnchorExplicit {
		t.Fatal("the explicit markers must ride the settings (the boot seed keys on them)")
	}

	t.Setenv("TESTORAMA_TRIAGE_FP_SIGNATURE_ANCHOR", "diagonal")
	if _, err := LoadSettings(""); err == nil {
		t.Fatal("a malformed anchor must fail the load loudly")
	}
	t.Setenv("TESTORAMA_TRIAGE_FP_SIGNATURE_ANCHOR", "")
	t.Setenv("TESTORAMA_TRIAGE_FP_CASE_SCOPED", "maybe")
	if _, err := LoadSettings(""); err == nil {
		t.Fatal("a malformed boolean must fail the load loudly")
	}
}

// TestRootCauseKeyOfEmptySignatureHasNoKey: a signature without
// root-cause frames has no raise chain to share, so it answers "" (a
// status-only hash would group every unrelated trace-less defect).
func TestRootCauseKeyOfEmptySignatureHasNoKey(t *testing.T) {
	if k := RootCauseKeyOf(SignatureInfo{Status: "failed"}); k != "" {
		t.Fatalf("empty root-cause window must have no key, got %q", k)
	}
	a := RootCauseKeyOf(SignatureInfo{Status: "failed", RootCause: []string{"at x"}})
	if a == "" || a == RootCauseKeyOf(SignatureInfo{Status: "broken", RootCause: []string{"at x"}}) {
		t.Fatal("the status must ride a non-empty root-cause identity")
	}
}

// TestFingerprintPlaneWarnRateLimited — fix round M-g: a corrupt plane
// row warns ONCE per window, never per failed result (fpCfgFor runs on
// the failure hot path), and the warn resumes after the window elapses.
func TestFingerprintPlaneWarnRateLimited(t *testing.T) {
	e := newKnobsEnv(t)
	e.setGlobalPolicy(t, `{"case_scoped":`+"\"junk\""+`}`) // corrupt: wrong type
	h := &captureHandler{}
	e.svc.log = slog.New(h)
	for i := 0; i < 5; i++ {
		_ = e.svc.fpCfgFor(context.Background(), e.d.Read, "p1")
	}
	if w := h.warns(); len(w) != 1 {
		t.Fatalf("5 resolutions warned %d times, want exactly 1 (rate-limited)", len(w))
	}
	// outside the window the warn fires again
	e.svc.fpWarnMu.Lock()
	e.svc.fpWarnAt["global"] = time.Now().Add(-2 * fpWarnEvery).UnixMilli()
	e.svc.fpWarnMu.Unlock()
	_ = e.svc.fpCfgFor(context.Background(), e.d.Read, "p1")
	if w := h.warns(); len(w) != 2 {
		t.Fatalf("after the window the warn must resume, got %d warns", len(w))
	}
}
