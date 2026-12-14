// The set group (add-cli-restructure): the settings surface.
//
//	set chart <metric>   chart preference (metrics prefs API — PUT option JSON)
//	set dims             metric dim allowlist (--allow key:class) + extraction mode
//	set project <id>     project YAML knobs (writes the config-dir file the loader reads)
//	set defect <id>      defect state (--state, via the transition API)
//
// Design decision: triage actions keep their domain verb under `triage`;
// `set defect --state` is a true setting (the defect state machine), not
// an action on the queue.
package full

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	iofs "io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/pflag"
	"go.yaml.in/yaml/v3"

	"github.com/burgdev/testorama/internal/config"

	"github.com/burgdev/testorama/internal/commands"
)

// --- set chart <metric> ------------------------------------------------------

type setChartOpts struct {
	env        testoEnv
	optionJSON string
	queryJSON  string
}

func setChartFlags(fs *pflag.FlagSet) *setChartOpts {
	o := &setChartOpts{}
	testoCommon(fs, &o.env)
	fs.StringVarP(&o.optionJSON, "option-json", "O", "", "ECharts option JSON to store (JSON-safe subset; functions/eval-like strings rejected)")
	fs.StringVar(&o.queryJSON, "query-json", "", "series query JSON (group_by + filters; default: keep the current one)")
	return o
}

func setChartCmd(args []string) error {
	fs := pflag.NewFlagSet("testo set chart", pflag.ContinueOnError)
	o := setChartFlags(fs)
	args = commands.ReorderPositionals(fs, args)
	fs.Usage = commands.SubUsage(fs, "testorama set chart <metric> --option-json <json> [--query-json <json>] [flags]",
		"testorama set chart duration_ms --option-json '{\"yAxis\":{\"name\":\"ms\"}}'")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() != 1 {
		return commands.UsageErr("testo set chart: exactly one metric name is required")
	}
	if o.optionJSON == "" {
		return commands.UsageErr("testo set chart: --option-json is required")
	}
	var opt json.RawMessage
	if err := json.Unmarshal([]byte(o.optionJSON), &opt); err != nil {
		return commands.UsageErr("testo set chart: --option-json is not valid JSON: %v", err)
	}
	if err := o.env.finish(); err != nil {
		return err
	}
	name := fs.Arg(0)
	ctx, cancel := context.WithTimeout(context.Background(), o.env.timeout)
	defer cancel()

	// Carry the current query forward unless --query-json replaces it: a
	// chart preference is {query, option}; re-setting only the option
	// must not wipe the stored query.
	var view struct {
		Data struct {
			Name      string `json:"name"`
			Effective struct {
				Query  json.RawMessage `json:"query"`
				Option json.RawMessage `json:"option"`
			} `json:"effective"`
		} `json:"data"`
	}
	if _, err := o.env.get(ctx, o.env.pathOf("/metrics/"+url.PathEscape(name)+"/chart", nil), &view, false); err != nil {
		return err
	}
	query := view.Data.Effective.Query
	if o.queryJSON != "" {
		if err := json.Unmarshal([]byte(o.queryJSON), &query); err != nil {
			return commands.UsageErr("testo set chart: --query-json is not valid JSON: %v", err)
		}
	}
	if query == nil {
		query = json.RawMessage(`{}`)
	}

	body := mustJSON(map[string]any{"query": json.RawMessage(query), "option": opt})
	var stored json.RawMessage
	raw, err := o.env.cl.CallBytesRaw(ctx, "PUT",
		o.env.pathOf("/metrics/"+url.PathEscape(name)+"/chart", nil),
		"application/json", body, &stored, o.env.jsonOut, nil)
	if err != nil {
		return err
	}
	if o.env.jsonOut {
		o.env.writeRaw(raw)
		return nil
	}
	ui := o.env.ui
	ui.Line("chart preference stored for %s (%d bytes option)", ui.Bold(name), len(opt))
	return nil
}

// --- set dims ---------------------------------------------------------------

type setDimsOpts struct {
	env   testoEnv
	mode  string
	allow []string
}

