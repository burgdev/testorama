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
	"github.com/spf13/pflag"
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
	// Top level (13 visible commands; add-cli-restructure + add-mcp-server): the ci family
	// stays flat (run/watch/upload — grouping would kill `testo run`
	// brevity), reads group under test/defect/triage, settings under set,
	// ops under admin. Every previous flat spelling below the marker is a
	// HIDDEN alias dispatching identically — scripts keep working, help
	// stays clean.
	switch args[0] {
	case "run":
		err = testoRunCmd(args[1:])
	case "watch":
		err = agentCmd(args[1:])
	case "upload":
		err = publishCmd(args[1:])
	case "test":
		err = testGroupCmd(args[1:])
	case "defect":
		err = defectGroupCmd(args[1:])
	case "triage":
		err = triageGroupCmd(args[1:])
	case "set":
		err = setGroupCmd(args[1:])
	case "serve":
		err = serve(args[1:])
	case "mcp":
		err = mcpCmd(args[1:])
	case "config":
		err = configCmd(args[1:])
	case "init":
		err = initCmd(args[1:])
	case "admin":
		err = adminGroupCmd(args[1:])
	case "version", "--version", "-v":
		fmt.Println(version.String())
	case "help", "-h", "--help":
		if len(args) > 1 {
			if g, ok := allGroups[args[1]]; ok {
				writeGroupHelp(os.Stdout, g)
			} else {
				fmt.Fprintf(os.Stderr, "testorama: unknown group %q (test | defect | triage | set | admin)\n\n", args[1])
				usage()
				os.Exit(2)
			}
		} else {
			usage()
		}

	// --- hidden aliases: every pre-restructure spelling, identical dispatch ---
	case "testo": // the old group path: testo testruns / testo run / …
		err = testoCmd(args[1:])
	case "testruns":
		err = testGroupCmd(prepend(args[1:], "runs", "list"))
	case "testrun":
		err = testGroupCmd(prepend(args[1:], "runs", "detail"))
	case "testcases":
		err = testGroupCmd(prepend(args[1:], "cases", "list"))
	case "case", "testcase":
		err = testGroupCmd(prepend(args[1:], "cases", "detail"))
	case "properties":
		err = testGroupCmd(prepend(args[1:], "properties"))
	case "defects":
		err = defectGroupCmd(prepend(args[1:], "list"))
	case "mute":
		err = triageGroupCmd(prepend(args[1:], "mute"))
	case "unmute":
		err = triageGroupCmd(prepend(args[1:], "unmute"))
	case "migrate":
		err = adminGroupCmd(prepend(args[1:], "migrate"))
	case "doctor":
		err = adminGroupCmd(prepend(args[1:], "doctor"))
	case "reconcile":
		err = adminGroupCmd(prepend(args[1:], "reconcile"))
	case "openapi":
		err = adminGroupCmd(prepend(args[1:], "openapi"))
	case "job":
		err = adminGroupCmd(prepend(args[1:], "job"))
	default:
		fmt.Fprintf(os.Stderr, "testorama: unknown subcommand %q\n\n", args[0])
		usage()
		os.Exit(2)
	}
	if err != nil {
		// pflag.ErrHelp: the command already printed its usage (a -h that
		// reached fs.Parse instead of the wantsHelp pre-check). Help is
		// success: exit 0, no error line.
		if errors.Is(err, pflag.ErrHelp) {
			os.Exit(0)
		}
		var gue groupUsageError
		if errors.As(err, &gue) {
			// unknown subcommand INSIDE a group: print that group's help
			// (the relevant surface), exit 2.
			fmt.Fprintf(os.Stderr, "testorama: %v\n\n", err)
			if g, ok := allGroups[gue.group]; ok {
				writeGroupHelp(os.Stderr, g)
			} else {
				usage()
			}
			os.Exit(2)
		}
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

// prepend builds argv prefixes for the hidden aliases: prepend(rest, "runs",
// "detail") turns `testrun l7f --json` into the group argv [runs detail
// l7f --json].
func prepend(rest []string, head ...string) []string {
	out := make([]string, 0, len(head)+len(rest))
	out = append(out, head...)
	return append(out, rest...)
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
// vector BEFORE the `--` terminator and returns the remaining args in
// order. A --config without a value is an error. Everything from a `--`
// terminator on is verbatim subcommand argv — a wrapped command's own
// `--config` flag is never ours to strip (`run -- myapp --config
// prod.toml` must hand the child its flag).
func splitConfigFlag(args []string) (rest []string, path string, err error) {
	for i := 0; i < len(args); i++ {
		if args[i] == "--" {
			rest = append(rest, args[i:]...)
			break
		}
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

// usageText is the plain help — the OVERVIEW (add-cli-restructure): five
// sections, one line per command; full flags + examples live one level
// down (`<group> -h` / `<command> -h`). Old flat spellings still dispatch
// as hidden aliases.
func usageText() string {
	return `testorama — self-hosted test-results platform

usage:
  testorama [--config FILE] <command> [flags]
  testorama <group> -h                  full flags + examples for one group

section ci — wrap a test command
  run [--testrun-ref REF] -- <command...>   create a test run, upload live while the command runs,
                                           finish it with the command's exit code + duration
  watch                                  live watcher over a results dir (debounced batches,
                                           heartbeat, explicit finish)
  upload                                 one-shot batch: zip the results, upload once, exit

section test — reads over the v1 API
  test runs [list]|<id>                  test run list / one run (--results, --failed-only,
                                          --open prints/opens the report view)
  test cases [list]|<name>               case list / one case (--history, --window)
  test results <id>                      one result detail + the report deep-link
  test properties                        discovered test run property keys (filter building)

section defect & triage
  defect [list]|<id>                     defect queues (--state, --category) / one defect
  triage [queue|confirm|dismiss|mute|unmute]   the suggestion queue + its actions

section set & admin
  set chart|dims|project|defect          settings surface (metrics prefs, dim allowlist,
                                          project YAML, defect state)
  admin migrate|doctor|reconcile|openapi|job   deployment + maintenance ops

section server & misc
  serve [--addr ADDR] [--insecure]       run the HTTP server (default loopback, random port;
                                           the bound URL is logged at boot)
  init [--force] [--print]               write a commented starter testorama.toml (values from
                                           the loader defaults; --print pipes to stdout)
  mcp                                   run the stdio MCP server for LLM agents (12 tools
                                           + failure-analysis prompt; docs/how-to/mcp.md)
  config export|import                   write / validate the effective configuration
  version                                print version
  help [<group>]                         this overview; <group> -h shows full flags + examples

configuration: --config FILE picks testorama.toml (or .testorama.toml); TESTORAMA_* env
  always wins (TESTORAMA_DB, TESTORAMA_STORAGE, TESTORAMA_AUTH, TESTORAMA_CONFIG_DIR … —
  see docs/how-to/configuration.md; 'testo init' writes a starter file). Connection
  flags for the API commands: --api-url/--project/--api-key with TESTORAMA_API_URL/
  PROJECT/KEY fallbacks; run/watch/upload also read [cli] settings and discover the
  project from the git repo name (see docs/how-to/cli.md).

exit codes: 0 success · 1 runtime failure · 2 usage error; ` + "`testo run`" + ` instead
  exits with the wrapped command's exit code (128+signal when killed).
`
}

// writeUsage renders usageText plain, or with bold section headers and
// accented command phrases on a color-capable TTY (NO_COLOR/TERM=dumb/pipe
// degrade to the identical plain bytes — the parity law).
func writeUsage(w io.Writer) {
	u := cli.New(w)
	text := usageText()
	if !u.Styled() {
		io.WriteString(w, text)
		return
	}
	headers := map[string]bool{
		"usage:": true,
		"configuration: --config FILE picks testorama.toml; TESTORAMA_* env always wins": true,
		"exit codes: 0 success · 1 runtime failure · 2 usage error; `testo run` instead": true,
	}
	sectionRe := regexp.MustCompile(`^section ([a-z& ]+)$`)
	cmdRe := regexp.MustCompile(`^(  )([^ ].*?)(\s{2,}|$)`)
	for _, line := range strings.Split(text, "\n") {
		if headers[strings.TrimSpace(line)] || sectionRe.MatchString(line) {
			line = u.Bold(line)
		} else if m := cmdRe.FindStringSubmatch(line); m != nil {
			line = m[1] + u.Accent(m[2]) + strings.TrimPrefix(line, m[1]+m[2])
		}
		fmt.Fprintln(w, line)
	}
}

func migrateCmd(args []string) error {
	if wantsHelp(args) { // `admin migrate -h`: help is success, not "takes no arguments"
		return groupHelpCmd(adminGroupSpec)
	}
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
