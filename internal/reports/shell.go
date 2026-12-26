package reports

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

// brandStylesheetURL is the shell's link to brand.css: the file's name with its
// content hash as the query (openspec
// fix-awesome-summary-donut-and-fail-icon, design R3). The file is served
// immutable for a year under its plain name, so only a new URL reaches a
// browser that holds an older one; the shell itself is no-cache. The mount and
// a static folder ignore the query.
var brandStylesheetURL = sync.OnceValue(func() string {
	css, _, _ := BrandFile("brand.css")
	sum := sha256.Sum256(css)
	return "brand.css?v=" + hex.EncodeToString(sum[:8])
})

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
	// scripts (options, base-URL, the window.open guard, the trace notice,
	// the attachment fetch guard, data-ready flag — six of them, D3). The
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
// fragments — with exactly eight recorded deviations and no others:
//
//	D1  no analytics tags (the CLI's gtag loader and its config script are omitted);
//	D2  the brand.css stylesheet link in the head (our palette and type stack),
//	    its URL carrying the file's content hash (brandStylesheetURL);
//	D3  the per-request CSP nonce attribute on every inline script;
//	D4  the window.allure shim omitted (no viewer bundle reads it — zero
//	    references in the 3.16.0 and the 3.34.1 bundles alike);
//	D5  a reduced-motion guard on the loader's spinner (reducedMotionGuard — the
//	    release's styles carry none; hard rule 8 binds the shell we serve);
//	D6  the start-up guard fix-awesome-trace-popup landed in the boot slot before
//	    the bundle (openGuardScript), its body fix-popup-guard-hardening's — the
//	    host after normalization, the string value once, document.open by
//	    argument count — ours and never the release's: read as found by the
//	    mirror and stripped whole;
//	D7  the trace notice beside the guard (openspec add-trace-blocked-notice,
//	    design §3): three parts of ours — a style element after the loader's
//	    in the head, a closed <dialog> and its script in the boot slot right
//	    after the guard's script and before the bundle's tags — Testorama's own
//	    answer to the viewer's popup-blocked dialog, shown when the vendored
//	    trace action is refused. The script carries the nonce (the fifth inline
//	    script) and names neither window.open nor the host, so the mirror's D6
//	    predicate still finds the guard alone; the three parts are ours and
//	    never the release's: read as found by the mirror and stripped whole;
//	D8  the attachment fetch guard after the notice's script (openspec
//	    fix-embedded-report-download-window, design §2): the shell's own
//	    window.fetch wrapper by which an error answer on the mount's attachment
//	    path never becomes a file — the vendored download reads no status and
//	    would save a 404's body as the attachment's file — written in the boot
//	    slot right after the trace notice's script and before the bundle's tags
//	    (the sixth inline script), and the notice's refused state it raises
//	    (design §3). The script names neither window.open nor the host nor the
//	    notice's marker, so the mirror's D6 and D7 predicates still find their
//	    scripts alone; ours and never the release's: read as found and stripped
//	    whole.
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
	b.WriteString("    " + appLoaderStylesHead + reducedMotionGuard + appLoaderStylesTail)
	// D7: the trace notice's style element, its own, right after the loader's
	// (the mirror strips it whole).
	b.WriteString(traceNoticeStyle)
	b.WriteString("\n")
	// {{{ headTags }}}: the template's four spaces indent the FIRST tag only
	// (the CLI joins the tags with single newlines), and an empty set is a
	// line of four spaces. D2: the brand stylesheet rides the set, in the
	// release's own link form, where the CLI writes its stylesheet links.
	b.WriteString("    " + strings.Join(append(headTags, stylesLinkTag(brandStylesheetURL())), "\n") + "\n")
	b.WriteString("    <script" + nonce + ">\n      window.allureReportOptions = " + string(opts) + "\n    </script>\n")
	b.WriteString("</head>\n<body>\n")
	b.WriteString("    " + appLoaderMarkup + "\n")
	b.WriteString("    <div id=\"app\"></div>\n")
	b.WriteString("    " + baseURLScript(nonce) + "\n")
	// D6: the landed start-up guard, in the shim's slot (D4: the shim itself
	// is not written) — after the base-URL pinner, before the bundle.
	b.WriteString(openGuardScript(nonce))
	// D7: the trace notice — its closed dialog, then its script (the script
	// runs at parse and finds the dialog above it) — in the boot slot right
	// after the guard's script and before the bundle's tags.
	b.WriteString(traceNoticeDialog)
	b.WriteString(traceNoticeScript(nonce))
	// D8: the attachment fetch guard, its own script after the notice's (the
	// notice's script hears its event; both exist before any of the viewer's
	// code runs) and before the bundle's tags.
	b.WriteString(attachmentFetchGuardScript(nonce))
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

