package server

// declared.go — the projects.yaml PLANE (add-projects-as-config tasks
// 3.1–3.5): the loader's declarations reach the database through the
// auth store's whole-law application (internal/auth/declared.go, design
// §3). The server maps the snapshot's declarations, runs the
// application at boot (serve.go, before the listener — a refusal aborts
// the boot) and at every successful reload (the manager hook), and
// keeps the standing refusal for the status route's projects_error and
// the reload answer's 409. The changed-guard (design §4) compares
// against the last APPLIED declarations, never the last LOADED file:
// a reload whose declarations are unchanged re-runs the application
// exactly when a refusal stands (the operator mended the database and
// wants the retry), and a mended file re-applies by differing.

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/live"
	"github.com/burgdev/testorama/internal/repo"
)

// declaredState is the plane's standing between reloads (one server,
// one applier: the manager serializes reloads, the boot precedes them).
type declaredState struct {
	mu sync.Mutex
	// lastApplied is the declaration list of the last application that
	// RAN TO COMMIT — nil until the first application. The changed-guard
	// compares against THIS, never the loaded snapshot (design §4).
	lastApplied []auth.DeclaredProject
	// refusal is the standing refusal of the last application attempt —
	// nil when the last attempt succeeded. The status route carries it
	// as projects_error; the reload answer carries it as a 409.
	refusal *auth.DeclaredRefusal
}

// mapDeclared maps the snapshot's declarations onto the application's
// shape: the ordinal is the file's own 1-based numbering (the loader
// preserves file order), so a refusal names the entry exactly as the
// file spells it. The repository pair rides along, normalized as the
// loader judged it (add-projects-config-repo-key).
func mapDeclared(cur *config.Snapshot) []auth.DeclaredProject {
	if cur == nil || cur.Dir == nil || len(cur.Dir.Declared) == 0 {
		return nil
	}
	out := make([]auth.DeclaredProject, 0, len(cur.Dir.Declared))
	for i, p := range cur.Dir.Declared {
		out = append(out, auth.DeclaredProject{
			ID:          p.ID,
			Name:        p.Name,
			Description: p.Description,
			Space:       p.Space,
			Repo:        p.Repo,
			Line:        p.Line,
			Index:       i + 1,
		})
	}
	return out
}

// declaredKey is one declaration's place in the changed-guard's set:
// the four declared fields and the repository pair ("" when the entry
// declares none — a declared pair always carries an address, so the
// empty tail is the absent pair's and no other's).
func declaredKey(p auth.DeclaredProject) string {
	k := p.ID + "\x00" + p.Name + "\x00" + p.Description + "\x00" + p.Space
	if p.Repo != nil {
		k += "\x00" + p.Repo.URL + "\x00" + p.Repo.Provider
	}
	return k
}

// declaredSetsEqual compares two declaration lists as SETS (the order
// is not meaning: a reordered file with the same declarations re-applies
// nothing). The pair is part of the key: a file that changes only a
// repository applies (design §4 of add-projects-config-repo-key).
func declaredSetsEqual(a, b []auth.DeclaredProject) bool {
	if len(a) != len(b) {
		return false
	}
	ka := make([]string, 0, len(a))
	for _, p := range a {
		ka = append(ka, declaredKey(p))
	}
	kb := make([]string, 0, len(b))
	for _, p := range b {
		kb = append(kb, declaredKey(p))
	}
	sort.Strings(ka)
	sort.Strings(kb)
	for i := range ka {
		if ka[i] != kb[i] {
			return false
		}
	}
	return true
}

// ApplyDeclaredProjects runs the application for the manager's CURRENT
// snapshot — the boot path (serve.go calls it before the listener and
// aborts the process on the returned error) and the test envs' boot
// seam. Nil when no manager is wired (no config dir: nothing to apply).
func (s *Server) ApplyDeclaredProjects(ctx context.Context) error {
	if s.cfgMgr == nil {
		return nil
	}
	return s.applyDeclaredProjects(ctx, s.cfgMgr.Current())
}

