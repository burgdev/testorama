// it_blob_tenancy_internal_test.go — the B4-03 adversarial battery
// (openspec fix-b4-musts; fable Block 4 finding B4-03: "blobs/{sha256}
// has no tenancy and survives revocation"). The pre-fix /files/blobs
// lane was the one content route with no org or project predicate:
// anyone keeping ANY files:read credential fetched ANY blob whose hash
// they held — across projects and orgs, forever after revocation, with
// a 200-vs-404 cross-tenant existence oracle on known hashes.
//
// THE RULING (FABLE-DECIDED): a serve-time reference check — the blob
// serves only while a LIVE attachment row references its hash in the
// caller's org, in a project the caller can read; revoked or foreign
// references answer the byte-identical storage-miss 404; URLs stay
// unchanged; operator principals keep the bare lane.
//
// Written FIRST and red: the pre-fix handler served every hash to every
// files:read principal (the foreign-org and third-tenant probes below
// were 200s with real bytes).
package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// seedBlob puts real bytes at {org}/blobs/{hash} and a LIVE attachment
// row referencing them under (org, project, result) — the minimum world
// in which the serve-time check has something to check. Answers the ref.
func seedBlob(t *testing.T, e *sweepEnv, org, project, marker, bytes string) string {
	t.Helper()
	sum := sha256.Sum256([]byte(bytes))
	hash := hex.EncodeToString(sum[:])
	ref := org + "/blobs/" + hash
	if _, err := e.store.Put(context.Background(), ref, strings.NewReader(bytes)); err != nil {
		t.Fatal(err)
	}
	run, res := "b4-run-"+marker, "b4-res-"+marker
	must := func(q string, args ...any) {
		if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seedBlob: %v", err)
		}
	}
	must(`INSERT INTO testruns (id, org_id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_total)
		VALUES (?, ?, ?, ?, 'finished', 'passed', 1, 1, 1)`, run, org, project, "b4-"+marker)
	must(`INSERT INTO test_cases (id, org_id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, ?, 'full-name-hash', ?, ?, ?, 1)`, "b4-case-"+marker, org, project, "b4-sk-"+marker, marker, marker, run)
	must(`INSERT INTO test_results (rid, id, org_id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at, is_latest)
		VALUES (?, ?, ?, ?, ?, ?, 'b4.json', 1, 'passed', ?, ?, 1, 1)`,
		model.InternalRid(res), res, org, run, project, "b4-case-"+marker, marker, marker)
	must(`INSERT INTO attachments (rid, id, org_id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'text/plain', ?, ?, ?, 1)`,
		model.InternalRid(res), "b4-att-"+marker, org, project, run, res, marker+".txt", len(bytes), hash, ref)
	return ref
}

// hashOf is seedBlob's content hash without the seeding.
func hashOf(bytes string) string {
	sum := sha256.Sum256([]byte(bytes))
	return hex.EncodeToString(sum[:])
}

// TestBlobForeignOrgIs404 — the cross-tenant oracle, closed: an org-B
// wildcard principal (PAT) fetching org-A's blob URL answers the
// BYTE-IDENTICAL miss-404 of a random hash, never data, never a
// distinguishable shape. Control: the operator lane on the same URL
// stays 200 (isolation, not breakage).
func TestBlobForeignOrgIs404(t *testing.T) {
	b := bootBattEnv(t)
	ref := seedBlob(t, b.sweepEnv, model.DefaultOrgID, orgAProj, "tenaa", "ORG-A-SECRET-BYTES")
	missRef := model.DefaultOrgID + "/blobs/" + strings.Repeat("ab", 32)

	fStatus, fHdr, fBody := b.battRawFull(http.MethodGet, "/files/"+ref, b.bPAT, "")
	mStatus, mHdr, mBody := b.battRawFull(http.MethodGet, "/files/"+missRef, b.bPAT, "")
	if fStatus != http.StatusNotFound || mStatus != http.StatusNotFound {
		t.Fatalf("org-B PAT on org-A blob = %d (miss twin %d), want both 404", fStatus, mStatus)
	}
	battByteEq(t, "blob tenancy", "orgB-PAT", fStatus, fHdr, fBody, mStatus, mHdr, mBody)
	if strings.Contains(fBody, "ORG-A-SECRET-BYTES") {
		t.Fatalf("foreign-org blob body leaked bytes: %s", fBody)
	}
	// Control: the instance-plane lane (the sweep env's admin token)
	// still reads the same URL — the bare operator lane stands.
	if st, raw := b.raw(http.MethodGet, "/files/"+ref, sweepAdminToken, "", nil); st != http.StatusOK || !strings.Contains(raw, "ORG-A-SECRET-BYTES") {
		t.Fatalf("operator lane on the org-A blob = %d (%s), want 200 + bytes", st, raw)
	}
}

