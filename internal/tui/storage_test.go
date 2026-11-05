// storage_test.go — the storage card (add-storage-analytics-retention):
// the fetcher decodes the admin usage project document (scope=project,
// the current project param), a 403 surfaces as an error the card
// renders as guidance, and the pane renders the label laws (estimate
// labels, quota line, retention ladder, next-sweep estimate).
package tui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const usageDoc = `{"data":{
  "scope":"project","org_id":null,"generated_at":1730000000000,
  "blob_bytes":4096,"blob_bytes_additive":false,"pinned_blob_bytes":1024,
  "db_bytes":204800,"db_bytes_estimate":true,"db_bytes_method":"row-proportional-estimate",
  "result_rows":12,"attachment_count":3,
  "quota":{"bytes":8192,"used":4096,"pct":0.5,"soft_pct":0.8,"over_soft":false,"quota_unreachable":false},
  "retention":{"attachments_large_days":7,"attachments_days":30,"raw_passed_days":14,"raw_failed_days":180,"result_grace_days":30,"testrun_days":365,"override":false,"rules":0},
  "trend":[],"next_sweep":{"estimate":true,"at":"2026-11-06T02:00:00Z","interval":"24h0m0s","anchor":"02:00","last_run_at":1730000000000,"last_outcome":"ok"}}}`

func TestStorageUsageFetch(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.String()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(usageDoc))
	}))
	defer srv.Close()

	f := newFetcher(newTestClient(srv.URL), "acme", 50)
	doc, err := f.storageUsage(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotPath, "scope=project") || !strings.Contains(gotPath, "project=acme") {
		t.Fatalf("fetch must scope to the current project: %s", gotPath)
	}
	if doc.BlobBytes != 4096 || doc.PinnedBlobBytes != 1024 || !doc.DBBytesEstimate {
		t.Fatalf("decode: %+v", doc)
	}
	if doc.Quota == nil || doc.Quota.Bytes != 8192 {
		t.Fatalf("quota decode: %+v", doc.Quota)
	}
	if doc.NextSweep == nil || doc.NextSweep.Anchor != "02:00" || !doc.NextSweep.Estimate {
		t.Fatalf("next sweep decode: %+v", doc.NextSweep)
	}

	// A 403 (key without usage:read) surfaces as the error the card
	// renders as guidance — never a crash.
	denied := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"status":403,"code":"forbidden","message":"missing scope: usage:read"}`))
	}))
	defer denied.Close()
	f2 := newFetcher(newTestClient(denied.URL), "acme", 50)
	if _, err := f2.storageUsage(context.Background()); err == nil {
		t.Fatal("403 must surface as an error")
	}
}

func TestStoragePaneRenders(t *testing.T) {
	m := New(Config{Base: "http://x", Project: "acme", Theme: "dark"})
	m.storage = &storageState{}
	// Seed the card directly: the pane is a pure renderer over the state.
	m.storage.doc = &StorageUsage{Scope: "project", BlobBytes: 4096, PinnedBlobBytes: 1024,
		DBBytes: 204800, DBBytesEstimate: true, DBBytesMethod: "row-proportional-estimate",
		ResultRows: 12, AttachmentCount: 3, NextSweep: &struct {
			At       string `json:"at"`
			Anchor   string `json:"anchor"`
			Estimate bool   `json:"estimate"`
		}{At: "2026-11-06T02:00:00Z", Anchor: "02:00", Estimate: true}}
	m.storage.doc.Quota = &struct {
		Bytes       int64    `json:"bytes"`
		Used        int64    `json:"used"`
		Pct         *float64 `json:"pct"`
		OverSoft    bool     `json:"over_soft"`
		Unreachable bool     `json:"quota_unreachable"`
	}{Bytes: 8192, Used: 4096}
	m.view = viewStorage
	out := m.View()
	for _, want := range []string{
		"storage", "4.0 KiB", "1.0 KiB", "estimate",
		"quota", "counts toward quota", "02:00", "esc back",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("pane must render %q:\n%s", want, out)
		}
	}

	// The error state guides (403 wording), never a crash.
	m.storage = &storageState{err: context.DeadlineExceeded}
	out = m.View()
	if !strings.Contains(out, "usage read failed") || !strings.Contains(out, "usage:read") {
		t.Fatalf("error state must guide:\n%s", out)
	}

	// The `:storage` command is registered; first open fetches (fresh
	// state), later opens reuse the card.
	found := false
	for _, c := range commandRegistry {
		if c.name == "storage" {
			found = true
		}
	}
	if !found {
		t.Fatal(":storage must be a registered command")
	}
	m2 := New(Config{Base: "http://x", Project: "acme", Theme: "dark"})
	if cmd := m2.gotoView(viewStorage); m2.view != viewStorage || cmd == nil {
		t.Fatal("gotoView(viewStorage) must switch the view and fetch on first open")
	}
}
