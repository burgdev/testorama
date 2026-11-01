package obs

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/burgdev/testorama/internal/db"
)

// launchCollector serves the two window-free launch gauges straight from
// the DB at scrape time — launch lifecycle transitions happen from three
// different finish paths (explicit, implicit-batch, heartbeat timeout) and
// the auto-finisher runs outside the request path, so inc/dec bookkeeping
// at each site would drift. A per-scrape GROUP BY cannot.
//
//	testorama_launch_active{project}           live launches (gauge)
//	testorama_launch_success_ratio{project}    passed/total of the latest
//	                                           finished launch (gauge)
//
// Rows beyond the cardinality cap are dropped and counted like any other
// capped series. Collect never fails: a transient read error yields an
// empty (not a broken) scrape — observability must not take the product
// plane down with it.
//
// INDEX NOTE (add-storage-ops): both per-scrape queries filter/group on
// lifecycle and (project_id, finished_at); they need ix_launches_lifecycle
// and ix_launches_project_finished to stay index-backed as launch volume
// grows — tracked in openspec/changes/add-storage-ops (section 4).
type launchCollector struct {
	db         *db.DB
	lim        *limiter
	capped     *prometheus.CounterVec
	active     *prometheus.GaugeVec
	successRat *prometheus.GaugeVec
}

func newLaunchCollector(d *db.DB, lim *limiter, capped *prometheus.CounterVec) *launchCollector {
	return &launchCollector{
		db:     d,
		lim:    lim,
		capped: capped,
		active: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "testorama_launch_active",
			Help: "Live (not yet finished) launches per project",
		}, []string{"project"}),
		successRat: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "testorama_launch_success_ratio",
			Help: "passed/total of each project's latest finished launch",
		}, []string{"project"}),
	}
}

// Describe implements prometheus.Collector.
func (c *launchCollector) Describe(ch chan<- *prometheus.Desc) {
	c.active.Describe(ch)
	c.successRat.Describe(ch)
}

// Collect implements prometheus.Collector: one bounded query per gauge,
// per scrape. Reset + refill (not DeleteLabelValues) keeps stale projects
// from lingering after their last launch finishes.
func (c *launchCollector) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	c.active.Reset()
	c.successRat.Reset()
	c.collectActive(ctx)
	c.collectRatio(ctx)

	c.active.Collect(ch)
	c.successRat.Collect(ch)
}

func (c *launchCollector) collectActive(ctx context.Context) {
	rows, err := c.db.Read.QueryContext(ctx,
		`SELECT project_id, COUNT(*) FROM launches WHERE lifecycle = 'live' GROUP BY project_id`)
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
		if !c.lim.allow("testorama_launch_active", []string{project}) {
			c.capped.WithLabelValues("testorama_launch_active").Inc()
			continue
		}
		c.active.WithLabelValues(project).Set(n)
	}
}

func (c *launchCollector) collectRatio(ctx context.Context) {
	// Latest finished/closed launch per project. CAST AS REAL is portable
	// SQL (SQLite + Postgres) and avoids integer division; cnt_total = 0
	// divides by 1, reporting 0 rather than a SQL error.
	rows, err := c.db.Read.QueryContext(ctx, `
		SELECT l.project_id,
		       CAST(l.cnt_passed AS REAL) / CASE WHEN l.cnt_total > 0 THEN l.cnt_total ELSE 1 END
		FROM launches l
		JOIN (SELECT project_id, MAX(finished_at) AS mf FROM launches
		      WHERE lifecycle IN ('finished','closed') AND finished_at IS NOT NULL
		      GROUP BY project_id) f
		  ON f.project_id = l.project_id AND f.mf = l.finished_at
		WHERE l.lifecycle IN ('finished','closed')`)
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
		if !c.lim.allow("testorama_launch_success_ratio", []string{project}) {
			c.capped.WithLabelValues("testorama_launch_success_ratio").Inc()
			continue
		}
		c.successRat.WithLabelValues(project).Set(ratio)
	}
}
