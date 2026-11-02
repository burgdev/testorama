package dogfood

import (
	"os"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
)

// TestMain routes the package through the adapter. TESTORAMA_DOGFOOD off
// (the default, plain `just check`): os.Exit(m.Run()), nothing else. On:
// the results dir is pinned and executor.json/environment.properties land
// next to the results after the run.
func TestMain(m *testing.M) { Main(m) }

// TestDogfoodAdapter is the suite the CI lane uploads: one allure result
// with subtests as steps, testify assertions as steps, an attachment,
// parameters and labels — exercising every adapter surface on real runs.
func TestDogfoodAdapter(t *testing.T) {
	Run(t, "adapter basics", func(t T) {
		t.Tag("dogfood")
		t.Feature("real-adapter evidence")
		t.Story("go suite emits allure results")
		t.Parameters("mode", map[bool]string{true: "dogfood", false: "inert"}[Enabled()])

		t.Run("subtests map to steps", func(t T) {
			t.Step("nested manual step", func(t T) {
				t.Assert().True(true, "steps nest under subtest steps")
			})
		})

		t.Run("testify hook records assertions", func(t T) {
			t.Assert().Equal(2, 1+1)
			t.Assert().NoError(nil)
			t.Require().True(true)
		})

		t.Run("attachments carry artifacts", func(t T) {
			t.Attach("suite-output.txt", "text/plain", []byte("testorama dogfood adapter\n"))
		})

		t.Run("parser classifiers agree on file roles", func(t T) {
			t.Assert().True(ingest.IsAllure2Result("00000000-0000-0000-0000-000000000000-result.json"))
			t.Assert().True(ingest.IsAllure2Context("executor.json"))
			t.Assert().True(ingest.IsAllure2Context("environment.properties"))
			t.Assert().True(ingest.IsAllure2Attachment("x-attachment.txt"))
			t.Assert().False(ingest.IsAllure2Result("executor.json"))
			t.Assert().False(ingest.IsAllure2Attachment("result.json"))
		})
	})
}

// TestAdapterInertPath pins the zero-overhead path: with the env forced
// off (regardless of how the lane was started) the adapter is a plain
// t.Run pass-through — no provider, no result files, hooks still usable.
func TestAdapterInertPath(t *testing.T) {
	t.Setenv(EnvDogfood, "") // belt and braces: inert even inside the dogfood lane
	ran := false
	Run(t, "inert passthrough", func(t T) {
		ran = true
		t.Assert().Nil(t.pt, "inert mode must not carry a provider")
		t.Require().NotNil(t.TB)
		t.Run("plain subtest", func(t T) {
			t.Assert().Equal(1, 1)
		})
		t.Step("plain step", func(t T) { t.Assert().True(true) })
		t.Attach("no-op", "text/plain", nil)
		t.Parameters("k", "v")
		t.Tag("inert")
		t.Epic("inert")
	})
	if !ran {
		t.Fatal("inert Run did not execute the body")
	}
	if _, err := os.Stat(ResultsDir() + "/inert"); err == nil {
		t.Fatal("inert mode must not write results")
	}
}

// TestAdapterDogfoodPath runs only in dogfood mode and asserts the LIVE
// results dir (the one the CI lane uploads) holds a parseable allure
// result for this very test — the in-process half of the drift guard;
// TestDogfoodRoundTrip covers the full-status palette.
func TestAdapterDogfoodPath(t *testing.T) {
	if !Enabled() {
		t.Skipf("%s off — inert behavior is covered by TestAdapterInertPath", EnvDogfood)
	}
	Run(t, "live results parse clean", func(t T) {
		t.Run("producer", func(t T) {
			t.Assert().NoError(nil)
		})
	})
	found := 0
	entries, err := os.ReadDir(ResultsDir())
	if err != nil {
		t.Fatalf("dogfood: results dir %s unreadable: %v", ResultsDir(), err)
	}
	for _, e := range entries {
		if !ingest.IsAllure2Result(e.Name()) {
			continue
		}
		data, err := os.ReadFile(ResultsDir() + "/" + e.Name())
		if err != nil {
			t.Fatalf("dogfood: %s unreadable: %v", e.Name(), err)
		}
		r, err := ingest.ParseAllure2Result(e.Name(), data)
		if err != nil {
			t.Fatalf("dogfood: drift! parser rejected real adapter output %s: %v", e.Name(), err)
		}
		if r.Name == "live results parse clean" {
			found++
		}
	}
	if found < 1 {
		// >= not ==: allure-results accumulates uuid-named files across
		// runs (fresh dir per CI checkout, dirty after local re-runs).
		t.Fatalf("dogfood: no parseable result for this test in %s (found %d)", ResultsDir(), found)
	}
}
