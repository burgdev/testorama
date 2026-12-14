// The triage group (add-cli-restructure): `testo triage
// [queue|confirm|dismiss|mute|unmute]`. The actions keep their domain verb
// — 'set mute' would be forced (design decision); triage actions are
// actions, not settings. The legacy flat spellings (`testo triage
// --confirm <id>`, top-level `mute`/`unmute`) dispatch through the same
// runners, hidden from help.
package full

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/commands"
)

// --- triage queue ----------------------------------------------------------

type triageQueueOpts struct {
	env   testoEnv
	state string
	kind  string
}

func triageQueueFlags(fs *pflag.FlagSet) *triageQueueOpts {
	o := &triageQueueOpts{}
	testoCommon(fs, &o.env)
	fs.StringVarP(&o.state, "state", "s", "", "queue filter: open (default) | confirmed | dismissed | all")
	fs.StringVar(&o.kind, "kind", "", "queue filter: fingerprint | scope")
	return o
}

// runQueue fetches and renders the suggestion queue.
func (o *triageQueueOpts) runQueue(ctx context.Context) error {
	q := url.Values{}
	if o.state != "" {
		q.Set("state", o.state)
	}
	if o.kind != "" {
		q.Set("kind", o.kind)
	}
	var list suggestionList
	raw, err := o.env.get(ctx, o.env.pathOf("/triage/queue", q), &list, o.env.jsonOut)
	if err != nil {
		return err
	}
	if o.env.jsonOut {
		o.env.writeRaw(raw)
		return nil
	}
	ui := o.env.ui
	ui.Header("triage queue", "project "+o.env.project)
	rows := make([][]string, 0, len(list.Data))
	for _, s := range list.Data {
		rows = append(rows, []string{
			truncate(s.ID, 10),
			s.Kind,
			ui.Status(sampleStatus(s)),
			s.Category,
			truncate(firstLine(s.SampleMessage), 40),
			strconv.FormatInt(s.Occurrences, 10),
			fmtAgo(s.LastSeenAt),
		})
	}
	ui.Table([]string{"id", "kind", "status", "cat", "sample", "occ", "last"}, rows)
	ui.Meta("%d of %d suggestions — confirm with 'testorama triage confirm <id>', drop with 'testorama triage dismiss <id>'",
		len(list.Data), list.Page.Total)
	return nil
}

// triageQueueCmd implements `testo triage [queue]` — the queue is the
// default action; the subcommand exists for discoverability.
func triageQueueCmd(args []string) error {
	fs := pflag.NewFlagSet("testo triage queue", pflag.ContinueOnError)
	o := triageQueueFlags(fs)
	fs.Usage = commands.SubUsage(fs, "testorama triage [queue] [flags]",
		"testorama triage",
		"testorama triage queue --state all -j")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() > 0 {
		return commands.UsageErr("testo triage queue: takes no positional arguments")
	}
	if err := o.env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), o.env.timeout)
	defer cancel()
	return o.runQueue(ctx)
}

// --- triage confirm / dismiss <id> ------------------------------------------

type triageActionOpts struct {
	env  testoEnv
	note string
}

func triageConfirmFlags(fs *pflag.FlagSet) *triageActionOpts {
	o := &triageActionOpts{}
	testoCommon(fs, &o.env)
	fs.StringVarP(&o.note, "note", "n", "", "triage-log note")
	return o
}

// runAction posts the confirm/dismiss for one suggestion id.
func (o *triageActionOpts) runAction(ctx context.Context, verb, id string) error {
	body := map[string]any{}
	if o.note != "" {
		body["note"] = o.note
	}
	raw, err := o.env.cl.CallBytesRaw(ctx, "POST",
		o.env.pathOf("/triage/queue/"+url.PathEscape(id)+"/"+verb, nil),
		"application/json", mustJSON(body), nil, o.env.jsonOut, nil)
	if err != nil {
		return fmt.Errorf("testo triage %s: %w", verb, err)
	}
	if o.env.jsonOut {
		o.env.writeRaw(raw)
		return nil
	}
	o.env.ui.Line("%s %s %s", verb+"ed", o.env.ui.Bold(id), o.env.ui.Dim("(queue updated)"))
	return nil
}

