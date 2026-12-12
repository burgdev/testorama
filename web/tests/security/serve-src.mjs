#!/usr/bin/env node
/**
 * serve-src.cjs — the run-6 mini transform-server, lifted in-tree
 * (openspec add-security-invariants layer 6; lineage:
 * audit-runner run-6 parent-tmp/feas/mini-serve-run6.cjs, chromium-only
 * per that run's CSP analysis).
 *
 * Serves the REAL web/src tree to a browser WITHOUT a vite build:
 * .vue via vue/compiler-sfc (+ tsc transpileModule for lang=ts), .ts
 * via tsc, .css as empty JS, bare imports resolved through
 * web/node_modules (pnpm layout) and rewritten to /nm/<realpath> URLs.
 * Loopback-only bind. The in-tree lift replaces run-6's store-import
 * materialization with a plain pnpm install (web/node_modules exists in
 * every dev/CI checkout — see README.md).
 *
 * CSP mode: env CSP=go|nginx|none (default go) — the EXACT shipped
 * shell header, read from the shipped sources at startup so the
 * standing assertion can never drift from them.
 *
 * /fixtures.js supplies the mock API (the hostile payloads under
 * test); fetch is patched by /probe-init.js BEFORE the app module
 * loads; observations POST to /probe-report.
 *
 * Usage: node serve-src.mjs <webdir> <port>
 */
'use strict';
import http from 'node:http';
import path from 'node:path';
import fs from 'node:fs';
import { createRequire } from 'node:module';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const webdir = path.resolve(process.argv[2] || path.join(here, '..', '..'));
const PORT = parseInt(process.argv[3] || '8899', 10);
const req = createRequire(path.join(webdir, 'package.json'));
const sfc = req('vue/compiler-sfc');
const ts = req('typescript');
const nmRoot = fs.realpathSync(path.join(webdir, 'node_modules'));
const publicDir = path.join(webdir, 'public');
const publicRoot = fs.existsSync(publicDir) ? fs.realpathSync(publicDir) : null;
// Vite defines import.meta.env at build time; native ESM leaves it undefined.
// Match probe-init.js's NODE_ENV: 'production' so dev-only console.warn guards
// stay silent while the app boots identically to the shipped bundle.
const PROD_IMPORT_META_ENV = '({DEV:false,PROD:true,MODE:"production",BASE_URL:"/",SSR:false})';

// The shipped CSP strings, read from the shipped sources (drift-free).
function shippedCSP() {
  const go = /const uiBaseCSP = ("(?:[^"\\]|\\.)*"(?:\s*\+\s*"(?:[^"\\]|\\.)*")*)/.exec(
    fs.readFileSync(path.join(webdir, '..', 'internal', 'server', 'routes_ui.go'), 'utf8'),
  );
  const nginx = /add_header Content-Security-Policy "([^"]+)" always;/.exec(
    fs.readFileSync(path.join(webdir, '..', 'docker', 'nginx-default.conf'), 'utf8'),
  );
  const evalGO = (m) => JSON.parse(m.replace(/"\s*\+\s*"/g, '')); // go string-literal concat (multi-line)
  return { go: go ? evalGO(go[1]) : null, nginx: nginx ? nginx[1] : null };
}
const shipped = shippedCSP();
const csp = process.env.CSP === 'none' ? null : (shipped[process.env.CSP] || shipped.go);

function mime(p) {
  if (p.endsWith('.js') || p.endsWith('.mjs') || p.endsWith('.cjs')) return 'text/javascript';
  if (p.endsWith('.css')) return 'text/css';
  if (p.endsWith('.html')) return 'text/html';
  if (p.endsWith('.json')) return 'application/json';
  if (p.endsWith('.svg')) return 'image/svg+xml';
  if (p.endsWith('.woff2')) return 'font/woff2';
  return 'application/octet-stream';
}

