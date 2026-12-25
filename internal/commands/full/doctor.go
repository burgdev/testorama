// doctor: deployment health checks (spec 09 security notes): the loopback
// bind guard, storage reachability, migration state, config dir validity +
// drift and secret-shaped file permissions. Exit code 1 on any FAIL.
package full

import (
	"context"
	"fmt"
	iofs "io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/commands"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/storage"
)

// doctorOpts carries `admin doctor`'s flags.
type doctorOpts struct {
	jsonOut bool
}

// doctorFlags registers doctor's flags (pflag; -j is the curated --json
// short form).
func doctorFlags(fs *pflag.FlagSet) *doctorOpts {
	o := &doctorOpts{}
	fs.BoolVarP(&o.jsonOut, "json", "j", false, "machine output: {\"status\":\"ok|failed\",\"checks\":[{\"status\",\"name\",\"detail\"}…]} (stable schema)")
	return o
}

func doctorCmd(args []string) error {
	fs := pflag.NewFlagSet("admin doctor", pflag.ContinueOnError)
	commands.RegisterVerbosityFlags(fs)
	o := doctorFlags(fs)
	fs.Usage = commands.SubUsage(fs, "testorama admin doctor [--json] [flags]",
		"testorama admin doctor --json")
	if commands.WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	jsonOut := &o.jsonOut
	if fs.NArg() > 0 {
		return commands.UsageErr("doctor takes no arguments")
	}
	// Charm polish (task 1.x/2.2): colored OK/WARN/FAIL markers on a TTY,
	// the byte-identical plain lines everywhere else, and a stable --json
	// schema for machines. The check logic itself is untouched.
	ui := cli.New(os.Stdout)
	var checks []doctorCheck
	failed := false
	report := func(ok bool, name, detail string) {
		mark := "OK"
		status := "ok"
		switch {
		case ok:
		case strings.HasPrefix(name, "warn"):
			mark, status = "WARN", "warn"
		default:
			mark, status, failed = "FAIL", "fail", true
		}
		checks = append(checks, doctorCheck{Status: status, Name: name, Detail: strings.TrimSpace(detail)})
		if *jsonOut {
			return
		}
		if detail != "" && detail[0] != ':' && detail[0] != '(' {
			detail = " " + detail
		}
		fmt.Printf("%s %s%s\n", ui.Marker(mark), name, detail)
	}

	cfg, err := config.FromEnv()
	if err != nil {
		report(false, "config env", ": "+err.Error())
		return errDoctorFailed
	}

	// Effective config is DIR-AWARE: the config dir participates in the
	// precedence chain, so doctor must probe the db/storage the server
	// would actually use — a DSN in testorama.yaml probed through the
	// env-only view would silently test a default sqlite file instead.
	mgr, err := doctorEffective(cfg)
	if err != nil {
		report(false, "config resolution", ": "+err.Error())
		return errDoctorFailed
	}
	eff := mgr.Effective()

	// 0. Config file: which testorama.toml (if any) fed this resolution
	// (add-config-file) — a file an operator THINKS is loaded but isn't
	// (wrong name, wrong dir) is the classic silent misconfiguration.
	if cfg.ConfigFile != "" {
		report(true, "config file", cfg.ConfigFile+" ("+cfg.ConfigOrigin+"; env overrides — restart to apply edits)")
	} else {
		report(true, "config file", "(none — env-only configuration)")
	}
	// Discovery warnings (add-config-ux): both testorama.toml and
	// .testorama.toml in one directory — the operator is editing the
	// ignored twin.
	for _, w := range cfg.FileWarnings {
		report(false, "config warning", w)
	}

	// 1. Loopback guard — auth mode none must bind loopback only (unless
	// the deployment explicitly opted in via auth.insecure_bind /
	// TESTORAMA_AUTH_INSECURE_BIND — surface that, don't hide it).
	if err := config.ValidateLoopbackBind(eff.AuthMode, eff.Addr, eff.InsecureBind); err != nil {
		report(false, "bind guard", ": "+err.Error())
	} else if eff.AuthMode == config.AuthNone && eff.InsecureBind && !config.IsLoopbackBind(eff.Addr) {
		report(true, "bind guard", fmt.Sprintf(
			"auth=%s addr=%s — insecure_bind opt-in active (trusted network or proxy auth required)",
			eff.AuthMode, eff.Addr))
	} else {
		report(true, "bind guard", fmt.Sprintf("auth=%s addr=%s", eff.AuthMode, eff.Addr))
	}

	// 2. Config dir: valid YAML, drift-safe permissions.
	if cfg.ConfigDir != "" {
		if _, err := config.LoadDir(cfg.ConfigDir); err != nil {
			report(false, "config dir", ": "+err.Error())
		} else {
			report(true, "config dir", cfg.ConfigDir)
		}
		var loose []string
		_ = filepath.WalkDir(cfg.ConfigDir, func(path string, d iofs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				if info, ierr := d.Info(); ierr == nil && info.Mode().Perm()&0o077 != 0 {
					if rel, rerr := filepath.Rel(cfg.ConfigDir, path); rerr == nil {
						loose = append(loose, rel)
					}
				}
			}
			return nil
		})
		sort.Strings(loose)
		if len(loose) > 0 {
			// Permissions are a warning, not a failure (spec 09: 0600
			// recommended because plugin configs may carry tokens).
			report(true, "warn: config file perms (want 0600)", ": loose files "+strings.Join(loose, ", "))
		}
	} else {
		report(true, "config dir", "(none — env-only configuration)")
	}

	// 3. Database + migration state (forward-only; behind = run migrate).
	// Probed on the EFFECTIVE db URL (dir-aware — see config resolution
	// above), reporting which source won so a wrong-layer probe is visible.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	d, err := db.Open(ctx, eff.DBURL)
	if err != nil {
		report(false, "database", fmt.Sprintf(": %v (effective source: %s)", err, layerOf(mgr, "db")))
		return errDoctorFailed
	}
	defer d.Close()
	latest, err := latestAppliedMigration(ctx, d)
	if err != nil {
		report(false, "database migrations", ": "+err.Error())
		return errDoctorFailed
	}
	embedded := embeddedLatestMigration()
	switch {
	case latest == embedded:
		report(true, "database migrations", fmt.Sprintf("at %05d (latest)", latest))
	case latest < embedded:
		report(false, "database migrations", fmt.Sprintf("applied %05d < embedded %05d — run `testorama migrate`", latest, embedded))
	default:
		report(false, "database migrations", fmt.Sprintf("applied %05d > embedded %05d — binary is older than the schema; restore from backup (one-way door, spec 09)", latest, embedded))
	}

	// 3b. Drift flag: DB runtime overrides sit ABOVE dir+env, so when any
	// are present the effective config intentionally differs from what the
	// config dir would produce — surface that instead of letting an
	// operator "fix" a value that a settings row keeps overriding.
	// 3c. Secrets awaiting re-provision (post-restore check, spec 09
	// secrets lifecycle): secrets never export, so after a config restore
	// the admin token / key pepper / secret settings are absent — list
	// them instead of failing mysteriously at first use.
	// Both need the settings table, so they run only on a fully migrated
	// DB (a behind-schema DB reports its migration gap above instead).
	if latest == embedded {
		settings := config.NewSettings(d, nil)
		if err := mgr.SetOverrides(settings); err == nil {
			if keys := dbOverrideKeys(mgr.Current().Sources); len(keys) > 0 {
				report(true, "warn: config drift (db overrides win over dir/env)",
					": "+strings.Join(keys, ", "))
			}
		}
		if missing := secretsCheck(ctx, eff, settings); len(missing) > 0 {
			report(true, "warn: secrets awaiting re-provision",
				": "+strings.Join(missing, ", ")+" (secrets never export; re-provision from the secret store)")
		}
	}

	// 4. Storage reachability (effective, dir-aware).
	st, err := storage.OpenPair(eff.StorageURL, eff.StorageColdURL, eff.StorageOptions())
	if err != nil {
		report(false, "storage", ": "+err.Error())
		return errDoctorFailed
	}
	sctx, scancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer scancel()
	if _, err := st.List(sctx, ""); err != nil {
		report(false, "storage reachability", ": "+err.Error())
	} else {
		report(true, "storage reachability", dbScheme(eff.StorageURL))
	}
	// 5. The cold root, a check of its own (add-cold-storage-tier): /readyz
	// probes the hot root only. One presence probe of the marker.
	if cold := storage.ColdOf(st); cold != nil {
		marked, err := cold.HasMarker(sctx)
		rows, rerr := blobledger.AnyCold(sctx, d.Read)
		switch {
		case err != nil:
			report(false, "cold storage", ": "+err.Error())
		case marked:
			report(true, "cold storage", dbScheme(eff.StorageColdURL)+" (marker present)")
		case rerr != nil:
			report(false, "cold storage", ": "+rerr.Error())
		case rows:
			report(false, "cold storage", ": rows say cold and the marker is absent (an unmounted disk or a wrong bucket)")
		default:
			report(true, "cold storage", dbScheme(eff.StorageColdURL)+" (nothing moved yet)")
		}
	}

	if failed {
		if *jsonOut {
			doctorJSON(ui, checks, "failed")
		}
		return errDoctorFailed
	}
	if *jsonOut {
		doctorJSON(ui, checks, "ok")
		return nil
	}
	fmt.Println("doctor: all checks passed")
	return nil
}

