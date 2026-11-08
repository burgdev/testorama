package ingest_test

// messagekey_parity_test.go — the PARITY LAW (openspec
// add-analytics-foundations, section 1): test_results.message_key is
// written by model.ResultMessageKey and must classify byte-identically
// to triage.MessageKey under the DEFAULT fingerprint config
// (MessageLines=1) — the unconfirmed failure grouping lines up with the
// message-tier defect suggestions, and drift here would silently fork
// the two grouping surfaces.
//
// External test package on purpose: internal/triage imports
// internal/ingest, so an in-package test file could not import triage.

import (
	"testing"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/triage"
)

func TestResultMessageKeyParityWithTriageMessageKey(t *testing.T) {
	// The zero-value config IS the default shape for the message tier
	// (messageLines() answers 1 for any value <= 0) — the config ingest
	// never sees when it writes the column.
	cfg := triage.FingerprintConfig{}
	corpus := []struct{ status, message string }{
		{"failed", "Connection refused"},
		{"failed", "Timeout after 30000ms waiting for 0x7f3a2b"},
		{"failed", "uuid 550e8400-e29b-41d4-a716-446655440000 not found"},
		{"failed", "at 2026-11-08T12:34:56.789Z, epoch 1762605296 or 1762605296123"},
		{"failed", "sha abc1234567890abcdef42 and short run abcdefabcdef"},
		{"failed", "took 1.5s plus 250ms and 42us and 100ns"},
		{"failed", "expected \"7\" but got '8' — counts differ\t\tby 3"},
		{"failed", "  leading and TRAILING spaces  "},
		{"failed", ""},
		{"failed", "\n"},
		{"failed", "first line is the identity\nsecond line with 99 numbers is not"},
		{"failed", "\nthe first line is EMPTY — it keeps its place"},
		{"broken", "MiXeD CaSe STATUS"},
		{"passed", "all good"},
		{"unknown", ""},
	}
	for _, c := range corpus {
		want := triage.MessageKey(cfg, c.status, c.message)
		got := model.ResultMessageKey(c.status, c.message)
		if got != want {
			t.Errorf("parity drift: status=%q message=%q\n  model.ResultMessageKey = %s\n  triage.MessageKey    = %s",
				c.status, c.message, got, want)
		}
		if again := model.ResultMessageKey(c.status, c.message); again != got {
			t.Errorf("not deterministic for status=%q message=%q", c.status, c.message)
		}
	}
	// Different first lines must differ; different statuses must differ.
	if model.ResultMessageKey("failed", "a") == model.ResultMessageKey("failed", "b") {
		t.Error("distinct first lines must hash distinctly")
	}
	if model.ResultMessageKey("failed", "a") == model.ResultMessageKey("broken", "a") {
		t.Error("distinct statuses must hash distinctly")
	}
}