// rewrite bare/alias import specifiers in ESM source to /nm/ or /src/ URLs
// exports-aware ESM resolver (browser/import condition) walking node_modules
// up from the importing file, following the pnpm symlink layout.
function resolveEsm(spec, fromFile) {
  const parts = spec.split('/');
  const pkg = spec.startsWith('@') ? parts.slice(0, 2).join('/') : parts[0];
  const sub = spec.startsWith('@') ? parts.slice(2).join('/') : parts.slice(1).join('/');
  let dir = path.dirname(fromFile);
  const tried = [];
  for (;;) {
    const root = path.join(dir, 'node_modules', pkg);
    tried.push(root);
    if (fs.existsSync(root)) {
      const realRoot = fs.realpathSync(root);
      const pjPath = path.join(realRoot, 'package.json');
      let pj = null;
      try { pj = JSON.parse(fs.readFileSync(pjPath, 'utf8')); } catch { /* unreadable */ }
      if (pj) {
        const exp = pj.exports;
        if (exp) {
          const want = sub ? './' + sub : '.';
          let target = null;
          if (exp[want]) target = exp[want];
          else {
            for (const k of Object.keys(exp)) {
              if (k.endsWith('*') && want.startsWith(k.slice(0, -1))) {
                target = exp[k];
              }
            }
          }
          const pick = (t) => {
            if (typeof t === 'string') return t;
            if (t && typeof t === 'object') return (typeof t.import === 'string' && t.import) || (typeof t.module === 'string' && t.module) || (typeof t.browser === 'string' && t.browser) || (typeof t.default === 'string' && t.default) || null;
            return null;
          };
          let rel = null;
          if (target && typeof target === 'object' && !Array.isArray(target)) {
            for (const cond of ['import', 'module', 'browser', 'default']) {
              if (target[cond]) { rel = pick(target[cond]); if (rel) break; }
            }
          } else if (target === null) rel = null; // explicitly blocked subpath -> file fallback
          else rel = pick(target);
          if (rel) {
            const f = path.join(realRoot, rel.replace(/^\./, ''));
            if (fs.existsSync(f) && fs.statSync(f).isFile()) {
              // run-6's tslib workaround: CJS-bridge entries (a .js that
              // re-imports '../tslib.js') break browsers (no default
              // export); prefer an adjacent pure-ESM build when present.
              const c = fs.readFileSync(f, 'utf8');
              if (/^import .* from ["']\.\.[^"']+\.js["']/m.test(c.slice(0, 800))) {
                const es6 = path.join(path.dirname(f), path.basename(f, '.js') + '.es6.mjs');
                const mjs = path.join(realRoot, 'tslib.es6.mjs');
                for (const cand of [es6, mjs, f.replace(/\.js$/, '.mjs'), f.replace(/\.js$/, '.es6.js')]) {
                  if (fs.existsSync(cand) && fs.statSync(cand).isFile()) return cand;
                }
              }
              return f;
            }
            for (const ext of ['.js', '.mjs']) {
              if (fs.existsSync(f + ext)) return f + ext;
            }
          }
        }
        if (!exp || !sub) {
          const m = pj.module || pj.main || (pj.browser && typeof pj.browser === 'string' ? pj.browser : 'index.js');
          const f = path.join(realRoot, m);
          if (fs.existsSync(f)) return f;
        }
        for (const cand of [sub, sub + '.js', sub + '.mjs', sub + '/index.js', sub + '/index.mjs']) {
          if (!cand) continue;
          const f = path.join(realRoot, cand);
          if (fs.existsSync(f) && fs.statSync(f).isFile()) return f;
        }
      }
    }
    const parent = path.dirname(dir);
    if (parent === dir) break;
    dir = parent;
  }
  throw new Error('resolveEsm failed for ' + spec + ' from ' + fromFile + '; tried ' + tried.slice(0, 6).join(','));
}