// doctorJSON prints the stable --json schema: one document, every check,
// machine-readable status (ok|warn|fail per check, ok|failed overall).
func doctorJSON(ui *cli.UI, checks []doctorCheck, status string) {
	jsonEncode(ui.Writer(), map[string]any{"status": status, "checks": checks})
}

var errDoctorFailed = fmt.Errorf("doctor: failing checks found")

// doctorCheck is one row of the --json output (stable schema, task 3.1).
type doctorCheck struct {
	Status string `json:"status"`           // ok | warn | fail
	Name   string `json:"name"`             // check name (warn: prefixed "warn: …")
	Detail string `json:"detail,omitempty"` // human detail
}

// doctorEffective resolves the config chain doctor probes from: the
// EFFECTIVE config (dir-aware), not the env-only FromEnv view. Extracted
// so the resolution path itself is pinned by doctor_test.go — if doctor
// ever regresses to env-only probing, that test fails.
func doctorEffective(cfg *config.Config) (*config.Manager, error) {
	return config.NewManager(cfg, cfg.ConfigDir, nil)
}

// layerOf names the layer that won for an overlay key ("dir", "env",
// "db", "default") — doctor reports it so a wrong-layer probe is visible.
func layerOf(m *config.Manager, key string) string {
	src, ok := m.Current().Sources[key]
	if !ok || src == "" {
		return "default"
	}
	return src
}

