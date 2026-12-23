package config

// The pack ceiling knob's cells (openspec add-ingest-batch-packs, task 3.1;
// design §3, ruling 1): limits.pack_ceiling_kb, env TESTORAMA_PACK_CEILING_KB,
// default 64, 0 = packing off — the default, the env layer (0 legal, a
// negative refused), the file layer (0 legal too: unlike max_batch_files,
// whose file lane routes through pos()), the config-dir overlay through the
// manager (live, and env wins over it), and the env export.

import (
	"strings"
	"testing"
)

func TestPackCeilingKnob(t *testing.T) {
	t.Run("the default is 64", func(t *testing.T) {
		t.Setenv("TESTORAMA_PACK_CEILING_KB", "")
		c, err := FromEnv()
		if err != nil {
			t.Fatalf("FromEnv: %v", err)
		}
		if defaultPackCeilingKB != 64 {
			t.Fatalf("the documented default is 64 KiB; the constant says %d", defaultPackCeilingKB)
		}
		if c.Limits.PackCeilingKB != defaultPackCeilingKB {
			t.Fatalf("PackCeilingKB = %d, want %d", c.Limits.PackCeilingKB, defaultPackCeilingKB)
		}
	})
	t.Run("env: 0 is off, any KiB stands, a negative is refused", func(t *testing.T) {
		for _, tc := range []struct {
			v    string
			want int
			err  bool
		}{
			{"0", 0, false},
			{"128", 128, false},
			{"1", 1, false},
			{"-1", 0, true},
			{"abc", 0, true},
		} {
			t.Setenv("TESTORAMA_PACK_CEILING_KB", tc.v)
			c, err := FromEnv()
			if tc.err {
				if err == nil || !strings.Contains(err.Error(), "TESTORAMA_PACK_CEILING_KB") {
					t.Errorf("%q: err = %v, want one naming the knob", tc.v, err)
				}
				continue
			}
			if err != nil {
				t.Fatalf("%q: %v", tc.v, err)
			}
			if c.Limits.PackCeilingKB != tc.want || !c.EnvSet["TESTORAMA_PACK_CEILING_KB"] {
				t.Errorf("%q: PackCeilingKB = %d (env set %v), want %d and the env recorded", tc.v, c.Limits.PackCeilingKB, c.EnvSet["TESTORAMA_PACK_CEILING_KB"], tc.want)
			}
		}
	})
	t.Run("the file: 0 is legal here too, a negative is refused by name", func(t *testing.T) {
		t.Setenv("TESTORAMA_PACK_CEILING_KB", "")
		for _, tc := range []struct {
			body string
			want int
			err  bool
		}{
			{"[limits]\npack_ceiling_kb = 15\n", 15, false},
			{"[limits]\npack_ceiling_kb = 0\n", 0, false},
			{"[limits]\npack_ceiling_kb = -1\n", 0, true},
		} {
			useConfigFile(t, writeConfigFile(t, "testorama.toml", tc.body))
			c, err := FromEnv()
			if tc.err {
				if err == nil || !strings.Contains(err.Error(), "limits.pack_ceiling_kb") {
					t.Errorf("%q: err = %v, want one naming the key", tc.body, err)
				}
				continue
			}
			if err != nil {
				t.Fatalf("%q: %v", tc.body, err)
			}
			if c.Limits.PackCeilingKB != tc.want {
				t.Errorf("%q: PackCeilingKB = %d, want %d", tc.body, c.Limits.PackCeilingKB, tc.want)
			}
		}
	})
	t.Run("the config dir overlays it live, and env wins over it", func(t *testing.T) {
		dir := writeTree(t, map[string]string{"testorama.yaml": "limits:\n  pack_ceiling_kb: 20\n"})
		t.Setenv("TESTORAMA_PACK_CEILING_KB", "")
		env, err := FromEnv()
		if err != nil {
			t.Fatal(err)
		}
		m, err := NewManager(env, dir, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(m.Stop)
		snap := m.Current()
		if snap.Eff.Limits.PackCeilingKB != 20 || snap.Sources["limits.pack_ceiling_kb"] != "dir" {
			t.Fatalf("dir limits: %d %v, want 20 from the dir", snap.Eff.Limits.PackCeilingKB, snap.Sources["limits.pack_ceiling_kb"])
		}
		if got := m.Effective().Limits.PackCeilingKB; got != 20 {
			t.Fatalf("Effective() = %d, want the dir's 20", got)
		}
		// Env set: the dir steps aside.
		t.Setenv("TESTORAMA_PACK_CEILING_KB", "9")
		env, err = FromEnv()
		if err != nil {
			t.Fatal(err)
		}
		m2, err := NewManager(env, dir, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(m2.Stop)
		snap = m2.Current()
		if snap.Eff.Limits.PackCeilingKB != 9 || snap.Sources["limits.pack_ceiling_kb"] != "env" {
			t.Fatalf("env vs dir: %d %v, want 9 from env", snap.Eff.Limits.PackCeilingKB, snap.Sources["limits.pack_ceiling_kb"])
		}
	})
	t.Run("neither file, dir nor env: the source is the default", func(t *testing.T) {
		t.Setenv("TESTORAMA_PACK_CEILING_KB", "")
		env, err := FromEnv()
		if err != nil {
			t.Fatal(err)
		}
		m, err := NewManager(env, t.TempDir(), nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(m.Stop)
		if src := m.Current().Sources["limits.pack_ceiling_kb"]; src != "default" {
			t.Fatalf("source = %q, want default", src)
		}
	})
	t.Run("the env export carries it", func(t *testing.T) {
		t.Setenv("TESTORAMA_PACK_CEILING_KB", "37")
		c, err := FromEnv()
		if err != nil {
			t.Fatal(err)
		}
		if out := string(ExportEnv(c)); !strings.Contains(out, "export TESTORAMA_PACK_CEILING_KB='37'") {
			t.Fatalf("ExportEnv lacks the knob:\n%s", out)
		}
	})
}
