// fts_race_test.go: the race half of the owner-shape search's build
// pair (fts_norace_test.go is the other; the importfmt package's
// parallel_perf_race_test.go is the precedent). One constant between
// them: whether the 100 ms latency bar asserts in this build.

//go:build race

package query

// ftsLatencyBarAsserted is FALSE under the race detector (openspec
// fix-load-class-reds, design 5; the advice's Q15). The bar is a PRODUCT
// claim, and a race build measures the detector's overhead, not the
// product: the search reads 1.1 to 1.5 ms quiet without the detector and
// 57 to 93 ms with it (fts_test.go's ftsQuietBusy comment), the detector's
// fiftyfold, so the bar as it stands is a flaky oracle here and a bar
// widened for the detector would be an arbitrary number. In this build the
// latency leg records its five reads with the build's name and skips
// naming the reading and the reason; it never asserts the bar and never
// passes on it silently. The build that gates the product's latency is
// the non-race build, Tier 1.
const ftsLatencyBarAsserted = false
