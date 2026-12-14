// The perf smoke's budget constants depend on the build (see
// parallel_perf_test.go for the measurement table and the formulas):
// overhead multiplies the delivered/workers base; slackBase is the
// quiet-box additive allowance; slackPerUnit is the allowance per unit
// of ambient load factor above the quiet fraction (race: residual
// ~4s at loadavg 13/20 → 14.7s at 18/20 — the run-queue blowup past
// saturation, amplified by the race detector's instrumentation);
// factorCap bounds the load the slack chases (beyond it the
// max-in-flight net carries collapse detection); capFactor bounds the
// budget to capFactor/workers of delivered (red-probe teeth +
// pathological-delivered honesty). Race runs inside the full catchup
// battery (every package racing at once) and alongside concurrent
// lanes — the loosest world. Calibrated on the lane box (i7-1280P,
// 20 cores, 2026-11-12); recalibrate (and re-date) when the box
// changes.

//go:build race

package importfmt

import "time"

func init() {
	perfSmokeOverhead = 1.25
	perfSmokeSlackBase = 5 * time.Second
	perfSmokeSlackPerUnit = 24 * time.Second
	perfSmokeFactorCap = 1.0
	perfSmokeCapFactor = 4.2
}
