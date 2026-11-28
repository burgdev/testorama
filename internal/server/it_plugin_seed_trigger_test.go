package server_test

// it_plugin_seed_trigger_test.go — THE SEED DISCOVERY'S PLUGIN LEG, end
// to end through the real server (add-detector-plugin-protocol, design
// section 9: the activation's re-keying, the JS detectors' precedent).
// The triage oracles (internal/triage/plugindetector_trigger_test.go)
// prove the leg unit-wise; these run the REAL booking (the host's
// describe hook, the drainer, bookPluginGeneration) and the sweep's own
// tick against it — no forced rescan exists at this level and no policy
// is written after the change:
//
//   - S1: a REAL generation bump (the test plugin re-armed, its second
//     process describing generation 2) books the row, and the enabling
//     project's seed unit reads pending — the marker's leg moves to
//     `<producer>@p2.g0` and the window's facts land under p2.g0 beside
//     the frozen p1.g0 ones.
//   - S2: an owner-removed reload (the owner plugin leaves the plugin
//     directory, the other declarer remains): the unit reads pending (the
//     marker's previous leg named the removed owner), the facts land under
//     the new owner's producer id, the marker's leg reads
//     `<newOwner>/<detectorId>@p1.g0`, and no booked row moved.
//
// The harnesses are it_plugin_detectors_test.go's, reused unedited; the
// one addition is the marker's LEG read (waitSeedMarkerLeg), here.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// seedMarkerLeg answers the seed marker's generation leg for one
// (project, type) — "" while the row is absent.
func (e *detEnv) seedMarkerLeg(t *testing.T, project, typ string) string {
	t.Helper()
	var raw string
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT value FROM settings WHERE name = ?`), "triage.detection.seed:"+project+":"+typ).Scan(&raw); err != nil {
		return ""
	}
	var m struct {
		CompletedAt int64  `json:"completedAt"`
		FPGen       string `json:"fpGen"`
	}
	if json.Unmarshal([]byte(raw), &m) != nil || m.CompletedAt == 0 {
		return ""
	}
	return m.FPGen
}

// seedMarkerCompletedAt answers the marker's completion stamp (0 while
// absent).
func (e *detEnv) seedMarkerCompletedAt(t *testing.T, project, typ string) int64 {
	t.Helper()
	var raw string
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT value FROM settings WHERE name = ?`), "triage.detection.seed:"+project+":"+typ).Scan(&raw); err != nil {
		return 0
	}
	var m struct {
		CompletedAt int64 `json:"completedAt"`
	}
	_ = json.Unmarshal([]byte(raw), &m)
	return m.CompletedAt
}

// waitSeedMarkerLeg waits until the seed marker's leg reads want and
// answers the marker's completion stamp. Bounded well under the harness's
// 90 s marker wait: at the harness's 200 ms sweep the re-seed lands
// within a few ticks of the change, and the unfixed tree never moves the
// leg at all (the oracle's red line).
func (e *detEnv) waitSeedMarkerLeg(t *testing.T, project, typ, want string) int64 {
	t.Helper()
	var leg string
	var at int64
	pollFor(t, 30*time.Second, "the seed marker's leg of "+project+"/"+typ+" to read "+want, func() bool {
		leg = e.seedMarkerLeg(t, project, typ)
		at = e.seedMarkerCompletedAt(t, project, typ)
		return leg == want
	})
	return at
}

// pluginStartedRows counts the plugin.started audit rows — one per
// process whose handshake completed: the outside world's witness that a
// spawn's epoch moved (the epoch itself is the host's; the server exposes
// no accessor), read BEFORE the state is waited on.
func (e *detEnv) pluginStartedRows(t *testing.T) int {
	t.Helper()
	return len(e.auditRows(t, "plugin.started"))
}

// uploadFailures posts n failed results of one message shape (one
// plugin Key) and answers their result ids.
func (e *detEnv) uploadFailures(t *testing.T, refPrefix string, n int, message string) []string {
	t.Helper()
	var out []string
	for i := 0; i < n; i++ {
		ref := fmt.Sprintf("%s-%d", refPrefix, i)
		e.uploadFailure(t, ref, refPrefix+fmt.Sprintf("_%d", i), message)
		out = append(out, e.waitResultOf(t, ref))
	}
	return out
}

// --- S1: a real generation bump re-seeds without a policy write -----------------

