// login.go — `testo login` / `testo logout` / `testo whoami` (openspec
// add-cli-login): the interactive credential lane over the user plane
// (POST /api/v1/auth/login, POST /api/v1/me/tokens, GET /api/v1/me).
// login prompts for URL (prefilled from env), login and password (never
// echoed), exchanges the password for a session token — the password is
// used for exactly one request and NEVER stored anywhere; only tokens
// land in ~/.config/testorama/cli.json (0600, the TUI state-file
// precedent). --pat NAME mints a long-lived personal access token after
// the exchange and stores THAT instead (sessions expire; PATs live
// until revoked), then drops the bootstrap session. logout clears the
// store (and revokes a stored session server-side); whoami shows the
// resolved identity + effective roles from the me endpoint.
//
// Auth mode none refuses honestly: the server answers 503
// login-unavailable and the CLI relays it — there is nothing to log
// into. Fat binary only (the interactive prompt + charm term reader
// never enter the thin client; the STORE itself is read by the shared
// seam in internal/commands/credstore.go).
package full

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	cterm "github.com/charmbracelet/x/term"
	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/commands"
)

// --- wire shapes (the user-management API, verbatim) -----------------------------

// userWire mirrors the user object in login/me responses (UserRecord).
type userWire struct {
	ID          string `json:"id"`
	Login       string `json:"login"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Disabled    bool   `json:"disabled"`
	IsAdmin     bool   `json:"is_admin"`
}

// loginWire is the auth/login response: the token exists exactly here.
type loginWire struct {
	Token     string   `json:"token"`
	ExpiresAt int64    `json:"expires_at"`
	User      userWire `json:"user"`
}

// patWire is the me/tokens mint response: {"data": rec, "token": …}.
type patWire struct {
	Token string `json:"token"`
	Data  struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"data"`
}

// --- login ----------------------------------------------------------------------

// Login is the runner for `testo login`.
func Login(args []string) error {
	fs := pflag.NewFlagSet("testo login", pflag.ContinueOnError)
	commands.RegisterVerbosityFlags(fs)
	apiURL := fs.StringP("api-url", "a", os.Getenv("TESTORAMA_API_URL"),
		"server base URL (env TESTORAMA_API_URL; when unset you are prompted)")
	patName := fs.String("pat", "",
		"mint a personal access token with this NAME and store it instead of the session (long-lived — sessions expire)")
	sessionName := fs.String("session-name", "",
		"login session label shown in the sessions list (default cli-<hostname>)")
	fs.Usage = commands.SubUsage(fs, "testo login [--api-url URL] [--pat NAME]",
		"testo login",
		"testo login --api-url https://testorama.example.com",
		"testo login --pat laptop   # mint + store a long-lived personal token")
	if commands.WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() > 0 {
		return commands.UsageErr("testo login takes no positional arguments (the login and password are prompted)")
	}
	if strings.TrimSpace(*patName) == "" && fs.Changed("pat") {
		return commands.UsageErr("testo login: --pat needs a name (it surfaces in audit rows and last-used reports)")
	}

	// The prompts are terminal-first: the password is read with echo
	// off, which needs a TTY. A piped stdin cannot do that honestly —
	// refuse instead of reading a password in the clear from a pipe.
	if !cterm.IsTerminal(os.Stdin.Fd()) {
		return errors.New("testo login needs an interactive terminal for the password prompt — " +
			"run it in a terminal; CI keeps using API keys (TESTORAMA_API_KEY / --api-key)")
	}

	url := *apiURL
	// ONE reader for the whole run: a fresh bufio.Reader per prompt
	// would buffer the surplus lines of a pasted multi-line answer
	// (URL, login, password in one paste) and discard them with the
	// reader — the shared reader keeps them for the next prompt.
	in := bufio.NewReader(os.Stdin)
	if url == "" {
		var err error
		url, err = promptLine(in, "server URL")
		if err != nil {
			return err
		}
		if url == "" {
			return commands.UsageErr("testo login: a server URL is required (--api-url, env TESTORAMA_API_URL, or the prompt)")
		}
	}
	login, err := promptLine(in, "login")
	if err != nil {
		return err
	}
	if login == "" {
		return commands.UsageErr("testo login: a login is required")
	}
	password, err := promptPassword()
	if err != nil {
		return err
	}
	if password == "" {
		return commands.UsageErr("testo login: a password is required")
	}
	name := strings.TrimSpace(*sessionName)
	if name == "" {
		if host, herr := os.Hostname(); herr == nil && host != "" {
			name = "cli-" + host
		} else {
			name = "cli"
		}
	}

	return runLogin(loginOptions{
		apiURL: url, login: login, password: password,
		patName: strings.TrimSpace(*patName), sessionName: name,
		out: os.Stdout,
	})
}

