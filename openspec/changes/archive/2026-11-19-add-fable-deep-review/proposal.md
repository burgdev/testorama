# Proposal: add-fable-deep-review (the full-app deep dive with fable)

## Why (owner ruling, verbatim — 2026-11-13)

> "I can currently use fable, show him everything (code and
> screenshots of each page), explain the idea of the project and so
> on. Keep it in separate useful blocks, a subagent with fable should
> then review everything, iterate until it is happy with any detail
> you show him. As saig, important is code, archirecture, security,
> performance! and especially also design and usability of users
> (keep it simple, but give advanded feature if needed). Make it a
> really deep dive review of the full app, web, tui, cli and so on.
> Plan it first well what and how to review it, let the plan review
> by opus and then give everything to claude fable."

> "You create scripts e.g. for taken all the screeshots if needed.
> Show him as many screenshots as needed. Make sure to check light
> and dark versions."

> "We should also start to make it mobile friendly which sometimes
> need a refeactor of the web ui. Make sure it works well on desktop,
> it is okay if functionality is reduces on mobile, but everything
> needs to be visible. Ask fable how to do it when needed .."

## The program

1. THE PLAN (this change's review-plan.md): the review blocks, the
   evidence pack (code zones + screenshot sweeps), the iteration
   protocol — reviewed by opus before execution
2. THE EVIDENCE: scripts/screenshot-sweep.mjs captures every route,
   light + dark, desktop (1440) + mobile (390) viewports
3. THE REVIEW: fable lanes, one block at a time, each receiving the
   project context + code zone + screenshots; iterate (findings →
   fix/response → re-show) until fable is happy per block
4. THE FINDINGS: each block's findings become fix lanes (the normal
   pipeline: review → fix → verify)
5. MOBILE: fable's mobile strategy first (the block-2 question),
   then the refactor lanes; desktop stays first-class, mobile may
   reduce functionality but never hides content