// applyDeclaredProjects is the changed-guard + application + recording
// (design §4): a refused load leaves the standing declarations; a
// refused load keeps lastApplied; equal, refusal-free → nothing;
// equal WITH a standing refusal → the retry; differ → apply.
func (s *Server) applyDeclaredProjects(ctx context.Context, cur *config.Snapshot) error {
	if cur == nil {
		return nil
	}
	if cur.Err != nil {
		// The loader refused the file: the last applied declarations
		// stand untouched, the standing refusal (if any) stands too.
		return nil
	}
	decls := mapDeclared(cur)

	s.decl.mu.Lock()
	same := declaredSetsEqual(s.decl.lastApplied, decls)
	standing := s.decl.refusal
	s.decl.mu.Unlock()
	if same && standing == nil {
		// Unchanged declarations, no refusal: nothing (the hand-made
		// change since the last application stands — design §4).
		return nil
	}
	if same && standing != nil {
		s.log.Info("config: projects.yaml unchanged; retrying the refused application")
	}

	changes, refusal, err := s.users.ApplyDeclaredProjects(ctx, "", decls)
	if err != nil {
		return fmt.Errorf("config: projects.yaml application failed: %w", err)
	}
	if refusal != nil {
		s.recordDeclaredRefusal(ctx, cur, refusal)
		return refusal
	}
	s.recordDeclaredSuccess(ctx, decls, changes)
	return nil
}

// recordDeclaredRefusal lands the refusal's three records (design
// §6): the standing key (projects_error / the reload 409), the audit
// row (project.declare.rejected) and the ops alarm — the spec's own
// type, projects.apply_rejected (the rejected-RELOAD alarm
// config.reload_rejected stays the loader path's, the manager hook's).
func (s *Server) recordDeclaredRefusal(ctx context.Context, cur *config.Snapshot, refusal *auth.DeclaredRefusal) {
	s.decl.mu.Lock()
	s.decl.refusal = refusal
	s.decl.mu.Unlock()
	s.log.Error("config: projects.yaml apply rejected; keeping last applied",
		"err", refusal.Error())
	s.audit.Record(ctx, auth.AuditEntry{
		Actor:  events.ActorSystem,
		Action: auth.AuditProjectDeclareRejected,
		Target: s.cfg.ConfigDir,
		After: map[string]any{
			"file":    "projects.yaml",
			"line":    refusal.Line,
			"entry":   refusal.ID,
			"message": refusal.Message,
		},
	})
	// The alarm rides the application's own context (bounded): on the
	// boot path the context is the serve context, still live; on the
	// reload path it is the hook's bounded context.
	actx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	live.EmitAlarm(actx, s.db, s.log, "projects.apply_rejected",
		map[string]any{"error": refusal.Error(), "kept": "projects"})
}

