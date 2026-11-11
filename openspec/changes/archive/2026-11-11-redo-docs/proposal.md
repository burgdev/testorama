# Redo the documentation

## Owner ask (verbatim, 2026-11-11)

"Review the docu, it is too complicated and too much.
Refactor, redo it.

Remove all the specs in explanation.

See https://www.mintlify.com/library/developer-documentation-best-practices as help (dont ise mintlify as tool).

We should have a quick start/overview, guides, references (api, plugins, ..), something else?

Try to embed code directly, e.g. from examples.

Keep it user orientated, we also need to explain how to use the page (e.g. compare, defects, ...) But keep this short an precise.
We can then link from the web ui.

So docu is first for users, how web ui and tui works, how to upload tests, 2nd for self hoster, how to install it, cobfigure, and so ond and then developers, how to use api, write plugins and so on..

First define a good new docu structure, let it review by claude opus. Then write new docu.

Auto generate api and if possible plugin reference.
For api embed swagger or something similiar?
Check how other go projects (e.g. zitadel) do their api and code docu .."

## Research findings

Current state: 52 how-to guides, 13 explanation specs (1,808 lines, to be
REMOVED), architecture.md at 784 lines, ~22.7k total doc lines. Structure
is Diátaxis in name but bloated in practice - one nav of 70+ entries.

Mintlify best practices (fetched): structure by content type and task
(getting started / quickstart / task guides / API reference / concepts /
troubleshooting / changelog); ONE PURPOSE per page; quickstart is the
first page tried (ship a working result fast); generate the API reference
from the OpenAPI spec; runnable copy-paste code samples with real
responses; docs-as-code (reviewed with the code); AI-readable output.

Zitadel (Go, fetched): Get Started / Key Concepts / Use Cases (task
guides) / Deploy & Operate (self-hosting) / Architecture & Concepts /
APIs (REST+gRPC reference) / versioned docs. Self-hosting its own top
section - the same audience split the owner asked for.

Mechanics available: Zensical supports pymdownx snippets with base paths
OUTSIDE docs/ (embed examples/ files directly) and {% include %}; the
repo already generates api/openapi-v1.json (just openapi); config
schema goldens exist (schemas/config.latest.json) for config reference
generation.

## Owner round 2 (verbatim, 2026-11-11)

"No openspec references in the docu and examples. If needed update or
add/remove examples as well ..

Add a simple zitadel/testorama/postgres docker compose."

DECISIONS: (a) docs/ and examples/ carry ZERO openspec references -
that is internal process tooling, meaningless to users; grep-sweep and
clean (update or add/remove examples as the sweep demands); (b) a
SIMPLE docker compose with three services: zitadel (the OIDC identity
provider), testorama, and postgres - the complete self-hosting stack
demonstrating external auth, landing under examples/ and referenced by
the self-hosting docs.

## Owner round 3 (verbatim, 2026-11-11)

"Check also other go projects as example how to do.. docu needs to be
mobile friendly as well (swagger is not, but ithers, redoc and more) .."

DECISIONS: (a) more Go precedents researched (Gitea: plain-task
installation/admin split, one page per concern, their API reference is
a SWAGGER.JSON served at /api/swagger - the Zitadel + Mintlify set
already recorded; MinIO: Installation-by-platform -> Administration ->
Developers -> Operations -> Reference, the same audience ladder);
(b) MOBILE-FRIENDLY IS A HARD REQUIREMENT - Swagger UI is not
mobile-friendly (the owner checked); the explorer choice becomes
Scalar or ReDoc (both responsive by design; Scalar is the modern
pick, ReDoc the read-only classic); the generated-markdown API pages
are the PRIMARY reference (markdown renders fine on mobile - the
Zensical theme is responsive); the explorer is secondary and must
pass a mobile viewport check (the docs QA gate gains a 375px
screenshot pass).

## Owner round 4 (verbatim, 2026-11-11)

"Add also a lane with a proper review of the architecture, web ui and
tui (also visually, user friendly, accessibale, ..)"

DECISION: a full-product UX/architecture audit lane (claude-opus, plan
mode - the design reviewer) walking the LIVE demo on 0.0.0.0:8670:
the web UI (every surface: projects, runs, report, compare, defects,
dashboards, settings) AND the TUI (the terminal dashboard, keys +
views), judged visually (screenshots light+dark, desktop+375px),
for user-friendliness, accessibility (contrast, focus, keyboard,
screen-reader shape), and architecture coherence (nav/IA consistency,
the three-audience model in the product itself). Findings ranked
CRITICAL/MAJOR/MINOR - the standing fix-lane mandate (anything not
smooth gets a fix lane).

## Audit outcome (2026-11-11, claude-opus, evidence/ux-architecture-audit.md)

3 CRITICAL, 12 MAJOR, 11 minors, 5 TUI findings from 57 Playwright
captures (19 routes x light/dark x 1440/375) + live TUI walks. The
fix-wave order: A honest verdicts (C1: 0-result runs show PASSED -
product truth bug; M6 new/known derivation; T2 empty) -> B status
contrast + glyphs (M1 AA failures, M2 hue-only counters, M11 n-select
focus, M12 hit targets) -> C one shell (M4 two chrome grammars, M5
clipped tabs, M10 orphans, C2 bare 404) -> D mobile collapse (C3 top
bar + hscroll, M9 stacked defects) -> E readable charts + triage list
(M3 red-at-75% ring, M7 axes, M8 title truncation) -> F TUI triage
parity (T1 no defects view!, T2 RUN ids, T3-5) -> the minors sweep.