// loginOptions is the collected login input (tests drive runLogin
// directly — no TTY involved).
type loginOptions struct {
	apiURL      string
	login       string
	password    string
	patName     string // non-empty: mint a PAT named this and store it
	sessionName string
	out         io.Writer
}

// loginRequest is the auth/login body — MARSHALLED, never %q-built:
// %q renders a pasted control byte as \xNN, which is not valid JSON,
// so the server would answer 400 bad-json before the auth verdict the
// user actually earned. json.Marshal emits \u00NN instead.
type loginRequest struct {
	Login       string `json:"login"`
	Password    string `json:"password"`
	SessionName string `json:"session_name"`
}

// patRequest is the me/tokens mint body (same marshal-not-%q rule).
type patRequest struct {
	Name string `json:"name"`
}

// runLogin exchanges the credentials and writes the store.
func runLogin(o loginOptions) error {
	if !strings.HasPrefix(o.apiURL, "http://") && !strings.HasPrefix(o.apiURL, "https://") {
		return commands.UsageErr("testo login: --api-url must start with http:// or https:// (got %q)", o.apiURL)
	}
	ui := cli.New(o.out)
	cl := commands.NewClient(o.apiURL, "", 30*time.Second)

	// The password makes exactly one trip: this request. Its response —
	// or its error — is the last time it matters; it is never logged,
	// never stored, never echoed.
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	var lr loginWire
	body, err := json.Marshal(loginRequest{Login: o.login, Password: o.password, SessionName: o.sessionName}) //nolint:gosec // G117: the login body by design: the password makes exactly one trip, this request to the operator's API URL (refused above unless http:// or https://; https in front of TLS termination), and is never logged, never stored, never echoed (fix-lint-gosec, R-LG-8)
	if err != nil {
		return fmt.Errorf("testo login: encode the login request: %w", err)
	}
	if err := cl.CallBytes(ctx, http.MethodPost, "/api/v1/auth/login", "application/json", body, &lr, nil); err != nil {
		return loginRefused(err)
	}
	if lr.Token == "" {
		return errors.New("testo login: the server accepted the login but returned no token — nothing to store")
	}

	cred := &commands.StoredCredential{
		APIURL:    o.apiURL,
		Token:     lr.Token,
		Kind:      commands.CredKindSession,
		Name:      o.sessionName,
		Login:     lr.User.Login,
		ExpiresAt: lr.ExpiresAt,
		CreatedAt: time.Now().UnixMilli(),
	}
	if o.patName != "" {
		// Mint the PAT THROUGH the fresh session (scopes cap at the
		// caller's own), then drop the bootstrap session — the store
		// keeps only the long-lived token. The session rides as the
		// bearer on a client of its own; the login client stays keyless.
		// EVERY exit from this lane drops the session: it is valid for
		// ~30 days, and a mint failure that returned without the drop
		// would orphan a live login nobody asked to keep.
		sess := commands.NewClient(o.apiURL, lr.Token, 30*time.Second)
		var pr patWire
		patBody, err := json.Marshal(patRequest{Name: o.patName})
		if err != nil {
			dropBootstrapSession(ctx, sess)
			return fmt.Errorf("testo login: encode the personal-token request: %w", err)
		}
		if err := sess.CallBytes(ctx, http.MethodPost, "/api/v1/me/tokens", "application/json", patBody, &pr, nil); err != nil {
			dropBootstrapSession(ctx, sess) // the login worked; don't orphan its session
			return fmt.Errorf("testo login: minting the personal token %q failed (the login itself worked): %w", o.patName, err)
		}
		if pr.Token == "" {
			dropBootstrapSession(ctx, sess)
			return fmt.Errorf("testo login: the server minted the personal token %q but returned no key material — nothing to store", o.patName)
		}
		dropBootstrapSession(ctx, sess)
		cred = &commands.StoredCredential{
			APIURL: o.apiURL, Token: pr.Token, Kind: commands.CredKindPAT,
			Name: o.patName, Login: lr.User.Login,
			CreatedAt: time.Now().UnixMilli(),
		}
	}
	if err := commands.SaveStoredCredential(cred); err != nil {
		// The token exists exactly once — server-side — so a failed
		// write ORPHANS it: name it and its revoke path so the user can
		// clean up (retrying mints yet another token).
		return fmt.Errorf("testo login: %w (the %s %q is not stored — it was shown nowhere; if you mind the orphan, revoke it at /api/v1/me/tokens and log in again)", err, cred.Kind, cred.Name)
	}

	who := lr.User.Login
	if lr.User.DisplayName != "" {
		who += " — " + lr.User.DisplayName
	}
	ui.Header("testo login", o.apiURL)
	ui.Line("logged in as %s", ui.Bold(who))
	if o.patName != "" {
		ui.Line("stored a personal token %q (kind: pat) — sessions expire, personal tokens live until revoked", o.patName)
	} else {
		exp := "unknown expiry"
		if t := cred.Expires(); !t.IsZero() {
			exp = t.Local().Format(time.DateOnly)
		}
		ui.Line("stored a login session %q (kind: session, expires %s)", o.sessionName, exp)
		ui.Line("%s", ui.Dim("every command now uses it: flag > env > stored login; `testo login --pat NAME` stores a long-lived token instead"))
	}
	ui.Line("store: %s", ui.Dim(commands.StoredCredentialPath()))
	return nil
}