func setDimsFlags(fs *pflag.FlagSet) *setDimsOpts {
	o := &setDimsOpts{}
	testoCommon(fs, &o.env)
	fs.StringVarP(&o.mode, "mode", "m", "", "extraction mode: off | auto | strict (default: keep current)")
	fs.StringArrayVar(&o.allow, "allow", nil, "dim allowlist entry key:class (class: identity|breakdown); repeatable; replaces the list")
	return o
}

func setDimsCmd(args []string) error {
	fs := pflag.NewFlagSet("testo set dims", pflag.ContinueOnError)
	o := setDimsFlags(fs)
	fs.Usage = commands.SubUsage(fs, "testorama set dims [--allow key:class]... [--mode auto] [flags]",
		"testorama set dims --allow env.name:identity --allow label.suite:breakdown --mode strict",
		"testorama set dims --allow env.name:identity")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if err := o.env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), o.env.timeout)
	defer cancel()

	// Read-modify-write: --allow replaces the allowlist, --mode the mode;
	// anything not passed stays as-is.
	var cur struct {
		Data struct {
			Mode string `json:"mode"`
			Dims []struct {
				Key   string `json:"key"`
				Class string `json:"class"`
			} `json:"dims"`
		} `json:"data"`
	}
	if _, err := o.env.get(ctx, o.env.pathOf("/metrics/settings", nil), &cur, false); err != nil {
		return err
	}
	mode := cur.Data.Mode
	if o.mode != "" {
		mode = o.mode
	}
	type dimRule struct {
		Key   string `json:"key"`
		Class string `json:"class"`
	}
	dims := make([]dimRule, 0, len(cur.Data.Dims))
	for _, d := range cur.Data.Dims {
		dims = append(dims, dimRule(d))
	}
	if o.allow != nil {
		dims = dims[:0]
		for _, a := range o.allow {
			key, class, ok := strings.Cut(a, ":")
			key, class = strings.TrimSpace(key), strings.TrimSpace(class)
			if !ok || key == "" || (class != "identity" && class != "breakdown") {
				return commands.UsageErr("testo set dims: --allow entries are key:class with class identity|breakdown, got %q", a)
			}
			dims = append(dims, dimRule{Key: key, Class: class})
		}
	}
	body := mustJSON(map[string]any{"mode": mode, "dims": dims})
	var out json.RawMessage
	raw, err := o.env.cl.CallBytesRaw(ctx, "PUT", o.env.pathOf("/metrics/settings", nil),
		"application/json", body, &out, o.env.jsonOut, nil)
	if err != nil {
		return err
	}
	if o.env.jsonOut {
		o.env.writeRaw(raw)
		return nil
	}
	ui := o.env.ui
	ui.Line("metric dims: mode %s, %d allowlisted", ui.Bold(mode), len(dims))
	for _, d := range dims {
		ui.Meta("  %s (%s)", d.Key, d.Class)
	}
	return nil
}

// --- set project <id> ---------------------------------------------------------

type setProjectOpts struct {
	quota         string
	retentionDays int
	force         bool
}

func setProjectFlags(fs *pflag.FlagSet) *setProjectOpts {
	o := &setProjectOpts{}
	// --quota is long-form-only since add-cli-verbosity: -q belongs to
	// the global quiet flag on every command (one grammar).
	fs.StringVar(&o.quota, "quota",
		"", "per-project storage quota, binary units — 10gb = 10 GiB (also gib/gi, mb/mib/mi, kb, tb or plain bytes; 'off' removes the ceiling)")
	commands.RegisterVerbosityFlags(fs)
	fs.IntVar(&o.retentionDays, "retention-days", 0, "per-project retention override in days (positive; 0 clears the override back to unset)")
	fs.BoolVar(&o.force, "force", false,
		"normalize a project YAML that carries fields the loader does not know: they are DROPPED from the rewritten file")
	return o
}

