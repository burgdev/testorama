package reports

import (
	"encoding/json"
	"fmt"
	"strings"
)

// shellOptions / shellExecutor / shellCI / shellRunSummary mirror the
// inline window.allureReportOptions shape byte-for-byte (field order =
// the CLI shell's key order) while carrying every string through
// encoding/json's HTML escaping — the script-context barrier (see
// ShellHTML).
type shellOptions struct {
	ID             string          `json:"id"`
	ReportName     string          `json:"reportName"`
	Logo           string          `json:"logo"`
	Theme          string          `json:"theme"`
	ReportLanguage string          `json:"reportLanguage"`
	CreatedAt      int64           `json:"createdAt"`
	ReportUUID     string          `json:"reportUuid"`
	GroupBy        []string        `json:"groupBy"`
	CacheKey       string          `json:"cacheKey"`
	CI             shellCI         `json:"ci"`
	Executor       json.RawMessage `json:"executor"`
	RunSummary     shellRunSummary `json:"runSummary"`
	Layout         string          `json:"layout"`
	AllureVersion  string          `json:"allureVersion"`
	Sections       []string        `json:"sections"`
	DefaultSection string          `json:"defaultSection"`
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
	// scripts (options, base-href, allure shim, data-ready flag). The
	// caller mints one per response and echoes it in the CSP header
	// (script-src 'self' 'nonce-…'): 'self' alone blocked the inline boot
	// in real browsers (review F2), and 'unsafe-inline' would re-open the
	// XSS surface the nonce exists to close. Empty emits no nonce attrs
	// (for callers serving without a CSP header).
	Nonce string
}

