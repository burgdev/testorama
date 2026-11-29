// usage_perf_norace_test.go: the non-race half of the storage view's
// budget build pair (usage_perf_race_test.go is the other; the query
// package's fts_norace_test.go is the precedent). One constant between
// them: whether the storage view's 4s read-path budget asserts in this
// build.

//go:build !race

package ops

// storageViewBudgetAsserted is TRUE without the race detector: this
// build measures the product, so the storage view's 4s read-path guard
// asserts as before, beside the zero-pinned pass's 100ms gate, which
// asserts in both builds (TestStorageViewReadPathBudget,
// usage_perf_test.go). The quiet non-race reading of 2026-11-29 is
// about 78ms at 40,000 references, far under half the guard (2s); a
// non-race QUIET reading above that line makes the margin the product's
// problem: the reading goes to the storage view's owner as a product
// fix, and no bar is widened for it.
const storageViewBudgetAsserted = true
