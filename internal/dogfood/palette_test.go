package dogfood

import (
	"os"
	"testing"
)

// The palette is the real-world output oracle for the drift guard:
// wrapped tests that pass, fail, break, skip, die through the RAW
// testing.T, and fail-then-skip ON PURPOSE. They never run in a normal
// `go test` — TestDogfoodRoundTrip spawns them as a child process
// (TESTORAMA_DOGFOOD_PALETTE=1) with the allure output pointed at a
// scratch dir, expects exit code 1, and validates the real adapter
// output through internal/ingest — the parser the product ships.
//
// The palette is deliberately NOT part of the uploaded CI results: it
// exists to assert parser behavior on every status, not to pollute
// testrun counters with intentional failures.

// paletteGuard keeps the palette out of every run except the spawned one.
func paletteGuard(t *testing.T) {
	t.Helper()
	if os.Getenv(EnvPalette) != "1" {
		t.Skip("drift-guard palette: spawned only by TestDogfoodRoundTrip")
	}
}

func TestPalettePassed(t *testing.T) {
	paletteGuard(t)
	Run(t, "palette passed", func(t T) {
		t.Tag("palette")
		t.Setup(func(t T) {
			t.Assert().True(true, "fixture ready")
		})
		t.Run("happy subtest", func(t T) {
			t.Assert().Equal(4, 2+2)
		})
		t.Run("second subtest", func(t T) {
			t.Attach("palette.txt", "text/plain", []byte("real attachment bytes"))
			t.Parameters("carrier", "fs")
		})
		t.Teardown(func(t T) {
			t.Step("cleanup", func(t T) {})
		})
	})
}

func TestPaletteFailed(t *testing.T) {
	paletteGuard(t)
	Run(t, "palette failed", func(t T) {
		t.Run("asserting subtest", func(t T) {
			t.Errorf("expected failure: dogfood palette (message)\nsecond line becomes trace context")
		})
	})
}

func TestPaletteBroken(t *testing.T) {
	paletteGuard(t)
	Run(t, "palette broken", func(t T) {
		t.Breakf("expected break: dogfood palette infrastructure stub")
	})
}

func TestPaletteSkipped(t *testing.T) {
	paletteGuard(t)
	Run(t, "palette skipped", func(t T) {
		t.Run("gate", func(t T) {
			t.Skip("expected skip: dogfood palette gate closed")
		})
	})
}

// TestPaletteRawFatal is the Goexit half of the false-green coverage: a
// subtest dying through the RAW testing.T (t.TB.Fatalf — the pattern of
// a helper holding *testing.T or a bare require.New) exits the goroutine
// past any trailing reconcile code; only the deferred reconcile may
// catch it. The result must land failed, never green.
func TestPaletteRawFatal(t *testing.T) {
	paletteGuard(t)
	Run(t, "palette raw fatal", func(t T) {
		t.Run("dies via raw testing.T", func(t T) {
			t.TB.Fatalf("raw Fatalf on the subtest T: must not go green")
		})
	})
}

// TestPaletteTopLevelRawFatal is the top-level false-green case: the
// body closes over the OUTER raw *testing.T (the real-world "helper
// holds t" pattern) and Fatals on it — the failure never flows through
// the adapter, so only Run's post-run patch+rewrite can keep the result
// file honest. It must land failed, never green.
func TestPaletteTopLevelRawFatal(rt *testing.T) {
	paletteGuard(rt)
	Run(rt, "palette top-level raw fatal", func(t T) {
		rt.Fatal("raw Fatal on the top-level test T: must not go green")
	})
}

// TestPaletteFailThenSkip pins status precedence: a failure recorded
// before a Skip must never be downgraded to skipped.
func TestPaletteFailThenSkip(t *testing.T) {
	paletteGuard(t)
	Run(t, "palette fail then skip", func(t T) {
		t.Run("fails first", func(t T) {
			t.Errorf("expected failure before the skip: dogfood palette")
		})
		t.Run("skips after", func(t T) {
			t.Skip("expected skip after the failure: dogfood palette")
		})
	})
}
