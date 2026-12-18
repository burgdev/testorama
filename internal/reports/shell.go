package reports

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// shellOptions mirrors the inline window.allureReportOptions shape the
// vendored release's CLI writes — the reportOptions literal of
// @allurereport/plugin-awesome@<VendoredVersion>'s dist/generators.js
// (generateStaticFiles): the field order IS the CLI's key order — while
// carrying every string through the CLI's own stringifyForInlineScript
// (the script-context barrier; see stringifyForInlineScript).
//
// The keys the CLI passes as undefined when a report has them not (git,
// runSummaryByEnv, stepTreeExpansion, defaultSortBy, overviewHref) are
// omitempty: an absent value is omitted exactly as the CLI's JSON.stringify
// drops an undefined property. Testorama writes runSummaryByEnv (one
// environment, "default", the same window as runSummary — what the CLI
// writes for a single-environment report) and leaves the other four absent,
// as the CLI does for a local report without git metadata, without the
// step-tree and sort options and without an overview plugin.
type shellOptions struct {
	ID                string                     `json:"id"`
	ReportName        string                     `json:"reportName"`
	Logo              string                     `json:"logo"`
	Theme             string                     `json:"theme"`
	ReportLanguage    string                     `json:"reportLanguage"`
	CreatedAt         int64                      `json:"createdAt"`
	ReportUUID        string                     `json:"reportUuid"`
	GroupBy           []string                   `json:"groupBy"`
	CacheKey          string                     `json:"cacheKey"`
	CI                shellCI                    `json:"ci"`
	Git               omitJSON                   `json:"git,omitempty"`
	Executor          any                        `json:"executor"`
	RunSummary        shellRunSummary            `json:"runSummary"`
	RunSummaryByEnv   map[string]shellRunSummary `json:"runSummaryByEnv,omitempty"`
	Layout            string                     `json:"layout"`
	AllureVersion     string                     `json:"allureVersion"`
	Sections          []string                   `json:"sections"`
	DefaultSection    string                     `json:"defaultSection"`
	StepTreeExpansion omitJSON                   `json:"stepTreeExpansion,omitempty"`
	DefaultSortBy     omitJSON                   `json:"defaultSortBy,omitempty"`
	OverviewHref      omitJSON                   `json:"overviewHref,omitempty"`
}

type shellExecutor struct {
	Name       string `json:"name"`
	BuildOrder int64  `json:"buildOrder"`
	BuildName  string `json:"buildName"`
	BuildURL   string `json:"buildUrl"`
	ReportName string `json:"reportName"`
}

type shellCI struct {
	Type            string `json:"type"`
	Detected        bool   `json:"detected"`
	RepoName        string `json:"repoName"`
	JobUID          string `json:"jobUid"`
	JobURL          string `json:"jobUrl"`
	JobName         string `json:"jobName"`
	JobRunUID       string `json:"jobRunUid"`
	JobRunURL       string `json:"jobRunUrl"`
	JobRunName      string `json:"jobRunName"`
	JobRunBranch    string `json:"jobRunBranch"`
	PullRequestURL  string `json:"pullRequestUrl"`
	PullRequestName string `json:"pullRequestName"`
}

type shellRunSummary struct {
	Start    int64 `json:"start"`
	Stop     int64 `json:"stop"`
	Duration int64 `json:"duration"`
}

// omitJSON is an optional raw JSON member of the options object: empty —
// omitted by the tag, as the CLI omits an undefined value — or the bytes of
// one JSON value (json.Marshal validates and compacts them).
type omitJSON []byte

func (o omitJSON) MarshalJSON() ([]byte, error) {
	if len(o) == 0 {
		return []byte("null"), nil
	}
	return o, nil
}

