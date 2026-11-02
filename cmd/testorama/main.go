// Command testorama is the self-hosted, Allure-native test-results platform
// server: one static binary, many entrypoints (architecture §3.3). This
// change ships serve/migrate; watch, publish and rebuild land with their own
// changes.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/version"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	// Central logging first (task 1.1): every subcommand — including the
	// long-lived serve — logs through one slog setup (json|pretty knob,
	// level knob, TTY auto-detect). Called before ANY dispatch so serve's
	// slog.Info and the CLI lanes share the handler.
	setupLogging(os.Stderr)
	// Persistent --config: recognized anywhere before/among the args and
	// stripped before dispatch, so every subcommand (serve, doctor,
	// migrate, job, config…) resolves through the same file without each
	// parser needing the flag (add-config-file).
	args, cfgPath, err := splitConfigFlag(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "testorama: %v\n", err)
		os.Exit(1)
	}
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	if cfgPath != "" {
		config.SetExplicitConfigFile(cfgPath)
	}
	switch args[0] {
	case "serve":
		err = serve(args[1:])
	case "watch":
		err = agentCmd(args[1:])
	case "upload":
		err = publishCmd(args[1:])
	case "run", "testruns", "testrun", "testcases", "testcase", "defects",
		"mute", "unmute", "triage", "properties":
		// Query family + run are top-level (user decision): `testorama testruns`.
		// The `testo` group below stays as the alias path — and `testo` doubles
		// as the short binary alias (alias testo=testorama / Docker symlink),
		// so `testo testruns` works via argv without any dispatch magic.
		err = testoCmd(args)
	case "testo":
		err = testoCmd(args[1:])
	case "migrate":
		err = migrateCmd(args[1:])
	case "job":
		err = jobCmd(args[1:])
	case "reconcile":
		err = reconcileCmd(args[1:])
	case "version", "--version", "-v":
		fmt.Println(version.String())
	case "openapi":
		err = openapiCmd(args[1:])
	case "doctor":
		err = doctorCmd(args[1:])
	case "config":
		err = configCmd(args[1:])
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "testorama: unknown subcommand %q\n\n", args[0])
		usage()
		os.Exit(2)
	}
	if err != nil {
		var ue usageError
		if errors.As(err, &ue) {
			fmt.Fprintf(os.Stderr, "testorama: %v\n", err)
			os.Exit(2)
		}
		// Error presentation (task 1.x polish): red+bold on a terminal,
		// the same plain "testorama: …" line everywhere else.
		cli.New(os.Stderr).ErrorLine("testorama", err.Error())
		os.Exit(1)
	}
}

// usageError marks usage problems (bad flags, missing required args): the
// process exits 2 instead of 1 so CI can tell "wrong invocation" from
// "command failed" (documented in the help footer).
type usageError struct{ err error }

func (u usageError) Error() string { return u.err.Error() }
func (u usageError) Unwrap() error { return u.err }

func usageErr(format string, a ...any) error {
	return usageError{fmt.Errorf(format, a...)}
}

// splitConfigFlag extracts the persistent --config flag (either
// "--config=path" or "--config path") from anywhere in the argument
// vector and returns the remaining args in order. A --config without a
// value is an error.
func splitConfigFlag(args []string) (rest []string, path string, err error) {
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--config":
			if i+1 >= len(args) {
				return nil, "", fmt.Errorf("--config needs a file path")
			}
			i++
			path = args[i]
		case strings.HasPrefix(args[i], "--config="):
			path = strings.TrimPrefix(args[i], "--config=")
			if path == "" {
				return nil, "", fmt.Errorf("--config needs a file path")
			}
		default:
			rest = append(rest, args[i])
		}
	}
	return rest, path, nil
}

func usage() { writeUsage(os.Stderr) }