// THE TRACE NOTICE (openspec add-trace-blocked-notice, design §3 to §6) — D7's
// three parts of ours, written by ShellHTML beside the guard and by nothing else:
// the style element after the loader's in the head, the closed <dialog> and its
// script in the boot slot right after the guard's script and before the bundle's
// tags. The vendored viewer's trace action, refused by the guard, shows a modal of
// its own whose advice ("Allow popups and retry") can never succeed under the
// guard; the notice replaces it: Testorama's own words (the trace stays on the
// instance), the way out (download the attachment, open it with Playwright's trace
// viewer locally) and the row's own download as its primary button. The vendored
// bytes are never touched: the script reads the viewer's own test ids and hides
// the vendored overlay while the notice shows; it closes the vendored modal through
// the viewer's own backdrop-tap handler when the notice closes.
//
// The bytes are the spec's candidate as measured (the design's three md5s); a
// change to them is the change's own to record. Three pins read them (design §8,
// the proposal's P19): the mirror strips each part REQUIRED PRESENT
// (TestShellMirrorsReference); every --tor-* declaration of the style is a
// declaration of web/src/styles/tokens.css, byte-identical (TestShellNoticeTokensSync);
// the <dialog> element's markup alone carries the wording law — it names the
// instance, the hosted viewer, the download and show-trace, and never the
// viewer's advice (TestShellTraceNoticeWording).
//
// TOKENS BY THE BRAND BINDING'S OWN LAW: the style reads the mount's --color-* and
// --font-* slots through var() (theme-following, both themes) and carries, scoped
// to the notice's root, the --tor-* tokens the binding does not — each a synced
// copy of its declaration in web/src/styles/tokens.css. The one value that is no
// token (the house dialog's mask, Naive UI's rgba(0, 0, 0, .4)) carries a
// notice-local name, never a --tor-* one.