// ShellOptions carries the per-testRun values injected into the synthesized
// shell's window.allureReportOptions (the same keys the Allure 3 CLI writes
// at report-generation time; branding slots per spec 06: reportName/logo/
// theme applied here, at serve time).
type ShellOptions struct {
	ReportName  string
	CacheKey    string // snapshot ETag — the shell's bustCache param
	CreatedAt   int64
	ReportUUID  string // testRun id
	Start       int64
	Stop        int64
	Duration    int64
	ExecutorURL string // testRun property build.url, when present
	Executor    string // executor.name / build.name
	BuildOrder  int64  // build.order (0 = absent)

	// Nonce is the per-request CSP nonce for the shell's inline boot
	// scripts (options, base-URL, the window.open guard, data-ready flag). The
	// caller mints one per response and echoes it in the CSP header
	// (script-src 'self' 'nonce-…'): 'self' alone blocked the inline boot
	// in real browsers (review F2), and 'unsafe-inline' would re-open the
	// XSS surface the nonce exists to close. Empty emits no nonce attrs
	// (for callers serving without a CSP header).
	Nonce string
}

// THE SHELL MIRRORS THE RELEASE'S OWN SHELL (openspec update-vendored-allure-report,
// design §4). ShellHTML renders the shell the vendored release's CLI writes — the
// template of @allurereport/plugin-awesome@<VendoredVersion>'s dist/generators.js
// (generateStaticFiles) over @allurereport/core-api@<VendoredVersion>'s static.js
// fragments — with exactly six recorded deviations and no others:
//
//	D1  no analytics tags (the CLI's gtag loader and its config script are omitted);
//	D2  the brand.css stylesheet link in the head (our palette and type stack);
//	D3  the per-request CSP nonce attribute on every inline script;
//	D4  the window.allure shim omitted (no viewer bundle reads it — zero
//	    references in the 3.16.0 and the 3.34.1 bundles alike);
//	D5  a reduced-motion guard on the loader's spinner (reducedMotionGuard — the
//	    release's styles carry none; hard rule 8 binds the shell we serve);
//	D6  the start-up guard fix-awesome-trace-popup landed in the boot slot before
//	    the bundle (openGuardScript), its body fix-popup-guard-hardening's — the
//	    host after normalization, the string value once, document.open by
//	    argument count — ours and never the release's: read as found by the
//	    mirror and stripped whole.
//
// Everything else — the document's doctype, indentation and whitespace, the
// loader's markup and styles, the favicon, the base-URL script's text, the
// options object's keys and their order, the data-ready line — is the
// release's, copied at the re-vendor and pinned byte for byte against the
// CLI's own index.html by TestShellMirrorsReference (a fragment changed and
// not re-copied reds there, never in a browser).
//
// Script-context safety (run-5 MED, script breakout): the inline
// window.allureReportOptions boot script carries UPLOADER-CONTROLLED values
// (executor.name / build.name / build.url ride testrun properties, and the
// offline export writes this same shape without a CSP nonce). The options
// object therefore goes through stringifyForInlineScript — the CLI's own
// escaping, which turns every <, > and & into \u003C, \u003E and \u0026 — so no
// interpolated value can ever close the <script> element. The nonce CSP
// covers the online mount; the offline export has no CSP, so the encoding
// itself must be the barrier.
func ShellHTML(o ShellOptions) []byte {
	// The executor object: the "{}" branch when the run names none, else
	// our executor shape — a VALUE, so the whole options object goes
	// through stringifyForInlineScript once (a pre-marshaled fragment
	// would carry Go's own escapes inside the release's).
	var executor any = struct{}{}
	if o.Executor != "" || o.ExecutorURL != "" {
		executor = shellExecutor{
			Name: o.Executor, BuildOrder: o.BuildOrder, BuildName: o.Executor,
			BuildURL: o.ExecutorURL, ReportName: o.Executor,
		}
	}
	window := shellRunSummary{Start: o.Start, Stop: o.Stop, Duration: o.Duration}
	opts := stringifyForInlineScript(shellOptions{
		ID:              "awesome",
		ReportName:      o.ReportName,
		Logo:            "",
		Theme:           "auto",
		ReportLanguage:  "en",
		CreatedAt:       o.CreatedAt,
		ReportUUID:      o.ReportUUID,
		GroupBy:         []string{}, // the CLI's `groupBy?.length ? groupBy : []`
		CacheKey:        o.CacheKey,
		CI:              shellCI{},
		Executor:        executor,
		RunSummary:      window,
		RunSummaryByEnv: map[string]shellRunSummary{"default": window},
		Layout:          "base",
		AllureVersion:   VendoredVersion,
		Sections:        []string{"charts", "timeline"},
		DefaultSection:  "",
	})

	// The template's headTags / bodyTags: the CLI walks the manifest in key
	// order — a ".woff" key is a font preload, "main.css" a stylesheet link
	// (optional at 3.34.1: the build carries none, its CSS injected at run
	// time — ShellAssets), "main.js" the bundle's script tag (required).
	// The 3.34.1 manifest carries no font file either (its faces are data
	// URIs inside the bundle); a build that brings files back is linked as
	// the CLI links them (design §3: the packaging is the release's).
	entries, err := readManifest()
	if err != nil {
		// Unreachable with the vendored tree embedded; keep the shell valid.
		entries = []manifestEntry{{Key: "main.js", File: "app.js"}}
	}
	headTags, bodyTags, err := manifestTags(entries)
	if err != nil {
		// Unreachable with the vendored tree embedded; keep the shell valid.
		headTags, bodyTags = nil, []string{scriptTag("app.js")}
	}

	nonce := ""
	if o.Nonce != "" {
		nonce = ` nonce="` + o.Nonce + `"`
	}

	var b strings.Builder
	// <head>: the template line by line.
	b.WriteString("<!DOCTYPE html>\n<html dir=\"ltr\" lang=\"en\">\n<head>\n")
	b.WriteString("    <meta charset=\"utf-8\">\n")
	// The title is the template's {{ reportName }} — Handlebars escapes it.
	b.WriteString("    <title> " + handlebarsEscape(o.ReportName) + " </title>\n")
	b.WriteString("    " + faviconLinkTag(appLoaderFaviconDataUri) + "\n")
	b.WriteString("    " + appLoaderStylesHead + reducedMotionGuard + appLoaderStylesTail + "\n")
	// {{{ headTags }}}: the template's four spaces indent the FIRST tag only
	// (the CLI joins the tags with single newlines), and an empty set is a
	// line of four spaces. D2: the brand stylesheet rides the set, in the
	// release's own link form, where the CLI writes its stylesheet links.
	b.WriteString("    " + strings.Join(append(headTags, stylesLinkTag("brand.css")), "\n") + "\n")
	b.WriteString("    <script" + nonce + ">\n      window.allureReportOptions = " + string(opts) + "\n    </script>\n")
	b.WriteString("</head>\n<body>\n")
	b.WriteString("    " + appLoaderMarkup + "\n")
	b.WriteString("    <div id=\"app\"></div>\n")
	b.WriteString("    " + baseURLScript(nonce) + "\n")
	// D6: the landed start-up guard, in the shim's slot (D4: the shim itself
	// is not written) — after the base-URL pinner, before the bundle.
	b.WriteString(openGuardScript(nonce))
	b.WriteString("    " + strings.Join(bodyTags, "\n") + "\n") // {{{ bodyTags }}}, the same join
	// D1: the analytics block (the template's {{#if analyticsEnable}}) is not written.
	b.WriteString("    \n      <script async" + nonce + ">\n        window.allureReportDataReady = true;\n      </script>\n    \n")
	b.WriteString("</body>\n</html>\n")
	return []byte(b.String())
}

