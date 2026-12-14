package obs

import (
	"sync/atomic"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/burgdev/testorama/internal/db"
)

// DefaultMaxSeries is the default cardinality cap (spec 11: 20k active
// series; overridable with TESTORAMA_METRICS_MAX_SERIES).
const DefaultMaxSeries = 20000

// durationBuckets spans sub-second batch pipelines up to multi-hour
// testRuns (the client_golang defaults stop at 10s — too low for CI runs).
var durationBuckets = []float64{.05, .1, .25, .5, 1, 2.5, 5, 10, 30, 60, 120, 300, 900, 3600}

// Metrics owns the product-plane Prometheus registry (spec 11 M0 set:
// ingest + testRun + system). Construction registers everything on a
// private registry — never the global default — so tests and the OTel
// bridge see exactly the server's series.
type Metrics struct {
	reg      *prometheus.Registry
	lim      *limiter
	dbs      *db.DB // nil = scrape-time testRun collectors stay absent
	testRuns *testRunCollector

	up prometheus.Gauge // testorama_up — 1 while the process serves

	// ingest
	IngestUploads  *CappedCounterVec   // testorama_ingest_uploads_total{project, outcome=ok|rejected|quarantined}
	IngestResults  *CappedCounterVec   // testorama_ingest_results_total{project, format}
	IngestBatchDur *CappedHistogramVec // testorama_ingest_batch_duration_seconds{project}
	// fix-b5-quick B5-07: the attempt-plane vs commit-plane split.
	// uploads/results/duration stay; batches_total disambiguates every
	// attempt by outcome (committed | rolled_back | rejected) and
	// writer_hold observes the write-transaction window — the B5-01
	// acceptance number (writer hold p95) as a scraped series.
	IngestBatches    *CappedCounterVec   // testorama_ingest_batches_total{project, outcome}
	IngestWriterHold *CappedHistogramVec // testorama_ingest_writer_hold_seconds{project}

	// testRuns (testrun_tests lands with the 01 window work — M0 excludes it)
	TestRunDur *CappedHistogramVec // testorama_testrun_duration_seconds{project}
	// testrun_active / testrun_success_ratio are scrape-time collectors
	// (testRunCollector below) so the auto-finisher can never skew them.

	// system
	StorageOps *CappedCounterVec  // testorama_storage_ops_total{backend, op, outcome}
	GCBlobs    prometheus.Counter // testorama_gc_deleted_blobs_total (GC job lands with add-storage-ops)

	// storage quotas (add-storage-quotas): ledger-derived usage + the
	// keep-rule-blocked flag, both set by the hourly quota job (the usage
	// queries are two indexed SUMs — no storage-backend calls).
	StorageUsage     *CappedGaugeVec // testorama_storage_usage_bytes{scope=global|project, project}
	QuotaUnreachable *CappedGaugeVec // testorama_quota_unreachable{scope=global|project, project} (1 = keep rules keep the scope over quota)

	// quotaRun is the last quota-job outcome for /api/v1/status (plain
	// state, not a metric: the soft/unreachable flags are status fields).
	quotaRun atomic.Pointer[QuotaRunState]

	// audit surface (spec 11): one counter per audited action
	AuditActions *CappedCounterVec // testorama_audit_actions_total{action}

	// job events (spec 09 job registry): one counter + one proper duration
	// histogram per (job, outcome) — the audit row and outbox event are the
	// verbose record, these are the alertable aggregates.
	JobFinished *CappedCounterVec   // testorama_job_finished_total{job, outcome}
	JobDuration *CappedHistogramVec // testorama_job_finished_duration_seconds{job, outcome}

	// volume watcher (spec 05 shared-volume mode, add-volume-watcher): per
	// mapping files and batches — file outcomes mirror the registry statuses
	// (stored | noop | quarantined), batch outcomes are ok | rejected. The
	// mapping label is the volumes.yaml entry name (default: the dir).
	VolumeFiles   *CappedCounterVec // testorama_volume_files_total{mapping, outcome}
	VolumeBatches *CappedCounterVec // testorama_volume_batches_total{mapping, outcome}

	// the capped-series warning (never capped itself)
	seriesCapped *prometheus.CounterVec // testorama_metric_series_capped_total{metric}
}

// QuotaRunState is the last quota-job outcome surfaced on /api/v1/status
// (usage bytes themselves are computed live from the ledger; these are the
// flags only the job can know).
type QuotaRunState struct {
	CheckedAtMS int64    `json:"checked_at_ms"`         // unix ms of the last quota pass
	SoftOver    []string `json:"soft_over,omitempty"`   // scopes at/over the soft limit
	Unreachable []string `json:"unreachable,omitempty"` // scopes keep rules keep over quota
}