// traceNoticeStyle is D7's first part: the notice's <style> element, its own,
// after the loader's. It defines nothing the viewer uses (its selectors are the
// notice's classes, its keyframes are named tor-trace-notice-*), so the idle mount
// is pixel-identical with it in the shell.
const traceNoticeStyle = `  <style>
    /* D7 — the trace notice (openspec add-trace-blocked-notice), ours, never the
       release's: read as found by the mirror and stripped whole. TOKEN-TRUE BY THE
       BRAND BINDING'S OWN LAW: the --color-* and --font-* slots are READ from the
       mount's binding (brand.css: theme-following, both themes); the --tor-* tokens
       the binding does not carry are a SYNCED COPY of web/src/styles/tokens.css,
       scoped to the notice's root (TestShellNoticeTokensSync pins every line). The
       mask is the house dialog's own (Naive UI 2.45.3's modal-mask: rgba(0, 0, 0,
       .4), both themes; App.vue overrides modalColor alone). */
    .tor-trace-notice {
      --tor-space-2: 8px;
      --tor-space-3: 12px;
      --tor-space-6: 24px;
      --tor-text-sm: 14px;
      --tor-text-base: 15px;
      --tor-lh-body: 1.45;
      --tor-radius-card: 10px;
      --tor-radius-control: 6px;
      --tor-motion-instant: 80ms;
      --tor-motion-fast: 120ms;
      --tor-motion-base: 200ms;
      --tor-ease-out: cubic-bezier(0.25, 1, 0.5, 1);
      --tor-ease-in: cubic-bezier(0.5, 0, 0.75, 0);
      --tor-shift: 4px;
      --tor-scale-pop: 0.98;
      --tor-focus-width: 1px;
      --tor-focus-offset: 2px;
      --tor-shadow-overlay: 0 12px 32px rgba(16, 32, 31, 0.18);
      --trace-notice-mask: rgba(0, 0, 0, 0.4);
      position: fixed;
      inset: 0;
      margin: auto;
      width: calc(100vw - 2 * var(--tor-space-6));
      max-width: 480px;
      height: fit-content;
      max-height: calc(100vh - 2 * var(--tor-space-6));
      overflow: auto;
      padding: 0;
      border: 1px solid var(--color-border-default);
      border-radius: var(--tor-radius-card);
      background: var(--color-bg-overlay);
      box-shadow: var(--tor-shadow-overlay);
      color: var(--color-text-primary);
      font-family: var(--font-family);
      font-size: var(--tor-text-base);
      line-height: var(--tor-lh-body);
      text-align: left;
    }
    html[data-theme='dark'] .tor-trace-notice {
      --tor-shadow-overlay: 0 16px 40px rgba(0, 0, 0, 0.6);
    }
    @media (prefers-reduced-motion: reduce) {
      .tor-trace-notice {
        --tor-motion-fast: var(--tor-motion-instant);
        --tor-motion-base: var(--tor-motion-instant);
        --tor-shift: 0px;
        --tor-scale-pop: 1;
      }
    }
    .tor-trace-notice:not([open]) {
      display: none;
    }
    .tor-trace-notice[open] {
      display: block;
      animation: tor-trace-notice-in var(--tor-motion-base) var(--tor-ease-out);
    }
    .tor-trace-notice[open]::backdrop {
      background: var(--trace-notice-mask);
      animation: tor-trace-notice-fade var(--tor-motion-base) var(--tor-ease-out);
    }
    .tor-trace-notice.is-closing[open],
    .tor-trace-notice.is-closing[open]::backdrop {
      animation: none;
      opacity: 0;
      transition: opacity var(--tor-motion-fast) var(--tor-ease-in);
    }
    @keyframes tor-trace-notice-in {
      from {
        opacity: 0;
        transform: scale(var(--tor-scale-pop)) translateY(var(--tor-shift));
      }
    }
    @keyframes tor-trace-notice-fade {
      from {
        opacity: 0;
      }
    }
    .tor-trace-notice-title {
      display: flex;
      align-items: center;
      box-sizing: border-box;
      min-height: 44px;
      margin: 0;
      padding: var(--tor-space-2) var(--tor-space-3);
      border-bottom: 1px solid var(--color-border-subtle);
      font-family: inherit;
      font-size: var(--tor-text-sm);
      font-weight: 600;
      line-height: var(--tor-lh-body);
      color: inherit;
    }
    .tor-trace-notice-body {
      padding: var(--tor-space-3);
    }
    /* THE NO-DOWNLOAD STATE (a missed trace attachment, its blob pruned): the title and
       the text of the missed copy, the command hidden; the standing copy otherwise */
    .tor-trace-notice:not(.is-missed) [data-notice-copy='missed-title'],
    .tor-trace-notice:not(.is-missed) [data-notice-copy='missed-text'],
    .tor-trace-notice.is-missed [data-notice-copy='title'],
    .tor-trace-notice.is-missed [data-notice-copy='text'],
    .tor-trace-notice.is-missed .tor-trace-notice-cmd {
      display: none;
    }
    /* THE REFUSED STATE (D7 extended by openspec fix-embedded-report-download-window,
       design §3): an error answer on the mount's attachment path — the storage's
       not-found envelope (the refused copy), or any other answer that is not ok
       (the failed copy, is-refused-failed): that copy's title and text, the
       standing, the missed and the other refused copy hidden, the command and
       the primary hidden; selectors over the standing declarations, no token */
    .tor-trace-notice:not(.is-refused) [data-notice-copy='refused-title'],
    .tor-trace-notice:not(.is-refused) [data-notice-copy='refused-text'],
    .tor-trace-notice:not(.is-refused) [data-notice-copy='failed-title'],
    .tor-trace-notice:not(.is-refused) [data-notice-copy='failed-text'],
    .tor-trace-notice.is-refused [data-notice-copy='title'],
    .tor-trace-notice.is-refused [data-notice-copy='text'],
    .tor-trace-notice.is-refused [data-notice-copy='missed-title'],
    .tor-trace-notice.is-refused [data-notice-copy='missed-text'],
    .tor-trace-notice.is-refused.is-refused-failed [data-notice-copy='refused-title'],
    .tor-trace-notice.is-refused.is-refused-failed [data-notice-copy='refused-text'],
    .tor-trace-notice.is-refused:not(.is-refused-failed) [data-notice-copy='failed-title'],
    .tor-trace-notice.is-refused:not(.is-refused-failed) [data-notice-copy='failed-text'],
    .tor-trace-notice.is-refused .tor-trace-notice-cmd {
      display: none;
    }
    .tor-trace-notice-text {
      margin: 0;
      font-family: inherit;
      font-size: inherit;
      color: inherit;
    }
    .tor-trace-notice-cmd {
      display: block;
      box-sizing: border-box;
      margin-top: var(--tor-space-3);
      padding: var(--tor-space-2) var(--tor-space-3);
      border: 1px solid var(--color-border-subtle);
      border-radius: var(--tor-radius-control);
      background: var(--color-bg-primary);
      font-family: var(--font-family-mono);
      font-size: var(--tor-text-sm);
      line-height: var(--tor-lh-body);
      color: var(--color-text-primary);
      white-space: pre-wrap;
      overflow-wrap: anywhere;
      user-select: all;
    }
    .tor-trace-notice-actions {
      display: flex;
      flex-wrap: wrap;
      justify-content: flex-end;
      gap: var(--tor-space-2);
      padding: 0 var(--tor-space-3) var(--tor-space-3);
    }
    .tor-trace-notice-btn {
      position: relative;
      display: inline-flex;
      align-items: center;
      justify-content: center;
      height: 28px;
      padding: 0 12px;
      border-radius: var(--tor-radius-control);
      font-family: inherit;
      font-size: var(--tor-text-sm);
      line-height: 1;
      cursor: pointer;
    }
    /* the hit floor (STYLEGUIDE, A11y floors): the inset of the house's own rule —
       24 by 24 on a fine pointer, 44 by 44 on a coarse one; the painted box is
       the same 28px control on both */
    .tor-trace-notice-btn::before {
      content: '';
      position: absolute;
      inset: calc(50% - 12px);
    }
    @media (pointer: coarse) {
      .tor-trace-notice-btn::before {
        inset: calc(50% - 22px);
      }
    }
    .tor-trace-notice-btn-download {
      border: 1px solid var(--color-intent-primary-bg);
      background: var(--color-intent-primary-bg);
      color: var(--color-intent-primary-on-bg);
      font-weight: 500;
    }
    .tor-trace-notice-btn-download:hover {
      border-color: var(--color-intent-primary-bg-hover);
      background: var(--color-intent-primary-bg-hover);
    }
    .tor-trace-notice-btn-close {
      border: 1px solid var(--color-border-default);
      background: var(--color-control-bg);
      color: var(--color-text-secondary);
      font-weight: 400;
    }
    .tor-trace-notice-btn-close:hover {
      background: var(--color-control-bg-hover);
      color: var(--color-text-primary);
    }
    .tor-trace-notice-btn[hidden] {
      display: none;
    }
    /* the focus ring (§5.1.7, the one treatment): 1px at a 2px offset, instant */
    .tor-trace-notice-btn:focus-visible {
      outline: var(--tor-focus-width) solid var(--color-focus-ring);
      outline-offset: var(--tor-focus-offset);
    }
    @media (forced-colors: active) {
      .tor-trace-notice-btn:focus-visible {
        outline: 2px solid Highlight;
        outline-offset: 2px;
      }
    }
  </style>
`

