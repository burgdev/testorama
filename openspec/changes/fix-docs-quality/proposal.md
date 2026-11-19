# Docs quality: the Opus findings

## Why (the owner, 2026-11-19, verbatim)

"Let opus review the docu if it is good. Well structured and not too
complicated."

## The Opus verdict (all 42 pages read, HEAD 326ea6e1)

- Well structured? **Mostly yes** (the three-path landing, the Send
  results table, the Reference split, Troubleshooting are good).
- Not too complicated? **No — too complicated**: pages pack in every
  guarantee and edge case; the tone is spec-like (house jargon: "rides",
  "honestly", "laws", "lanes", "seams", "planes", "by construction").
- One real journey hole: the Host-it path dead-ends — no page connects
  auth-on to a CI key.

## Fix-first (the review's rank, verbatim-adjacent)

1. WRITE "Set up for your team" (Self-hosting, after Install): auth
   none->keys, the bootstrap admin token, the first user, mint a CI
   key with upload scope, one curl upload check, the CI secret.
2. REBUILD CI around testo run (the page calls it THE default but
   every recipe uses testo.sh): per system one complete testo run job
   (binary download + API-key secret), testo.sh as fallback. Fix the
   concrete bugs: the your-org placeholder (the repo is burgdev), the
   false live:true claim (the upload runs after the tests — nothing is
   live), the GitLab script that lives in OUR repo not the user's.
3. FIX THE QUICK-START RERUN: reuse of ref local#1 appends to the same
   run — the page promises cross-run history; tell readers -R local#2.
   The alias detour moves out of the critical path (./testorama
   directly; the alias later); the --space paragraph moves out.
4. FILL OR HIDE the dead pages: the glossary placeholder (fold
   Concepts in, or drop from the sidebar); the four empty changelog
   pages collapse to the CHANGELOG link; the lowercase generated
   titles (front-matter title: on the wrappers; "CLI reference").
5. SIMPLIFY the four heaviest guides (Test runs, Compare, Defects,
   Quick start): a short "What this is for" opening; the details/
   edge cases under "Advanced"; restructure Compare around tasks.
6. THE REST: the sentence-level bugs (the broken S3 sentence, the
   duplicated nearest-match, the stray comma, the hard-coded
   api-reference URL, just openapi in user pages); the Concepts
   vocabulary gaps (Space!, milestone, mute, suggestion, verdict);
   the Allure 3 story unified; the team-tier stack contradiction;
   the upgrade example (ghcr pull first); the internal jargon sweep;
   the config generator's openspec-name leaks; the smaller IA moves
   (spaces/virtual projects out of settings, metric history out of
   dashboards, quality gates their own page).

## Capabilities

documentation: the handbook reads as a guide (simple first, advanced
under Advanced), the Host-it journey completes (auth to CI key), and
every shipped page carries real content.