// dbOverrideKeys lists overlay keys currently overridden by settings rows
// ("config.*" — the DB layer wins over dir+env): the actual-drift signal.
func dbOverrideKeys(sources map[string]string) []string {
	var keys []string
	for k, src := range sources {
		if src == "db" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}

// secretsCheck lists secrets that are provisioned NOWHERE (env, config dir
// or — for the admin token — the stored digest): the post-restore state.
// auth mode none authenticates nobody, so its secrets are moot.
func secretsCheck(ctx context.Context, eff *config.Config, settings *config.Settings) []string {
	if eff == nil || settings == nil || eff.AuthMode == config.AuthNone {
		return nil
	}
	var missing []string
	if eff.AdminToken == "" {
		if _, ok, err := settings.AdminTokenDigest(ctx); err != nil || !ok {
			missing = append(missing, "auth.admin_token (env TESTORAMA_ADMIN_TOKEN / PUT /api/v1/settings / first-boot mint)")
		}
	}
	if eff.KeyPepper == "" {
		missing = append(missing, "auth.key_pepper (env TESTORAMA_KEY_PEPPER / testorama.yaml; without it keys die on restart)")
	}
	// Secret-typed settings rows with no value: restored metadata without
	// the secret itself.
	if rows, err := settings.List(ctx); err == nil {
		for _, r := range rows {
			if r.Secret && !r.HasValue {
				missing = append(missing, "setting "+r.Name+" (secret-typed, empty)")
			}
		}
	}
	return missing
}

func latestAppliedMigration(ctx context.Context, d *db.DB) (int, error) {
	var latest sqlNullInt
	// `WHERE is_applied` (no `= 1`): goose's column is BOOLEAN on
	// Postgres — the `= 1` spelling is a type error there and made the
	// doctor's currency check unreadable on every PG deployment
	// (same fix as internal/obs/health.go's readyz probe).
	row := d.Read.QueryRowContext(ctx, d.Rebind(
		"SELECT MAX(version_id) FROM goose_db_version WHERE is_applied"))
	if err := row.Scan(&latest); err != nil {
		// A database without the goose table is simply fresh (nothing
		// applied yet) — the version check reports the actionable guidance.
		if strings.Contains(err.Error(), "no such table") ||
			strings.Contains(err.Error(), "does not exist") {
			return 0, nil
		}
		return 0, fmt.Errorf("read goose version: %w", err)
	}
	if !latest.valid || latest.int < 0 {
		return 0, nil // fresh database, nothing applied yet
	}
	return latest.int, nil
}

// sqlNullInt dodges importing database/sql for one scan.
type sqlNullInt struct {
	int   int
	valid bool
}

func (n *sqlNullInt) Scan(v any) error {
	switch t := v.(type) {
	case nil:
		n.valid, n.int = false, 0
		return nil
	case int64:
		n.valid, n.int = true, int(t)
		return nil
	case []byte:
		p, err := strconv.Atoi(strings.TrimSpace(string(t)))
		if err != nil {
			return err
		}
		n.valid, n.int = true, p
		return nil
	case string:
		p, err := strconv.Atoi(strings.TrimSpace(t))
		if err != nil {
			return err
		}
		n.valid, n.int = true, p
		return nil
	default:
		return fmt.Errorf("unexpected migration version type %T", v)
	}
}

// embeddedLatestMigration is the largest migration number compiled in
// (single-sourced from the db package's embedded set).
func embeddedLatestMigration() int { return db.LatestEmbeddedMigration() }
