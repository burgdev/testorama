# The defect icon/badge system + one entity-icon law

## Why (the owner, 2026-11-22, verbatim)

"Show numbered badge (and dots in mobile view) for Defects Open and
Suggestions (two separate, with the same color as in the defect view).
Why this suggestion icon? It is the same for the setup, isnt it?
Check all the icons for a defect (and badge style) -> suggestion,
open, fixed (wait verify), closed: fixed. There is not good 'system'.
Let it review by ux agent with suggestion how to to it properly ..
Also make sure to use always the same icons for e.g. Test runs, Test
case and so on. E.g. in the defect tab test runs and test cases are
different compare to the main menu (use the one from the main menu)"

## What Changes

1. THE NAV BADGES: Defects carries TWO numbered badges — Open
   (open-state count, the defect view's open color) and Suggestions
   (the suggestion count, its color); mobile collapses to two dots in
   the same colors. (Today: one mixed dot.)
2. THE DEFECT LIFECYCLE ICON SYSTEM (the designer's audit + ruling):
   every state — suggestion, open/new, known, fixed (waiting
   verify), closed:fixed, invalid/muted — gets ONE icon + badge style
   from a coherent system (shape families, not arbitrary glyphs; the
   suggestion icon must stop colliding with the setup/gear glyph);
   the states' colors follow the defect view's tone law.
3. THE ENTITY-ICON LAW: one icon per entity EVERYWHERE — Test runs,
   Test cases, Defects, Dashboards use the MAIN MENU's icons as the
   canonical registry (the defect tab's run/case icons adopt them);
   the registry is one map (the design system's glyph vocabulary) all
   surfaces read; drift becomes impossible (a lint/law pin).
4. Implementation: the designer rules first (the audit of every
   current icon/badge site with screenshots), zai applies, the visual
   verification (sonnet tier) checks every surface.

## The oracle

Every lifecycle state's icon+badge rendered in one table (both
themes); the nav badges desktop+390; the entity icons identical
nav ↔ defect tabs ↔ everywhere (a pin).
