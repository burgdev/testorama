package server

// textdict_gc.go — the message/trace dictionary GC's periodic lane
// (run-9 audit LOW, fix-audit-run9): the sweep itself lives with the
// dictionaries' writer (internal/ingest/textdict_gc.go); this file
// registers it on the jobs registry like the tus staging janitor —
// hourly, behind the DB lease (single sweeper across worker
// processes). The per-pass quota bounds each run; a quiet pass (0,0)
// writes no audit row (the audit-noise law).
import (
	"context"
	"time"

	"github.com/burgdev/testorama/internal/ops"
)

const textDictGCJob = "textdict-gc"

func (s *Server) registerTextDictGC(ctx context.Context) {
	if s.jobs == nil || s.svc == nil {
		return
	}
	if err := s.jobs.EnsureJob(ctx, ops.Job{
		Name:     textDictGCJob,
		Interval: time.Hour,
		QuietWhen: func(summary map[string]any) bool {
			msgs, _ := summary["messagesSwept"].(int64)
			traces, _ := summary["tracesSwept"].(int64)
			return msgs == 0 && traces == 0
		},
		Run: func(ctx context.Context) (map[string]any, error) {
			msgs, traces, err := s.svc.SweepTextDicts(ctx)
			if err != nil {
				return nil, err
			}
			if msgs > 0 || traces > 0 {
				s.log.Info("ingest: text dictionary gc swept orphans",
					"messages", msgs, "traces", traces)
			}
			return map[string]any{"messagesSwept": msgs, "tracesSwept": traces}, nil
		},
	}); err != nil {
		s.log.Error("ingest: text dictionary gc job registration failed (orphan dictionary rows will accumulate until the next boot)", "err", err.Error())
	}
}