// stringifyForInlineScript is core-api@3.34.1's stringifyForInlineScript: the
// JSON text of v with every <, > and & (and both line separators) written as
// \u escapes, so the text cannot end a script element or a JS line. The
// release's exact form (upper-case hex) is kept: the same options produce the
// CLI's bytes.
func stringifyForInlineScript(v any) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil { // unreachable: the options carry only JSON-safe types
		return []byte("{}")
	}
	b := bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
	r := strings.NewReplacer(
		"<", `\u003C`, ">", `\u003E`, "&", `\u0026`,
		"\u2028", `\u2028`, "\u2029", `\u2029`,
	)
	return []byte(r.Replace(string(b)))
}

// handlebarsEscape is Handlebars' escapeExpression, with which the template
// renders {{ reportName }}: the seven characters of its badChars map.
func handlebarsEscape(s string) string {
	return strings.NewReplacer(
		"&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;",
		"'", "&#x27;", "`", "&#x60;", "=", "&#x3D;",
	).Replace(s)
}

// The tag builders are core-api@3.34.1 static.js's own, verbatim.
func scriptTag(src string) string {
	// createScriptTag(src) with no options: async and defer expand to empty
	// strings, so three spaces separate the tag name from src.
	return `<script   src="` + src + `"></script>`
}