// recordDeclaredSuccess clears the standing refusal, remembers the
// applied list, and lands the per-change records (design §6): one
// project.created outbox row per created project, one audit row per
// change — project.create for a created project, project.declare.update
// for a renamed/re-described row, and the space.project.assign /
// unassign rows beside the declare.update when the application moved a
// project. The repository rides the same rows (add-projects-config-repo-
// key design §3): a created project's pair rides its create row, a pair
// the application set on a present row gains its repo before and after
// on the declare.update row AND the standing project.repo.set row the
// route writes (actor system, the file named as the source) — one
// action keeps one meaning across every writer. An unchanged change
// writes NOTHING; no project.repo.clear ever comes from the file.
func (s *Server) recordDeclaredSuccess(ctx context.Context, decls []auth.DeclaredProject, changes []auth.DeclaredChange) {
	s.decl.mu.Lock()
	s.decl.lastApplied = decls
	s.decl.refusal = nil
	s.decl.mu.Unlock()

	created, updated, unchanged := 0, 0, 0
	for _, ch := range changes {
		switch ch.Outcome {
		case auth.DeclaredCreated:
			created++
			// Event parity with the admin create (routes_query.go): one
			// project.created outbox row, the system as actor — SSE
			// subscribers learn a declared create exactly like an
			// explicit one.
			e := events.New(events.ProjectCreated, ch.ID, "", map[string]any{"project": ch.ID, "actor": events.ActorSystem})
			if raw, merr := json.Marshal(e.Payload); merr == nil {
				_, _ = s.db.Write.ExecContext(ctx, s.db.Rebind(
					`INSERT INTO event_outbox (id, org_id, event_type, project_id, testrun_id, actor, payload, created_at)
					 VALUES (?, COALESCE((SELECT org_id FROM projects WHERE id = ?), 'org_00000000000000000000000001'), ?, ?, ?, ?, ?, ?)`),
					e.ID, e.ProjectID, e.Type, e.ProjectID, e.TestRunID, e.Actor, raw, e.CreatedAt)
			}
			after := map[string]any{
				"id": ch.ID, "name": ch.NameAfter, "description": ch.DescriptionAfter,
				"space": ch.SpaceAfter, "source": "projects.yaml",
			}
			if ch.RepoAfter != nil {
				// A born-with value rides the create row, as a born-with
				// space does.
				after["repo"] = declaredRepoJSON(ch.RepoAfter)
			}
			s.audit.Record(ctx, auth.AuditEntry{
				Actor:  events.ActorSystem,
				Action: "project.create",
				Target: "project:" + ch.ID,
				After:  after,
			})
		case auth.DeclaredUpdated:
			updated++
			s.audit.Record(ctx, auth.AuditEntry{
				Actor:  events.ActorSystem,
				Action: auth.AuditProjectDeclareUpdate,
				Target: "project:" + ch.ID,
				// The repository among the fields: the stored pair before
				// (null when the project had none), the row's pair after.
				Before: map[string]any{"name": ch.NameBefore, "description": ch.DescriptionBefore, "space": ch.SpaceBefore,
					"repo": declaredRepoJSON(ch.RepoBefore)},
				After: map[string]any{"name": ch.NameAfter, "description": ch.DescriptionAfter, "space": ch.SpaceAfter,
					"repo": declaredRepoJSON(ch.RepoAfter), "source": "projects.yaml"},
			})
			if ch.Moved {
				action, space := "space.project.assign", ch.SpaceAfter
				if ch.Unassign {
					action, space = "space.project.unassign", ch.SpaceBefore
				}
				s.audit.Record(ctx, auth.AuditEntry{
					Actor:  events.ActorSystem,
					Action: action,
					Target: "space:" + space + ":" + ch.ID,
					After:  map[string]any{"source": "projects.yaml"},
				})
			}
			if ch.RepoSet {
				// The standing row the route writes, its shape plus the
				// source: one action, one meaning, across every writer.
				s.audit.Record(ctx, auth.AuditEntry{
					Actor:  events.ActorSystem,
					Action: "project.repo.set",
					Target: "project:" + ch.ID,
					After: map[string]any{"url": ch.RepoAfter.URL, "provider": ch.RepoAfter.Provider,
						"source": "projects.yaml"},
				})
			}
		default:
			unchanged++
		}
	}
	if created+updated > 0 {
		s.log.Info("config: projects.yaml applied",
			"declared", len(decls), "created", created, "updated", updated, "unchanged", unchanged)
	}
}

// declaredRepoJSON is a pair as an audit snapshot's `repo` value: the
// route's own shape ({url, provider}), null when the project has none
// (a nil map marshals to null).
func declaredRepoJSON(pair *repo.RepoRef) map[string]any {
	if pair == nil {
		return nil
	}
	return map[string]any{"url": pair.URL, "provider": pair.Provider}
}

// declaredReloadHook runs the application after every reload whose
// SNAPSHOT loaded clean (a refused load keeps the last applied
// declarations standing — design §4). Registered on the manager in
// NewWithOptions, beside the rejected-reload alarm hook.
func (s *Server) declaredReloadHook(old, fresh *config.Snapshot) {
	if fresh == nil || fresh.Err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.applyDeclaredProjects(ctx, fresh); err != nil {
		// The hook path has no answer to carry the refusal to: the
		// records (audit row, alarm, projects_error) are the refusal's
		// voice; this line is the operator's breadcrumb.
		s.log.Error("config: projects.yaml application failed on reload", "err", err.Error())
	}
}

// declaredProjectsError is the status route's projects_error value: the
// standing refusal's message, or "" (the key is omitted) when the last
// application succeeded or the plane never ran.
func (s *Server) declaredProjectsError() string {
	s.decl.mu.Lock()
	defer s.decl.mu.Unlock()
	if s.decl.refusal == nil {
		return ""
	}
	return s.decl.refusal.Error()
}
