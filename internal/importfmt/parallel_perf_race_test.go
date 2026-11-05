// The perf smoke's time budget depends on the build: the race
// detector's instrumentation overhead is real (a standalone race run
// lands ~10s for the 40s serial floor — 4x), and the FULL suite runs
// every package's race tests in parallel, which roughly doubles wall
// clock again. The budgets stay meaningful under both: norace 8s
// (≥5x), race 20s (≥2x even on a loaded box; a collapsed-to-serial
// pool would take 40s and still fail). The value is set by the two
// build-tagged init files — no duplicate symbol for tag-blind
// analyzers to trip over.

//go:build race

package importfmt

import "time"

func init() { perfSmokeBudget = 20 * time.Second }
