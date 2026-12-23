package reports

import (
	"fmt"
	"testing"
)

// BenchmarkBuildSharedStageIndex (fix-report-steps fix round, the
// review's perf concern): the run-wide shared-fixture census runs on
// EVERY Build — the cold path of the report. The unmarshaling strategy
// (full map[string]any decode vs the typed window-only carrier) is the
// whole cost at real-run scale, so this bench pins it: 4000 staged
// results, each a realistic ~3.5KB carrier (2 before stages + 8 body
// steps + 1 after stage, nested steps/parameters — the payload the
// typed decode must SKIP), class-fixture windows shared per 4 results,
// fresh function fixtures per result.
func benchStageResults(n int) []ResultRow {
	results := make([]ResultRow, 0, n)
	for i := 0; i < n; i++ {
		cls := int64(i / 4)
		testStart := int64(2_000_000 + i*10_000)
		testStop := testStart + 3_500
		// the shared class fixture window: ONE per 4 results
		clsStart := int64(1_000_000 + cls*40_000)
		clsStop := clsStart + 900
		freshStart := testStart - 60
		freshStop := testStart - 10
		teardownStart := clsStart + 45_000 // after ALL 4 tests of the class — shared like the setup
		teardownStop := teardownStart + 400

		step := func(name string, s, e int64) string {
			return fmt.Sprintf(
				`{"name":%q,"status":"passed","statusDetails":{},"stage":"finished","start":%d,"stop":%d,`+
					`"parameters":[{"name":"browser","value":"chromium"},{"name":"viewport","value":"1280x720"}],`+
					`"attachments":[{"name":"log.txt","source":"a%08x.txt","type":"text/plain"}],`+
					`"steps":[{"name":%q,"status":"passed","statusDetails":{},"stage":"finished","start":%d,"stop":%d}]}`,
				name, s, e, i, "inner "+name, s+1, e-1)
		}
		body := ""
		for k := 0; k < 8; k++ {
			if k > 0 {
				body += ","
			}
			s := testStart + int64(k)*400
			body += step(fmt.Sprintf("body step %d", k), s, s+380)
		}
		raw := fmt.Sprintf(
			`{"beforeStages":[`+
				`{"name":"fleet_session","status":"passed","statusDetails":{},"stage":"finished","start":%d,"stop":%d,"steps":[%s]},`+
				`{"name":"per_test_env","status":"passed","statusDetails":{},"stage":"finished","start":%d,"stop":%d,"steps":[%s]}],`+
				`"testStage":[%s],`+
				`"afterStages":[{"name":"fleet_session::teardown","status":"passed","statusDetails":{},"stage":"finished","start":%d,"stop":%d,"steps":[%s]}]}`,
			clsStart, clsStop, step("mount cluster", clsStart, clsStop),
			freshStart, freshStop, step("fresh context", freshStart, freshStop),
			body,
			teardownStart, teardownStop, step("unmount cluster", teardownStart, teardownStop),
		)
		results = append(results, ResultRow{
			ID:      fmt.Sprintf("res-%06d", i),
			CaseID:  fmt.Sprintf("case-%06d", i),
			Name:    fmt.Sprintf("test_%06d", i),
			StartMs: testStart,
			StopMs:  testStop,
			// plain-JSON steps payload (legacy-row shape — the zstd
			// decompression cost is identical for either strategy, so
			// the A/B isolates the decode)
			StepsRaw: []byte(raw),
		})
	}
	return results
}

func BenchmarkBuildSharedStageIndex4000(b *testing.B) {
	results := benchStageResults(4000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		idx := buildSharedStageIndex(results, nil)
		// class windows: 1000 before + 1000 after; fresh envs: 4000 (before only)
		if len(idx) != 2*(4000/4)+4000 {
			b.Fatalf("index size %d, want %d", len(idx), 2*(4000/4)+4000)
		}
	}
}