func stylesLinkTag(src string) string {
	return `<link rel="stylesheet" type="text/css" href="` + src + `">`
}

func fontLinkTag(src string) string {
	return `<link rel="preload" href="` + src + `" as="font" type="font/woff" crossorigin /> `
}

func faviconLinkTag(src string) string {
	return `<link rel="icon" href="` + src + `">`
}

// manifestTags turns the manifest's entries into the head tags (font
// preloads and the stylesheet link) and the body tags (the bundle's script
// tag) the shell template's {{{ headTags }}} and {{{ bodyTags }}} stand for,
// walking the manifest in order as the CLI's generateStaticFiles does.
func manifestTags(entries []manifestEntry) (headTags, bodyTags []string, err error) {
	for _, e := range entries {
		switch {
		case strings.Contains(e.Key, ".woff"):
			headTags = append(headTags, fontLinkTag(e.File))
		case e.Key == "main.css":
			headTags = append(headTags, stylesLinkTag(e.File))
		case e.Key == "main.js":
			bodyTags = append(bodyTags, scriptTag(e.File))
		}
	}
	if len(bodyTags) == 0 {
		return nil, nil, fmt.Errorf("reports: vendored manifest lacks main.js")
	}
	return headTags, bodyTags, nil
}

// baseURLScript pins relative fetches to the shell's directory so the viewer
// works mounted under /testruns/{testRunId}/ (core-api@3.34.1's
// createBaseUrlScript, verbatim — leading newline and two-space tail included;
// plus the nonce attribute, D3).
func baseURLScript(nonce string) string {
	return "\n    <script" + nonce + ">\n" +
		`      const url = new URL(window.location.href);
      url.search = "";
      url.hash = "";
      const baseEl = document.createElement("base");
      
      baseEl.href = url.toString();
      
      window.document.head.appendChild(baseEl);
    </script>
  `
}