// NewMetrics builds the M0 metric set. maxSeries <= 0 means DefaultMaxSeries;
// a nil db disables only the scrape-time testRun collectors.
func NewMetrics(d *db.DB, maxSeries int) *Metrics {
	if maxSeries <= 0 {
		maxSeries = DefaultMaxSeries
	}
	m := &Metrics{
		reg: prometheus.NewRegistry(),
		lim: newLimiter(maxSeries),
		dbs: d,
	}
	m.seriesCapped = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "testorama_metric_series_capped_total",
		Help: "Samples dropped because the metric series cardinality cap was reached (raise the cap or un-promote the property)",
	}, []string{"metric"})
	m.reg.MustRegister(m.seriesCapped)

	cap := func(name, help string, labels []string) *CappedCounterVec {
		v := prometheus.NewCounterVec(prometheus.CounterOpts{Name: name, Help: help}, labels)
		m.reg.MustRegister(v)
		return &CappedCounterVec{vec: v, name: name, lim: m.lim, capped: m.seriesCapped}
	}
	hist := func(name, help string, labels []string) *CappedHistogramVec {
		v := prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: name, Help: help, Buckets: durationBuckets,
		}, labels)
		m.reg.MustRegister(v)
		return &CappedHistogramVec{vec: v, name: name, lim: m.lim, capped: m.seriesCapped}
	}

	m.up = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "testorama_up", Help: "1 while the testorama process is serving"})
	m.up.Set(1)
	m.reg.MustRegister(m.up)

	m.IngestUploads = cap("testorama_ingest_uploads_total",
		"Upload batches processed, by outcome (ok | rejected | quarantined)",
		[]string{"project", "outcome"})
	m.IngestResults = cap("testorama_ingest_results_total",
		"Test results ingested, by parse format",
		[]string{"project", "format"})
	m.IngestBatchDur = hist("testorama_ingest_batch_duration_seconds",
		"Ingest batch wall time", []string{"project"})
	m.IngestBatches = cap("testorama_ingest_batches_total",
		"Ingest batch attempts by outcome (committed | rolled_back | rejected)",
		[]string{"project", "outcome"})
	m.IngestWriterHold = hist("testorama_ingest_writer_hold_seconds",
		"Ingest write-transaction hold window (the single-writer occupancy)", []string{"project"})

	m.TestRunDur = hist("testorama_testrun_duration_seconds",
		"TestRun duration (create → finish), observed at every finish path", []string{"project"})

	m.StorageOps = cap("testorama_storage_ops_total",
		"Storage backend operations, by outcome",
		[]string{"backend", "op", "outcome"})
	m.GCBlobs = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "testorama_gc_deleted_blobs_total",
		Help: "Blobs deleted by the storage GC sweep (job lands with add-storage-ops)"})
	m.reg.MustRegister(m.GCBlobs)

	gauge := func(name, help string, labels []string) *CappedGaugeVec {
		v := prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: name, Help: help}, labels)
		m.reg.MustRegister(v)
		return &CappedGaugeVec{vec: v, name: name, lim: m.lim, capped: m.seriesCapped}
	}
	m.StorageUsage = gauge("testorama_storage_usage_bytes",
		"Storage usage in bytes from the blob ledger (dedup-aware; scope=global is the fleet total, scope=project is the project's distinct-hash sum)",
		[]string{"scope", "project"})
	m.QuotaUnreachable = gauge("testorama_quota_unreachable",
		"1 when a quota scope cannot reach its limit because keep rules protect everything deletable",
		[]string{"scope", "project"})

	m.AuditActions = cap("testorama_audit_actions_total",
		"Audited actions, by action name (spec 08 audit surface)",
		[]string{"action"})

	m.JobFinished = cap("testorama_job_finished_total",
		"Background jobs finished, by job name and outcome",
		[]string{"job", "outcome"})
	m.JobDuration = hist("testorama_job_finished_duration_seconds",
		"Background job wall time, by job name and outcome",
		[]string{"job", "outcome"})

	m.VolumeFiles = cap("testorama_volume_files_total",
		"Watched-volume files by mapping and outcome (stored | noop | quarantined | held | oversize)",
		[]string{"mapping", "outcome"})
	m.VolumeBatches = cap("testorama_volume_batches_total",
		"Watched-volume ingest batches, by mapping and outcome (ok | rejected)",
		[]string{"mapping", "outcome"})

	if d != nil {
		m.testRuns = newTestRunCollector(d, m.lim, m.seriesCapped)
		m.reg.MustRegister(m.testRuns)
	}
	return m
}

