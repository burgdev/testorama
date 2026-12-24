// pin.go — the retention pin's CLI verbs (openspec add-pin-to-cli-and-ui):
//
//	testorama test runs pin <run>   [--reason text]
//	testorama test runs unpin <run> [--reason text]
//
// The house's two-verb grammar for a state flip (the API's own two
// routes; the triage group's mute/unmute precedent). One output line on
// the TTY (the run in the display law's badge form — RUN- plus the LAST
// 7 characters, never a front cut — the state after the action, the
// consequence in a dim parenthetical); the API's own document verbatim
// under --json; --reason rides the body (audited; the server's
// 2000-character cap is the ONE enforcement point — the CLI never
// duplicates it). A usage problem exits 2 through the standing
// UsageError; a refused action, an unknown run, an unresolved or
// ambiguous token and a transport failure exit 1 with the error on
// stderr (main's standing exit map).
package full

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/commands"
)

// --- the flag surface ----------------------------------------------------------

// pinOpts is the two verbs' shared flag surface: the standing connection
// block plus --reason.
type pinOpts struct {
	env    testoEnv
	reason string
}

func pinFlags(fs *pflag.FlagSet) *pinOpts {
	o := &pinOpts{}
	testoCommon(fs, &o.env)
	fs.StringVar(&o.reason, "reason", "", "audit note carried on the action (the server caps it at 2000 characters)")
	return o
}

// --- the argument: display form resolves, full id passes ----------------------

// runTokenShape matches the display law's badge form (RUN- plus the
// last 7 characters) — the resolver's own wire contract (internal/query
// resolve.go's refTokenRe, mirrored here because the query plane's
// regexp is unexported and the CLI must not import the query plane).
var runTokenShape = regexp.MustCompile(`^(?i:RUN)-([0-9A-Za-z]{7})$`)

// displayRunID renders the display law's badge form for readers: RUN-
// plus the LAST 7 characters of the id (never a front cut; ids ride the
// Crockford base32 alphabet, so the byte slice is safe).
func displayRunID(id string) string {
	if len(id) > 7 {
		id = id[len(id)-7:]
	}
	return "RUN-" + id
}

// resolveRunArg turns the <run> argument into the id the routes take: a
// display-form token resolves through the project's resolve route (one
// call, one token, RUN|-typed, project-scoped — the standing road for
// display-form tokens); anything not token-shaped is a full id and
// passes through as given (the route's own 404 answers an unknown run).
// An unresolved token fails naming the token; an ambiguous one fails
// naming the count and asking for the full id. Hidden runs never
// resolve (the resolver's no-leak law) — the full id is the road for
// those. Scope coarseness, recorded honestly in the change's design
// (ruling 1.4): the resolver rides testcases:read, so a key minted with
// testruns:write alone cannot resolve a token — the error below is the
// server's own 403 — and the full id needs no read scope.
func (e *testoEnv) resolveRunArg(ctx context.Context, verb, arg string) (string, error) {
	m := runTokenShape.FindStringSubmatch(strings.TrimSpace(arg))
	if m == nil {
		return arg, nil
	}
	token := strings.ToUpper("RUN-" + m[1])
	q := url.Values{}
	q.Set("refs", token)
	var res struct {
		Data struct {
			Refs map[string]struct {
				ID    string `json:"id"`
				Count int64  `json:"count"`
			} `json:"refs"`
		} `json:"data"`
	}
	if err := e.cl.Call(ctx, "GET", e.pathOf("/resolve", q), "", nil, &res, nil); err != nil {
		return "", fmt.Errorf("test runs %s: resolving %s: %w", verb, token, err)
	}
	r, ok := res.Data.Refs[token]
	if !ok || r.Count == 0 {
		return "", fmt.Errorf("test runs %s: %s does not match any visible test run in the project — pass the full id", verb, token)
	}
	if r.Count > 1 || r.ID == "" {
		return "", fmt.Errorf("test runs %s: %s matches %d test runs — pass the full id", verb, token, r.Count)
	}
	return r.ID, nil
}

// --- the runner -----------------------------------------------------------------

// runPinVerb is the two verbs' shared body: resolve the argument, POST
// the route with the optional reason, print the one line (or the API's
// document verbatim under --json).
func (o *pinOpts) runPinVerb(ctx context.Context, pin bool, runArg string) error {
	verb, route := "pin", "pin"
	if !pin {
		verb, route = "unpin", "unpin"
	}
	id, err := o.env.resolveRunArg(ctx, verb, runArg)
	if err != nil {
		return err
	}
	body := map[string]any{}
	if o.reason != "" {
		body["reason"] = o.reason
	}
	var outcome commands.PinOutcome
	raw, err := o.env.cl.CallBytesRaw(ctx, "POST",
		o.env.pathOf("/testruns/"+url.PathEscape(id)+"/"+route, nil),
		"application/json", mustJSON(body), &outcome, o.env.jsonOut, nil)
	if err != nil {
		return fmt.Errorf("test runs %s: %w", verb, err)
	}
	if o.env.jsonOut {
		o.env.writeRaw(raw)
		return nil
	}
	ui := o.env.ui
	// the answer's id is the run the route acted on — render the display
	// law's badge form (ids shown to readers; a full-id argument is
	// rendered as the display form, never shown whole)
	idShown := outcome.Data.ID
	if idShown == "" {
		idShown = id
	}
	if outcome.Data.Pinned {
		ui.Line("pinned %s %s", ui.Bold(displayRunID(idShown)), ui.Dim("(exempt from the retention sweep)"))
	} else {
		ui.Line("unpinned %s %s", ui.Bold(displayRunID(idShown)), ui.Dim("(the retention ladder resumes at the next sweep)"))
	}
	return nil
}

// runPinCmd is the shared command wrapper (parse, validate, connect, run).
func runPinCmd(pin bool, args []string) error {
	verb := "pin"
	if !pin {
		verb = "unpin"
	}
	fs := pflag.NewFlagSet("testo test runs "+verb, pflag.ContinueOnError)
	o := pinFlags(fs)
	args = commands.ReorderPositionals(fs, args)
	// the examples show BOTH argument forms (ruling 1.4): the display
	// form and the full id
	fs.Usage = commands.SubUsage(fs, "testorama test runs "+verb+" <run> [--reason text] [flags]",
		"testorama test runs "+verb+" RUN-2S4RW67 --reason 'release 1.2'",
		"testorama test runs "+verb+" 01JD6KPX7QVR2Y4WZN9MAB2CD3")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() != 1 {
		return commands.UsageErr("testo test runs %s: exactly one test run is required (the display form RUN-XXXXXXX or the full id)", verb)
	}
	if err := o.env.finish(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), o.env.timeout)
	defer cancel()
	return o.runPinVerb(ctx, pin, fs.Arg(0))
}

// testoRunPinCmd implements `testorama test runs pin <run>`.
func testoRunPinCmd(args []string) error { return runPinCmd(true, args) }

// testoRunUnpinCmd implements `testorama test runs unpin <run>`.
func testoRunUnpinCmd(args []string) error { return runPinCmd(false, args) }