// openGuardScript is the shell's own open guard, on window.open and on
// document.open (openspec fix-awesome-trace-popup, design §2 and §5;
// hardened by fix-popup-guard-hardening, design §2 to §4), in the boot slot
// after the base-href pinner and BEFORE the bundle's <script src>.
//
// THE LAW: the embedded report SHALL NOT, by an action of its own, hand
// an attachment's bytes to a page outside the instance's origin — the
// Playwright trace opener's handoff never starts. The vendored viewer's
// trace action (any attachment typed application/vnd.allure.playwright-trace)
// calls window.open("", "_blank"), writes a loader into the blank window,
// navigates it to trace.playwright.dev and, 1750 ms later, posts the
// attachment's blob to it. The mount's Content-Security-Policy governs
// fetches, frames and scripts — never a popup navigation or a postMessage —
// so the cure is this script and not a directive; the header stays as it is.
//
// THE RULE, exactly two classes of destination, each read from what the
// call names: an EMPTY destination (absent — undefined or null — or an
// empty string VALUE: "", a boxed empty string, an empty array, an empty
// toString's result; or an about: URL: about:blank, about:blank?…,
// about:srcdoc, each a blank document the opener can write into) and the
// host trace.playwright.dev AFTER NORMALIZATION — the URL parser's
// hostname lower-cased, then stripped of its trailing dots and
// percent-encoded dots — parsed against the document's URL (whatever the
// scheme, the port or the credentials in front of it; a subdomain, a
// look-alike and the host in a path or a fragment are not it; a
// destination that does not parse is refused). The lower-case first: a
// special scheme's host is folded by the parser, an opaque host's is not.
// Both dot shapes: the parser decodes a percent-encoded dot under every
// scheme that reaches a host and keeps it under an opaque one, so the rule
// does not depend on the scheme. Each returns null, and the viewer shows
// its own popup-blocked dialog. Every other open — a hash, a blob:, a
// prior report's URL on another origin — is the browser's own; every
// <a target="_blank"> is untouched, for the guard wraps window.open and
// document.open alone.
//
// THE STRING VALUE, ONCE: the destination is converted to a string
// outside the try that guards the parse, and the empty test reads the
// value — so a conversion that throws throws to the caller as the
// browser's own open does, and nothing opens either way.
//
// document.open, BY ARGUMENT COUNT: with three or more arguments it is the
// window-open form (a URL, a window name, the window features) and the
// same rule reads it; with fewer — the classic form, which opens the
// document for writing — the call is the browser's own, never read (the
// shipped viewer never calls it: zero document.open sites in the vendored
// tree). The wrap is an own property of the document that boots the
// viewer (in Chromium document.open lives on Document.prototype), the
// native kept in the closure; it survives the classic form, which keeps
// the same document object, and rides every document that boots the shell
// — a same-origin window the mount opens to the mount's own document —
// because the guard boots there, never because of a shared renderer. A
// same-origin window opened to any other document carries neither wrap:
// the queued class, a realm beyond a document that boots the shell.
//
// THE ORDER IS THE DOCUMENT'S (design §5): the bundle's open sites read
// window.open at the call, so a guard placed after the bundle would refuse
// them too on 3.16.0 — but a build that captured the reference at load would
// hold the native open and pass a late guard by. Written here, the guard is
// in place before any of the viewer's code runs, on every document that
// boots the viewer: ShellHTML renders both the served mount and the offline
// export's index.html (a static folder carries no response header — which is
// why a header could never be the cure), and the pins read the order in both.
func openGuardScript(nonce string) string {
	return "  <script" + nonce + ">\n" + openGuardBody + "  </script>\n"
}

const openGuardBody = `    (() => {
      const nativeOpen = window.open;
      const nativeDocumentOpen = document.open;
      const refused = (url) => {
        if (url === undefined || url === null) return true;
        const target = String(url);
        if (target === "") return true;
        let parsed;
        try {
          parsed = new URL(target, window.location.href);
        } catch {
          return true;
        }
        const host = parsed.hostname.toLowerCase().replace(/(?:\.|%2e)+$/, "");
        return parsed.protocol === "about:" || host === "trace.playwright.dev";
      };
      window.open = (...args) => (refused(args[0]) ? null : nativeOpen.apply(window, args));
      document.open = (...args) => (args.length >= 3 && refused(args[0]) ? null : nativeDocumentOpen.apply(document, args));
    })();
`

