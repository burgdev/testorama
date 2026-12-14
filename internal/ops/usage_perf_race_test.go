// usage_perf_race_test.go: the race half of the storage view's budget
// build pair (usage_perf_norace_test.go is the other; the query
// package's fts_race_test.go is the precedent). One constant between
// them: whether the storage view's 4s read-path budget asserts in this
// build.

//go:build race

package ops

// storageViewBudgetAsserted is FALSE under the race detector (openspec
// fix-ops-budget-race-pin, design 2; the advice's Q15, the search bar's
// ruling). The 4s guard is a PRODUCT claim, and a race build measures
// the detector's overhead, not the product: the storage view's read
// path at 40,000 references reads about 78ms on a quiet box without
// the detector and 56 times that with it (4.38s, red against the
// budget on the race battery's evidence leg), the detector's
// instrumentation on this SQLite-heavy path being the whole
// difference. In this build TestStorageViewReadPathBudget still asserts
// the zero-pinned pass's 100ms gate, a shape assertion (the EXISTS gate
// must not scan attachments) whose symptom is time and that passed
// under the detector on the evidence leg; then it logs the read path's
// reading with the build's name and skips the guard naming the
// reading, the budget and the reason; it never asserts the guard and
// never passes on it silently. The build that gates the product's read
// path is the non-race build, Tier 1.
const storageViewBudgetAsserted = false
