package obs

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/burgdev/testorama/internal/db"
)

// testRunCollector serves the two window-free testRun gauges straight from
// the DB at scrape time — testRun lifecycle transitions happen from three
// different finish paths (explicit, implicit-batch, heartbeat timeout) and
// the auto-finisher runs outside the request path, so inc/dec bookkeeping
// at each site would drift. A per-scrape GROUP BY cannot.
//
//	testorama_testrun_active{project}           live testRuns (gauge)
//	testorama_testrun_success_ratio{project}    passed/total of the latest
//	                                           finished testRun (gauge)
//
// Rows beyond the cardinality cap are dropped and counted like any other
// capped series. Collect never fails: a transient read error yields an
// empty (not a broken) scrape — observability must not take the product
// plane down with it.
//
// INDEX NOTE (add-storage-ops): both per-scrape queries filter/group on
// lifecycle and (project_id, finished_at); ix_testruns_lifecycle and
// ix_testruns_project_finished landed with migration 00007 — both gauges
// stay index-backed as testRun volume grows.
type testRunCollector struct {
	db         *db.DB
	lim        *limiter
	capped     *prometheus.CounterVec
	active     *prometheus.GaugeVec
	successRat *prometheus.GaugeVec
}

func newTestRunCollector(d *db.DB, lim *limiter, capped *prometheus.CounterVec) *testRunCollector {
	return &testRunCollector{
		db:     d,
		lim:    lim,
		capped: capped,
		active: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "testorama_testrun_active",
			Help: "Live (not yet finished) testRuns per project",
		}, []string{"project"}),
		successRat: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "testorama_testrun_success_ratio",
			Help: "passed/total of each project's latest finished testRun",
		}, []string{"project"}),
	}
}

// Describe implements prometheus.Collector.
func (c *testRunCollector) Describe(ch chan<- *prometheus.Desc) {
	c.active.Describe(ch)
	c.successRat.Describe(ch)
}

// Collect implements prometheus.Collector: one bounded query per gauge,
// per scrape. Reset + refill (not DeleteLabelValues) keeps stale projects
// from lingering after their last testRun finishes.
func (c *testRunCollector) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	c.active.Reset()
	c.successRat.Reset()
	c.collectActive(ctx)
	c.collectRatio(ctx)

	c.active.Collect(ch)
	c.successRat.Collect(ch)
}

func (c *testRunCollector) collectActive(ctx context.Context) {
	rows, err := c.db.Read.QueryContext(ctx,
		`SELECT project_id, COUNT(*) FROM testruns WHERE lifecycle = 'live' AND hidden = 0 GROUP BY project_id`)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var project string
		var n float64
		if err := rows.Scan(&project, &n); err != nil {
			return
		}
		if !c.lim.allow("testorama_testrun_active", []string{project}) {
			c.capped.WithLabelValues("testorama_testrun_active").Inc()
			continue
		}
		c.active.WithLabelValues(project).Set(n)
	}
	// The loop is the function's whole work: a failed walk takes the Scan
	// error's own posture (return), so the after tree behaves as the
	// before tree; the check stands because the linter is right that the
	// error was otherwise lost.
	if err := rows.Err(); err != nil {
		return
	}
}

func (c *testRunCollector) collectRatio(ctx context.Context) {
	// Latest finished/closed testRun per project. CAST AS DOUBLE
	// PRECISION is portable SQL (SQLite + Postgres) and avoids integer
	// division; float8 on both dialects so the gauge carries the same
	// digits the query surfaces read (REAL is float4 on Postgres —
	// fable B3R2-05). cnt_total = 0 divides by 1, reporting 0 rather
	// than a SQL error.
	rows, err := c.db.Read.QueryContext(ctx, `
		SELECT l.project_id,
		       CAST(l.cnt_passed AS DOUBLE PRECISION) / CASE WHEN l.cnt_total > 0 THEN l.cnt_total ELSE 1 END
		FROM testruns l
		JOIN (SELECT project_id, MAX(finished_at) AS mf FROM testruns
		      WHERE lifecycle IN ('finished','closed') AND finished_at IS NOT NULL AND hidden = 0
		      GROUP BY project_id) f
		  ON f.project_id = l.project_id AND f.mf = l.finished_at
		WHERE l.lifecycle IN ('finished','closed') AND l.hidden = 0`)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var project string
		var ratio float64
		if err := rows.Scan(&project, &ratio); err != nil {
			return
		}
		if !c.lim.allow("testorama_testrun_success_ratio", []string{project}) {
			c.capped.WithLabelValues("testorama_testrun_success_ratio").Inc()
			continue
		}
		c.successRat.WithLabelValues(project).Set(ratio)
	}
	// The loop is the function's whole work: as in collectActive.
	if err := rows.Err(); err != nil {
		return
	}
}