// dropBootstrapSession kills the login session server-side once the
// --pat lane is done with it — success, mint failure, or empty key
// material. Best-effort by contract: a failed drop is noted on stderr
// (the session simply expires on its own) and never masks the primary
// outcome the caller is about to return.
func dropBootstrapSession(ctx context.Context, cl *commands.Client) {
	if err := cl.CallBytes(ctx, http.MethodPost, "/api/v1/auth/logout", "", nil, nil, nil); err != nil {
		fmt.Fprintf(os.Stderr, "testorama: could not drop the login session — it expires on its own: %v\n", err)
	}
}

// loginRefused maps the server's honest login errors to honest CLI
// errors (no oracle invented client-side — the wording mirrors the
// API's own 401/429/503 contracts).
func loginRefused(err error) error {
	var ae *commands.APIError
	if !errors.As(err, &ae) {
		return fmt.Errorf("testo login: %w", err)
	}
	switch {
	case ae.Status == http.StatusServiceUnavailable || ae.Code == "login-unavailable":
		return fmt.Errorf("testo login: this server has no login surface (auth mode none) — there is nothing to log into%s",
			guidanceSuffix(ae))
	case ae.Status == http.StatusUnauthorized:
		return errors.New("testo login: login failed — check the login and password (the account may also be disabled or have no password set)")
	case ae.Status == http.StatusTooManyRequests:
		return fmt.Errorf("testo login: too many login attempts (per-IP cap) — wait and retry%s", guidanceSuffix(ae))
	}
	return fmt.Errorf("testo login: %w", err)
}

