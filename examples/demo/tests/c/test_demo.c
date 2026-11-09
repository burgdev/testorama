/*
 * test_demo.c — the Testorama C example runner (examples/c — openspec:
 * add-example-suites).
 *
 * A minimal runner around allure_emit.h: no framework, no dependency —
 * the case table below drives the whole suite. It emits the python
 * parity palette (examples/python/test_demo.py):
 *
 *     3 stable passes ............ login succeeds (JSON attachment),
 *                                  search returns results (text log),
 *                                  cart export csv (CSV attachment)
 *     1 failed ................... checkout total is summed
 *     1 broken ................... payment gateway is reachable
 *     1 skipped .................. preview dashboard (behind a flag)
 *     1 flaky .................... search index is fresh — a retry
 *                                  chain: attempt 1 fails, attempt 2
 *                                  passes (same historyId → flaky=1)
 *     6 parameterized ........... login matrix [chromium|firefox ×
 *                                  alice|bob|carol] — exactly one combo
 *                                  (firefox x bob) fails
 *
 *     => 13 cases, 14 result files in .allure-results/ (gitignored).
 *        The runner EXITS NON-ZERO on purpose — the failure palette is
 *        the feature.
 *
 * Build + run:  make  (or just examples c). Deterministic: ids are
 * derived from case identities, so every run writes the same report.
 */

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "allure_emit.h"

#define LABELS(...) (const al_pair[]){ __VA_ARGS__, {NULL, NULL} }
#define PARAMS(...) (const al_pair[]){ __VA_ARGS__, {NULL, NULL} }
#define ATTS(...) (const al_attachment[]){ __VA_ARGS__, {NULL, NULL, NULL, NULL} }

/* --- tiny fakes: self-contained, no network -------------------------------- */
/* The shared epic/feature/story labels every case carries (python
 * parity: @allure.epic("Demo") + feature/story decorators). */
#define DEMO_LABELS(feature_name, story_name, sev)                            \
    LABELS({"epic", "Demo"},                                                  \
           {"feature", (feature_name)},                                       \
           {"story", (story_name)},                                           \
           {"severity", (sev)},                                               \
           {"language", "c"},                                                 \
           {"framework", "minimal runner"})

/* --- tiny fakes: self-contained, no network -------------------------------- */

static int fake_login_ok(const char *user) { return strcmp(user, "nobody") != 0; }

static long fake_total_cents(void) {
    /* Deliberately wrong (forgets qty): the checkout case asserts the
     * correct expectation and fails — that failure is a feature. */
    return 4999 + 899;
}

/* --- the runner -------------------------------------------------------------- */

static int failures = 0;

static void emit_case(const al_case *c) {
    printf("  %-6s %s\n", c->status, c->name);
    if (strcmp(c->status, "failed") == 0 || strcmp(c->status, "broken") == 0) {
        failures++;
    }
    allure_emit(c);
}

