package config

// backpressure_test.go — pin 15 THE CONFIG (openspec add-storage-backpressure,
// design section 9): the four keys ([storage] max_inflight, inflight_wait,
// slow_p95_ms; [ingest] batch_timeout) through the config's law — file and
// env precedence, the boot-time validation naming both spellings, the
// schema's minor bump and the exporters printing all four. Mutants: the
// cross-key guard removed (a batch_timeout at the heartbeat boots); an env
// name misspelled (the env set changes nothing).

import (
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/storage"
)

func TestBackpressureKeysDefaultsAndOptions(t *testing.T) {
	c := Defaults()
	if c.StorageMaxInflight != 8 || c.StorageInflightWait != 2*time.Second || c.StorageSlowP95MS != 1000 || c.IngestBatchTimeout != 10*time.Minute {
		t.Fatalf("defaults = %d %s %d %s, want 8 2s 1000 10m", c.StorageMaxInflight, c.StorageInflightWait, c.StorageSlowP95MS, c.IngestBatchTimeout)
	}
	opts := c.StorageOptions()
	if opts != (storage.OpenOptions{MaxInflight: 8, InflightWait: 2 * time.Second, SlowP95MS: 1000}) {
		t.Errorf("StorageOptions() = %+v", opts)
	}
}

func TestBackpressureKeysFileAndEnvPrecedence(t *testing.T) {
	file := `
[storage]
max_inflight = 3
inflight_wait = "750ms"
slow_p95_ms = 250

[ingest]
batch_timeout = "5m"
`
	useConfigFile(t, writeConfigFile(t, "testorama.toml", file))

	c, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	if c.StorageMaxInflight != 3 || c.StorageInflightWait != 750*time.Millisecond || c.StorageSlowP95MS != 250 || c.IngestBatchTimeout != 5*time.Minute {
		t.Fatalf("the file's values did not apply: %d %s %d %s", c.StorageMaxInflight, c.StorageInflightWait, c.StorageSlowP95MS, c.IngestBatchTimeout)
	}
	if o := c.StorageOptions(); o.MaxInflight != 3 || o.InflightWait != 750*time.Millisecond || o.SlowP95MS != 250 {
		t.Errorf("StorageOptions() after the file = %+v", o)
	}

	// Env wins, knob by knob.
	t.Setenv("TESTORAMA_STORAGE_MAX_INFLIGHT", "16")
	t.Setenv("TESTORAMA_STORAGE_INFLIGHT_WAIT", "1s")
	t.Setenv("TESTORAMA_STORAGE_SLOW_P95_MS", "0")
	t.Setenv("TESTORAMA_INGEST_BATCH_TIMEOUT", "2m")
	c, err = FromEnv()
	if err != nil {
		t.Fatalf("FromEnv with env set: %v", err)
	}
	if c.StorageMaxInflight != 16 || c.StorageInflightWait != time.Second || c.StorageSlowP95MS != 0 || c.IngestBatchTimeout != 2*time.Minute {
		t.Fatalf("env did not win: %d %s %d %s", c.StorageMaxInflight, c.StorageInflightWait, c.StorageSlowP95MS, c.IngestBatchTimeout)
	}
}

func TestBackpressureKeysFailAtBootNamingBothSpellings(t *testing.T) {
	for _, tc := range []struct {
		name  string
		env   map[string]string
		file  string
		wants []string
	}{
		{
			name:  "negative max_inflight by env",
			env:   map[string]string{"TESTORAMA_STORAGE_MAX_INFLIGHT": "-1"},
			wants: []string{"storage.max_inflight", "TESTORAMA_STORAGE_MAX_INFLIGHT", "0 = no bound"},
		},
		{
			name:  "negative max_inflight by file",
			file:  "[storage]\nmax_inflight = -1\n",
			wants: []string{"storage.max_inflight", "0 = no bound"},
		},
		{
			name:  "inflight_wait under 100ms by env",
			env:   map[string]string{"TESTORAMA_STORAGE_INFLIGHT_WAIT": "50ms"},
			wants: []string{"storage.inflight_wait", "TESTORAMA_STORAGE_INFLIGHT_WAIT", "100ms"},
		},
		{
			name:  "inflight_wait under 100ms by file",
			file:  "[storage]\ninflight_wait = \"50ms\"\n",
			wants: []string{"storage.inflight_wait", "TESTORAMA_STORAGE_INFLIGHT_WAIT"},
		},
		{
			name:  "negative slow_p95_ms by env",
			env:   map[string]string{"TESTORAMA_STORAGE_SLOW_P95_MS": "-1"},
			wants: []string{"storage.slow_p95_ms", "TESTORAMA_STORAGE_SLOW_P95_MS", "0 = the slow-storage WARN off"},
		},
		{
			name:  "negative slow_p95_ms by file",
			file:  "[storage]\nslow_p95_ms = -5\n",
			wants: []string{"storage.slow_p95_ms", "0 = the WARN off"},
		},
		{
			name:  "batch_timeout under 1s by env",
			env:   map[string]string{"TESTORAMA_INGEST_BATCH_TIMEOUT": "500ms"},
			wants: []string{"ingest.batch_timeout", "TESTORAMA_INGEST_BATCH_TIMEOUT", "1s"},
		},
		{
			name:  "batch_timeout at the heartbeat by env",
			env:   map[string]string{"TESTORAMA_INGEST_BATCH_TIMEOUT": "15m"},
			wants: []string{"ingest.batch_timeout", "TESTORAMA_INGEST_BATCH_TIMEOUT", "ingest.heartbeat_timeout", "TESTORAMA_HEARTBEAT_TIMEOUT"},
		},
		{
			name:  "batch_timeout over the heartbeat by file",
			file:  "[ingest]\nheartbeat_timeout = \"20m\"\nbatch_timeout = \"30m\"\n",
			wants: []string{"ingest.batch_timeout", "TESTORAMA_INGEST_BATCH_TIMEOUT", "ingest.heartbeat_timeout", "TESTORAMA_HEARTBEAT_TIMEOUT"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.file != "" {
				useConfigFile(t, writeConfigFile(t, "testorama.toml", tc.file))
			}
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			_, err := FromEnv()
			if err == nil {
				t.Fatal("boot accepted the value, want a loud error")
			}
			for _, w := range tc.wants {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("the error does not name %q: %v", w, err)
				}
			}
			t.Logf("%v", err)
		})
	}
}