// usageText is the plain help; writeUsage styles it on a TTY (byte-identical
// when piped — the parity law).
func usageText() string {
	return `testorama — self-hosted test-results platform

usage:
  testorama [--config FILE] <command> [flags]   run a command against one config
  testorama serve    [--addr ADDR] [--insecure]   run the HTTP server (default 127.0.0.1:0 —
                                     loopback, kernel-picked port; the bound URL is logged at boot).
                                     --insecure: allow auth=none on non-loopback binds
                                     (intranet/proxy-fronted; you own the consequences)
  testorama run [--testrun-ref REF] [--title T] [--results-dir DIR] -- <command...>
                                     PRIMARY CI ENTRY (mirrors allurectl watch -- <cmd>): create a testrun,
                                     watch + upload the results dir live while the command runs, then
                                     finish the testrun with the command's exit code + duration.
                                     The command is opaque (uv/poetry/npm/pytest — env is never touched).
  testorama testruns [--filter RSQL] [--json]    query family over the v1 API:
  testorama testrun <id> [--results] [--failed-only] [--json]
  testorama cases [--filter] [--flaky] [--muted] [--json]
  testorama case <name> [--history] [--window 30d] [--json]
  testorama defects [--state new|known|fixed|verified] [--category] [--json]
  testorama mute <case> --reason <text> [--until 7d] / unmute <case>
  testorama triage [--confirm <id>] [--dismiss <id>] [--json]
  testorama properties [--keys] [--json]
                           (the query family also groups under 'testo'; testo is also the
                           short binary alias — alias testo=testorama or the Docker
                           symlink — so 'testo testruns' etc. work as-is)
  testorama watch    --api-url URL --project P --testrun-ref REF [--results-dir DIR] [--once]
                                     live watcher: debounced batch uploads, heartbeat, explicit finish
  testorama upload   --api-url URL --project P --testrun-ref REF [--results-dir DIR]
                                     batch: zip results, upload once, print counters, exit
  testorama migrate                    apply database migrations and exit
  testorama job run <name> [--dry-run]  one-shot registry run (gc, audit-prune) for central scheduling
  testorama job list                   registry contents + lease state
  testorama reconcile [--watch|--repair]  recompute + diff case aggregates (report-only; exit 1 on drift)
                                       --repair backfills drifted/pre-migration cases first (upgrade step: run once; exit 1 when repairs were applied)
  testorama openapi                    print the OpenAPI document for the v1 API
  testorama doctor                     deployment health checks (bind guard, storage, migrations, config drift)
  testorama config export [--effective] [--format yaml|toml|json|env]  write the effective config (secrets never exported)
  testorama config import <file>          validate + merge an exported config file
  testorama version                    print version

configuration (config file, then environment — env always wins):
  --config FILE            explicit testorama.toml (missing = startup error);
                           without it: ./testorama.toml > $XDG_CONFIG_HOME/
                           testorama/config.toml > /etc/testorama/testorama.toml
                           (first hit wins; secrets are refused in the file —
                           see docs/how-to/configuration.md)

configuration (environment):
  TESTORAMA_ADDR          listen address (default 127.0.0.1:0 — loopback, random
                          free port; set :8080 or 0.0.0.0:9000 for a predictable/remote bind)
  TESTORAMA_DB            sqlite://path | postgres://dsn
  TESTORAMA_STORAGE       fs://dir | s3://bucket/prefix?region=…&endpoint=…
  TESTORAMA_AUTH          none | single-admin | keys (default none — safe with the loopback
                          default bind; non-loopback binds require keys/single-admin or an
                          explicit TESTORAMA_AUTH_INSECURE_BIND=1 / serve --insecure opt-in)
  TESTORAMA_AUTH_INSECURE_BIND  1 | 0 (default 0) — opt into auth=none on a non-loopback
                          bind: trusted intranets and reverse-proxy-fronted containers only
  TESTORAMA_ADMIN_TOKEN   admin bearer token (default: bootstrap token printed once at first boot)
  TESTORAMA_CONFIG_DIR    config dir (YAML, hot-reloaded; spec 09 layout)
  TESTORAMA_MAX_BODY      max upload body in MB (default 100)
  TESTORAMA_DISK_CAP      disk-cap alarm ratio, (0,1] (default 0.9)
  TESTORAMA_RECONCILE_INTERVAL  nightly case reconcile interval (Go duration; default 24h, 0 disables)
  TESTORAMA_ROLES          api | worker | all (default all) — api serves HTTP only,
                          worker runs the job registry only (spec 09 T2 split)
  TESTORAMA_GC_INTERVAL    gc + retention sweep cadence (Go duration; default 24h, 0 = CLI-only)
  TESTORAMA_ZSTD           transparent zstd compression on|off (default on; spec 03)
  TESTORAMA_ZSTD_LEVEL     zstd level 1..22 (default 3)
  TESTORAMA_ZSTD_SKIP      extra skip-list entries (builtin names or hex:<magic>)
  TESTORAMA_RETENTION_*    retention ladder overrides (attachments_large_days, attachments_days,
                          raw_passed_days, raw_failed_days, result_grace_days, testrun_days,
                          large_size_mb, audit_days)
  TESTORAMA_CASE_DURATION_CAP   distinct-duration entries kept per case (default 10000; must match across serve/reconcile/rebuild — exceeding it quantizes durations to power-of-ten ms buckets, percentiles read low by <1 bucket)

logging (change add-cli-logging):
  TESTORAMA_LOG_FORMAT   auto | pretty | json (default auto: pretty on a TTY, json otherwise)
  TESTORAMA_LOG_LEVEL    debug | info | warn | error (default info)
  NO_COLOR / TERM=dumb   strip colors everywhere (styled output degrades to plain)

exit codes (all commands):
  0   success
  1   runtime failure (server error, upload failure after retries, drift …)
  2   usage error (unknown subcommand, bad flags); testo run instead exits
      with the wrapped command's exit code (128+signal when it was killed)
`
}