// faviconDataURI is the vendored build's icon (verbatim from the CLI shell).
const faviconDataURI = "data:image/svg+xml,%3Csvg width='32' height='32' fill='none' xmlns='http://www.w3.org/2000/svg'%3E%3Cpath fill-rule='evenodd' clip-rule='evenodd' d='M22.232 4.662a3.6 3.6 0 0 1 5.09.035c2.855 2.894 4.662 6.885 4.662 11.295a3.6 3.6 0 0 1-7.2 0c0-2.406-.981-4.61-2.587-6.24a3.6 3.6 0 0 1 .035-5.09Z' fill='url(%23a)'/%3E%3Cpath fill-rule='evenodd' clip-rule='evenodd' d='M12.392 3.6a3.6 3.6 0 0 1 3.6-3.6c4.41 0 8.401 1.807 11.296 4.662a3.6 3.6 0 1 1-5.056 5.126C20.602 8.18 18.398 7.2 15.992 7.2a3.6 3.6 0 0 1-3.6-3.6Z' fill='url(%23b)'/%3E%3Cpath fill-rule='evenodd' clip-rule='evenodd' d='M0 15.992C0 7.157 7.157 0 15.992 0a3.6 3.6 0 0 1 0 7.2A8.789 8.789 0 0 0 7.2 15.992c0 2.406.981 4.61 2.588 6.24a3.6 3.6 0 0 1-5.126 5.056C1.807 24.393 0 20.402 0 15.992Z' fill='url(%23c)'/%3E%3Cpath fill-rule='evenodd' clip-rule='evenodd' d='M4.661 22.232a3.6 3.6 0 0 1 5.091-.035c1.63 1.606 3.834 2.587 6.24 2.587a3.6 3.6 0 0 1 0 7.2c-4.41 0-8.401-1.807-11.295-4.661a3.6 3.6 0 0 1-.036-5.091Z' fill='url(%23d)'/%3E%3Cpath fill-rule='evenodd' clip-rule='evenodd' d='M28.384 12.392a3.6 3.6 0 0 1 3.6 3.6c0 8.835-7.157 15.992-15.992 15.992a3.6 3.6 0 0 1 0-7.2 8.789 8.789 0 0 0 8.792-8.792 3.6 3.6 0 0 1 3.6-3.6Z' fill='url(%23e)'/%3E%3Cpath fill-rule='evenodd' clip-rule='evenodd' d='M28.385 12.392a3.6 3.6 0 0 1 3.6 3.6v12.392a3.6 3.6 0 0 1-7.2 0V15.992a3.6 3.6 0 0 1 3.6-3.6Z' fill='url(%23f)'/%3E%3Cg clip-path='url(%23g)'%3E%3Cpath fill-rule='evenodd' clip-rule='evenodd' d='M22.232 4.662a3.6 3.6 0 0 1 5.091.035c2.855 2.894 4.662 6.885 4.662 11.295a3.6 3.6 0 0 1-7.2 0c0-2.406-.982-4.61-2.588-6.24a3.6 3.6 0 0 1 .035-5.09Z' fill='url(%23h)'/%3E%3C/g%3E%3Cdefs%3E%3ClinearGradient id='a' x1='26.4' y1='9.6' x2='28.8' y2='15' gradientUnits='userSpaceOnUse'%3E%3Cstop stop-color='%237E22CE'/%3E%3Cstop offset='1' stop-color='%238B5CF6'/%3E%3C/linearGradient%3E%3ClinearGradient id='b' x1='26.8' y1='9.4' x2='17.8' y2='3.6' gradientUnits='userSpaceOnUse'%3E%3Cstop stop-color='%23EF4444'/%3E%3Cstop offset='1' stop-color='%23DC2626'/%3E%3C/linearGradient%3E%3ClinearGradient id='c' x1='3.6' y1='14' x2='5.4' y2='24.8' gradientUnits='userSpaceOnUse'%3E%3Cstop stop-color='%2322C55E'/%3E%3Cstop offset='1' stop-color='%2315803D'/%3E%3C/linearGradient%3E%3ClinearGradient id='d' x1='4.8' y1='22.2' x2='14.4' y2='29.2' gradientUnits='userSpaceOnUse'%3E%3Cstop stop-color='%2394A3B8'/%3E%3Cstop offset='.958' stop-color='%2364748B'/%3E%3Cstop offset='1' stop-color='%2364748B'/%3E%3C/linearGradient%3E%3ClinearGradient id='e' x1='28.4' y1='22.173' x2='22.188' y2='28.384' gradientUnits='userSpaceOnUse'%3E%3Cstop stop-color='%23D97706'/%3E%3Cstop offset='1' stop-color='%23FBBF24'/%3E%3C/linearGradient%3E%3ClinearGradient id='f' x1='29.2' y1='54.4' x2='30.626' y2='54.256' gradientUnits='userSpaceOnUse'%3E%3Cstop stop-color='%23FBBF24'/%3E%3Cstop offset='1' stop-color='%23FBBF24'/%3E%3C/linearGradient%3E%3ClinearGradient id='h' x1='26.4' y1='9.6' x2='28.8' y2='15' gradientUnits='userSpaceOnUse'%3E%3Cstop stop-color='%237E22CE'/%3E%3Cstop offset='1' stop-color='%238B5CF6'/%3E%3C/linearGradient%3E%3CclipPath id='g'%3E%3Cpath fill='%23fff' transform='translate(24.8 12)' d='M0 0h7.2v8H0z'/%3E%3C/clipPath%3E%3C/defs%3E%3C/svg%3E"