// Registry exposes the product-plane registry (the /metrics handler and
// the OTel Prometheus bridge).
func (m *Metrics) Registry() *prometheus.Registry { return m.reg }

// SetQuotaRunState records the last quota-job outcome (status endpoint).
func (m *Metrics) SetQuotaRunState(s *QuotaRunState) {
	if m == nil {
		return
	}
	m.quotaRun.Store(s)
}

// QuotaRunState returns the last quota-job outcome (nil before the first
// run or when this process runs no jobs).
func (m *Metrics) QuotaRunState() *QuotaRunState {
	if m == nil {
		return nil
	}
	return m.quotaRun.Load()
}

// MaxSeries reports the configured cardinality cap.
func (m *Metrics) MaxSeries() int { return m.lim.max }

// ActiveSeries reports tracked series fingerprints (diagnostics; -1 when
// unlimited).
func (m *Metrics) ActiveSeries() int { return m.lim.active() }

// TestRunFinished records one testRun finish on the duration histogram. It
// takes seconds straight so every finish path (explicit, implicit batch,
// heartbeat timeout) feeds the same series. Nil-safe.
func (m *Metrics) TestRunFinished(project string, durationSeconds float64) {
	if m == nil || durationSeconds < 0 {
		return
	}
	m.TestRunDur.Observe(durationSeconds, project)
}

// IngestUpload counts one upload-batch outcome on the uploads counter
// (spec 11 series testorama_ingest_uploads_total). Nil-safe like every
// helper below: a service built without AttachMetrics (bare-constructor
// tests, embedders) is unmetered, never panicking on a nil receiver.
func (m *Metrics) IngestUpload(project, outcome string) {
	if m == nil {
		return
	}
	m.IngestUploads.Inc(project, outcome)
}

// IngestResultsAdd adds n parsed results by format (nil-safe; see
// IngestUpload).
func (m *Metrics) IngestResultsAdd(project, format string, n int) {
	if m == nil {
		return
	}
	m.IngestResults.Add(float64(n), project, format)
}

// IngestBatchDuration observes one batch's wall time (nil-safe; see
// IngestUpload). fix-b5-quick B5-07: committed batches only — a
// rolled-back attempt is an attempt (ingest_batches_total{rolled_back}),
// not a duration sample.
func (m *Metrics) IngestBatchDuration(project string, seconds float64) {
	if m == nil {
		return
	}
	m.IngestBatchDur.Observe(seconds, project)
}

// IngestBatchOutcome counts one batch attempt's outcome on the commit-
// plane counter (committed | rolled_back | rejected; nil-safe).
func (m *Metrics) IngestBatchOutcome(project, outcome string) {
	if m == nil {
		return
	}
	m.IngestBatches.Inc(project, outcome)
}

// IngestWriterHoldSeconds observes the batch commit seam's wall window —
// the writer occupancy the performance bar judges (nil-safe).
func (m *Metrics) IngestWriterHoldSeconds(project string, seconds float64) {
	if m == nil {
		return
	}
	m.IngestWriterHold.Observe(seconds, project)
}

// StorageOp records one backend operation outcome. Nil-safe.
func (m *Metrics) StorageOp(backend, op string, err error) {
	if m == nil {
		return
	}
	outcome := "ok"
	if err != nil {
		outcome = "error"
	}
	m.StorageOps.Inc(backend, op, outcome)
}

// AuditAction counts one audited action (spec 11 audit surface). Nil-safe.
func (m *Metrics) AuditAction(action string) {
	if m == nil {
		return
	}
	m.AuditActions.Inc(action)
}

// JobFinishedEvent records one finished background job: the counter's
// {job, outcome} total and the duration histogram (spec 09 job registry;
// the GC sweep also feeds testorama_gc_deleted_blobs_total separately).
// Nil-safe.
func (m *Metrics) JobFinishedEvent(job, outcome string, durationSeconds float64) {
	if m == nil {
		return
	}
	m.JobFinished.Inc(job, outcome)
	m.JobDuration.Observe(durationSeconds, job, outcome)
}

// VolumeFile counts one watched file's outcome on the capped registry
// (spec 05 shared-volume mode): stored | noop | quarantined | held
// (testrun_ref keys unresolved — held until the env file provides them) |
// oversize (over the read cap, skipped until it changes). Nil-safe.
func (m *Metrics) VolumeFile(mapping, outcome string) {
	if m == nil {
		return
	}
	m.VolumeFiles.Inc(mapping, outcome)
}

// VolumeBatch counts one watched-volume ingest batch (ok | rejected) on
// the capped registry. Nil-safe.
func (m *Metrics) VolumeBatch(mapping, outcome string) {
	if m == nil {
		return
	}
	m.VolumeBatches.Inc(mapping, outcome)
}
