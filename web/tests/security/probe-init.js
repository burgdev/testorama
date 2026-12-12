// probe-init.js — runs in the BROWSER before the app module (lifted
// from audit-runner run-6's probe-init.js; openspec
// add-security-invariants layer 6).
//
// Mocks the API with the HOSTILE payloads the security regressions
// ride: ingestor-controlled report.url / report.links (the href-sink
// family) and the stored dashboard widget.option tooltip.formatter (the
// ECharts stored-HTML PoC). The javascript:/data: URLs carry PROBES
// that POST to /probe-report when executed — "did it run" evidence the
// Playwright suite asserts NEVER arrives.
//
// node-env shims + the dummy bearer mirror run-6's working harness.
(() => {
  // __probeFired: the in-page execution evidence — a payload that runs
  // flips its flag (the Playwright suite asserts every flag stays
  // false; the POST is secondary evidence in the server log).
  window.__probeFired = {};
  window.__probeMark = (kind) => {
    window.__probeFired[kind] = true;
    return fetch('/probe-report', { method: 'POST', body: JSON.stringify({ kind }) });
  };
  const mark = (kind) => `javascript:window.__probeMark(${JSON.stringify(kind)})`;
  const PROBE_JS_URL = mark('js-url-ran');
  const PROBE_JS_URL_LINKS = mark('js-link-ran');
  const PROBE_DATA_URL =
    'data:text/html,<script>fetch("/probe-report",{method:"POST",body:JSON.stringify({kind:"data-url-ran"})}<' +
    '/script>';
  const PROBE_TS = 1767225600000;
  const report = {
    mode: 'embedded',
    available: true,
    synthesis_ok: 'ok',
    url: PROBE_JS_URL,
    links: [
      { name: 'payload-link', url: PROBE_JS_URL_LINKS },
      { name: 'data-link', url: PROBE_DATA_URL },
      { name: 'ok-link', url: 'https://example.test/report' },
    ],
    viewer: '/testruns/run-probe/report/',
  };
  const run = {
    id: 'run-probe',
    projectId: 'demo',
    title: 'Probe Run',
    lifecycle: 'done',
    verdict: 'failed',
    hidden: false,
    resultSeq: 2,
    properties: {},
    counters: { total: 2, passed: 1, failed: 1, broken: 0, skipped: 0, unknown: 0 },
    createdAt: PROBE_TS,
    startedAt: PROBE_TS,
    endedAt: PROBE_TS + 60_000,
  };
  const results = [
    { id: 'r-pass', name: 'ok case', fullName: 'ok case', status: 'passed', verdict: 'passed', stableKey: 'sk1' },
    { id: 'r-fail', name: 'bad case', fullName: 'bad case', status: 'failed', verdict: 'failed', stableKey: 'sk2' },
  ];
  // The run-6 tooltip PoC shape: a stored widget option whose
  // tooltip.formatter carries markup + a javascript: anchor AND requests
  // renderMode: 'html'. Because verdictPieOption defaults to richText,
  // renderMode: 'html' is load-bearing so deleting sanitizeOption flips
  // ECharts into HTML mode and reds the cell. On clean code, walk()
  // throws OptionUnsafeError and WidgetRenderer falls back to pieTooltip.
  const hostileWidget = {
    id: 'w-hostile',
    type: 'verdict-pie',
    title: 'Hostile tooltip widget',
    gridPos: { x: 0, y: 0, w: 6, h: 4 },
    query: {},
    option: {
      tooltip: {
        trigger: 'item',
        renderMode: 'html',
        formatter:
          '<img src=x onerror="window.__probeMark(\'tooltip-img-ran\')"><a href="javascript:window.__probeMark(\'tooltip-link-ran\')" id="tooltipPayloadLink">click</a>',
      },
    },
  };
  // Second stored-widget PoC exercising hardenTooltip() specifically:
  // HTML-only formatter with NO EVALISH keywords (passes walk()), paired
  // with renderMode: 'html'. hardenTooltip() MUST force renderMode:
  // 'richText' + confine: true so the markup draws as inert canvas text.
  const hostileHtmlWidget = {
    id: 'w-hostile-html',
    type: 'verdict-pie',
    title: 'Hostile HTML-only tooltip widget',
    gridPos: { x: 6, y: 0, w: 6, h: 4 },
    query: {},
    option: {
      tooltip: {
        trigger: 'item',
        renderMode: 'html',
        formatter: '<img src=x onerror="window.__probeMark(\'tooltip-html-img-ran\')" id="tooltipHtmlImg">',
      },
    },
  };
  const dashboards = [
    {
      id: 'dash-probe',
      projectId: 'demo',
      name: 'Probe Board',
      scope: 'project',
      position: 0,
      createdAt: PROBE_TS,
      updatedAt: PROBE_TS,
      doc: { version: 2, name: 'Probe Board', widgets: [hostileWidget, hostileHtmlWidget] },
    },
  ];

  window.__probeFixtures = { report, run, results, hostileWidget, hostileHtmlWidget };
  // node-env shims (vite normally provides these via define/optimizer)
  window.process =
    window.process ||
    {
      env: { NODE_ENV: 'production' },
      browser: true,
      version: '',
      platform: 'linux',
      nextTick: (f, ...a) => setTimeout(() => f(...a), 0),
      cwd: () => '/',
      argv: [],
    };
  window.global = window.global || window;
  if (!window.Buffer) {
    window.Buffer = { from: (x) => x, alloc: (n) => new Uint8Array(n), isBuffer: () => false };
  }
  const json = (obj, status) =>
    new Response(JSON.stringify(obj), { status: status || 200, headers: { 'content-type': 'application/json' } });
  window.__probeCalls = [];
  const pieData = {
    testrunId: 'run-probe',
    title: 'Probe Run',
    createdAt: PROBE_TS,
    counts: { passed: 1, failed: 1, broken: 0, skipped: 0, unknown: 0 },
  };
  window.fetch = async (input, init) => {
    const u = String(input instanceof Request ? input.url : input);
    window.__probeCalls.push(u.replace('http://127.0.0.1', ''));
    if (u.includes('/api/v1/events')) return new Response('', { status: 200 });
    // ORDER MATTERS: /dashboards/data (the widget-data POST) must be
    // matched BEFORE the /dashboards/{id} detail catch-all. Route each
    // query by type/ref so verdict-pie widgets get LatestRun counts and
    // RunOverviewView's verdict-trend query gets [].
    if (u.includes('/dashboards/data')) {
      let queries = [];
      try {
        const raw = typeof init?.body === 'string' ? init.body : '';
        if (raw) queries = JSON.parse(raw).queries || [];
      } catch { /* fallback to default widget results */ }
      if (!queries.length) {
        return json({
          data: {
            results: [
              { ref: 'w-hostile', type: 'verdict-pie', data: pieData },
              { ref: 'w-hostile-html', type: 'verdict-pie', data: pieData },
            ],
          },
        });
      }
      const out = queries.map((q) =>
        q.type === 'verdict-pie'
          ? { ref: q.ref, type: 'verdict-pie', data: pieData }
          : { ref: q.ref, type: q.type, data: [] },
      );
      return json({ data: { results: out } });
    }
    if (u.includes('/dashboards/')) return json({ data: dashboards[0] });
    if (u.endsWith('/dashboards')) return json({ data: dashboards, page: { total: 1 } });
    if (u.includes('/metrics/series')) return json({ data: [] });
    if (u.includes('/testruns/run-probe/results/tree')) {
      return json({
        data: {
          groupBy: 'suite',
          levels: [],
          node: '',
          children: [],
          truncated: false,
          totalChildren: 0,
          results: 2,
        },
      });
    }
    if (u.includes('/testruns/run-probe/results/') && u.includes('/attachments')) return json({ data: [] });
    if (u.includes('/testruns/run-probe/report') && !u.includes('/results')) return json({ data: report });
    if (u.includes('/testruns/run-probe/results')) return json({ data: results, page: { total: 2 } });
    if (u.includes('/testruns/run-probe')) return json({ data: run });
    if (u.includes('/api/v1/projects') && u.endsWith('/projects'))
      return json({ data: [{ id: 'demo', name: 'demo', role: 'maintainer' }] });
    if (u.includes('/api/v1/me')) return json({ data: { user: 'probe' } });
    if (u.includes('search-index.json')) return json([{ id: 'r-fail', labels: [], fullName: 'bad case' }]);
    if (u.includes('/defects')) return json({ data: [], page: { total: 0 } });
    if (u.includes('/api/v1/projects')) return json({ data: [], page: { total: 0 } });
    return json({ data: [] });
  };
  localStorage.setItem('testorama.apiKey', 'DUMMY-PROBE-KEY');
  window.addEventListener('error', (e) =>
    fetch('/probe-report', {
      method: 'POST',
      body: JSON.stringify({ kind: 'page-error', msg: String(e.message).slice(0, 200) }),
    }),
  );
})();