// traceNoticeDialog is D7's second part: the notice's closed <dialog>, written in
// the body before its script. A modal alertdialog named by its title and described
// by its text and its command; every copy lives in the markup as static text — the
// standing one and the no-download one for a trace attachment whose blob was
// pruned (add-trace-blocked-notice), and the refused and the failed ones for an
// error answer on the mount's attachment path (fix-embedded-report-download-window,
// design §4, verbatim) — and the script's classes hide those that do not apply,
// so the wording law reads all of them. Closed, it renders nothing (dialog:not([open])
// is display: none in the UA sheet).
// THE BAR CARRIES NO × (design §6, a recorded difference from the oracle's dialog):
// one exit verb, the footer's "Close".
const traceNoticeDialog = `    <dialog class="tor-trace-notice" id="tor-trace-notice" role="alertdialog" aria-modal="true" aria-labelledby="tor-trace-notice-title" aria-describedby="tor-trace-notice-text tor-trace-notice-cmd" data-testid="tor-trace-notice">
      <h2 class="tor-trace-notice-title" id="tor-trace-notice-title"><span data-notice-copy="title">This trace stays on the instance</span><span data-notice-copy="missed-title">This trace is no longer on the instance</span><span data-notice-copy="refused-title">This attachment is not available right now</span><span data-notice-copy="failed-title">This attachment could not be loaded</span></h2>
      <div class="tor-trace-notice-body">
        <p class="tor-trace-notice-text" id="tor-trace-notice-text"><span data-notice-copy="text">Testorama keeps attachments on this instance and does not open the hosted Playwright trace viewer. To view the trace, download the file, then open it with Playwright's trace viewer:</span><span data-notice-copy="missed-text">The attachment was pruned from this instance by retention, so there is no file to download or open.</span><span data-notice-copy="refused-text">The instance's storage did not give this attachment's file: it was removed, or the storage did not answer. Nothing was saved. Reload the page and try again. If the file was removed, the report then shows it as not found; for a finished test run this can take up to five minutes. To get it back, upload it again, or ask the test run's owner to upload it.</span><span data-notice-copy="failed-text">Nothing was saved. Try again; if it still fails, ask the test run's owner for the file.</span></p>
        <code class="tor-trace-notice-cmd" id="tor-trace-notice-cmd">npx playwright show-trace &lt;file&gt;</code>
      </div>
      <div class="tor-trace-notice-actions">
        <button type="button" class="tor-trace-notice-btn tor-trace-notice-btn-download" data-notice="download">Download trace</button>
        <button type="button" class="tor-trace-notice-btn tor-trace-notice-btn-close" data-notice="close">Close</button>
      </div>
    </dialog>
`