// guidanceSuffix appends the API's own guidance line when present.
func guidanceSuffix(ae *commands.APIError) string {
	if ae.Guidance == "" {
		return ""
	}
	return " · " + ae.Guidance
}

// --- prompts --------------------------------------------------------------------

// promptLine asks on stderr (stdout stays clean) and reads one trimmed
// line from the SHARED reader (see Login — one reader per run keeps a
// pasted multi-line answer from being swallowed).
func promptLine(in *bufio.Reader, label string) (string, error) {
	fmt.Fprintf(os.Stderr, "%s: ", label)
	line, err := in.ReadString('\n')
	if err != nil && line == "" {
		return "", fmt.Errorf("testo login: reading %s: %w", label, err)
	}
	return strings.TrimSpace(line), nil
}

// promptPassword reads the password with echo off (terminal raw mode).
func promptPassword() (string, error) {
	fmt.Fprint(os.Stderr, "password: ")
	b, err := cterm.ReadPassword(os.Stdin.Fd())
	fmt.Fprintln(os.Stderr) // the newline after the hidden entry
	if err != nil {
		return "", fmt.Errorf("testo login: reading the password: %w", err)
	}
	return string(b), nil
}

// --- logout ---------------------------------------------------------------------

// Logout is the runner for `testo logout`.
func Logout(args []string) error {
	fs := pflag.NewFlagSet("testo logout", pflag.ContinueOnError)
	commands.RegisterVerbosityFlags(fs)
	fs.Usage = commands.SubUsage(fs, "testo logout", "testo logout")
	if commands.WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() > 0 {
		return commands.UsageErr("testo logout takes no arguments")
	}
	return runLogout(os.Stdout)
}

// runLogout clears the store, revoking a stored SESSION server-side
// first (a PAT cannot revoke itself — the me/tokens plane needs a login
// session — so it is cleared locally with an honest note instead).
func runLogout(out io.Writer) error {
	ui := cli.New(out)
	cred, _ := commands.LoadStoredCredential()
	if cred == nil {
		ui.Line("not logged in (no stored credential)")
		return nil
	}
	if cred.Kind == commands.CredKindSession {
		cl := commands.NewClient(cred.APIURL, cred.Token, 15*time.Second)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		err := cl.CallBytes(ctx, http.MethodPost, "/api/v1/auth/logout", "", nil, nil, nil)
		cancel()
		if err != nil {
			ui.Line("%s", ui.Dim("could not reach the server to revoke the session — it expires on its own; clearing the local credential anyway"))
		}
	}
	if err := commands.ClearStoredCredential(); err != nil {
		return fmt.Errorf("testo logout: %w", err)
	}
	ui.Header("testo logout", cred.APIURL)
	switch cred.Kind {
	case commands.CredKindPAT:
		ui.Line("cleared the stored personal token %q", cred.Name)
		ui.Line("%s", ui.Dim("the token stays valid on the server until revoked — personal tokens cannot revoke themselves (log in again and DELETE /api/v1/me/tokens/{id}, or use the admin key surface)"))
	default:
		ui.Line("cleared the stored login session %q (revoked server-side)", cred.Name)
	}
	return nil
}

// --- whoami ---------------------------------------------------------------------

// Whoami is the runner for `testo whoami`.
func Whoami(args []string) error {
	fs := pflag.NewFlagSet("testo whoami", pflag.ContinueOnError)
	commands.RegisterVerbosityFlags(fs)
	apiURL := fs.StringP("api-url", "a", os.Getenv("TESTORAMA_API_URL"),
		"server base URL (env TESTORAMA_API_URL; falls back to the stored login)")
	apiKey := fs.StringP("api-key", "k", os.Getenv("TESTORAMA_API_KEY"),
		"API key (env TESTORAMA_API_KEY; falls back to the stored login)")
	jsonOut := fs.BoolP("json", "j", false, "machine output: the me response verbatim")
	fs.Usage = commands.SubUsage(fs, "testo whoami [-a URL] [-k KEY] [-j]",
		"testo whoami",
		"testo whoami --api-url https://testorama.example.com")
	if commands.WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() > 0 {
		return commands.UsageErr("testo whoami takes no positional arguments")
	}
	return runWhoami(whoamiOptions{apiURL: *apiURL, apiKey: *apiKey, jsonOut: *jsonOut,
		urlFromFlag: fs.Changed("api-url"), keyFromFlag: fs.Changed("api-key"), out: os.Stdout})
}