// appLoaderFaviconDataUri is core-api@3.34.1 static.js's appLoaderFaviconDataUri, verbatim.
const appLoaderFaviconDataUri = "data:image/svg+xml,%3Csvg width='32' height='32' fill='none' xmlns='http://www.w3.org/2000/svg'%3E%3Cpath fill-rule='evenodd' clip-rule='evenodd' d='M22.232 4.662a3.6 3.6 0 0 1 5.09.035c2.855 2.894 4.662 6.885 4.662 11.295a3.6 3.6 0 0 1-7.2 0c0-2.406-.981-4.61-2.587-6.24a3.6 3.6 0 0 1 .035-5.09Z' fill='url(%23a)'/%3E%3Cpath fill-rule='evenodd' clip-rule='evenodd' d='M12.392 3.6a3.6 3.6 0 0 1 3.6-3.6c4.41 0 8.401 1.807 11.296 4.662a3.6 3.6 0 1 1-5.056 5.126C20.602 8.18 18.398 7.2 15.992 7.2a3.6 3.6 0 0 1-3.6-3.6Z' fill='url(%23b)'/%3E%3Cpath fill-rule='evenodd' clip-rule='evenodd' d='M0 15.992C0 7.157 7.157 0 15.992 0a3.6 3.6 0 0 1 0 7.2A8.789 8.789 0 0 0 7.2 15.992c0 2.406.981 4.61 2.588 6.24a3.6 3.6 0 0 1-5.126 5.056C1.807 24.393 0 20.402 0 15.992Z' fill='url(%23c)'/%3E%3Cpath fill-rule='evenodd' clip-rule='evenodd' d='M4.661 22.232a3.6 3.6 0 0 1 5.091-.035c1.63 1.606 3.834 2.587 6.24 2.587a3.6 3.6 0 0 1 0 7.2c-4.41 0-8.401-1.807-11.295-4.661a3.6 3.6 0 0 1-.036-5.091Z' fill='url(%23d)'/%3E%3Cpath fill-rule='evenodd' clip-rule='evenodd' d='M28.384 12.392a3.6 3.6 0 0 1 3.6 3.6c0 8.835-7.157 15.992-15.992 15.992a3.6 3.6 0 0 1 0-7.2 8.789 8.789 0 0 0 8.792-8.792 3.6 3.6 0 0 1 3.6-3.6Z' fill='url(%23e)'/%3E%3Cpath fill-rule='evenodd' clip-rule='evenodd' d='M28.385 12.392a3.6 3.6 0 0 1 3.6 3.6v12.392a3.6 3.6 0 0 1-7.2 0V15.992a3.6 3.6 0 0 1 3.6-3.6Z' fill='url(%23f)'/%3E%3Cg clip-path='url(%23g)'%3E%3Cpath fill-rule='evenodd' clip-rule='evenodd' d='M22.232 4.662a3.6 3.6 0 0 1 5.091.035c2.855 2.894 4.662 6.885 4.662 11.295a3.6 3.6 0 0 1-7.2 0c0-2.406-.982-4.61-2.588-6.24a3.6 3.6 0 0 1 .035-5.09Z' fill='url(%23h)'/%3E%3C/g%3E%3Cdefs%3E%3ClinearGradient id='a' x1='26.4' y1='9.6' x2='28.8' y2='15' gradientUnits='userSpaceOnUse'%3E%3Cstop stop-color='%237E22CE'/%3E%3Cstop offset='1' stop-color='%238B5CF6'/%3E%3C/linearGradient%3E%3ClinearGradient id='b' x1='26.8' y1='9.4' x2='17.8' y2='3.6' gradientUnits='userSpaceOnUse'%3E%3Cstop stop-color='%23EF4444'/%3E%3Cstop offset='1' stop-color='%23DC2626'/%3E%3C/linearGradient%3E%3ClinearGradient id='c' x1='3.6' y1='14' x2='5.4' y2='24.8' gradientUnits='userSpaceOnUse'%3E%3Cstop stop-color='%2322C55E'/%3E%3Cstop offset='1' stop-color='%2315803D'/%3E%3C/linearGradient%3E%3ClinearGradient id='d' x1='4.8' y1='22.2' x2='14.4' y2='29.2' gradientUnits='userSpaceOnUse'%3E%3Cstop stop-color='%2394A3B8'/%3E%3Cstop offset='.958' stop-color='%2364748B'/%3E%3Cstop offset='1' stop-color='%2364748B'/%3E%3C/linearGradient%3E%3ClinearGradient id='e' x1='28.4' y1='22.173' x2='22.188' y2='28.384' gradientUnits='userSpaceOnUse'%3E%3Cstop stop-color='%23D97706'/%3E%3Cstop offset='1' stop-color='%23FBBF24'/%3E%3C/linearGradient%3E%3ClinearGradient id='f' x1='29.2' y1='54.4' x2='30.626' y2='54.256' gradientUnits='userSpaceOnUse'%3E%3Cstop stop-color='%23FBBF24'/%3E%3Cstop offset='1' stop-color='%23FBBF24'/%3E%3C/linearGradient%3E%3ClinearGradient id='h' x1='26.4' y1='9.6' x2='28.8' y2='15' gradientUnits='userSpaceOnUse'%3E%3Cstop stop-color='%237E22CE'/%3E%3Cstop offset='1' stop-color='%238B5CF6'/%3E%3C/linearGradient%3E%3CclipPath id='g'%3E%3Cpath fill='%23fff' transform='translate(24.8 12)' d='M0 0h7.2v8H0z'/%3E%3C/clipPath%3E%3C/defs%3E%3C/svg%3E"