// traceNoticeBody is D7's third part: the notice's script, between the <script> tags
// the way openGuardBody is. It contains neither window.open nor the host's name, so
// the mirror's D6 predicate finds the guard alone. THE TRIGGERS are two: the vendored
// [data-testid="pw-trace-popup-blocked"] dialog entering the DOM — the viewer renders
// it for ONE action, the refused trace opener — read by a MutationObserver; never the
// guard's refusal (a script's refused window.open raises nothing); and, since
// fix-embedded-report-download-window (design §3), the attachment fetch guard's
// event on the document (tor:attachment-refused, D8's script sends it when an error
// answer on the mount's attachment path is refused), which opens the refused state
// through the standing machinery: the same dialog, its trigger memo, its closes and
// its focus return, and no vendored overlay hidden or clicked (there is no blocked
// dialog under a refusal; the viewer's own attachment modal stays as the viewer
// left it). THE KEYBOARD IS THE NOTICE'S WHILE IT IS OPEN (openspec
// fix-notice-state-keyboard-shield): one capture-phase keydown listener on the
// window stops every key before the viewer's document listeners, in all four
// copies and through the fade (TestShellNoticeKeyboardShield). THE HOOKS are the
// package's own test ids (attachment-modal, pw-trace-popup-blocked,
// attachment-download-button, test-result-attachment), never its CSS-module class
// names, whose suffixes are content hashes that churn between builds; P19 pins all
// four in the vendored entry bundle. A re-vendor that drops the blocked dialog
// degrades to today's behaviour: the notice never shows, the vendored dialog does.
const traceNoticeBody = `    (() => {
      // The trace notice (openspec add-trace-blocked-notice, design §3): the shell's
      // own answer to the vendored viewer's popup-blocked dialog. The viewer shows
      // that dialog for ONE action only — the trace opener, after the guard returned
      // null — so its appearance IS the refused action: nothing else triggers the
      // notice. The vendored dialog's overlay is hidden while ours shows and is
      // closed through the viewer's own backdrop-tap handler when ours closes; the
      // vendored bytes are never touched.
      const dialog = document.getElementById('tor-trace-notice');
      // a browser without the modal dialog element keeps today's behaviour: the viewer's
      // own dialog shows, untouched (nothing below hides it)
      if (!dialog || typeof dialog.showModal !== 'function') return;
      const blockedSelector = '[data-testid="pw-trace-popup-blocked"]';
      const overlaySelector = '[data-testid="attachment-modal"]';
      const rowSelector = '[data-testid="test-result-attachment"]';
      const downloadSelector = '[data-testid="attachment-download-button"]';
      const downloadButton = dialog.querySelector('[data-notice="download"]');
      const closeButton = dialog.querySelector('[data-notice="close"]');
      let hiddenOverlay = null;
      let returnFocusTo = null;
      let lastTrigger = null;
      let rowDownload = null;
      let downloadRequested = false;
      let closing = false;

      const tokenMs = (name) => {
        const ms = parseFloat(getComputedStyle(dialog).getPropertyValue(name));
        return Number.isFinite(ms) ? ms : 0;
      };

      // the trigger of the refused action: the last pressed button is remembered by a
      // capture-phase record, for a browser that focuses no button on a click (Safari)
      document.addEventListener('click', (event) => {
        const target = event.target;
        lastTrigger = target && target.closest ? target.closest('button') : null;
      }, true);

      const show = () => {
        const blocked = document.querySelector(blockedSelector);
        if (!blocked) return;
        const overlay = blocked.closest(overlaySelector);
        if (overlay) {
          overlay.style.display = 'none';
          hiddenOverlay = overlay;
        }
        const active = document.activeElement;
        const focused = active && active !== document.body && !(overlay && overlay.contains(active));
        // the last pressed button first: the raising press has always set it (this
        // callback runs in that press's own task), and a browser that focuses no
        // button on a click leaves the focus where it was — on the document, or on
        // another control — a stale element that is not the action; the element
        // focused at the show is the fallback
        returnFocusTo = lastTrigger && lastTrigger.isConnected ? lastTrigger : (focused ? active : null);
        const row = lastTrigger && lastTrigger.closest(rowSelector);
        const download = row ? row.querySelector(downloadSelector) : null;
        // the vendored row disables its download action for a missed attachment (its
        // blob pruned): the no-download state, its own copy
        const missed = Boolean(download && download.disabled);
        dialog.classList.toggle('is-missed', missed);
        // the refused state is never kept into the standing one (the copies are the state's)
        dialog.classList.remove('is-refused', 'is-refused-failed');
        dialog.setAttribute('aria-describedby', missed ? 'tor-trace-notice-text' : 'tor-trace-notice-text tor-trace-notice-cmd');
        rowDownload = download && !download.disabled ? download : null;
        downloadButton.hidden = !rowDownload;
        downloadRequested = false;
        // the platform's own dialog focusing steps land on the first focusable control:
        // the primary, or the Close button where no download is offered (the primary is
        // hidden then, so the steps skip it)
        dialog.showModal();
      };

      // THE REFUSED STATE (openspec fix-embedded-report-download-window, design
      // §3): the attachment fetch guard's event — an error answer on the mount's
      // attachment path — opens the same dialog in its refused state, a sibling
      // of the missed one, through the standing machinery: the trigger memo (the
      // capture-phase click record) names the element to return the focus to —
      // the button the refused action was pressed on, the row's download, the
      // modal's, the row's expand, or the row's download this script clicked for
      // the reader on the primary road (a programmatic click dispatches through
      // the document, and the memo records it) — with the element focused at the
      // show as the fallback, as the standing show reads them. The detail carries
      // 'unavailable' (true for the storage's not-found envelope alone: the refused
      // copy; any other answer that is not ok is the failed copy), the status and
      // the file's name. Described by the text alone, the command and the primary
      // hidden, Close the one control (the platform's focusing steps skip the
      // hidden primary). NOTHING of the viewer's is hidden and none is clicked at
      // the close: there is no blocked dialog under a refusal, and the viewer's
      // own attachment modal, when the refusal rose inside it, stays as the viewer
      // left it. A refusal that arrives while the notice is open or closing shows
      // nothing again (the page is inert under a modal dialog; the reader has the
      // message).
      const showRefused = (detail) => {
        if (dialog.open || closing) return;
        const failed = !(detail && detail.unavailable === true);
        dialog.classList.remove('is-missed');
        dialog.classList.add('is-refused');
        dialog.classList.toggle('is-refused-failed', failed);
        dialog.setAttribute('aria-describedby', 'tor-trace-notice-text');
        const active = document.activeElement;
        const focused = active && active !== document.body;
        returnFocusTo = lastTrigger && lastTrigger.isConnected ? lastTrigger : (focused ? active : null);
        rowDownload = null;
        downloadButton.hidden = true;
        downloadRequested = false;
        dialog.showModal();
      };
      document.addEventListener('tor:attachment-refused', (event) => showRefused(event.detail));

      const finishClose = () => {
        if (dialog.open) dialog.close();
      };

      // THE KEYBOARD IS THE NOTICE'S WHILE IT IS OPEN, its fade included
      // (openspec fix-notice-state-keyboard-shield): no keydown reaches the viewer.
      // A modal dialog makes the page inert for the pointer and the focus, not for
      // the vendored hotkeys, which listen on the document in the CAPTURE phase and
      // would act behind the notice. So the one listener sits on the window, before
      // every document listener whatever the order of registration, and stops the
      // IMMEDIATE propagation (a plain stop on the document would not hold its
      // neighbours there). It reads no key and prevents no default: Escape (the
      // cancel event below), Tab, Enter and Space are the platform's default
      // actions, and the browser's own keys stay the browser's. It reads the
      // dialog's own open state, never a flag per copy. It is the oracle's own
      // rule: the viewer switches its shortcuts off while its own attachment modal
      // is open and cannot know this dialog. Over that modal, Escape therefore
      // closes the notice alone, and the next Escape is the modal's.
      window.addEventListener('keydown', (event) => {
        if (dialog.open) event.stopImmediatePropagation();
      }, true);

      const requestClose = () => {
        if (!dialog.open || closing) return;
        closing = true;
        if (hiddenOverlay && hiddenOverlay.isConnected) hiddenOverlay.click();
        dialog.classList.add('is-closing');
        const wait = tokenMs('--tor-motion-fast');
        if (wait > 0) setTimeout(finishClose, wait);
        else finishClose();
      };

      dialog.addEventListener('close', () => {
        dialog.classList.remove('is-closing');
        closing = false;
        if (hiddenOverlay) {
          if (hiddenOverlay.isConnected) hiddenOverlay.style.display = '';
          hiddenOverlay = null;
        }
        const back = returnFocusTo;
        returnFocusTo = null;
        if (back && back.isConnected && back.focus) back.focus({ preventScroll: true });
        // the row's own download, only when the reader asked for it by that button
        if (downloadRequested && rowDownload && rowDownload.isConnected) rowDownload.click();
        rowDownload = null;
        downloadRequested = false;
      });
      dialog.addEventListener('cancel', (event) => {
        event.preventDefault();
        requestClose();
      });
      // a tap on the backdrop is read by the pointer's position at the release, never by the
      // click's target: the platform sends a backdrop tap as a click whose target is the
      // dialog, and so does a drag across two of its parts (their common ancestor)
      dialog.addEventListener('click', (event) => {
        const box = dialog.getBoundingClientRect();
        if (event.clientX < box.left || event.clientX > box.right || event.clientY < box.top || event.clientY > box.bottom) requestClose();
      });
      closeButton.addEventListener('click', requestClose);
      downloadButton.addEventListener('click', () => {
        downloadRequested = true;
        requestClose();
      });

      new MutationObserver(() => {
        if (!dialog.open && !closing && document.querySelector(blockedSelector)) show();
      }).observe(document.documentElement, { childList: true, subtree: true });
    })();
`

