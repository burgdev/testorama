package reports

import (
	"fmt"
	"strings"
)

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
func ShellHTML(o ShellOptions) []byte {
	executor := "{}"
	if o.Executor != "" || o.ExecutorURL != "" {
		executor = fmt.Sprintf(`{"name":%q,"buildOrder":%d,"buildName":%q,"buildUrl":%q,"reportName":%q}`,
			o.Executor, o.BuildOrder, o.Executor, o.ExecutorURL, o.Executor)
	}
	opts := fmt.Sprintf(`{"id":"awesome","reportName":%q,"logo":"","theme":"auto","reportLanguage":"en",`+
		`"createdAt":%d,"reportUuid":%q,"groupBy":[],"cacheKey":%q,`+
		`"ci":{"type":"","detected":false,"repoName":"","jobUid":"","jobUrl":"","jobName":"","jobRunUid":"","jobRunUrl":"","jobRunName":"","jobRunBranch":"","pullRequestUrl":"","pullRequestName":""},`+
		`"executor":%s,"runSummary":{"start":%d,"stop":%d,"duration":%d},`+
		`"layout":"base","allureVersion":%q,"sections":["charts","timeline"],"defaultSection":""}`,
		o.ReportName, o.CreatedAt, o.ReportUUID, o.CacheKey, executor,
		o.Start, o.Stop, o.Duration, VendoredVersion)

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
	b.WriteString("  <script" + nonce + ">\n    window.allureReportOptions = " + opts + ";\n  </script>\n")
	b.WriteString(fmt.Sprintf("  <link rel=\"stylesheet\" href=\"%s\">\n", css))
	b.WriteString("  <link rel=\"stylesheet\" href=\"brand.css\">\n")
	b.WriteString("</head>\n<body>\n")
	b.WriteString(loaderHTML)
	b.WriteString("  <div id=\"app\"></div>\n")
	b.WriteString(baseHrefScript(nonce))
	b.WriteString("  <script" + nonce + ">\n" + metricsAugmentJS + "\n  </script>\n")
	b.WriteString(fmt.Sprintf("  <script src=\"%s\"></script>\n", js))
	b.WriteString("  <script async" + nonce + ">window.allureReportDataReady = true;</script>\n")
	b.WriteString("</body>\n</html>\n")
	return []byte(b.String())
}