function rewriteImports(code, fromFile) {
  const re = /(import|export)(\s*[^;'"]*?from\s*)(['"])([^'"]+)\3|(import\s*\(\s*)(['"])([^'"]+)\6|((?<![\w$.])import\s*)(['"])([^'"]+)\9/gm;
  return code.replace(re, (m, kw1, mid, q, spec, kw2, q2, spec2, kw3, q3, spec3) => {
    const s = spec !== undefined ? spec : (spec2 !== undefined ? spec2 : spec3);
    if (!s) return m;
    if (s.startsWith('http')) return m;
    if (s.startsWith('./') || s.startsWith('../') || s.startsWith('/')) {
      if (/\.(js|mjs|cjs|css|json|vue|svg|wasm)(\?|$)/.test(s)) return m;
      const base = s.startsWith('/') ? path.join(webdir, s) : path.resolve(path.dirname(fromFile), s);
      for (const ext of ['.js', '.mjs', '.ts', '.vue', '/index.js', '/index.mjs', '/index.ts', '.json', '.css']) {
        if (fs.existsSync(base + ext) && fs.statSync(base + ext).isFile()) {
          const nu = s + ext;
          if (spec !== undefined) return `${kw1}${mid}${q}${nu}${q}`;
          if (spec2 !== undefined) return `${kw2}${q2}${nu}${q2}`;
          return `${kw3}${q3}${nu}${q3}`;
        }
      }
      return m;
    }
    let out;
    if (s.startsWith('@/')) out = '/src/' + s.slice(2);
    else if (s === 'node:crypto') out = '/src/lib/nodeShims/crypto.ts'; // vite.config.ts browser alias
    else {
      try {
        const real = resolveEsm(s.replace(/\?.*$/, ''), fromFile);
        out = '/nm' + real;
      } catch { return m; }  
    }
    if (spec !== undefined) return `${kw1}${mid}${q}${out}${q}`;
    if (spec2 !== undefined) return `${kw2}${q2}${out}${q2}`;
    return `${kw3}${q3}${out}${q3}`;
  });
}

function tsTranspile(code, fname) {
  const out = ts.transpileModule(code, {
    compilerOptions: { module: ts.ModuleKind.ESNext, target: ts.ScriptTarget.ES2022, verbatimModuleSyntax: false, isolatedModules: true },
    fileName: fname,
  });
  return out.outputText;
}

const cache = new Map();
function transformVue(filename) {
  const source = fs.readFileSync(filename, 'utf8');
  const { descriptor } = sfc.parse(source, { filename });
  const id = 'd' + Buffer.from(filename).toString('base64url').slice(0, 12);
  let code = 'const _sfc_main = {};\n';
  let bindings;
  if (descriptor.script || descriptor.scriptSetup) {
    const s = sfc.compileScript(descriptor, { id, inlineTemplate: false, templateOptions: { compilerOptions: { mode: 'module' } } });
    bindings = s.bindings;
    let sc = s.content;
    const lang = (descriptor.scriptSetup && descriptor.scriptSetup.lang) || (descriptor.script && descriptor.script.lang) || 'js';
    if (lang === 'ts') sc = tsTranspile(sc, filename + '.ts');
    sc = sc.replace(/export default/, 'const _sfc_main =');
    code = sc + '\n';
  }
  if (descriptor.template) {
    const t = sfc.compileTemplate({ id, filename, source: descriptor.template.content, compilerOptions: { mode: 'module', bindingMetadata: bindings } });
    if (t.errors && t.errors.length) throw new Error('template errors in ' + filename + ': ' + t.errors.join('; ').slice(0, 300));
    let tcode = t.code;
    const scriptLang = (descriptor.scriptSetup && descriptor.scriptSetup.lang) || (descriptor.script && descriptor.script.lang) || 'js';
    if (scriptLang === 'ts') tcode = tsTranspile(tcode, filename + '.template.ts');
    code += '\n' + tcode + '\n_sfc_main.render = render;\n';
  }
  code += '\nexport default _sfc_main;\n';
  return code;
}

const server = http.createServer((reqq, res) => {
  const _end = res.end.bind(res);
  res.end = (...a) => { console.log('REQ', reqq.method, reqq.url, '->', res.statusCode); return _end(...a); };
  try {
    const url = new URL(reqq.url, 'http://x');
    let p = decodeURIComponent(url.pathname);
    if (p === '/' || p === '/index.html' || p.startsWith('/projects') || p.startsWith('/login') || p.startsWith('/settings') || p.startsWith('/storage') || p.startsWith('/spaces')) {
      res.writeHead(200, {
        'content-type': 'text/html',
        'cache-control': 'no-store',
        'x-content-type-options': 'nosniff',
        'referrer-policy': 'strict-origin-when-cross-origin',
        ...(csp ? { 'content-security-policy': csp } : {}),
      });
      res.end(`<!doctype html><html><head><meta charset="utf-8">
<title>security probe shell</title>
<style>
/* Minimal sizing for the chart surfaces (the transform server stubs
 * the app's CSS modules as empty — layout rules live there; the chart
 * containers need explicit height or echarts renders into 0px). */
.runtime, .runtime > div, [data-testid^="widget-"] { min-height: 300px; }
.wbody { height: 260px; }
.att-echarts-frame, .att-modal-echarts-frame { display: block; width: 100%; height: 300px; }
</style>
<script src="/env.js"></script>
<script src="/probe-init.js"></script>
</head><body><div id="app"></div>
<script type="module" src="/src/main.ts"></script>
</body></html>`);
      return;
    }
    if (p === '/env.js') {
      res.writeHead(200, { 'content-type': 'text/javascript', 'cache-control': 'no-store' });
      res.end('window.__TESTORAMA_RUNTIME_ENV__ = { apiUrl: "", reportUrl: "" };');
      return;
    }
    if (p === '/probe-init.js') {
      res.writeHead(200, { 'content-type': 'text/javascript', 'cache-control': 'no-store' });
      res.end(fs.readFileSync(path.join(here, 'probe-init.js'), 'utf8'));
      return;
    }
    if (p === '/probe-report') {
      let body = '';
      reqq.on('data', (c) => { body += c; });
      reqq.on('end', () => { console.log('OBSERVATION ' + body); res.writeHead(204); res.end(); });
      return;
    }
    if (p === '/__csp') {
      // the harness reads the SERVED policy for its standing assertion.
      res.writeHead(200, { 'content-type': 'application/json' });
      res.end(JSON.stringify({ served: csp, mode: process.env.CSP || 'go', shipped }));
      return;
    }
    if (p.startsWith('/nm/')) {
      const real = p.slice(3).split('?')[0];
      // Sandbox (review fix 9, tightened in fix-security-browser-suite):
      // /nm/ maps strictly into the resolved web/node_modules directory —
      // supports symlinked lane node_modules while refusing any resolved
      // path outside node_modules (e.g. /nm/etc/passwd, /nm/<webdir>/package.json).
      let realp = null;
      try { realp = fs.realpathSync(path.resolve(real)); } catch { /* fallthrough */ }
      if (!realp || !realp.startsWith(nmRoot + path.sep)) {
        console.log('NM-SANDBOX-REFUSED', real);
        res.writeHead(403); res.end('forbidden'); return;
      }
      if (!fs.existsSync(realp) || !fs.statSync(realp).isFile()) { res.writeHead(404); res.end('nf'); return; }
      if (/\.css$/.test(real)) {
        // CSS-as-module: the browser refuses text/css module scripts;
        // styling is irrelevant to the security regressions (serve an
        // empty JS module, exactly like the /src/ branch).
        res.writeHead(200, { 'content-type': 'text/javascript', 'cache-control': 'no-cache', 'x-content-type-options': 'nosniff' });
        res.end('export default {};');
        return;
      }
      // tslib CJS-bridge neutralization (run-6's workaround, serve
      // side): the package's modules/index.js default-imports the UMD
      // tslib.js, which browsers cannot load as ESM. Serve a synthetic
      // ESM bridge over the pure-ESM tslib.es6.js instead — named
      // exports flow through, default becomes the namespace (the same
      // shape the CJS bridge provided).
      const isTslibBridge = /\/[\w@.-]+\/node_modules\/tslib\/modules\/index\.js$/.test(realp)
      const isTslibUMD = /\/[\w@.-]+\/node_modules\/tslib\/tslib\.js$/.test(realp)
      if (isTslibBridge || isTslibUMD) {
        const dir = path.dirname(realp)
        const es6 = path.join(dir, isTslibBridge ? '..' : '.', 'tslib.es6.js')
        if (fs.existsSync(es6)) {
          const rel = isTslibBridge ? '../tslib.es6.js' : './tslib.es6.js'
          const shim = `import * as t from '${rel}';\nexport * from '${rel}';\nexport default t;\n`
          res.writeHead(200, { 'content-type': 'text/javascript', 'cache-control': 'no-cache', 'x-content-type-options': 'nosniff' });
          res.end(shim);
          return;
        }
      }
      let buf = fs.readFileSync(realp);
      if (/\.(mjs|js)$/.test(realp)) {
        try {
          const key = 'nm:' + realp;
          if (!cache.has(key)) {
            let code = buf.toString('utf8');
            // UMD-to-ESM wrap (run-6's interactjs class): packages that
            // ship UMD-only (module/main -> dist/*.min.js, no ESM export)
            // cannot load as browser modules. Provide the CJS globals the
            // UMD factory wants, then export the factory's result.
            const head = code.slice(0, 2000);
            if (/typeof exports|module\.exports/.test(head) && !/^export /m.test(head)) {
              code = `const module = { exports: {} }; const exports = module.exports;\n${code}\nexport default module.exports;\n`;
            }
            cache.set(key, rewriteImports(code, realp));
          }
          buf = cache.get(key);
        } catch { /* serve raw */ }
      }
      res.writeHead(200, { 'content-type': mime(realp), 'cache-control': 'no-cache', 'x-content-type-options': 'nosniff' });
      res.end(buf);
      return;
    }
    if (p.startsWith('/src/')) {
      const rel = p.slice(1).split('?')[0];
      let real = path.join(webdir, rel);
      if (!fs.existsSync(real)) {
        for (const cand of [rel + '.ts', rel + '.js', rel + '.vue', path.join(rel, 'index.ts'), path.join(rel, 'index.js')]) {
          const c = path.join(webdir, cand);
          if (fs.existsSync(c) && fs.statSync(c).isFile()) { real = c; break; }
        }
      }
      if (!fs.existsSync(real) || !fs.statSync(real).isFile()) { res.writeHead(404); res.end('nf'); return; }
      let code;
      if (real.endsWith('.vue')) {
        if (!cache.has(real)) cache.set(real, transformVue(real));
        code = cache.get(real);
      } else if (real.endsWith('.ts')) {
        code = tsTranspile(fs.readFileSync(real, 'utf8'), real);
      } else if (real.endsWith('.css')) {
        code = 'export default {};';
      } else {
        res.writeHead(200, { 'content-type': mime(real), 'cache-control': 'no-cache', 'x-content-type-options': 'nosniff' });
        res.end(fs.readFileSync(real));
        return;
      }
      code = code.replace(/\bimport\.meta\.env\b/g, PROD_IMPORT_META_ENV);
      code = rewriteImports(code, real);
      res.writeHead(200, { 'content-type': 'text/javascript', 'cache-control': 'no-store', 'x-content-type-options': 'nosniff' });
      res.end(code);
      return;
    }
    if (publicRoot) {
      const candidate = path.resolve(publicRoot, p.replace(/^\/+/, ''));
      let pubReal = null;
      try { pubReal = fs.realpathSync(candidate); } catch { /* not found */ }
      if (pubReal && pubReal.startsWith(publicRoot + path.sep) && fs.statSync(pubReal).isFile()) {
        res.writeHead(200, { 'content-type': mime(pubReal), 'cache-control': 'no-cache', 'x-content-type-options': 'nosniff' });
        res.end(fs.readFileSync(pubReal));
        return;
      }
    }
    res.writeHead(404); res.end('nf');
  } catch (e) {
    console.error('SRV-ERR', reqq.url, String(e).slice(0, 300));
    res.writeHead(500); res.end('err');
  }
});
server.listen(PORT, '127.0.0.1', () => console.log('listening http://127.0.0.1:' + PORT + ' csp=' + (csp ? csp.slice(0, 60) + '…' : 'NONE')));