func triageConfirmCmd(verb string) func([]string) error {
	name := "testorama triage " + verb
	return func(args []string) error {
		fs := pflag.NewFlagSet(name, pflag.ContinueOnError)
		o := triageConfirmFlags(fs)
		args = commands.ReorderPositionals(fs, args)
		fs.Usage = commands.SubUsage(fs, "testorama triage "+verb+" <id> [--note text] [flags]",
			"testorama triage confirm s9k3 --note 'confirmed bug'",
			"testorama triage dismiss s9k2")
		if err := fs.Parse(args); err != nil {
			return commands.UsageError{Err: err}
		}
		if fs.NArg() != 1 {
			return commands.UsageErr("%s: exactly one suggestion id is required", name)
		}
		if err := o.env.finish(); err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), o.env.timeout)
		defer cancel()
		return o.runAction(ctx, verb, fs.Arg(0))
	}
}

// --- triage mute <case> ------------------------------------------------------

type muteOpts struct {
	env    testoEnv
	reason string
	until  string
	scope  string
}

func muteFlags(fs *pflag.FlagSet) *muteOpts {
	o := &muteOpts{}
	testoCommon(fs, &o.env)
	fs.StringVar(&o.reason, "reason", "", "why this case is muted (required)")
	fs.StringVarP(&o.until, "until", "u", "", "expiry, e.g. 7d (default: no expiry)")
	fs.StringVar(&o.scope, "scope", "", "mute scope label")
	return o
}

// testoMuteCmd implements `testo triage mute <case>` (and the legacy
// top-level `mute` alias).
func testoMuteCmd(args []string) error {
	fs := pflag.NewFlagSet("testo triage mute", pflag.ContinueOnError)
	o := muteFlags(fs)
	args = commands.ReorderPositionals(fs, args)
	fs.Usage = commands.SubUsage(fs, "testorama triage mute <case> --reason <text> [--until 7d] [flags]",
		"testorama triage mute 'acme.tests.FlakyWidget' --reason 'infra flake INFRA-41' --until 7d")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() != 1 {
		return commands.UsageErr("testo triage mute: exactly one case name is required")
	}
	if o.reason == "" {
		return commands.UsageErr("testo triage mute: --reason is required")
	}
	if err := o.env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), o.env.timeout)
	defer cancel()

	c, err := o.env.resolveCase(ctx, fs.Arg(0))
	if err != nil {
		return err
	}
	body := map[string]any{"caseId": c.ID, "reason": o.reason}
	if o.scope != "" {
		body["scope"] = o.scope
	}
	if o.until != "" {
		d, err := parseWindow(o.until)
		if err != nil {
			return commands.UsageErr("testo triage mute: %v", err)
		}
		body["until"] = time.Now().Add(d).UnixMilli()
	}

	var created struct {
		Data []muteView `json:"data"`
	}
	raw, err := o.env.cl.CallBytesRaw(ctx, "POST", o.env.pathOf("/mutes", nil),
		"application/json", mustJSON(body), &created, o.env.jsonOut, nil)
	if err != nil {
		return err
	}
	if o.env.jsonOut {
		o.env.writeRaw(raw)
		return nil
	}
	ui := o.env.ui
	for _, m := range created.Data {
		untilStr := "no expiry"
		if m.Until > 0 {
			untilStr = "until " + time.UnixMilli(m.Until).Format(time.DateOnly)
		}
		ui.Line("muted %s (%s)", ui.Bold(orDefault(c.FullName, c.Name)), untilStr)
	}
	return nil
}

// --- triage unmute <case> ----------------------------------------------------

// unmuteOpts — no per-command flags; the constructor renders the shared
// connection flags in group help.
type unmuteOpts struct {
	env testoEnv
}

func unmuteFlags(fs *pflag.FlagSet) *unmuteOpts {
	o := &unmuteOpts{}
	testoCommon(fs, &o.env)
	return o
}

