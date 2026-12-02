package commands

// credstore.go — the stored CLI credential (openspec add-cli-login):
// `testo login` writes the server URL plus a BEARER TOKEN — a login
// session or a freshly minted personal access token; a PASSWORD is
// never written anywhere — to ~/.config/testorama/cli.json (0600, the
// TUI state-file precedent, best-effort everywhere). The store is the
// LAST precedence layer of the API-key surface for the whole CLI
// family: flag > env > [cli] settings > stored credential.
//
// A stored token only travels to ITS OWN server: when the resolved URL
// is a different origin the credential is skipped with an honest note —
// a token minted on one server is invalid on another, and sending it
// there would leak it for nothing. This file is pure stdlib so the thin
// testo-client closure stays unchanged (login/logout/whoami themselves
// are fat-only; the seam is shared).

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Credential kinds.
const (
	CredKindSession = "session" // a login-session bearer token
	CredKindPAT     = "pat"     // a personal access token minted at login
)

// StoredCredential is the cli.json document: everything `testo login`
// needs to make future commands "just work", and nothing it must not
// keep (no passwords, ever — only tokens that were minted for this
// client and can be revoked server-side).
type StoredCredential struct {
	// APIURL is the server the token belongs to (origin, as entered).
	APIURL string `json:"api_url"`
	// Token is the bearer token (session or PAT). Never echoed by any
	// command; whoami re-derives identity from the me endpoint.
	Token string `json:"token"`
	// Kind: session or pat (drives logout behavior + the whoami label).
	Kind string `json:"kind"`
	// Name is the session name or PAT name (display only).
	Name string `json:"name,omitempty"`
	// Login is the user's login (display only — the me endpoint remains
	// the source of truth for identity).
	Login string `json:"login,omitempty"`
	// ExpiresAt is the session expiry (unix ms; 0 for PATs, which live
	// until revoked).
	ExpiresAt int64 `json:"expires_at,omitempty"`
	// CreatedAt is when this client stored the credential (unix ms).
	CreatedAt int64 `json:"created_at"`
}

// Expires reports the session expiry as a time (zero for PATs).
func (sc *StoredCredential) Expires() time.Time {
	if sc == nil || sc.ExpiresAt == 0 {
		return time.Time{}
	}
	return time.UnixMilli(sc.ExpiresAt)
}

// storedCredentialPath resolves the store: TESTORAMA_CLI_STATE wins
// (tests), then the XDG config dir's testorama/ subtree next to the
// TUI's tui.json.
func storedCredentialPath() string {
	if p := os.Getenv("TESTORAMA_CLI_STATE"); p != "" {
		return p
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "testorama", "cli.json")
}

// StoredCredentialPath exposes the store location for display (login
// names the file it wrote; tests pin it via TESTORAMA_CLI_STATE).
func StoredCredentialPath() string { return storedCredentialPath() }

// LoadStoredCredential reads the store. nil means "not logged in"
// (missing file, empty token, or corrupt file); a corrupt file also
// returns a one-line warning — silently ignoring a file the user
// believes in is the worst outcome, so the note names the path. Every
// seam that consults the store OWES the user that note on stderr
// (WarnStoredLogin); a skipped note reads as "logged out".
func LoadStoredCredential() (*StoredCredential, string) {
	p := storedCredentialPath()
	if p == "" {
		return nil, ""
	}
	data, err := os.ReadFile(p) //nolint:gosec // G304: the CLI's own login store: TESTORAMA_CLI_STATE, else the user config dir's testorama/cli.json, written 0600 inside a 0700 directory by SaveStoredCredential (fix-lint-gosec, R-LG-4)
	if err != nil {
		return nil, "" // absent/unreadable = not logged in; no noise
	}
	var sc StoredCredential
	if err := json.Unmarshal(data, &sc); err != nil || sc.Token == "" || sc.APIURL == "" {
		return nil, fmt.Sprintf("corrupt login state ignored at %s (unreadable or incomplete) — run `testo login` again", p)
	}
	return &sc, ""
}

// SaveStoredCredential writes the store: parent dirs, then the file
// 0600 — a bearer token on disk is a credential, not a convenience
// setting like the TUI state. os.WriteFile alone is not enough: it
// keeps an EXISTING file's mode, so a re-login over a loosened store
// (a chmod, a copy through a world-readable medium) would persist the
// token world-readable — the explicit Chmod tightens it back.
func SaveStoredCredential(sc *StoredCredential) error {
	p := storedCredentialPath()
	if p == "" {
		return fmt.Errorf("cannot resolve the config directory for the stored credential")
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return fmt.Errorf("store login: %w", err)
	}
	data, err := json.MarshalIndent(sc, "", "  ")
	if err != nil {
		return fmt.Errorf("store login: %w", err)
	}
	if err := os.WriteFile(p, append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("store login: %w", err)
	}
	if err := os.Chmod(p, 0o600); err != nil {
		return fmt.Errorf("store login: tighten mode: %w", err)
	}
	return nil
}

// ClearStoredCredential removes the store (logout). A missing file is
// success — logout is idempotent.
func ClearStoredCredential() error {
	p := storedCredentialPath()
	if p == "" {
		return nil
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("clear stored login: %w", err)
	}
	return nil
}

// WarnStoredLogin prints a stored-credential note to stderr when
// non-empty — the shared "testorama: …" line every seam owes the user
// exactly once per invocation (the corrupt-state note, the
// wrong-server skip note). stderr, never stdout: stdout belongs to
// data and, in `testo mcp`, to JSON-RPC. Seams that consult both the
// URL and the key layer dedupe: with a corrupt store both return the
// SAME note, so the second print is skipped by string comparison at
// the call site.
func WarnStoredLogin(note string) {
	if note != "" {
		fmt.Fprintf(os.Stderr, "testorama: %s\n", note)
	}
}

// StoredAPIURL fills an unset URL from the store (flag > env > [cli] >
// stored): explicit wins untouched; the stored URL only answers when
// nothing else named a server.
func StoredAPIURL(explicit string) (string, string) {
	if explicit != "" {
		return explicit, ""
	}
	sc, warn := LoadStoredCredential()
	if sc != nil && sc.APIURL != "" {
		return sc.APIURL, warn
	}
	return "", warn
}

// StoredAPIKey fills an unset API key from the store — but ONLY for the
// token's own server. explicit (flag or env) always wins; a stored
// token for a different origin is skipped with an honest note telling
// the user how to get a credential for the server they are targeting.
func StoredAPIKey(apiURL, explicit string) (string, string) {
	if explicit != "" {
		return explicit, ""
	}
	sc, warn := LoadStoredCredential()
	if sc == nil {
		return "", warn
	}
	if sameOrigin(apiURL, sc.APIURL) {
		return sc.Token, ""
	}
	return "", fmt.Sprintf(
		"stored login for %s skipped — %s is a different server; pass --api-key or run `testo login --api-url %s`",
		sc.APIURL, apiURL, apiURL)
}

// sameOrigin compares two base URLs tolerantly: a trailing slash (or
// the lack of one) is the same server, everything else is not.
func sameOrigin(a, b string) bool {
	return strings.TrimRight(a, "/") == strings.TrimRight(b, "/")
}