// appLoaderLogoSvg is core-api@3.34.1 static.js's appLoaderLogoSvg, verbatim (the loader's logo, inline).
const appLoaderLogoSvg = `<svg class="allure-app-loader__logo" viewBox="0 0 32 32" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true"><path fill-rule="evenodd" clip-rule="evenodd" d="M22.232 4.662a3.6 3.6 0 0 1 5.09.035c2.855 2.894 4.662 6.885 4.662 11.295a3.6 3.6 0 0 1-7.2 0c0-2.406-.981-4.61-2.587-6.24a3.6 3.6 0 0 1 .035-5.09Z" fill="url(#allure-loader-a)"/><path fill-rule="evenodd" clip-rule="evenodd" d="M12.392 3.6a3.6 3.6 0 0 1 3.6-3.6c4.41 0 8.401 1.807 11.296 4.662a3.6 3.6 0 1 1-5.056 5.126C20.602 8.18 18.398 7.2 15.992 7.2a3.6 3.6 0 0 1-3.6-3.6Z" fill="url(#allure-loader-b)"/><path fill-rule="evenodd" clip-rule="evenodd" d="M0 15.992C0 7.157 7.157 0 15.992 0a3.6 3.6 0 0 1 0 7.2A8.789 8.789 0 0 0 7.2 15.992c0 2.406.981 4.61 2.588 6.24a3.6 3.6 0 0 1-5.126 5.056C1.807 24.393 0 20.402 0 15.992Z" fill="url(#allure-loader-c)"/><path fill-rule="evenodd" clip-rule="evenodd" d="M4.661 22.232a3.6 3.6 0 0 1 5.091-.035c1.63 1.606 3.834 2.587 6.24 2.587a3.6 3.6 0 0 1 0 7.2c-4.41 0-8.401-1.807-11.295-4.661a3.6 3.6 0 0 1-.036-5.091Z" fill="url(#allure-loader-d)"/><path fill-rule="evenodd" clip-rule="evenodd" d="M28.384 12.392a3.6 3.6 0 0 1 3.6 3.6c0 8.835-7.157 15.992-15.992 15.992a3.6 3.6 0 0 1 0-7.2 8.789 8.789 0 0 0 8.792-8.792 3.6 3.6 0 0 1 3.6-3.6Z" fill="url(#allure-loader-e)"/><path fill-rule="evenodd" clip-rule="evenodd" d="M28.385 12.392a3.6 3.6 0 0 1 3.6 3.6v12.392a3.6 3.6 0 0 1-7.2 0V15.992a3.6 3.6 0 0 1 3.6-3.6Z" fill="url(#allure-loader-f)"/><g clip-path="url(#allure-loader-g)"><path fill-rule="evenodd" clip-rule="evenodd" d="M22.232 4.662a3.6 3.6 0 0 1 5.091.035c2.855 2.894 4.662 6.885 4.662 11.295a3.6 3.6 0 0 1-7.2 0c0-2.406-.982-4.61-2.588-6.24a3.6 3.6 0 0 1 .035-5.09Z" fill="url(#allure-loader-h)"/></g><defs><linearGradient id="allure-loader-a" x1="26.4" y1="9.6" x2="28.8" y2="15" gradientUnits="userSpaceOnUse"><stop stop-color="#7E22CE"/><stop offset="1" stop-color="#8B5CF6"/></linearGradient><linearGradient id="allure-loader-b" x1="26.8" y1="9.4" x2="17.8" y2="3.6" gradientUnits="userSpaceOnUse"><stop stop-color="#EF4444"/><stop offset="1" stop-color="#DC2626"/></linearGradient><linearGradient id="allure-loader-c" x1="3.6" y1="14" x2="5.4" y2="24.8" gradientUnits="userSpaceOnUse"><stop stop-color="#22C55E"/><stop offset="1" stop-color="#15803D"/></linearGradient><linearGradient id="allure-loader-d" x1="4.8" y1="22.2" x2="14.4" y2="29.2" gradientUnits="userSpaceOnUse"><stop stop-color="#94A3B8"/><stop offset=".958" stop-color="#64748B"/><stop offset="1" stop-color="#64748B"/></linearGradient><linearGradient id="allure-loader-e" x1="28.4" y1="22.173" x2="22.188" y2="28.384" gradientUnits="userSpaceOnUse"><stop stop-color="#D97706"/><stop offset="1" stop-color="#FBBF24"/></linearGradient><linearGradient id="allure-loader-f" x1="29.2" y1="54.4" x2="30.626" y2="54.256" gradientUnits="userSpaceOnUse"><stop stop-color="#FBBF24"/><stop offset="1" stop-color="#FBBF24"/></linearGradient><linearGradient id="allure-loader-h" x1="26.4" y1="9.6" x2="28.8" y2="15" gradientUnits="userSpaceOnUse"><stop stop-color="#7E22CE"/><stop offset="1" stop-color="#8B5CF6"/></linearGradient><clipPath id="allure-loader-g"><path fill="#fff" transform="translate(24.8 12)" d="M0 0h7.2v8H0z"/></clipPath></defs></svg>`

