package ingest

// pluginhooks.go — transform activation for plugins (openspec:
// add-plugin-system, slice 2a). internal/plugin re-declares the transform
// contract (D-S1.7) so the plugin core pulls no data-plane deps; this
// file is the OTHER half of that seam: the ingest-side adapter plus the
// activation gate.
//
// Activation is config-gated by construction: the (slice-2b) server
// attaches a hook source only when plugins are enabled, and the source
// itself returns only plugins that (a) declare the transform capability
// and (b) are running. No source attached — or an empty snapshot —
// leaves the chain exactly as declared in Options.Transforms: zero added
// work per batch beyond one nil check.
//
// Fail policy: the adapter reports the plugin's policy verbatim
// (manifest transforms[].fail, config override, then default), so
// applyChain stays the single decision point — a plugin that errors,
// times out, or is dropped by its dispatcher lane fails open (logged +
// transform_skipped on the batch) or closed (409, nothing indexed)
// exactly like any other chain member.

import (
	"context"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/plugin"
)

// PluginHooks supplies the CURRENT plugin transform hooks. Both
// *plugin.Host and *plugin.TransformDispatcher implement it; the
// dispatcher is the recommended wiring — its per-plugin queues keep a
// slow or hung plugin from holding the ingest write path.
type PluginHooks interface {
	TransformHooks() []plugin.Transform
}

// PluginTransforms adapts host transform hooks onto the ingest chain.
// The chain order is the host's id-sorted snapshot order.
func PluginTransforms(hooks []plugin.Transform) []Transform {
	if len(hooks) == 0 {
		return nil // no plugin declares transform → nothing added to the chain
	}
	out := make([]Transform, 0, len(hooks))
	for _, h := range hooks {
		out = append(out, pluginTransform{h: h})
	}
	return out
}

// pluginTransform adapts one plugin hook; metadata delegates live so
// policy/version track the plugin's current config, not a stale copy.
type pluginTransform struct {
	h plugin.Transform
}

func (p pluginTransform) Kind() string    { return "plugin" }
func (p pluginTransform) ID() string      { return p.h.ID() }
func (p pluginTransform) Version() string { return p.h.Version() }
func (p pluginTransform) Policy() Policy  { return Policy(p.h.Policy()) }
func (p pluginTransform) Apply(ctx context.Context, results []model.Result) error {
	return p.h.Apply(ctx, results)
}

// AttachPluginTransforms gates plugin-transform activation. Attach
// before serving traffic (the gate is a plain field read per batch);
// nil detaches. The chain stays append-only: declared Options.Transforms
// run first, then the plugin hooks.
func (s *Service) AttachPluginTransforms(src PluginHooks) {
	s.transformMu.Lock()
	defer s.transformMu.Unlock()
	s.transformSrc = src
}

// pluginSource snapshots the attached hook source (nil = activation off).
func (s *Service) pluginSource() PluginHooks {
	s.transformMu.RLock()
	defer s.transformMu.RUnlock()
	return s.transformSrc
}

// batchChain resolves the transform chain for ONE batch: the declared
// chain plus, when activation is on and plugins are up, the adapted
// plugin hooks. Resolved once per batch so the recorded chain
// (testruns.transform_chain) is exactly the chain that ran.
func (s *Service) batchChain() []Transform {
	declared := s.opt.Transforms
	src := s.pluginSource()
	if src == nil {
		return declared
	}
	adapted := PluginTransforms(src.TransformHooks())
	if len(adapted) == 0 {
		return declared
	}
	chain := make([]Transform, 0, len(declared)+len(adapted))
	chain = append(chain, declared...)
	chain = append(chain, adapted...)
	return chain
}