int main(void) {
    const char *results = getenv("C_ALLURE_DIR");
    if (!results || !*results) results = ".allure-results";
    allure_begin(results);

    /* --- stable passes --------------------------------------------------- */

    emit_case(&(al_case){
        .name = "login succeeds",
        .full_name = "Demo > Authentication > login succeeds",
        .status = "passed",
        .labels = DEMO_LABELS("Authentication", "Password login", "blocker"),
        .attachments = ATTS({"login-response.json",
                             "{\"user\": \"alice\", \"ok\": true, \"ttl_s\": 60}\n",
                             "application/json", "json"}),
    });

    emit_case(&(al_case){
        .name = "search returns results",
        .full_name = "Demo > Catalog > search returns results",
        .status = "passed",
        .labels = DEMO_LABELS("Catalog", "Search", "critical"),
        .attachments = ATTS({"search-timeline.txt",
                             "GET /api/search?q=coffee — 200 OK (12ms)\n"
                             "GET /api/search/suggest — 200 OK (3ms)\n",
                             "text/plain", "txt"}),
    });

    emit_case(&(al_case){
        .name = "cart export csv",
        .full_name = "Demo > Cart > cart export csv",
        .status = "passed",
        .labels = DEMO_LABELS("Cart", "CSV export", "minor"),
        .attachments = ATTS({"cart-export.csv",
                             "sku,title,qty,price_cents\n"
                             "SKU-0,coffee grinder,1,4999\n"
                             "SKU-1,coffee filters,2,899\n",
                             "text/csv", "csv"}),
    });

    /* --- failed: assertion mismatch -------------------------------------- */

    long expected = 6797; /* qty * price, summed — see fake_total_cents */
    long actual = fake_total_cents();
    char checkout_msg[128];
    snprintf(checkout_msg, sizeof checkout_msg,
             "checkout total %ld != expected %ld (qty ignored?)", actual, expected);
    emit_case(&(al_case){
        .name = "checkout total is summed",
        .full_name = "Demo > Checkout > checkout total is summed",
        .status = actual == expected ? "passed" : "failed",
        .message = actual == expected ? NULL : checkout_msg,
        .labels = DEMO_LABELS("Checkout", "Totals", "critical"),
        .attachments = ATTS({"checkout-debug.log",
                             "expected_total_cents=6797\nactual_total_cents=5898\n"
                             "cart_qty_ignored=true\n",
                             "text/plain", "txt"}),
    });

    /* --- broken: unexpected error ---------------------------------------- */

    emit_case(&(al_case){
        .name = "payment gateway is reachable",
        .full_name = "Demo > Payments > payment gateway is reachable",
        .status = "broken",
        .message = "payment-gateway: connection refused (sandbox down)",
        .labels = DEMO_LABELS("Payments", "Gateway health", "critical"),
    });

    /* --- skipped: behind a flag ------------------------------------------ */

    emit_case(&(al_case){
        .name = "preview dashboard",
        .full_name = "Demo > Preview > preview dashboard",
        .status = "skipped",
        .message = "preview dashboard behind C_ENABLE_PREVIEW=1 "
                   "(skips otherwise — on purpose)",
        .labels = DEMO_LABELS("Preview", "Preview", "trivial"),
    });

    /* --- flaky: a retry chain (same full_name → same historyId) ---------- */

    emit_case(&(al_case){
        .name = "search index is fresh",
        .full_name = "Demo > Catalog > search index is fresh",
        .status = "failed",
        .message = "search index stale (simulated flake: deterministic "
                   "strike, attempt 1)",
        .labels = DEMO_LABELS("Catalog", "Index freshness", "normal"),
    });
    emit_case(&(al_case){
        .name = "search index is fresh",
        .full_name = "Demo > Catalog > search index is fresh",
        .status = "passed",
        .message = "",
        .labels = DEMO_LABELS("Catalog", "Index freshness", "normal"),
        .attachments = ATTS({"index-probe.txt",
                             "probe attempt 2: idx_age_s=45\n",
                             "text/plain", "txt"}),
    });

    /* --- parameterized matrix: 2 browsers × 3 users, one failing combo ---
     * ALLURE_ID per variant keeps the six cases distinct (python parity:
     * allure.dynamic.id — the stable-key chain's first hit). */

    static const char *browsers[] = {"chromium", "firefox"};
    static const char *users[] = {"alice", "bob", "carol"};
    char name[64], full[96], id[80];
    for (int b = 0; b < 2; b++) {
        for (int u = 0; u < 3; u++) {
            snprintf(name, sizeof name, "login matrix [%s|%s]", browsers[b], users[u]);
            snprintf(full, sizeof full, "Demo > Authentication > %s", name);
            snprintf(id, sizeof id, "demo-login-matrix-%s-%s", browsers[b], users[u]);
            int ok = fake_login_ok(users[u]);
            int combo_fails = strcmp(browsers[b], "firefox") == 0 && strcmp(users[u], "bob") == 0;
            char msg[128] = "";
            if (combo_fails) {
                snprintf(msg, sizeof msg,
                         "firefox x bob: session cookie missing for %s on %s",
                         users[u], browsers[b]);
            }
            emit_case(&(al_case){
                .name = name,
                .full_name = full,
                .status = (!combo_fails && ok) ? "passed" : "failed",
                .message = combo_fails ? msg : NULL,
                .params = PARAMS({"browser", browsers[b]}, {"user", users[u]}),
                .labels = LABELS({"epic", "Demo"},
                                 {"feature", "Authentication"},
                                 {"story", "Cross-browser login matrix"},
                                 {"severity", "normal"},
                                 {"ALLURE_ID", id},
                                 {"language", "c"},
                                 {"framework", "minimal runner"}),
            });
        }
    }

    allure_finish();
    printf("c-suite: 13 cases (%d failing) → %u result files in %s/\n",
           failures, allure_case_count(), results);
    return failures ? 1 : 0;
}