// parseQuotaSize parses a human byte size (10gb, 500mb, 1tb, plain
// bytes). Units are BINARY throughout — kb = KiB = 1<<10, mb = MiB,
// gb = GiB, tb = TiB — matching how storage UIs quote capacities; the
// explicit i-spellings (kib/mib/gib/tib, ki/mi/gi/ti) are accepted as
// synonyms so neither habit errors.
func parseQuotaSize(s string) (int64, error) {
	orig := strings.TrimSpace(s)
	s = strings.ToLower(orig)
	mult := int64(1)
	for _, u := range []struct {
		suffix string
		mult   int64
	}{
		{"kib", 1 << 10}, {"ki", 1 << 10}, {"kb", 1 << 10},
		{"mib", 1 << 20}, {"mi", 1 << 20}, {"mb", 1 << 20},
		{"gib", 1 << 30}, {"gi", 1 << 30}, {"gb", 1 << 30},
		{"tib", 1 << 40}, {"ti", 1 << 40}, {"tb", 1 << 40},
		{"b", 1},
	} {
		if strings.HasSuffix(s, u.suffix) {
			mult, s = u.mult, strings.TrimSuffix(s, u.suffix)
			break
		}
	}
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("not a size: %q (binary units: 10gb = 10gib = 10gi = 10 GiB; plain numbers are bytes)", orig)
	}
	return n * mult, nil
}

// unknownYAMLFields reports the top-level-ish field names a strict
// (KnownFields) decode rejects — the fields the loader does not know and
// a struct-remarshal rewrite would silently drop.
func unknownYAMLFields(raw []byte, v any) []string {
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	err := dec.Decode(v)
	if err == nil {
		return nil
	}
	var te *yaml.TypeError
	if !errors.As(err, &te) {
		return nil // not an unknown-fields problem; the lenient decode upstream already reported real YAML errors
	}
	var fields []string
	for _, e := range te.Errors {
		// yaml.v3 shape: `line 3: field frobnicate not found in type ...`
		if i := strings.Index(e, "field "); i >= 0 {
			f := e[i+len("field "):]
			if j := strings.Index(f, " not found"); j >= 0 {
				f = f[:j]
			}
			fields = append(fields, f)
		}
	}
	if len(fields) == 0 {
		fields = append(fields, strings.Split(te.Error(), "\n")...)
	}
	return fields
}

// copyTree mirrors a config dir into dst (regular files only, modes
// preserved) so a candidate write can be validated through the REAL
// loader before it touches the operator's dir.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d iofs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, rerr := filepath.Rel(src, p)
		if rerr != nil {
			return rerr
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o750)
		}
		if !d.Type().IsRegular() { // symlinks/specials: not loader-relevant
			return nil
		}
		data, err := os.ReadFile(p) //nolint:gosec // G122: the walk is the operator's config dir (TESTORAMA_CONFIG_DIR: the subject of this command), read file by file into its staged copy; G304: p is the walk's own path under that root (fix-lint-gosec, R-LG-4, R-LG-5)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode().Perm()) //nolint:gosec // G703: target is the staging copy's own path (the MkdirTemp stage joined with filepath.Rel(src, p), src the operator's config dir); the mode is the source file's own (copyTree mirrors the operator's file modes) (fix-lint-gosec, R-LG-4)
	})
}

