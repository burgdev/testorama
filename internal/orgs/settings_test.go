// Org settings tier probes (openspec add-orgs-tenancy slice 3, task
// 3.2): the enumerated per-org DB-backed keys, typed validation, and
// the secrets law (write-only, never rendered).
package orgs

import (
	"context"
	"errors"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// TestOrgSettingsTierLaws: set/get/delete round-trip, the typed
// validators of the enumerated keys, liberal unknown-key acceptance
// (the KV is a seam other changes own), and the secret masking.
func TestOrgSettingsTierLaws(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	org := model.DefaultOrgID

	// round-trip a ui.* key (the effective tier's namespace)
	if _, err := s.SetSetting(ctx, org, "ui.theme", "dark", "user:u1"); err != nil {
		t.Fatal(err)
	}
	entries, err := s.ListSettings(ctx, org)
	if err != nil || len(entries) != 1 {
		t.Fatalf("list: %v %v", entries, err)
	}
	if entries[0].Value != "dark" || entries[0].Secret || entries[0].UpdatedBy != "user:u1" {
		t.Fatalf("entry: %+v", entries[0])
	}

	// the enumerated per-org keys round-trip
	for k, v := range map[string]string{
		"oidc.issuer":            "https://sso.example.com",
		"oidc.client_id":         "testorama",
		"oidc.client_secret":     "s3cret-value",
		"smtp.host":              "smtp.example.com",
		"smtp.port":              "587",
		"smtp.from":              "bot@example.com",
		"smtp.password":          "hunter2",
		"retention.default_days": "90",
		"quota.max_storage_gb":   "100",
		"storage.url":            "s3://key:secret@bucket",
	} {
		if _, err := s.SetSetting(ctx, org, k, v, "admin"); err != nil {
			t.Errorf("set %s: %v", k, err)
		}
	}

	// typed validation refuses the lawless shapes
	for _, bad := range [][2]string{
		{"oidc.issuer", "not-a-url"},
		{"smtp.port", "70000"},
		{"smtp.port", "0"},
		{"retention.default_days", "-1"},
		{"storage.url", "noscheme"},
		{"smtp.host", "has space"},
	} {
		if _, err := s.SetSetting(ctx, org, bad[0], bad[1], "admin"); err == nil {
			t.Errorf("invalid %s=%q accepted", bad[0], bad[1])
		}
	}

	// liberal unknown keys pass while well-formed (other changes own keys)
	if _, err := s.SetSetting(ctx, org, "sharing.public", "off", "admin"); err != nil {
		t.Errorf("unknown key: %v", err)
	}
	if _, err := s.SetSetting(ctx, org, "BAD KEY", "x", "admin"); err == nil {
		t.Error("malformed key accepted")
	}

	// THE SECRETS LAW: secret-class values NEVER cross the read path
	entries, err = s.ListSettings(ctx, org)
	if err != nil {
		t.Fatal(err)
	}
	leak := map[string]bool{}
	for _, e := range entries {
		if e.Secret {
			if e.Value != "" {
				leak[e.Key] = true
			}
		}
	}
	if len(leak) > 0 {
		t.Fatalf("secret values leaked on read: %v", leak)
	}
	byKey := map[string]SettingEntry{}
	for _, e := range entries {
		byKey[e.Key] = e
	}
	for _, k := range []string{"oidc.client_secret", "smtp.password", "storage.url"} {
		if !byKey[k].Secret {
			t.Fatalf("%s not secret-class: %+v", k, byKey[k])
		}
	}
	// shape-derived secretish keys mask too (the class law's belt)
	if _, err := s.SetSetting(ctx, org, "custom.api_token", "xyz", "admin"); err != nil {
		t.Fatal(err)
	}
	entries, _ = s.ListSettings(ctx, org)
	for _, e := range entries {
		if e.Key == "custom.api_token" && (!e.Secret || e.Value != "") {
			t.Fatalf("shape-secret key rendered: %+v", e)
		}
	}

	// the masked view answers writes too; the consumer seam reads raw
	if v, ok, err := s.SettingValue(ctx, org, "oidc.client_secret"); err != nil || !ok || v != "s3cret-value" {
		t.Fatalf("consumer seam: %q %v %v", v, ok, err)
	}

	// delete: gone, then 404-shaped
	if err := s.DeleteSetting(ctx, org, "ui.theme"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteSetting(ctx, org, "ui.theme"); !errors.Is(err, ErrSettingNotFound) {
		t.Fatalf("double delete: %v", err)
	}
}

// TestOrgSettingsTierIsolation: rows are per-org by construction — a
// second org's tier never answers the first org's reads.
func TestOrgSettingsTierIsolation(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	other, err := s.CreateOrg(ctx, "iso", "Iso")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetSetting(ctx, model.DefaultOrgID, "ui.theme", "dark", "admin"); err != nil {
		t.Fatal(err)
	}
	entries, err := s.ListSettings(ctx, other.ID)
	if err != nil || len(entries) != 0 {
		t.Fatalf("cross-org leak: %v %v", entries, err)
	}
	if v, ok, _ := s.SettingValue(ctx, other.ID, "ui.theme"); ok || v != "" {
		t.Fatalf("cross-org value: %q %v", v, ok)
	}
}

// TestOrgSettingsBatchAtomic pins the slice-3 review MUST 3 at the
// store seam: a batch with an invalid key writes NOTHING (the earlier
// keys — possibly a SECRET — must not strand), and a valid batch
// writes every row in one shot, answering the sorted key set.
func TestOrgSettingsBatchAtomic(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	org := model.DefaultOrgID

	// The reviewer's shape: a SECRET first key, an invalid second —
	// nothing may land.
	if _, err := s.SetSettings(ctx, org, map[string]string{
		"smtp.password": "hunter2", "smtp.port": "70000",
	}, "admin"); err == nil {
		t.Fatal("invalid batch accepted")
	}
	if v, ok, _ := s.SettingValue(ctx, org, "smtp.password"); ok || v != "" {
		t.Fatalf("refused batch persisted smtp.password: (%q, %v)", v, ok)
	}
	if v, ok, _ := s.SettingValue(ctx, org, "smtp.port"); ok || v != "" {
		t.Fatalf("refused batch persisted smtp.port: (%q, %v)", v, ok)
	}

	// A valid batch lands whole, sorted keys answered.
	keys, err := s.SetSettings(ctx, org, map[string]string{
		"ui.theme": "dark", "smtp.port": "587",
	}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 || keys[0] != "smtp.port" || keys[1] != "ui.theme" {
		t.Fatalf("keys answered unsorted: %v", keys)
	}
	for k, want := range map[string]string{"ui.theme": "dark", "smtp.port": "587"} {
		if v, ok, _ := s.SettingValue(ctx, org, k); !ok || v != want {
			t.Fatalf("%s = (%q, %v), want %q", k, v, ok, want)
		}
	}

	// The ui.* vocabularies mirror the retired global tier (minor d):
	// junk shapes refuse, the vocab members pass.
	for _, bad := range [][2]string{
		{"ui.theme", "solarized"}, {"ui.theme", ""}, {"ui.density", "cozy"},
	} {
		if _, err := s.SetSetting(ctx, org, bad[0], bad[1], "admin"); err == nil {
			t.Errorf("invalid %s=%q accepted", bad[0], bad[1])
		}
		if _, err := s.SetSettings(ctx, org, map[string]string{bad[0]: bad[1]}, "admin"); err == nil {
			t.Errorf("invalid batch %s=%q accepted", bad[0], bad[1])
		}
	}
	for _, good := range [][2]string{{"ui.theme", "system"}, {"ui.density", "compact"}} {
		if _, err := s.SetSetting(ctx, org, good[0], good[1], "admin"); err != nil {
			t.Errorf("valid %s=%q refused: %v", good[0], good[1], err)
		}
	}

	// The empty batch is a no-op that answers empty (never nil-paged).
	if keys, err := s.SetSettings(ctx, org, map[string]string{}, "admin"); err != nil || len(keys) != 0 {
		t.Fatalf("empty batch: %v %v", keys, err)
	}
}
