package triage

// plugin_records.go — the READ side of a plugin producer's per-org triage
// records (openspec add-detector-plugin-protocol, design section 3, the
// ruling of 2515dd4e: the records reset in TWO moments only, a host load
// or reload and an operator's enable, never a crash respawn). One
// read-only accessor, so the server's oracle of the second moment reads
// the record right after the enable handler returns instead of inferring
// it from behaviour. It changes nothing: no lock is held beyond a copy,
// and the two locks are taken one after the other, in the order the
// writers take them (pluginProducersOfRecord, resetPluginProducerRecords).

import (
	"sort"
	"strings"
)

// PluginProducerRecord is one (org, producer) entry of a plugin's per-org
// records: the health outcome the classifier's arm 5 reads (ok when
// nothing is tracked, exactly as that arm reads it), the per-org
// consecutive-failure count, and whether that org's circuit is open.
type PluginProducerRecord struct {
	Org         string `json:"org"`
	Producer    string `json:"producer"`
	Outcome     string `json:"outcome"`
	Consecutive int    `json:"consecutive"`
	Open        bool   `json:"open"`
}

// PluginProducerRecords answers every per-org record held for one
// plugin's producers (<pluginId>/<detectorId>), org then producer order.
// An org appears once its health or its breaker holds an entry for one of
// them; a producer whose records were reset reads ok with a zero count
// and a closed circuit (the reset keeps the breaker entry and clears its
// state). A plugin with no record anywhere, a plugin that hosts no
// detector, and a service with no host wired all answer an empty list.
func (s *Service) PluginProducerRecords(pluginID string) []PluginProducerRecord {
	prefix := pluginID + "/"
	// pluginHealthKey and breakKey both are {org, producer}, so each
	// converts to the read's own key.
	type key struct{ org, producer string }
	health := map[key]string{}
	s.fpHookMu.RLock()
	for k, o := range s.fpPluginHealth {
		if strings.HasPrefix(k.producer, prefix) {
			health[key(k)] = fpOutcomeName(o)
		}
	}
	s.fpHookMu.RUnlock()
	type circuit struct {
		consecutive int
		open        bool
	}
	breakers := map[key]circuit{}
	s.breakerMu.Lock()
	for k, st := range s.breakers {
		if strings.HasPrefix(k.producer, prefix) {
			breakers[key(k)] = circuit{consecutive: st.consecutive, open: st.open}
		}
	}
	s.breakerMu.Unlock()
	seen := map[key]bool{}
	for k := range health {
		seen[k] = true
	}
	for k := range breakers {
		seen[k] = true
	}
	keys := make([]key, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].org != keys[j].org {
			return keys[i].org < keys[j].org
		}
		return keys[i].producer < keys[j].producer
	})
	out := make([]PluginProducerRecord, 0, len(keys))
	for _, k := range keys {
		outcome := health[k]
		if outcome == "" {
			outcome = fpOutcomeName(fpOutcomeOK)
		}
		c := breakers[k]
		out = append(out, PluginProducerRecord{Org: k.org, Producer: k.producer, Outcome: outcome,
			Consecutive: c.consecutive, Open: c.open})
	}
	return out
}