// testoUnmuteCmd implements `testo triage unmute <case>` (and the legacy
// top-level `unmute` alias).
func testoUnmuteCmd(args []string) error {
	fs := pflag.NewFlagSet("testo triage unmute", pflag.ContinueOnError)
	o := unmuteFlags(fs)
	args = commands.ReorderPositionals(fs, args)
	fs.Usage = commands.SubUsage(fs, "testorama triage unmute <case> [flags]",
		"testorama triage unmute 'acme.tests.FlakyWidget'")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() != 1 {
		return commands.UsageErr("testo triage unmute: exactly one case name is required")
	}
	if err := o.env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), o.env.timeout)
	defer cancel()

	c, err := o.env.resolveCase(ctx, fs.Arg(0))
	if err != nil {
		return err
	}
	q := url.Values{}
	q.Set("case", c.ID)
	var active muteList
	if err := o.env.cl.Call(ctx, "GET", o.env.pathOf("/mutes", q), "", nil, &active, nil); err != nil {
		return err
	}
	if len(active.Data) == 0 {
		if o.env.jsonOut {
			jsonEncode(o.env.ui.Writer(), map[string]any{"unmuted": []string{}})
			return nil
		}
		o.env.ui.Meta("%s is not muted", orDefault(c.FullName, c.Name))
		return nil
	}
	ids := make([]string, 0, len(active.Data))
	for _, m := range active.Data {
		if err := o.env.cl.Call(ctx, "DELETE", o.env.pathOf("/mutes/"+url.PathEscape(m.ID), nil), "", nil, nil, nil); err != nil {
			return fmt.Errorf("testo triage unmute: %w", err)
		}
		ids = append(ids, m.ID)
	}
	if o.env.jsonOut {
		jsonEncode(o.env.ui.Writer(), map[string]any{"unmuted": ids})
		return nil
	}
	ui := o.env.ui
	ui.Line("unmuted %s (%d mute%s lifted)", ui.Bold(orDefault(c.FullName, c.Name)),
		len(ids), plural(len(ids)))
	return nil
}

// --- legacy flat triage (hidden alias) ---------------------------------------

// testoTriageCmd is the LEGACY flag-driven form: `testo triage [--queue]
// | [--confirm <id>] | [--dismiss <id>]` with queue filters. Kept
// byte-compatible for scripts; new spellings are the subcommands above.
func testoTriageCmd(args []string) error {
	fs := pflag.NewFlagSet("testo triage", pflag.ContinueOnError)
	o := triageQueueFlags(fs)
	confirm := fs.String("confirm", "", "confirm a suggestion by id (creates the defect / links the case)")
	dismiss := fs.String("dismiss", "", "dismiss a suggestion by id")
	note := fs.StringP("note", "n", "", "triage-log note for --confirm/--dismiss")
	fs.Usage = commands.SubUsage(fs, "testorama triage [--queue] | [--confirm <id>] | [--dismiss <id>]",
		"testorama triage",
		"testorama triage --dismiss s9k2",
		"testorama triage --confirm s9k3 --note 'confirmed bug'")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	actions := 0
	for _, s := range []string{*confirm, *dismiss} {
		if s != "" {
			actions++
		}
	}
	if actions > 1 {
		return commands.UsageErr("testo triage: --confirm and --dismiss are mutually exclusive")
	}
	if err := o.env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), o.env.timeout)
	defer cancel()

	if *confirm != "" || *dismiss != "" {
		id, verb := *confirm, "confirm"
		if *dismiss != "" {
			id, verb = *dismiss, "dismiss"
		}
		act := &triageActionOpts{env: o.env, note: *note}
		return act.runAction(ctx, verb, id)
	}
	return o.runQueue(ctx)
}

// --- group dispatch ----------------------------------------------------------

// TriageGroup dispatches `testo triage …`: subcommand-first for the new
// spellings, flag-driven fallthrough for the legacy flat form (so
// `testo triage --confirm s9k2` keeps working unchanged).
func TriageGroup(args []string) error {
	if len(args) == 0 {
		return triageQueueCmd(nil)
	}
	if commands.WantsHelp(args) { // `triage -h` prints the group page like every other group
		return GroupHelpCmd(triageGroupSpec)
	}
	switch args[0] {
	case "queue":
		return triageQueueCmd(args[1:])
	case "confirm":
		return triageConfirmCmd("confirm")(args[1:])
	case "dismiss":
		return triageConfirmCmd("dismiss")(args[1:])
	case "mute":
		return testoMuteCmd(args[1:])
	case "unmute":
		return testoUnmuteCmd(args[1:])
	default:
		// legacy flat form: flags only (`triage --confirm …`, `triage
		// --state open`); anything else is an unknown subcommand
		if strings.HasPrefix(args[0], "-") {
			return testoTriageCmd(args)
		}
		return commands.GroupUnknownSubcommand("triage", args[0])
	}
}
