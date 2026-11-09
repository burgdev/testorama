// test_demo.mjs — the Testorama JS example suite (examples/demo/tests/js —
// openspec: add-example-suites).
//
// The python parity palette (examples/demo/tests/python/test_demo.py): 13 items —
//
//     3 stable passes ............ login succeeds, search returns results,
//                                  cart export csv (nested steps)
//     1 failed (assertion) ....... checkout total is summed
//     1 broken (RuntimeError) .... payment gateway is reachable
//     1 skipped .................. preview dashboard (behind a flag)
//     1 flaky (retry) ............ search index is fresh (seeded: the
//                                  first attempt strikes, the retry
//                                  passes — one retry chain, flaky=1)
//     6 parameterized ........... login matrix [chromium|firefox ×
//                                  alice|bob|carol] — exactly one combo
//                                  (firefox x bob) fails
//
//     => 13 test items: 9 passed, 2 failed, 1 broken, 1 skipped (+1
//        flaky in Testorama: retry attempts disagree) — 14 result
//        files (the flaky test writes one per attempt).
//
// Attachments: text and JSON (the report viewer renders both). Run:
//
//     node --test --test-isolation=none \
//          --test-reporter=./lib/allure_reporter.mjs test_demo.mjs
//
// (or `npm test` / `just examples js`). Results land in
// .allure-results/ (gitignored). The suite EXITS NON-ZERO on purpose —
// the failure palette is the feature. JS_SEED (or DEMO_SEED) reseeds
// the flaky draw; the default (8) is the deterministic strike-then-pass.
// (python parity: DEMO_SEED=3 does the same for examples/demo/tests/python.)

import assert from 'node:assert/strict';

import { test, describe } from './lib/allure.mjs';
import {
  allureId,
  attach,
  epic,
  feature,
  label,
  owner,
  parameter,
  seededRng,
  severity,
  step,
  story,
  tag,
  withRetries,
} from './lib/allure.mjs';

const rng = seededRng();

// --- tiny fakes: the suite is self-contained, no network, no sleeps --

function fakeLogin(user, credential) {
  // Fake auth for a self-contained demo; not a real secret.
  return { user, ok: credential === 'hunter2-demo' };
}

function fakeSearch(query) {
  const catalog = ['coffee grinder', 'coffee filters', 'espresso cups'];
  return catalog
    .filter((item) => item.includes(query))
    .map((item, i) => ({ sku: `SKU-${i}`, title: item }));
}

function fakeCart() {
  return [
    { sku: 'SKU-0', title: 'coffee grinder', qty: 1, price_cents: 4999 },
    { sku: 'SKU-1', title: 'coffee filters', qty: 2, price_cents: 899 },
  ];
}

function fakeTotalCents(cart) {
  // Deliberately wrong (forgets qty): the checkout test asserts the
  // correct expectation and fails — that failure is a feature.
  return cart.reduce((sum, item) => sum + item.price_cents, 0);
}

// --- stable passes ----------------------------------------------------