// TestPluginDetectorSeedTriggerGenerationBumpReseedsWithoutAPolicyWrite
// — S1. The project enables the type; the seed pass completes under
// generation 1 (the marker's leg names the producer ahead of it) and
// three failures of the window carry their p1.g0 facts through the
// consumer. THE BUMP: the operator disables and re-arms the plugin; its
// second process (the spawn epoch moved, then running) describes
// generation 2 and the server books the row (the audit row and the
// event of the wiring suite). From here NO policy is written and nothing
// forces a rescan: the sweep's own tick must discover the unit pending —
// the marker's leg moves to `<producer>@p2.g0` within a few ticks of the
// booking, and each window failure carries a p2.g0 fact beside its
// frozen p1.g0 one. Before the leg the marker stayed at p1 until the
// next unrelated policy write or a restart.
func TestPluginDetectorSeedTriggerGenerationBumpReseedsWithoutAPolicyWrite(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	e := bootOneDetector(t, dir, dbPath, nil, "", map[string]string{
		"TESTPLUGIN_DETECT_REQUEST_LOG": filepath.Join(dir, "detect.log"),
		"TESTPLUGIN_SPAWN_FILE":         filepath.Join(dir, "spawned"),
		"TESTPLUGIN_DETECTOR_RESPAWN":   "bump-generation",
	})
	const project = "demo"
	e.ensureProject(t, project)
	e.enablePluginType(t, project)
	// the first pass completes under generation 1 BEFORE the failures land
	// (the wiring suite's ordering: the seed job then makes no call of its
	// own while the consumer serves the uploads — the two never contend
	// for the plugin's in-flight lock)
	e.waitSeedMarkerLeg(t, project, detType, detProducer+"@p1.g0")
	results := e.uploadFailures(t, "trig1", 3, "boom trigger")
	frozen := map[string]string{}
	for _, res := range results {
		frozen[res] = e.waitPluginFact(t, res, "p1.g0").hash
	}
	pollFor(t, 20*time.Second, "the first sight to record generation 1", func() bool {
		return e.settingValue(t, pluginGenRow) == "1"
	})

	// THE BUMP: disable, enable — spawn 2 (the epoch moved: a second
	// plugin.started row), then running, then the real booking lands.
	// The disable's kill is given a moment to be reaped BEFORE the re-arm:
	// the old supervise loop reads whatever state it finds when it wakes
	// on the death, and a re-arm that lands first is read as a crash (the
	// host finding the triage trigger oracles report; this oracle is about
	// the seed leg, not that race).
	started := e.pluginStartedRows(t)
	if code, out := e.call(http.MethodPost, "/api/v1/plugins/"+detPluginID+"/disable", nil, ""); code != http.StatusOK {
		t.Fatalf("disable = %d %v", code, out)
	}
	e.waitPluginState(detPluginID, "disabled")
	time.Sleep(250 * time.Millisecond)
	if code, out := e.call(http.MethodPost, "/api/v1/plugins/"+detPluginID+"/enable", nil, ""); code != http.StatusOK {
		t.Fatalf("enable = %d %v", code, out)
	}
	pollFor(t, 20*time.Second, "the re-arm's spawn (a second plugin.started row)", func() bool {
		return e.pluginStartedRows(t) > started
	})
	e.waitPluginState(detPluginID, "running")
	pollFor(t, 20*time.Second, "the booking to flip the generation row", func() bool {
		return e.settingValue(t, pluginGenRow) == "2"
	})
	var bookedAt int64
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT updated_at FROM settings WHERE name = ?`), pluginGenRow).Scan(&bookedAt); err != nil {
		t.Fatal(err)
	}

	// THE SWEEP'S OWN TICK discovers the unit pending (no forced rescan,
	// no policy write) and the window re-derives under p2
	completedAt := e.waitSeedMarkerLeg(t, project, detType, detProducer+"@p2.g0")
	if lag := time.Duration(completedAt-bookedAt) * time.Millisecond; lag < 0 || lag > 10*time.Second {
		t.Fatalf("the re-seed must follow the booking within a few sweep ticks (200 ms each here), took %s", lag)
	}
	t.Logf("S1: the booking landed at %d, the re-seeded marker at %d (%s later, sweep tick %s)", bookedAt, completedAt, time.Duration(completedAt-bookedAt)*time.Millisecond, 200*time.Millisecond)
	for _, res := range results {
		var rows int
		if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
			`SELECT COUNT(*) FROM result_fingerprints WHERE result_id = ? AND fp_type = ?`), res, detType).Scan(&rows); err != nil {
			t.Fatal(err)
		}
		if rows != 2 {
			t.Fatalf("%s carries exactly one fact per generation (the frozen p1.g0 and the seeded p2.g0), got %d rows: %+v", res, rows, e.pluginFacts(t, res))
		}
		if got := e.waitPluginFact(t, res, "p2.g0"); got.detectorID != detProducer {
			t.Fatalf("the seeded fact lands under the producer's identity: %+v", got)
		}
		if got := e.waitPluginFact(t, res, "p1.g0"); got.hash != frozen[res] {
			t.Fatalf("the generation-1 fact stays frozen: %s, was %s", got.hash, frozen[res])
		}
	}
	// the policy was never written again: the project's row is the one save
	if n := countRows(t, e.dbh, `SELECT COUNT(*) FROM project_settings WHERE project_id = ? AND key = ?`, project, "fingerprint_policy"); n != 1 {
		t.Fatalf("one policy row, written once before the bump: %d rows", n)
	}
}

// --- S2: an owner-removed reload re-seeds under the new owner -------------------

// TestPluginDetectorSeedTriggerOwnerRemovedReloadReseedsUnderTheNewOwner
// — S2. Two loaded plugins declare the type; the id-sorted first (A)
// owns it and seeds the window under its producer id (the marker's leg
// names A); B's generation row booked while it was a conflict loser.
// THE OWNER LEAVES THE PLUGIN DIRECTORY and a plain reload rebuilds the
// host (the wiring suite's scenario): B owns the type under the SAME
// generation string, so no booked row moves — only the live owner table
// did. From here NO policy is written and nothing forces a rescan: the
// sweep's own tick discovers the unit pending (the marker's previous leg
// names the removed owner), the window's facts land under B's producer
// id after the sweep tick(s), A's rows stay frozen, and the marker's leg
// reads `<B>/<detectorId>@p1.g0`.
func TestPluginDetectorSeedTriggerOwnerRemovedReloadReseedsUnderTheNewOwner(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	const owner, loser = "testorama.aaa", "testorama.bbb"
	producerA, producerB := owner+"/"+detSlug, loser+"/"+detSlug
	genRow := func(id string) string { return "triage.detection.plugingen:" + id + "/" + detSlug }
	e := bootDetectorEnv(t, dir, dbPath, nil,
		detPluginSpec{id: owner, slug: detSlug, role: "primary"},
		detPluginSpec{id: loser, slug: detSlug, role: "primary"})
	e.waitPluginState(owner, "running")
	e.waitPluginState(loser, "running")
	const project = "demo"
	e.ensureProject(t, project)
	e.enablePluginType(t, project)
	for _, id := range []string{owner, loser} {
		pollFor(t, 20*time.Second, id+"'s first sight to record generation 1 (the loser's row books too)", func() bool {
			return e.settingValue(t, genRow(id)) == "1"
		})
	}
	// the first pass completes under the owner BEFORE the failures land (the
	// unit is CURRENT under the removed-to-be owner: its leg names A)
	e.waitSeedMarkerLeg(t, project, detType, producerA+"@p1.g0")
	results := e.uploadFailures(t, "trig2", 3, "boom owner")
	for _, res := range results {
		if got := e.waitPluginFact(t, res, "p1.g0"); got.detectorID != producerA {
			t.Fatalf("harness: the id-sorted first plugin owns the type and serves its failures: %+v", got)
		}
	}

	// THE OWNER LEAVES THE DIRECTORY: a plain reload rebuilds the host
	if err := os.RemoveAll(filepath.Join(dir, "plugins", owner)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.mgr.Reload(); err != nil {
		t.Fatalf("the plain reload: %v", err)
	}
	var rows []map[string]any
	pollFor(t, 20*time.Second, "the owner_changed audit row", func() bool {
		rows = e.auditRows(t, "detector.plugin.owner_changed")
		return len(rows) == 1
	})
	var st map[string]any
	pollFor(t, 30*time.Second, "the former loser to own the type, running", func() bool {
		byType, _ := e.candidates(t, project)
		st = byType[detType]
		return st != nil && st["pluginId"] == loser && st["state"] == "running"
	})

	// THE SWEEP'S OWN TICK discovers the unit pending (no forced rescan,
	// no policy write) and the window re-derives under B
	e.waitSeedMarkerLeg(t, project, detType, producerB+"@p1.g0")
	for _, res := range results {
		facts := e.pluginFacts(t, res)
		var underA, underB bool
		for _, f := range facts {
			if f.fpType != detType || f.fpGen != "p1.g0" {
				t.Fatalf("every fact of the type is a p1.g0 one: %+v", facts)
			}
			underA = underA || f.detectorID == producerA
			underB = underB || f.detectorID == producerB
		}
		if !underA || !underB || len(facts) != 2 {
			t.Fatalf("%s carries the frozen fact under the removed owner and the seeded one under the new owner, got %+v", res, facts)
		}
	}
	// leg (a) saw nothing here: both booked rows still read the same generation
	for _, id := range []string{owner, loser} {
		if got := e.settingValue(t, genRow(id)); got != "1" {
			t.Fatalf("%s's booked generation never moved (the ownership change is leg (b)'s alone): %q", id, got)
		}
	}
}