// setProjectCmd implements `testo set project <id> --quota …`: the CLI as
// a nicer editor for the config-dir project YAML. The writer never
// destroys operator content silently: a YAML carrying fields the loader
// does not know is REFUSED without --force (which normalizes — unknown
// fields drop, with a warning naming them); a hand-formatted file is
// rewritten in normalized form with a note. The write itself is atomic
// (tmp + rename in the target dir) and validated through LoadDir against
// a staged copy of the whole config dir BEFORE the rename lands — a
// rejected write never touches the operator's files.
func setProjectCmd(args []string) error {
	fs := pflag.NewFlagSet("testo set project", pflag.ContinueOnError)
	o := setProjectFlags(fs)
	args = commands.ReorderPositionals(fs, args)
	fs.Usage = commands.SubUsage(fs, "testorama set project <id> [--quota 10gb] [--retention-days 30] [flags]",
		"testorama set project acme --quota 10gb --retention-days 90",
		"testorama set project acme --quota off")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() != 1 {
		return commands.UsageErr("testo set project: exactly one project id is required")
	}
	retentionSet := fs.Changed("retention-days") // 0 is a VALUE: it clears the override
	if o.quota == "" && !retentionSet {
		return commands.UsageErr("testo set project: pass at least one of --quota / --retention-days")
	}
	if o.retentionDays < 0 {
		return commands.UsageErr("testo set project: --retention-days must be 0 (clear) or positive")
	}
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	if cfg.ConfigDir == "" {
		return commands.UsageErr("testo set project: no config dir — set TESTORAMA_CONFIG_DIR (the writer edits $CONFIG_DIR/projects/<id>.yaml)")
	}

	id := fs.Arg(0)
	path := filepath.Join(cfg.ConfigDir, "projects", id+".yaml")
	pf := config.ProjectFile{}
	if raw, err := os.ReadFile(path); err == nil { //nolint:gosec // G304: the user's own argument: the project id given to `testo set project`, joined under the operator's config dir, the file this command edits (fix-lint-gosec, R-LG-4)
		if err := yaml.Unmarshal(raw, &pf); err != nil {
			return fmt.Errorf("testo set project: %s is not valid project YAML: %w", path, err)
		}
		// Never silently drop operator content: fields the loader does
		// not know would vanish in the struct-remarshal rewrite.
		if unknown := unknownYAMLFields(raw, &config.ProjectFile{}); len(unknown) > 0 {
			if !o.force {
				return commands.UsageErr("testo set project: %s carries unknown fields (%s) the loader would DROP; re-run with --force to normalize", path, strings.Join(unknown, ", "))
			}
			fmt.Fprintf(os.Stderr, "testorama: warning: %s: dropping unknown fields: %s\n", path, strings.Join(unknown, ", "))
		} else if rem, rerr := yaml.Marshal(pf); rerr == nil && !bytes.Equal(rem, raw) {
			fmt.Fprintf(os.Stderr, "testorama: note: %s will be rewritten in normalized form (comments/formatting are not preserved)\n", path)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	if o.quota != "" {
		if o.quota == "off" || o.quota == "none" || o.quota == "0" {
			pf.Storage.QuotaBytes = nil
		} else {
			n, err := parseQuotaSize(o.quota)
			if err != nil {
				return commands.UsageErr("testo set project: %v", err)
			}
			pf.Storage.QuotaBytes = &n
		}
	}
	switch {
	case !retentionSet: // untouched
	case o.retentionDays == 0:
		pf.Retention.Days = nil // explicit clear → falls back to defaults
	default:
		d := o.retentionDays
		pf.Retention.Days = &d
	}

	out, err := yaml.Marshal(pf)
	if err != nil {
		return err
	}
	// Validate BEFORE the write lands: stage a copy of the whole config
	// dir with the candidate file and load it through the real loader. A
	// rejected write never touches the operator's dir.
	stage, err := os.MkdirTemp("", "testorama-set-project-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if _, serr := os.Stat(cfg.ConfigDir); serr == nil {
		if err := copyTree(cfg.ConfigDir, stage); err != nil {
			return fmt.Errorf("testo set project: staging config dir: %w", err)
		}
	} else if !errors.Is(serr, os.ErrNotExist) {
		return serr
	}
	stagePath := filepath.Join(stage, "projects", id+".yaml")
	if err := os.MkdirAll(filepath.Dir(stagePath), 0o750); err != nil {
		return err
	}
	if err := os.WriteFile(stagePath, out, 0o600); err != nil {
		return err
	}
	if _, err := config.LoadDir(stage); err != nil {
		return commands.UsageErr("testo set project: refusing to write — %v", err)
	}
	// Atomic land: tmp in the TARGET dir (same filesystem) + rename.
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	tmp := path + ".testorama.tmp"
	if err := os.WriteFile(tmp, out, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	fmt.Printf("wrote %s (validated through the config-dir loader)\n", path)
	if pf.Storage.QuotaBytes != nil {
		fmt.Printf("  storage.quota_bytes: %d\n", *pf.Storage.QuotaBytes)
	} else {
		fmt.Printf("  storage.quota_bytes: (none)\n")
	}
	if pf.Retention.Days != nil {
		fmt.Printf("  retention.days: %d\n", *pf.Retention.Days)
	} else {
		fmt.Printf("  retention.days: (unset — defaults apply)\n")
	}
	return nil
}

// --- set defect <id> ----------------------------------------------------------

type setDefectOpts struct {
	env   testoEnv
	state string
	note  string
}

func setDefectFlags(fs *pflag.FlagSet) *setDefectOpts {
	o := &setDefectOpts{}
	testoCommon(fs, &o.env)
	fs.StringVarP(&o.state, "state", "s", "", "target state: new | known | fixed | verified | invalid (required)")
	fs.StringVarP(&o.note, "note", "n", "", "triage-log note for the transition")
	return o
}

func setDefectCmd(args []string) error {
	fs := pflag.NewFlagSet("testo set defect", pflag.ContinueOnError)
	o := setDefectFlags(fs)
	args = commands.ReorderPositionals(fs, args)
	fs.Usage = commands.SubUsage(fs, "testorama set defect <id> --state <state> [--note text] [flags]",
		"testorama set defect d41 --state known --note 'INFRA-41 tracked'")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() != 1 {
		return commands.UsageErr("testo set defect: exactly one defect id is required")
	}
	if o.state == "" {
		return commands.UsageErr("testo set defect: --state is required (new | known | fixed | verified | invalid)")
	}
	if err := o.env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), o.env.timeout)
	defer cancel()

	body := map[string]any{"to": o.state}
	if o.note != "" {
		body["note"] = o.note
	}
	var raw []byte
	var err error
	raw, err = o.env.cl.CallBytesRaw(ctx, "POST",
		o.env.pathOf("/defects/"+url.PathEscape(fs.Arg(0))+"/transition", nil),
		"application/json", mustJSON(body), nil, o.env.jsonOut, nil)
	if err != nil {
		return fmt.Errorf("testo set defect: %w", err)
	}
	if o.env.jsonOut {
		o.env.writeRaw(raw)
		return nil
	}
	ui := o.env.ui
	ui.Line("defect %s → %s", ui.Bold(fs.Arg(0)), ui.Status(defectStateStatus(o.state)))
	return nil
}

// --- group dispatch ------------------------------------------------------------

// SetGroup dispatches `testo set …`.
func SetGroup(args []string) error {
	if len(args) == 0 || commands.WantsHelp(args) {
		return GroupHelpCmd(setGroupSpec)
	}
	rest := args[1:]
	switch args[0] {
	case "chart":
		return setChartCmd(rest)
	case "dims":
		return setDimsCmd(rest)
	case "project":
		return setProjectCmd(rest)
	case "defect":
		return setDefectCmd(rest)
	default:
		return commands.GroupUnknownSubcommand("set", args[0])
	}
}

// setGroupSpec is the `set` group help page.
var setGroupSpec = &groupSpec{
	name:  "set",
	title: "the settings surface (metrics prefs, dim allowlist, project YAML, defect state)",
	usage: []string{
		"testorama set chart <metric> --option-json <json> [--query-json <json>] [flags]",
		"testorama set dims [--allow key:class]... [--mode auto] [flags]",
		"testorama set project <id> [--quota 10gb] [--retention-days 30] [flags]",
		"testorama set defect <id> --state <state> [--note text] [flags]",
	},
	subs: []subEntry{
		{
			usage:   "set chart <metric>",
			short:   "store a chart preference (ECharts option JSON; the query rides along unless replaced)",
			flagsFn: func(fs *pflag.FlagSet) { setChartFlags(fs) },
			examples: []string{
				"testorama set chart duration_ms --option-json '{\"yAxis\":{\"name\":\"ms\"}}'",
			},
		},
		{
			usage:   "set dims",
			short:   "metric dim allowlist (--allow key:class, repeatable) + extraction mode",
			flagsFn: func(fs *pflag.FlagSet) { setDimsFlags(fs) },
			examples: []string{
				"testorama set dims --allow env.name:identity --mode strict",
			},
		},
		{
			usage:   "set project <id>",
			short:   "project YAML knobs — writes $CONFIG_DIR/projects/<id>.yaml and validates through the loader",
			flagsFn: func(fs *pflag.FlagSet) { setProjectFlags(fs) },
			examples: []string{
				"testorama set project acme --quota 10gb --retention-days 90",
			},
		},
		{
			usage:   "set defect <id>",
			short:   "defect state transition (--state new|known|fixed|verified|invalid)",
			flagsFn: func(fs *pflag.FlagSet) { setDefectFlags(fs) },
			examples: []string{
				"testorama set defect d41 --state known --note 'INFRA-41 tracked'",
			},
		},
	},
}