describe('Demo', () => {
  describe('Authentication', () => {
    test('login succeeds', () => {
      epic('Demo');
      feature('Authentication');
      story('Password login');
      severity('blocker');
      owner('demo-team');
      tag('metrics', 'smoke', 'critical-path', 'auth', 'regression');

      const session = fakeLogin('alice', 'hunter2-demo');
      attach('login-response.json', { user: session.user, ok: session.ok, ttl_s: 60 }, 'application/json');
      label('env', 'staging'); // per-test env label — group_by=label.env demo
      assert.equal(session.ok, true);
    });

    // The parameterized matrix: 2 browsers × 3 users, one failing
    // combo — ALLURE_ID per variant keeps the six cases distinct
    // (python parity: allure.dynamic.id).
    for (const browser of ['chromium', 'firefox']) {
      for (const user of ['alice', 'bob', 'carol']) {
        test(`login matrix [${browser}|${user}]`, () => {
          epic('Demo');
          feature('Authentication');
          story('Cross-browser login matrix');
          severity('normal');
          allureId(`demo-login-matrix-${browser}-${user}`);
          parameter('browser', browser);
          parameter('user', user);

          const session = fakeLogin(user, 'hunter2-demo');
          assert.equal(session.ok, true);
          if (`${browser}|${user}` === 'firefox|bob') {
            assert.fail(`firefox x bob: session cookie missing for ${user} on ${browser}`);
          }
        });
      }
    }
  });

  describe('Catalog', () => {
    test('search returns results', () => {
      epic('Demo');
      feature('Catalog');
      story('Search');
      severity('critical');
      tag('metrics', 'search', 'read-path');

      const hits = fakeSearch('coffee');
      assert.equal(hits.length, 2); // grinder + filters; espresso cups does not match

      attach('search-response.json', { query: 'coffee', results: hits }, 'application/json');
      attach(
        'search-timeline.txt',
        'GET /api/search?q=coffee — 200 OK (12ms)\nGET /api/search/suggest — 200 OK (3ms)\n',
        'text/plain',
      );
    });

    test('search index is fresh', async () => {
      epic('Demo');
      feature('Catalog');
      story('Index freshness');
      severity('normal');
      tag('metrics');

      // Seeded flake: attempt 1 strikes (the < 0.3 draw at seed 8),
      // the retry passes — withRetries records the failed attempt so
      // the reporter emits a retry chain (flaky in Testorama).
      await withRetries(2, (attempt) => {
        attach(`index-probe-attempt-${attempt}.txt`, `probe attempt ${attempt}: idx_age_s=301\n`, 'text/plain');
        const strike = rng() < 0.3;
        assert.ok(!strike, `search index stale (simulated flake: seeded draw < 0.3, attempt ${attempt})`);
      });
    });
  });

  describe('Cart', () => {
    test('cart export csv', async () => {
      epic('Demo');
      feature('Cart');
      story('CSV export');
      severity('minor');
      tag('metrics');

      const cart = fakeCart();
      const rows = ['sku,title,qty,price_cents', ...cart.map((i) => `${i.sku},${i.title},${i.qty},${i.price_cents}`)];

      // A real nested step tree — the report viewer renders step trees.
      await step('open the cart export dialog', async () => {
        await step('navigate to the cart page', () => {
          attach('nav-log.txt', 'GET /cart — 200 OK (12ms)\n', 'text/plain');
        });
        await step("click 'Export CSV'", () => {});
      });
      await step('verify the export', async () => {
        await step('parse the rows', () => {});
        await step('check the header line', () => {});
      });

      attach('cart-export.csv', rows.join('\n') + '\n', 'text/csv');
      assert.equal(rows.length, cart.length + 1); // header + rows
    });
  });

  describe('Checkout', () => {
    test('checkout total is summed', () => {
      epic('Demo');
      feature('Checkout');
      story('Totals');
      severity('critical');

      const cart = fakeCart();
      const expected = cart.reduce((sum, item) => sum + item.qty * item.price_cents, 0); // 6797
      const actual = fakeTotalCents(cart); // 5888: qty ignored
      attach(
        'checkout-debug.log',
        `cart=${JSON.stringify(cart)}\nexpected_total_cents=${expected}\nactual_total_cents=${actual}\n`,
        'text/plain',
      );
      assert.equal(actual, expected, `checkout total ${actual} != expected ${expected} (qty ignored?)`);
    });
  });

  describe('Payments', () => {
    test('payment gateway is reachable', () => {
      epic('Demo');
      feature('Payments');
      story('Gateway health');
      severity('critical');

      // Simulates an infrastructure error — lands as `broken` (not
      // `failed`): a non-assertion throw, classified by the reporter.
      throw new Error('payment-gateway: connection refused (sandbox down)');
    });
  });

  describe('Preview', () => {
    // t.skip() INSIDE the body (not the { skip } option): the body runs,
    // so the labels land on the result — python parity, where the
    // skipped test still carries its decorators.
    test('preview dashboard', (t) => {
      epic('Demo');
      feature('Preview');
      severity('trivial');
      t.skip('preview dashboard behind JS_ENABLE_PREVIEW=1 (skips otherwise — on purpose)');
      assert.ok(true);
    });
  });
});
