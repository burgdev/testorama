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
      { label: 'payload-link', url: PROBE_JS_URL_LINKS },
      { label: 'data-link', url: PROBE_DATA_URL },
      { label: 'ok-link', url: 'https://example.test/report' },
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

  // Uploaded ECharts attachment fixtures on run-probe / r-fail (openspec
  // fix-attachment-echarts-sanitize, design §3 & §5 E1–E4):
  //   - att-echarts-run6: declared vnd.echarts+json carrying run-6 EVALISH
  //     (javascript: + img onerror) -> refused via OptionUnsafeError
  //   - att-echarts-html: declared vnd.echarts+json carrying HTML-only
  //     formatters (same-origin + cross-origin beacons, onerror, per-series
  //     renderMode:'html') -> hardened to richText + confine on canvas
  //   - att-echarts-shape-html / att-echarts-shape-evalish: bare
  //     application/json upgraded via looksLikeEchartsOption
  //   - att-echarts-imgurl / att-echarts-imgurl-empty / att-echarts-imgurl-bg:
  //     canvas/richText image-URL vectors split by surface so both full
  //     guard removal AND re-anchoring /image:\/\//i fire live beacons
  const attPayloads = {
    'att-echarts-run6': {
      name: 'att-echarts-run6.echarts.json',
      contentType: 'application/vnd.echarts+json',
      body: JSON.stringify({
        title: { text: 'Hostile Run-6 Attachment' },
        tooltip: {
          trigger: 'item',
          formatter:
            '<img src=x id="attRun6Img" onerror="window.__probeMark(\'att-run6-img-ran\')"><a href="javascript:window.__probeMark(\'att-run6-link-ran\')" id="attRun6Link">click</a>',
        },
        series: [
          {
            type: 'pie',
            radius: ['0%', '80%'],
            data: [
              { name: 'alpha', value: 50 },
              { name: 'beta', value: 50 },
            ],
          },
        ],
      }),
    },
    'att-echarts-html': {
      name: 'att-echarts-html.echarts.json',
      contentType: 'application/vnd.echarts+json',
      body: JSON.stringify({
        title: { text: 'Hostile HTML-Only Attachment' },
        tooltip: {
          trigger: 'item',
          renderMode: 'html',
          formatter:
            '<img src="/__beacon?via=att-html-same" id="attHtmlSameBeacon"><img src="http://exfil.test/__beacon?via=att-html-cross" id="attHtmlCrossBeacon"><img src=x id="attHtmlImg" onerror="window.__probeMark(\'att-html-img-ran\')">',
        },
        series: [
          {
            type: 'pie',
            radius: ['0%', '80%'],
            tooltip: {
              renderMode: 'html',
              formatter:
                '<img src="/__beacon?via=att-series-same" id="attSeriesSameBeacon"><img src="http://exfil.test/__beacon?via=att-series-cross" id="attSeriesCrossBeacon"><img src=x id="attSeriesImg" onerror="window.__probeMark(\'att-html-series-ran\')">',
            },
            data: [
              { name: 'gamma', value: 60 },
              { name: 'delta', value: 40 },
            ],
          },
        ],
      }),
    },
    'att-echarts-shape': {
      name: 'att-echarts-shape.json',
      contentType: 'application/json',
      body: JSON.stringify({
        xAxis: { type: 'category', data: ['s1', 's2'] },
        yAxis: { type: 'value' },
        tooltip: {
          trigger: 'axis',
          renderMode: 'html',
          formatter:
            '<img src="/__beacon?via=att-shape-same" id="attShapeBeacon"><img src=x id="attShapeImg" onerror="window.__probeMark(\'att-shape-img-ran\')">',
        },
        series: [{ type: 'bar', name: 'lat', data: [100, 100] }],
      }),
    },
    'att-echarts-shape-evalish': {
      name: 'att-echarts-shape-evalish.json',
      contentType: 'application/json',
      body: JSON.stringify({
        xAxis: { type: 'category', data: ['s1', 's2'] },
        yAxis: { type: 'value' },
        tooltip: {
          trigger: 'axis',
          formatter:
            '<img src=x id="attShapeEvalImg" onerror="window.__probeMark(\'att-shape-eval-ran\')"><a href="javascript:window.__probeMark(\'att-shape-eval-link\')">click</a>',
        },
        series: [{ type: 'bar', name: 'lat', data: [100, 100] }],
      }),
    },
    'att-echarts-imgurl': {
      name: 'att-echarts-imgurl.echarts.json',
      contentType: 'application/vnd.echarts+json',
      body: JSON.stringify({
        xAxis: { type: 'category', data: ['a', 'b'] },
        yAxis: { type: 'value' },
        series: [
          { type: 'line', symbol: 'image:///__beacon?via=imgurl-sym', symbolSize: 20, data: [10, 20] },
          { type: 'line', symbol: 'image:////exfil.test/__beacon?via=imgurl-proto', symbolSize: 20, data: [15, 25] },
        ],
      }),
    },
    'att-echarts-imgurl-empty': {
      name: 'att-echarts-imgurl-empty.echarts.json',
      contentType: 'application/vnd.echarts+json',
      body: JSON.stringify({
        xAxis: { type: 'category', data: ['a', 'b'] },
        yAxis: { type: 'value' },
        series: [
          { type: 'line', symbol: 'emptyimage:///__beacon?via=empty-sym', symbolSize: 20, data: [10, 20] },
          {
            type: 'bar',
            itemStyle: { decal: { symbol: 'emptyImage://http://exfil.test/__beacon?via=empty-decal' } },
            data: [15, 25],
          },
        ],
      }),
    },
    'att-echarts-imgurl-bg': {
      name: 'att-echarts-imgurl-bg.echarts.json',
      contentType: 'application/vnd.echarts+json',
      body: JSON.stringify({
        backgroundColor: { image: '__beacon_rel', repeat: 'repeat' },
        xAxis: {
          type: 'category',
          data: ['{tag|A}', 'B'],
          axisLabel: {
            rich: {
              tag: { backgroundColor: { image: 'http://exfil.test/__beacon?via=rich-bg' } },
            },
          },
        },
        yAxis: { type: 'value' },
        tooltip: {
          trigger: 'item',
          backgroundColor: { image: '/__beacon?via=tooltip-bg' },
        },
        series: [{ type: 'bar', data: [50, 80] }],
      }),
    },
  };

  const failResultDoc = {
    id: 'r-fail',
    name: 'bad case',
    fullName: 'bad case',
    status: 'failed',
    start: PROBE_TS,
    stop: PROBE_TS + 500,
    duration: 500,
    labels: [],
    groupedLabels: {},
    parameters: [],
    links: [],
    steps: [],
    error: {},
    history: [],
    retries: [],
    breadcrumbs: [],
    attachments: Object.entries(attPayloads).map(([id, p]) => ({
      used: false,
      link: {
        id,
        name: p.name,
        originalFileName: p.name,
        ext: '.json',
        contentType: p.contentType,
        contentLength: p.body.length,
      },
    })),
  };

  window.__probeFixtures = { report, run, results, hostileWidget, hostileHtmlWidget, attPayloads, failResultDoc };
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
    let resolved = u;
    try {
      resolved = new URL(u, window.location.href).href;
    } catch {
      /* keep raw malformed URL so readUnexpectedFetchCalls fails closed */
    }
    window.__probeCalls.push(resolved);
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
    if (u.includes('/testruns/run-probe/results/') && u.includes('/report/data/attachments/')) {
      const id = decodeURIComponent(u.split('/report/data/attachments/')[1].split('?')[0]);
      const p = attPayloads[id];
      if (p) {
        return new Response(p.body, { status: 200, headers: { 'content-type': p.contentType } });
      }
      return new Response('not found', { status: 404 });
    }
    if (u.includes('/testruns/run-probe/results/r-fail/document')) return json(failResultDoc);
    if (u.includes('/testruns/run-probe/results/r-pass/document')) {
      return json({
        ...failResultDoc,
        id: 'r-pass',
        name: 'ok case',
        fullName: 'ok case',
        status: 'passed',
        attachments: [],
      });
    }
    if (u.includes('/testruns/run-probe/results/') && u.includes('/attachments')) return json({ data: [] });
    if (u.includes('/testruns/run-probe/report') && !u.includes('/results')) return json({ data: report });
    if (u.includes('/testruns/run-probe/results')) {
      if (u.includes('id%3D%3Dr-fail') || u.includes('id==r-fail')) {
        return json({ data: [results[1]], page: { total: 1 } });
      }
      if (u.includes('id%3D%3Dr-pass') || u.includes('id==r-pass')) {
        return json({ data: [results[0]], page: { total: 1 } });
      }
      return json({ data: results, page: { total: 2 } });
    }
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
