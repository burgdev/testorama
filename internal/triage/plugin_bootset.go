package triage

// plugin_bootset.go — ONE READ-ONLY ACCESSOR: the deployment's boot
// active set, its async names (openspec add-detector-plugin-protocol,
// the final seam review's finding 1). triage.yaml's fingerprint.active
// (and the TESTORAMA_TRIAGE_FP_ACTIVE comma list) is a DOCUMENTED deploy
// plane of the active set (settings.go, applyActiveTypes): the loader
// splits it into the windows (Fingerprint.ActiveTypes) and the async
// names (Fingerprint.PluginTypes), and the resolver starts EVERY
// project's config from it (fpCfgFor: cfg := s.cfg.Fingerprint), under
// the stored planes. The boot mapping (SeedGlobalFingerprintFromConfig)
// copies only case_scoped and signature_anchor onto the instance row, so
// NOTHING STORED names the boot plane's async types: a reader that looks
// only at the stored planes never sees them. The server's activation
// event reads them here to decide whether its stored-plane pre-filter may
// bound its candidate projects. This file changes nothing: no lock is
// held (the config is a value copied at construction and never written
// since), and the answer is a copy.

// BootActiveAsyncTypes answers the async names of the deployment's boot
// active set — the plugin: names triage.yaml's fingerprint.active (or
// TESTORAMA_TRIAGE_FP_ACTIVE) spells — in the config's own order; nil
// when it spells none. These are the names the resolver seeds into EVERY
// project's config before any stored plane applies. A stored plane that
// spells its own active list REPLACES them for its projects (the
// list-replaces law), so a name's presence here says "every project may
// enable it", never "every project enables it": the caller still asks
// the resolver (EffectiveFingerprintPolicy) per project.
func (s *Service) BootActiveAsyncTypes() []string {
	if len(s.cfg.Fingerprint.PluginTypes) == 0 {
		return nil
	}
	return append([]string(nil), s.cfg.Fingerprint.PluginTypes...)
}