// whoamiOptions is the resolved whoami input plus the flag/env labels
// (the report names WHERE each value came from).
type whoamiOptions struct {
	apiURL, apiKey string
	jsonOut        bool
	urlFromFlag    bool
	keyFromFlag    bool
	out            io.Writer
}

// meWire is the me response: the full user shape for login sessions,
// the flat principal summary for keys/admin/anonymous. "projects" has
// BOTH shapes on the wire (a string list for flat principals, access
// objects for login sessions) — flexList decodes either.
type meWire struct {
	Data struct {
		// flat shape (key / admin / anonymous principals)
		Kind   string   `json:"kind"`
		ID     string   `json:"id"`
		Name   string   `json:"name"`
		Scopes []string `json:"scopes"`
		// shared: strings (flat) or access objects (login sessions)
		Projects flexList `json:"projects"`
		// user shape (login sessions)
		User *userWire `json:"user"`
		// InstanceAdmin is the operations flag (renamed; global_admin stays
		// as the deprecated wire mirror until the web lane migrates).
		InstanceAdmin bool        `json:"instance_admin"`
		GlobalAdmin   bool        `json:"global_admin"` // DEPRECATED mirror
		Groups        []groupWire `json:"groups"`
	}
}

type groupWire struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// projectAccess is one effective per-project access row.
type projectAccess struct {
	Project                 string   `json:"project"`
	Roles                   []string `json:"roles"`
	Scopes                  []string `json:"scopes"`
	BypassesStandingFilters bool     `json:"bypasses_standing_filters"`
}

// flexList decodes "projects" in both shapes: a flat principal answers
// a string list, a login session answers access objects.
type flexList struct {
	Strings  []string
	Objects  []projectAccess
	IsObject bool
}

func (f *flexList) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '[' {
		// try strings, then objects — whichever fits
		var ss []string
		if err := json.Unmarshal(b, &ss); err == nil {
			f.Strings = ss
			return nil
		}
		var pa []projectAccess
		if err := json.Unmarshal(b, &pa); err == nil {
			f.Objects, f.IsObject = pa, true
			return nil
		}
	}
	return nil // null / unknown shape: empty
}

