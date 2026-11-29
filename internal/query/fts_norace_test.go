// fts_norace_test.go: the non-race half of the owner-shape search's
// build pair (fts_race_test.go is the other; the importfmt package's
// parallel_perf_norace_test.go is the precedent). One constant between
// them: whether the 100 ms latency bar asserts in this build.

//go:build !race

package query

// ftsLatencyBarAsserted is TRUE without the race detector: this build
// measures the product, so the owner-shape search bar asserts behind its
// quiet precondition, as before (the latency leg of
// TestMessageSearchOwnerShapeEvidence, fts_test.go). A non-race QUIET
// reading above about 50 ms, half the bar, makes the margin the product's
// problem: the reading goes to the search's owner as a product fix, and
// no bar is widened for it.
const ftsLatencyBarAsserted = true