// writeUsage renders usageText plain, or with bold section headers and
// accented command phrases on a color-capable TTY (NO_COLOR/TERM=dumb/pipe
// degrade to the identical plain bytes).
func writeUsage(w io.Writer) {
	u := cli.New(w)
	text := usageText()
	if !u.Styled() {
		io.WriteString(w, text)
		return
	}
	headers := map[string]bool{
		"usage:": true,
		"configuration (config file, then environment — env always wins):": true,
		"configuration (environment):":                                     true,
		"logging (change add-cli-logging):":                                true,
		"exit codes (all commands):":                                       true,
	}
	cmdRe := regexp.MustCompile(`^(  )(testorama|testo)( [a-z][a-zA-Z0-9_-]*)?`)
	for _, line := range strings.Split(text, "\n") {
		if headers[strings.TrimSpace(line)] {
			line = u.Bold(line)
		} else if m := cmdRe.FindStringSubmatch(line); m != nil {
			line = m[1] + u.Accent(strings.TrimPrefix(m[0], m[1])) + strings.TrimPrefix(line, m[0])
		}
		fmt.Fprintln(w, line)
	}
}

func migrateCmd(args []string) error {
	if len(args) > 0 {
		return usageErr("migrate takes no arguments")
	}
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	d, err := db.Open(ctx, cfg.DBURL)
	if err != nil {
		return err
	}
	defer d.Close()
	if err := d.Migrate(ctx); err != nil {
		return err
	}
	// One greppable status line (task 1.x polish); silent no more, still
	// script-safe: nothing parses migrate output today.
	cli.New(os.Stdout).Meta("migrate: migrations applied (db=%s)", dbScheme(cfg.DBURL))
	return nil
}

func dbScheme(raw string) string {
	for i := 0; i < len(raw); i++ {
		if raw[i] == ':' && i+2 < len(raw) && raw[i+1] == '/' && raw[i+2] == '/' {
			return raw[:i]
		}
	}
	return raw
}

// Central slog setup (change add-cli-logging, task 1.1): one knob pair
// for every subcommand —
//
//	TESTORAMA_LOG_FORMAT  auto | pretty | json   (default auto)
//	TESTORAMA_LOG_LEVEL   debug | info | warn | error (default info)
//
// auto = pretty on a TTY (colored levels via the shared cli palette),
// json everywhere else — collectors get structured lines by default,
// humans in a terminal get color. NO_COLOR and TERM=dumb degrade pretty
// to plain text through the same gate the cli package uses (byte-identical
// output discipline). Lives in main.go next to its caller (main) so the
// setup and the dispatch it precedes read as one unit.

// setupLogging installs slog.Default from the environment and returns the
// effective handler name ("pretty" | "json") for tests and startup lines.
func setupLogging(w io.Writer) string {
	format := strings.ToLower(os.Getenv("TESTORAMA_LOG_FORMAT"))
	if format == "" {
		format = "auto"
	}
	level := parseLogLevel(os.Getenv("TESTORAMA_LOG_LEVEL"))

	ui := cli.New(w)
	switch format {
	case "json":
	case "pretty":
	case "auto":
		if ui.Styled() {
			format = "pretty"
		} else {
			format = "json"
		}
	default:
		fmt.Fprintf(os.Stderr, "testorama: unknown TESTORAMA_LOG_FORMAT %q (auto|pretty|json)\n", format)
		if ui.Styled() {
			format = "pretty"
		} else {
			format = "json"
		}
	}

	var h slog.Handler
	if format == "json" {
		h = slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})
	} else {
		h = prettyHandler(w, level, ui)
	}
	slog.SetDefault(slog.New(h))
	return format
}

// parseLogLevel maps the env knob to slog levels (default info).
func parseLogLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// prettyHandler is a TextHandler with colored levels (and dimmed keys) on
// styled output; plain text otherwise — same fields, same order, so a
// forced-pretty run in CI still parses like the default.
func prettyHandler(w io.Writer, level slog.Level, ui *cli.UI) slog.Handler {
	return slog.NewTextHandler(w, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) > 0 {
				return a
			}
			switch a.Key {
			case slog.TimeKey:
				if t, ok := a.Value.Any().(time.Time); ok {
					return slog.String(slog.TimeKey, t.Format("15:04:05.000"))
				}
			case slog.LevelKey:
				if lv, ok := a.Value.Any().(slog.Level); ok {
					return slog.String(slog.LevelKey, colorLevel(ui, lv))
				}
			case slog.MessageKey:
				if s, ok := a.Value.Any().(string); ok {
					return slog.String(slog.MessageKey, ui.Bold(s))
				}
			}
			return a
		},
	})
}

// colorLevel renders the level word in the status palette (info=brand,
// warn=amber, error=red); plain when colors are off. The word itself
// stays the literal slog token (ERROR/WARN/INFO/DEBUG) in BOTH modes —
// `grep ERROR` must find error lines, styled or not; only the color
// changes.
func colorLevel(ui *cli.UI, lv slog.Level) string {
	s := lv.String()
	if !ui.Styled() {
		return s
	}
	switch {
	case lv >= slog.LevelError:
		return ui.Fail(s)
	case lv >= slog.LevelWarn:
		return ui.Warn(s)
	case lv >= slog.LevelInfo:
		return ui.Accent(s)
	default:
		return ui.Dim(s)
	}
}