// runWhoami resolves the connection exactly like the rest of the family
// (flag > env > stored) — and SAYS which layer answered — then renders
// the me response.
func runWhoami(o whoamiOptions) error {
	url, urlSrc := o.apiURL, connSource(o.urlFromFlag, "TESTORAMA_API_URL")
	var warn string
	if url == "" {
		url, warn = commands.StoredAPIURL("")
		if url != "" {
			urlSrc = "stored login"
		}
	}
	if url == "" {
		commands.WarnStoredLogin(warn)
		return commands.UsageErr("testo whoami: not logged in and no --api-url — run `testo login` (or pass --api-url / TESTORAMA_API_URL)")
	}
	key, keySrc := o.apiKey, connSource(o.keyFromFlag, "TESTORAMA_API_KEY")
	if key == "" {
		var note string
		key, note = commands.StoredAPIKey(url, "")
		if key != "" {
			if sc, _ := commands.LoadStoredCredential(); sc != nil {
				keySrc = "stored login (" + sc.Kind + ")"
			}
		} else {
			commands.WarnStoredLogin(note)
		}
	}

	cl := commands.NewClient(url, key, 30*time.Second)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	data, err := cl.CallRaw(ctx, http.MethodGet, "/api/v1/me", "", nil, nil)
	if err != nil {
		var ae *commands.APIError
		if errors.As(err, &ae) && ae.Status == http.StatusUnauthorized {
			return fmt.Errorf("testo whoami: the credential was rejected (revoked or expired) — run `testo login` again")
		}
		return fmt.Errorf("testo whoami: %w", err)
	}
	if o.jsonOut {
		// The API's own JSON, verbatim (the family's -j contract).
		fmt.Fprintln(o.out, string(data))
		return nil
	}

	var me meWire
	if err := json.Unmarshal(data, &me); err != nil {
		return fmt.Errorf("testo whoami: decode response: %w", err)
	}
	ui := cli.New(o.out)
	ui.Header("testo whoami", url)
	credLabel := keySrc
	if key == "" {
		credLabel = "none (auth mode none or anonymous read)" //nolint:gosec // G101: a label of the credential's origin printed by whoami, not a credential (fix-lint-gosec, R-LG-9)
	}
	ui.Meta("server: %s (from %s)", url, urlSrc)
	ui.Meta("credential: %s", credLabel)
	ui.Line("")
	if me.Data.User != nil {
		u := me.Data.User
		admin := ""
		if me.Data.InstanceAdmin || me.Data.GlobalAdmin {
			admin = "  " + ui.Bold("[instance admin]")
		}
		ui.Line("%s%s", ui.Bold(u.Login+userSuffix(u)), admin)
		var gs []string
		for _, g := range me.Data.Groups {
			if g.Name != "" {
				gs = append(gs, g.Name)
			}
		}
		if len(gs) > 0 {
			ui.Line("groups: %s", strings.Join(gs, ", "))
		}
		for _, pa := range me.Data.Projects.Objects {
			line := "project " + ui.Accent(pa.Project) + ": " + strings.Join(pa.Roles, ", ")
			if pa.BypassesStandingFilters {
				line += "  (bypasses standing filters)"
			}
			ui.Line("%s", line)
		}
		if len(me.Data.Projects.Objects) == 0 {
			ui.Line("%s", ui.Dim("no project access (an empty project list means no projects, never all of them)"))
		}
		return nil
	}
	// Flat principal: an API key, the bootstrap admin, or anonymous.
	ui.Line("%s", ui.Bold(me.Data.Kind+principalSuffix(me.Data.Kind, me.Data.ID, me.Data.Name)))
	if len(me.Data.Scopes) > 0 {
		ui.Line("scopes: %s", strings.Join(me.Data.Scopes, ", "))
	}
	if len(me.Data.Projects.Strings) > 0 {
		ui.Line("projects: %s", strings.Join(me.Data.Projects.Strings, ", "))
	} else if len(me.Data.Projects.Objects) > 0 {
		for _, pa := range me.Data.Projects.Objects {
			ui.Line("project %s: %s", ui.Accent(pa.Project), strings.Join(pa.Roles, ", "))
		}
	}
	return nil
}

// connSource names where a connection value came from (flag vs env —
// the flag default carries the env, so "changed" is the only
// distinction left to make).
func connSource(fromFlag bool, envName string) string {
	if fromFlag {
		return "flag"
	}
	if os.Getenv(envName) != "" {
		return "env " + envName
	}
	return ""
}

// userSuffix renders the display name + email after the login.
func userSuffix(u *userWire) string {
	parts := make([]string, 0, 2)
	if u.DisplayName != "" {
		parts = append(parts, u.DisplayName)
	}
	if u.Email != "" {
		parts = append(parts, "<"+u.Email+">")
	}
	if len(parts) == 0 {
		return ""
	}
	return " — " + strings.Join(parts, " ")
}

// principalSuffix renders the flat principal's id/name.
func principalSuffix(kind, id, name string) string {
	switch {
	case id != "" && name != "":
		return " " + id + " — " + name
	case name != "":
		return " " + name
	case id != "":
		return " " + id
	}
	return ""
}