// TestTheDefaultBatchBudgetFollowsAShorterLease: the DEFAULT budget never
// outlives the run's lease — a deployment that only lowers the heartbeat
// keeps booting, with the budget at two thirds of it; an explicit budget at
// or over the heartbeat still fails at boot (the pin's cross-key case).
func TestTheDefaultBatchBudgetFollowsAShorterLease(t *testing.T) {
	t.Setenv("TESTORAMA_HEARTBEAT_TIMEOUT", "3m")
	c, err := FromEnv()
	if err != nil {
		t.Fatalf("a shorter heartbeat alone must boot: %v", err)
	}
	if c.IngestBatchTimeout != 2*time.Minute {
		t.Errorf("the default budget under a 3m heartbeat = %s, want 2m (two thirds)", c.IngestBatchTimeout)
	}
	t.Setenv("TESTORAMA_HEARTBEAT_TIMEOUT", "30m")
	c, err = FromEnv()
	if err != nil || c.IngestBatchTimeout != 10*time.Minute {
		t.Errorf("the default budget under a 30m heartbeat = %s (%v), want the 10m default", c.IngestBatchTimeout, err)
	}
	t.Setenv("TESTORAMA_HEARTBEAT_TIMEOUT", "3m")
	t.Setenv("TESTORAMA_INGEST_BATCH_TIMEOUT", "10m")
	if _, err := FromEnv(); err == nil {
		t.Fatal("an explicit budget over the heartbeat booted, want the cross-key error")
	}
	// The derived budget keeps the spec's 1s minimum (the code review's
	// Q5): under a 1s heartbeat two thirds of it is 666ms — under the
	// minimum — and no budget of 1s or more stays under that heartbeat, so
	// boot FAILS naming both keys and both env spellings and the minimum;
	// it never boots a 666ms budget (the floor's guard removed reds it).
	t.Setenv("TESTORAMA_INGEST_BATCH_TIMEOUT", "")
	t.Setenv("TESTORAMA_HEARTBEAT_TIMEOUT", "1s")
	_, err = FromEnv()
	if err == nil {
		t.Fatal("a 1s heartbeat booted, want the derived budget's minimum to refuse it")
	}
	for _, want := range []string{"ingest.batch_timeout", "TESTORAMA_INGEST_BATCH_TIMEOUT", "ingest.heartbeat_timeout", "TESTORAMA_HEARTBEAT_TIMEOUT", "1s"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the boot error lacks %q: %v", want, err)
		}
	}
}

func TestBackpressureKeysExportPrintsTheFour(t *testing.T) {
	c := Defaults()
	c.StorageMaxInflight, c.StorageInflightWait, c.StorageSlowP95MS, c.IngestBatchTimeout = 3, 750*time.Millisecond, 250, 5*time.Minute
	toml := string(ExportTOML(c))
	for _, want := range []string{"max_inflight = 3", `inflight_wait = "750ms"`, "slow_p95_ms = 250", `batch_timeout = "5m0s"`} {
		if !strings.Contains(toml, want) {
			t.Errorf("ExportTOML lacks %q", want)
		}
	}
	js := string(ExportJSON(c))
	for _, want := range []string{`"max_inflight": 3`, `"inflight_wait": "750ms"`, `"slow_p95_ms": 250`, `"batch_timeout": "5m0s"`} {
		if !strings.Contains(js, want) {
			t.Errorf("ExportJSON lacks %q", want)
		}
	}
	env := string(ExportEnv(c))
	for _, want := range []string{"export TESTORAMA_STORAGE_MAX_INFLIGHT='3'", "export TESTORAMA_STORAGE_INFLIGHT_WAIT='750ms'", "export TESTORAMA_STORAGE_SLOW_P95_MS='250'", "export TESTORAMA_INGEST_BATCH_TIMEOUT='5m0s'"} {
		if !strings.Contains(env, want) {
			t.Errorf("ExportEnv lacks %q", want)
		}
	}
	// The export round-trips through the loader (the file layer accepts it).
	useConfigFile(t, writeConfigFile(t, "testorama.toml", toml))
	got, err := FromEnv()
	if err != nil {
		t.Fatalf("the exported TOML does not load: %v", err)
	}
	if got.StorageMaxInflight != 3 || got.StorageInflightWait != 750*time.Millisecond || got.StorageSlowP95MS != 250 || got.IngestBatchTimeout != 5*time.Minute {
		t.Errorf("the exported TOML round-trips to %d %s %d %s", got.StorageMaxInflight, got.StorageInflightWait, got.StorageSlowP95MS, got.IngestBatchTimeout)
	}
}