// traceNoticeScript is D7's script element: the nonce attribute where the shell
// carries one (D3: the shell's inline scripts are six), bare in the offline
// export's index.html — the same two shapes as openGuardScript.
func traceNoticeScript(nonce string) string {
	return "  <script" + nonce + ">\n" + traceNoticeBody + "  </script>\n"
}

// attachmentFetchGuardScript is D8's script element (openspec
// fix-embedded-report-download-window): the nonce attribute where the shell
// carries one, bare in the offline export's index.html — the same two shapes
// as openGuardScript and traceNoticeScript. ShellHTML writes it after the
// notice's script and before the bundle's tags (design §2: after the notice and
// not between the guard and it, so the standing pins keep reading the notice
// right after the guard; the order between the two of ours is immaterial at
// run time — both exist before any of the viewer's code runs).
func attachmentFetchGuardScript(nonce string) string {
	return "  <script" + nonce + ">\n" + attachmentFetchGuardBody + "  </script>\n"
}

// attachmentFetchGuardBody is D8, the shell's eighth recorded deviation (openspec
// fix-embedded-report-download-window, design §2 and §6): the shell's own wrapper
// on window.fetch, ours and never the release's. THE HARM: the vendored download
// (3.34.1: module 6062's iQ, module 1984's v and o) fetches
// `data/attachments/<id><ext>?attachment` with ONE argument — globalThis.fetch,
// read at call time — awaits blob() and saves whatever came as the attachment's
// file, reading no status; its handlers catch nothing. Under the lazy law
// (fix-storage-trust-registered-blobs) an attachment removed from the storage
// behind the ledger's back stays listed present until a read flags it, and inside
// that window a reader's ordinary press saves the 404's JSON body as the file,
// silently. THE CURE IS A REJECTION THE SHELL CONSUMES: only a rejected await
// stops the save before createObjectURL (a resolved "marked" response cannot:
// only an erroring body makes blob() reject, and that hides the envelope), and an
// unhandled one would be an uncaught error in the page — so the guard tells the
// notice by an event and throws its marked error, and an unhandledrejection
// listener prevents the default for the mark alone (a vendored error of another
// kind stays the browser's own report).
//
// THE SCOPE READS WHAT THE CALL NAMES, never a list of roads (a re-vendor that
// adds a road is covered by construction): the request's URL — a string, a URL
// or a Request's url — resolved against the document's base URL, in scope when
// its protocol is http: or https:, its origin is the document's and its
// pathname ends in /data/attachments/<one segment>; the query is not read (the
// vendored `?attachment` is not required). Out of scope by construction: a data:
// URL (the single-file report; the export served from file:), another origin,
// the synthesized data files, the vendored chunks. THE RULE: the native fetch
// runs first; an answer that is ok is returned untouched, its body never read
// here; an answer that is NOT ok on the scoped path is refused, whatever its
// status. The guard reads the envelope (response.json(); a body that is not
// JSON reads as none) and sends `tor:attachment-refused` on the document with
// `unavailable` (true when the envelope's error is report-attachment-
// unavailable: the one answer the mount's attachment door gives for a gone
// blob AND for a store that errored — server.serveAttachmentMissing — which the
// guard cannot tell apart), `status` and the file's name (the path's last
// segment). THE SERVER MOVES NO BYTE: the refused read is itself a read through
// the server's store, and its not-found flags the ledger's row as any read does
// (blobstore.Reader) — the API lists the attachment missed on the next read.
//
// THE MARKER is tor-attachment-fetch-guard, the mark's own name: the mirror
// strips the script by it, REQUIRED PRESENT (TestShellMirrorsReference), and the
// pin reads the script by it (TestShellAttachmentFetchGuard). The body carries
// neither window.open with the host (D6's predicate finds the open guard
// alone), nor tor-trace-notice (D7's finds the notice alone), nor a script's
// closing tag. A REJECTION THE VIEWER'S OWN CODE HANDLES is unchanged by the
// guard: a data: URL, a network failure and an abort propagate as before.
const attachmentFetchGuardBody = `    (() => {
      // tor-attachment-fetch-guard (D8): the shell's own wrapper on window.fetch — the
      // scope, the rule and the mark are the constant's comment's, in shell.go
      const nativeFetch = window.fetch;
      const MARK = 'tor-attachment-fetch-guard';
      // the mount's attachment path: /data/attachments/<one segment> at the pathname's end
      const attachmentPath = new RegExp('/data/attachments/[^/]+$');
      const scopedUrl = (input) => {
        try {
          const named = input && typeof input === 'object' && typeof input.url === 'string' ? input.url : String(input);
          const u = new URL(named, document.baseURI);
          if (u.protocol !== 'http:' && u.protocol !== 'https:') return null;
          if (u.origin !== location.origin) return null;
          return attachmentPath.test(u.pathname) ? u : null;
        } catch {
          return null;
        }
      };
      const refuse = async (response, u) => {
        let envelope = null;
        try {
          envelope = await response.json();
        } catch {
          envelope = null;
        }
        document.dispatchEvent(new CustomEvent('tor:attachment-refused', {
          detail: {
            unavailable: Boolean(envelope && envelope.error === 'report-attachment-unavailable'),
            status: response.status,
            name: u.pathname.slice(u.pathname.lastIndexOf('/') + 1),
          },
        }));
        const refused = new Error('tor:attachment-refused: ' + response.status + ' ' + u.pathname);
        refused[MARK] = true;
        throw refused;
      };
      window.fetch = (...args) => {
        const u = scopedUrl(args[0]);
        if (!u) return nativeFetch.apply(window, args);
        return nativeFetch.apply(window, args).then((response) => (response.ok ? response : refuse(response, u)));
      };
      window.addEventListener('unhandledrejection', (event) => {
        if (event.reason && typeof event.reason === 'object' && event.reason[MARK] === true) event.preventDefault();
      });
    })();
`