// metricsAugmentJS is the tier-2 Allure integration (add-metric-history
// slice 2): it rides the shell's existing nonce'd allure-shim inline
// script — the vendored viewer stays byte-identical (no fork, no new
// script tag: the shell stays 4 inline + the bundle) and the CSP needs
// no change (this script is nonce-admitted; the iframe it injects is
// same-origin, covered by default-src 'self'; injected DOM is built with
// createElement/textContent only — user-controlled metric names never
// pass through innerHTML).
//
// Mechanism: the hook installs BEFORE the vendored bundle executes, wraps
// window.fetch (and XHR, belt-and-braces for a future re-vendor) and reads
// the viewer's own data fetches — data/test-results/{id}.json carries a
// testorama block (project, caseId, metric refs synthesized from the
// metrics table, NOT the blobs: the links survive attachment pruning).
// When the displayed result carries metrics, a "View series" deep link +
// a same-origin mini-plot iframe (the SPA's embeddable metrics route)
// inject under the result header. DOM anchoring uses the result view's
// H1 (stable across re-vendors; the CSS-module class hashes are not) and
// re-injects after viewer re-renders (idempotent, MutationObserver-driven).
//
// Bounds & staleness (metric-s2 review F5): the known-result registry is
// SIZE-CAPPED (FIFO eviction — a long viewer session must not pin every
// fetched detail forever), the data-tor-metrics marker is re-checked
// against the CURRENT rid on every inject pass (an in-place viewer patch
// that reuses the same host node for a different result swaps the panel,
// never leaves result A's series under result B), and the h1 anchoring
// assumption is documented at the querySelector call.
const metricsAugmentJS = `window.allure = window.allure || {};
(function () {
  'use strict';
  if (window.__testoramaMetrics) return;
  window.__testoramaMetrics = true;
  var known = {}; // result id -> testorama block {project, caseId, metrics[]}
  var order = []; // insertion order of the known keys (FIFO eviction)
  var KNOWN_CAP = 24; // bound: a session browses handfuls of results, not all
  var lastRid = null;

  function record(rid, text) {
    try {
      var d = JSON.parse(text);
      var tor = d && d.testorama;
      if (!tor || !tor.project || !tor.caseId || !tor.metrics || !tor.metrics.length) return;
      if (!Object.prototype.hasOwnProperty.call(known, rid)) {
        order.push(rid);
        if (order.length > KNOWN_CAP) delete known[order.shift()];
      }
      known[rid] = tor;
      lastRid = rid;
      schedule();
    } catch (e) { /* not a result detail */ }
  }

  // Observe the viewer's data fetches (transport-agnostic: fetch + XHR).
  var path = /data\/test-results\/([^/?#]+)\.json/;
  var of = window.fetch;
  if (of) {
    window.fetch = function () {
      var url = arguments.length ? String(arguments[0]) : '';
      var p = of.apply(this, arguments);
      var m = path.exec(url);
      if (m) p.then(function (resp) {
        try { resp.clone().text().then(function (t) { record(m[1], t); }); } catch (e) {}
      }).catch(function () {});
      return p;
    };
  }
  var oo = XMLHttpRequest.prototype.open;
  XMLHttpRequest.prototype.open = function (method, url) {
    this.__torUrl = String(url);
    return oo.apply(this, arguments);
  };
  var os = XMLHttpRequest.prototype.send;
  XMLHttpRequest.prototype.send = function () {
    var xhr = this;
    xhr.addEventListener('load', function () {
      var m = path.exec(xhr.__torUrl || '');
      if (m) record(m[1], xhr.responseText);
    });
    return os.apply(this, arguments);
  };

  // The displayed result: the viewer routes by result id in the hash;
  // the per-result mount (no tree) answers with the last fetched detail.
  function activeRid() {
    var h = (location.hash || '').slice(1);
    if (h && known[h]) return h;
    return lastRid && known[lastRid] ? lastRid : null;
  }

  var pending = false;
  function schedule() {
    if (pending) return;
    pending = true;
    setTimeout(function () { pending = false; inject(); }, 60);
  }

  function inject() {
    var rid = activeRid();
    if (!rid) return;
    // ASSUMPTION: document.querySelector('h1') takes the FIRST h1 in the
    // document — in the vendored result view that is the result-name
    // header (the single-result mount renders exactly one; the choice is
    // stable across re-vendors, unlike CSS-module class hashes). If a
    // future viewer renders a different first h1, this fails safe: a
    // wrong or missing anchor means no injection (the observer retries),
    // never a metrics panel on the wrong result.
    var h1 = document.querySelector('h1');
    if (!h1) return; // result view not mounted — observer retries
    var host = h1.parentElement && h1.parentElement.parentElement;
    if (!host) return;
    var marked = host.getAttribute('data-tor-metrics');
    if (marked === rid) return; // already injected for THIS result
    if (marked) {
      // stale panel: the viewer patched the SAME host node in place for a
      // different result — tear the old one down before re-injecting, or
      // result A's series would sit under result B's header.
      var stale = host.querySelector('[data-tor-metrics-panel]');
      if (stale) stale.remove();
      host.removeAttribute('data-tor-metrics');
    }
    var tor = known[rid];
    var base = '/projects/' + encodeURIComponent(tor.project) +
      '/testcases/' + encodeURIComponent(tor.caseId) + '/metrics';
    var firstName = tor.metrics[0].name;
    var more = tor.metrics.length > 1 ? ' (+' + (tor.metrics.length - 1) + ')' : '';

    host.setAttribute('data-tor-metrics', rid);
    var box = document.createElement('section');
    box.setAttribute('data-tor-metrics-panel', '');
    box.style.cssText = 'margin:12px 0;padding:10px 14px;border:1px solid rgba(128,138,148,.35);border-radius:8px';

    var head = document.createElement('div');
    head.style.cssText = 'display:flex;align-items:baseline;gap:12px;font:inherit';
    var title = document.createElement('span');
    title.textContent = 'Metric history';
    title.style.cssText = 'font-size:12px;font-weight:600;letter-spacing:.06em;text-transform:uppercase;opacity:.75';
    var link = document.createElement('a');
    link.href = base + '?name=' + encodeURIComponent(firstName);
    link.target = '_blank';
    link.rel = 'noopener';
    link.textContent = 'View series \u2192 ' + firstName + more;
    head.appendChild(title);
    head.appendChild(link);

    var frame = document.createElement('iframe');
    frame.title = 'Metric series plot for ' + firstName;
    frame.src = base + '?embed=1&name=' + encodeURIComponent(firstName);
    frame.style.cssText = 'width:100%;height:420px;margin-top:8px;border:0;border-radius:6px';

    box.appendChild(head);
    box.appendChild(frame);
    // after the result header (its first child), before the labels/steps
    host.insertBefore(box, host.children[1] || null);
  }

  var obs = new MutationObserver(schedule);
  function start() {
    if (!document.body) { setTimeout(start, 50); return; }
    obs.observe(document.body, { childList: true, subtree: true });
    schedule();
  }
  window.addEventListener('hashchange', schedule);
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start);
  else start();
})();`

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