// appLoaderStylesHead is core-api@3.34.1 static.js's appLoaderStyles from its leading newline to the
// keyframes block's closing brace — verbatim; the release's own text, copied at the re-vendor.
const appLoaderStylesHead = `
  <style>
    .allure-app-loader {
      position: fixed;
      inset: 0;
      z-index: 2147483647;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      gap: 24px;
      background: #f7f8fb;
      color: #22252a;
      font: 14px/20px Arial, Helvetica, sans-serif;
    }

    .allure-app-loader__spinner {
      width: 24px;
      height: 24px;
      border: 2px solid rgba(34, 37, 42, 0.16);
      border-bottom-color: #3d7eff;
      border-radius: 50%;
      animation: allure-app-loader-spin 0.7s linear infinite;
    }

    .allure-app-loader__logo {
      width: 40px;
      height: 40px;
    }

    @media (prefers-color-scheme: dark) {
      .allure-app-loader {
        background: #1c1c1e;
        color: #e5e5e7;
      }

      .allure-app-loader__spinner {
        border-color: rgba(229, 229, 231, 0.2);
        border-bottom-color: #8ab4ff;
      }
    }

    @keyframes allure-app-loader-spin {
      to {
        transform: rotate(360deg);
      }
    }
`

// reducedMotionGuard is D5, ours: the release's loader styles carry no reduced-motion rule, and
// hard rule 8 binds the shell we serve — the spinner rests under prefers-reduced-motion: reduce.
// Three lines, inside the style element, before its closing tag; the vendored bytes are untouched.
const reducedMotionGuard = `    @media (prefers-reduced-motion: reduce) {
      .allure-app-loader__spinner { animation: none; }
    }
`

// appLoaderStylesTail closes the release's style element (its own last line).
const appLoaderStylesTail = `  </style>
`

// appLoaderMarkup is core-api@3.34.1 static.js's createAppLoaderMarkup(), verbatim (the leading
// newline and the two-space tail included — the template's indentation depends on them). The id
// allure-app-loader is LOAD-BEARING: the app lifts the loader with
// document.getElementById("allure-app-loader")?.remove() once its layout mounts (without it the
// overlay sits over a fully rendered report on every mount — review B1's root cause).
const appLoaderMarkup = `
    <div id="allure-app-loader" class="allure-app-loader" role="status" aria-label="Loading report" aria-live="polite">
      ` + appLoaderLogoSvg + `
      <div class="allure-app-loader__spinner" aria-hidden="true"></div>
    </div>
  `