// TestBlobAccessEndsWithProjectAccess — the revocation sketch: the SAME
// URL answers 200 to a credential scoped to the referencing project and
// the storage-miss 404 to one scoped elsewhere (and 401 once revoked) —
// access ends with project access, URLs unchanged. Org members keep
// org-wide reach BY DESIGN (AllowedProject's law); the project-scoped
// key is where the boundary bites.
func TestBlobAccessEndsWithProjectAccess(t *testing.T) {
	e := bootSweepEnv(t, nil)
	for _, p := range []string{"b4-alpha", "b4-beta"} {
		if status, body := e.admin("POST", "/api/v1/projects", map[string]any{"name": p}); status != http.StatusCreated {
			t.Fatalf("create %s: %d %v", p, status, body)
		}
	}
	ref := seedBlob(t, e, model.DefaultOrgID, "b4-alpha", "alpha", "ALPHA-PROJECT-BYTES")

	mintKey := func(name string, projects []string) (id, token string) {
		st, body := e.admin("POST", "/api/v1/admin/keys", map[string]any{
			"name": name, "scopes": []string{"read:*"}, "projects": projects})
		if st != http.StatusCreated {
			t.Fatalf("mint %s: %d %v", name, st, body)
		}
		d := body["data"].(map[string]any)
		id, _ = d["id"].(string)
		token, _ = body["token"].(string)
		return id, token
	}
	// The alpha-scoped key reads its own project's blob.
	inID, inKey := mintKey("b4-in", []string{"b4-alpha"})
	if st, raw := e.raw(http.MethodGet, "/files/"+ref, inKey, "", nil); st != http.StatusOK || !strings.Contains(raw, "ALPHA-PROJECT-BYTES") {
		t.Fatalf("alpha-scoped key on its own blob = %d (%s), want 200 + bytes", st, raw)
	}
	// The SAME URL through an equally-privileged key scoped to another
	// project: the storage-miss 404 — access followed the scope.
	_, outKey := mintKey("b4-out", []string{"b4-beta"})
	fStatus, fBody := e.raw(http.MethodGet, "/files/"+ref, outKey, "", nil)
	mStatus, mBody := e.raw(http.MethodGet, "/files/"+model.DefaultOrgID+"/blobs/"+strings.Repeat("cd", 32), outKey, "", nil)
	if fStatus != http.StatusNotFound || mStatus != http.StatusNotFound {
		t.Fatalf("beta-scoped key on alpha's blob = %d (miss twin %d), want both 404", fStatus, mStatus)
	}
	if fBody != mBody {
		t.Fatalf("tenancy 404 is not byte-identical to the storage miss: %q vs %q", fBody, mBody)
	}
	// And the credential end: the revoked alpha key answers 401, never
	// bytes.
	if st, _ := e.admin("DELETE", "/api/v1/admin/keys/"+inID, nil); st != http.StatusOK && st != http.StatusNoContent {
		t.Fatalf("revoke alpha key: %d", st)
	}
	if st, raw := e.raw(http.MethodGet, "/files/"+ref, inKey, "", nil); st != http.StatusUnauthorized || strings.Contains(raw, "ALPHA-PROJECT-BYTES") {
		t.Fatalf("revoked key on the blob = %d (%s), want 401, never bytes", st, raw)
	}
}

// TestBlobSharedHashServesOnlyReferencingTenants — dedupe shares BYTES,
// never access: the same hash live in orgs A and B serves each tenant's
// own URL to that tenant, and a THIRD org (no live row) gets the 404 on
// both — a 200-vs-404 on a known hash leaks nothing about the other
// tenants' storage.
func TestBlobSharedHashServesOnlyReferencingTenants(t *testing.T) {
	b := bootBattEnv(t)
	const shared = "SHARED-ACROSS-TENANTS-BYTES"
	refA := seedBlob(t, b.sweepEnv, model.DefaultOrgID, orgAProj, "tenaa", shared)
	hash := hashOf(shared)
	refB := orgB + "/blobs/" + hash
	if _, err := b.store.Put(context.Background(), refB, strings.NewReader(shared)); err != nil {
		t.Fatal(err)
	}
	if _, err := b.dbh.Write.ExecContext(t.Context(), b.dbh.Rebind(
		`INSERT INTO attachments (rid, id, org_id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
		 VALUES (?, 'b4-att-shared-b', ?, ?, 'tena-b-run-1', 'tena-b-res-1', 'shared.txt', 'text/plain', ?, ?, ?, 1)`),
		model.InternalRid("tena-b-res-1"), orgB, orgBProj, len(shared), hash, refB); err != nil {
		t.Fatalf("orgB seed: %v", err)
	}

	// Each referencing tenant reads its OWN org-scoped URL.
	if st, raw := b.raw(http.MethodGet, "/files/"+refB, b.bPAT, "", nil); st != http.StatusOK || !strings.Contains(raw, shared) {
		t.Fatalf("org-B principal on its own shared-hash URL = %d (%s), want 200 + bytes", st, raw)
	}
	// The org-B principal on org-A's KEY of the same hash: 404 — a
	// tenant fetches its own storage keys.
	if st, _ := b.raw(http.MethodGet, "/files/"+refA, b.bPAT, "", nil); st != http.StatusNotFound {
		t.Fatalf("org-B principal on org-A's key of the shared hash = %d, want 404", st)
	}
	// ORG C (a third tenant, no live row anywhere): every shape 404s.
	orgC := "org_00000000000000000000000003"
	if _, err := b.dbh.Write.ExecContext(t.Context(), b.dbh.Rebind(
		`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, 'acme-c', 'Acme C', 0)`), orgC); err != nil {
		t.Fatal(err)
	}
	cUser := b.createUser(t, "b4.orgc.reader", false)
	for _, q := range []string{
		`UPDATE users SET org_id = ? WHERE id = ?`,
		`UPDATE org_members SET org_id = ?, role = 'owner', disabled = 0 WHERE user_id = ?`,
	} {
		if _, err := b.dbh.Write.ExecContext(t.Context(), b.dbh.Rebind(q), orgC, cUser); err != nil {
			t.Fatal(err)
		}
	}
	cTok := b.login(t, "b4.orgc.reader")
	for _, r := range []string{refA, refB} {
		if st, raw := b.raw(http.MethodGet, "/files/"+r, cTok, "", nil); st != http.StatusNotFound || strings.Contains(raw, shared) {
			t.Fatalf("org-C principal on %s = %d (%s), want the no-leak 404", r, st, raw)
		}
	}
}
