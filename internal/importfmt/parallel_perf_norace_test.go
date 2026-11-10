// The perf smoke's budget constants depend on the build (see
// parallel_perf_test.go for the measurement table and the formulas):
// overhead multiplies the delivered/workers base; slackBase is the
// quiet-box additive allowance; slackPerUnit is the allowance per unit
// of ambient load factor above the quiet fraction; factorCap bounds
// the load the slack chases (beyond it the max-in-flight net carries
// collapse detection); capFactor bounds the budget to capFactor/
// workers of delivered (red-probe teeth + pathological-delivered
// honesty). Norace smokes run in focused lanes (the proposal's breach
// shape: ≥3 concurrent race-suite lanes → residual ~1.8s), a far
// tighter world than the race battery. Calibrated on the lane box
// (i7-1280P, 20 cores, 2026-11-12); recalibrate (and re-date) when
// the box changes.

//go:build !race

package importfmt

import "time"

func init() {
	perfSmokeOverhead = 1.15
	perfSmokeSlackBase = 2 * time.Second
	perfSmokeSlackPerUnit = 8 * time.Second
	perfSmokeFactorCap = 1.0
	perfSmokeCapFactor = 2.5
}