// ShellHTML renders the shell page the vendored bundle boots from. It mirrors
// the CLI-generated index.html with two deliberate deviations (see
// vendor/awesome/VENDORED.md): no analytics tags, and brand.css injected
// after the main stylesheet.
//
// Script-context safety (run-5 MED, script breakout): the inline
// window.allureReportOptions boot script carries UPLOADER-CONTROLLED values
// (executor.name / build.name / build.url ride testrun properties, and the
// offline export writes this same shape without a CSP nonce). The options
// object is therefore built with encoding/json — whose default HTML
// escaping turns every <, > and & into \u003c/\u003e/\u0026 — so no
// interpolated value can ever close the <script> element (a literal
// "</script" cannot appear in the marshaled blob, unlike Go's %q, which
// passes angle brackets through raw). The nonce CSP covers the online
// mount; the offline export has no CSP, so the encoding itself must be
// the barrier.
func ShellHTML(o ShellOptions) []byte {
	executor := []byte("{}")
	if o.Executor != "" || o.ExecutorURL != "" {
		executor, _ = json.Marshal(shellExecutor{
			Name: o.Executor, BuildOrder: o.BuildOrder, BuildName: o.Executor,
			BuildURL: o.ExecutorURL, ReportName: o.Executor,
		})
	}
	groupBy := []string{} //nolint:revive // explicit empty array (CLI parity)
	opts, err := json.Marshal(shellOptions{
		ID:             "awesome",
		ReportName:     o.ReportName,
		Logo:           "",
		Theme:          "auto",
		ReportLanguage: "en",
		CreatedAt:      o.CreatedAt,
		ReportUUID:     o.ReportUUID,
		GroupBy:        groupBy,
		CacheKey:       o.CacheKey,
		CI:             shellCI{},
		Executor:       json.RawMessage(executor),
		RunSummary:     shellRunSummary{Start: o.Start, Stop: o.Stop, Duration: o.Duration},
		Layout:         "base",
		AllureVersion:  VendoredVersion,
		Sections:       []string{"charts", "timeline"},
		DefaultSection: "",
	})
	if err != nil { // unreachable: the struct carries only JSON-safe types
		opts = []byte("{}")
	}

	js, css, err := ShellAssets()
	if err != nil {
		// Unreachable with the vendored tree embedded; keep the shell valid.
		js, css = "app.js", "styles.css"
	}
	nonce := ""
	if o.Nonce != "" {
		nonce = ` nonce="` + o.Nonce + `"`
	}
	var b strings.Builder
	b.WriteString("<!doctype html>\n<html dir=\"ltr\" lang=\"en\">\n<head>\n")
	b.WriteString("  <meta charset=\"utf-8\">\n")
	b.WriteString("  <title> " + htmlEsc(o.ReportName) + " </title>\n")
	b.WriteString(fmt.Sprintf("  <link rel=\"icon\" href=\"%s\">\n", faviconDataURI))
	b.WriteString("  <style>\n" + loaderCSS + "  </style>\n")
	b.WriteString("  <script" + nonce + ">\n    window.allureReportOptions = " + string(opts) + ";\n  </script>\n")
	b.WriteString(fmt.Sprintf("  <link rel=\"stylesheet\" href=\"%s\">\n", css))
	b.WriteString("  <link rel=\"stylesheet\" href=\"brand.css\">\n")
	b.WriteString("</head>\n<body>\n")
	b.WriteString(loaderHTML)
	b.WriteString("  <div id=\"app\"></div>\n")
	b.WriteString(baseHrefScript(nonce))
	b.WriteString(fmt.Sprintf("  <script src=\"%s\"></script>\n", js))
	b.WriteString("  <script async" + nonce + ">window.allureReportDataReady = true;</script>\n")
	b.WriteString("</body>\n</html>\n")
	return []byte(b.String())
}

// baseHrefScript pins relative fetches to the shell's directory so the
// viewer works mounted under /testruns/{testRunId}/ (verbatim from the
// CLI template, plus the CSP nonce attribute — see ShellOptions.Nonce).
func baseHrefScript(nonce string) string {
	return "  <script" + nonce + ">\n" +
		`    const { origin, pathname } = window.location;
    const url = new URL(pathname, origin);
    const baseEl = document.createElement("base");
    baseEl.href = url.toString();
    window.document.head.appendChild(baseEl);
  </script>
`
}

const loaderCSS = `    .allure-app-loader {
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
      border: 3px solid #d6d9e0;
      border-top-color: #046c73;
      border-radius: 50%;
      animation: allure-app-loader-rot 0.8s linear infinite;
    }
    @keyframes allure-app-loader-rot {
      to { transform: rotate(360deg); }
    }
`

const loaderHTML = `  <div id="allure-app-loader" class="allure-app-loader" aria-label="loading report">
    <div class="allure-app-loader__spinner"></div>
  </div>
`

// The id is LOAD-BEARING (review B1 root cause): the vendored app lifts the
// loader with document.getElementById("allure-app-loader")?.remove() once
// the layout mounts. Without it the light-gray overlay sat at z-index
// 2147483647 over a fully-rendered report on EVERY mount — the pane looked
// like an infinite spinner while the report was complete underneath.

func htmlEsc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&#34;", "'", "&#39;")
	return r.Replace(s)
}
