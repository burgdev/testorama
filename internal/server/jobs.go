// Jobs registry wiring (spec 09): when the process's role set includes
// worker, the server owns ALL recurring maintenance through one registry
// behind DB leases — a second serve (any role) against the same DB never
// double-runs a job. api-only processes skip the registry entirely.
package server

import (
	"context"
	"log/slog"
	"os"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/live"
	"github.com/burgdev/testorama/internal/ops"
)

// startJobs builds the registry (gc + audit-prune), starts it on the given
// context and returns it. An invalid TESTORAMA_RETENTION_* / GC interval
// environment degrades to defaults with a loud error — serve validates
// these at boot (fail-loud path), so this is a last-resort guard for
// hand-built configurations (tests, embedders).
func (s *Server) startJobs(ctx context.Context) *ops.Registry {
	envLadder, err := ops.RetentionFromEnv(os.Getenv)
	if err != nil {
		s.log.Error("jobs: retention env invalid; defaults kept", "err", err.Error())
		envLadder = ops.EnvLadder{}
	}
	interval, err := ops.GCIntervalFromEnv(nil)
	if err != nil {
		s.log.Error("jobs: TESTORAMA_GC_INTERVAL invalid; default cadence kept", "err", err.Error())
		interval = ops.DefaultGCInterval
	}
	retention := func() (ops.RetentionView, error) {
		var dir *config.DirConfig
		if s.cfgMgr != nil {
			if snap := s.cfgMgr.Current(); snap != nil {
				dir = snap.Dir
			}
		}
		return ops.ResolveRetention(envLadder, dir)
	}
	reg := ops.NewRegistry(s.db, ops.RegistryOptions{Metrics: s.metrics})
	if err := (ops.DefaultDeps{
		DB:         s.db,
		Store:      s.store,
		Retention:  retention,
		GCInterval: interval,
		Metrics:    s.metrics,
	}).RegisterDefaults(reg); err != nil {
		s.log.Error("jobs: registry build failed", "err", err.Error())
		return nil
	}
	reg.Start(ctx)
	jobs := reg.Jobs()
	names := make([]string, 0, len(jobs))
	for _, j := range jobs {
		if j.Interval > 0 {
			names = append(names, j.Name)
		}
	}
	slog.Info("job registry started", "scheduled", names)

	// Shared-volume watcher (spec 05 / add-volume-watcher): volumes.yaml
	// mappings run server-side on the worker role — one watcher per mapping
	// behind a registry lease, ingesting straight into the pipeline and
	// heartbeating the live manager on file activity (a quiet volume goes
	// stale and the finisher auto-finishes it, reason=timeout). No config
	// dir → no mappings → nothing to watch.
	if s.cfgMgr != nil {
		heartbeatFn := func(ctx context.Context, projectID, testRunID string) error {
			_, err := s.lv.Heartbeat(ctx, projectID, testRunID)
			return err
		}
		sup := live.NewVolumeSupervisor(live.VolumeDeps{
			Registry:  reg,
			Ingest:    s.svc,
			Heartbeat: heartbeatFn,
			// OrgOf (orgs slice 2): tenancy for volume ingests — nil here
			// would panic the flush loop on the first batch (add-orgs-tenancy
			// regression). Resolves via the store; unknown project = no batch.
			OrgOf: func(ctx context.Context, project string) (string, bool, error) {
				return s.db.ProjectOrg(ctx, project)
			},
			Mappings: func() []config.VolumeMapping {
				snap := s.cfgMgr.Current()
				if snap == nil || snap.Dir == nil {
					return nil
				}
				return snap.Dir.Volumes
			},
			Metrics: s.metrics,
		})
		sup.Start(ctx)
	}
	return reg
}

// Jobs exposes the registry (nil when this process runs no jobs — role
// api). Tests and admin surfaces use this to probe leases / run one-shots.
func (s *Server) Jobs() *ops.Registry { return s.jobs }

// RunsJobs reports whether this process runs background jobs (TESTORAMA_ROLES
// api → false; worker/all → true).
func (s *Server) RunsJobs() bool { return s.jobs != nil }
