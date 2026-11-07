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
  const report = {
    mode: 'embedded',
    available: true,
    synthesisOK: 'ok',
    url: PROBE_JS_URL,
    links: [
      { label: 'payload-link', url: PROBE_JS_URL_LINKS },
      { label: 'data-link', url: PROBE_DATA_URL },
      { label: 'ok-link', url: 'https://example.test/report' },
    ],
    viewer: '/testruns/run-probe/report/',
    verdict: 'failed',
    knownFails: 0,
    newFails: 1,
  };
  const run = {
    id: 'run-probe',
    title: 'Probe Run',
    lifecycle: 'done',
    verdict: 'failed',
    hidden: false,
    counters: { total: 2, passed: 1, failed: 1, broken: 0, skipped: 0, unknown: 0 },
    createdAt: '2026-01-01T00:00:00Z',
  };
  const results = [
    { id: 'r-pass', name: 'ok case', fullName: 'ok case', status: 'passed', verdict: 'passed', stableKey: 'sk1' },
    { id: 'r-fail', name: 'bad case', fullName: 'bad case', status: 'failed', verdict: 'failed', stableKey: 'sk2' },
  ];
  // The run-6 tooltip PoC shape: a stored widget option whose
  // tooltip.formatter carries markup + a javascript: anchor. The fix
  // (WidgetRenderer's sanitizeOption pass) must force renderMode
  // 'richText' — the markup never lands as DOM.
  const hostileWidget = {
    id: 'w-hostile',
    type: 'verdict-pie',
    title: 'Hostile tooltip widget',
    gridPos: { x: 0, y: 0, w: 6, h: 4 },
    query: {},
    option: {
      tooltip: {
        trigger: 'item',
        formatter:
          '<img src=x onerror="window.__probeMark(\'tooltip-img-ran\')"><a href="javascript:window.__probeMark(\'tooltip-link-ran\')" id="tooltipPayloadLink">click</a>',
      },
    },
  };
  const dashboards = [
    {
      id: 'dash-probe',
      name: 'Probe Board',
      scope: 'project',
      position: 0,
      createdAt: 1,
      updatedAt: 1,
      doc: { version: 1, widgets: [hostileWidget] },
    },
  ];

  window.__probeFixtures = { report, run, results, hostileWidget };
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
  window.fetch = async (input, _init) => {
    const u = String(input instanceof Request ? input.url : input);
    window.__probeCalls.push(u.replace('http://127.0.0.1', ''));
    if (u.includes('/api/v1/events')) return new Response('', { status: 200 });
    // ORDER MATTERS: /dashboards/data (the widget-data POST) must be
    // matched BEFORE the /dashboards/{id} detail catch-all.
    if (u.includes('/dashboards/data'))
      return json({
        data: {
          results: [
            {
              ref: 'w-hostile',
              type: 'verdict-pie',
              data: {
                testrunId: 'run-probe',
                title: 'Probe Run',
                createdAt: 1,
                counts: { passed: 1, failed: 1, broken: 0, skipped: 0, unknown: 0 },
              },
            },
          ],
        },
      });
    if (u.includes('/dashboards/')) return json({ data: dashboards[0] });
    if (u.endsWith('/dashboards')) return json({ data: dashboards, page: { total: 1 } });
    if (u.includes('/metrics/series')) return json({ data: [] });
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
