# The More sheet's Preferences door, the anonymous prefs pass, and the settings mobile fix

## Why (the owner, 2026-11-23, verbatim)

1. "I want a preferences menu entry as well .."
2. "I am not logged in, basic localstorage prefs should be support."
3. "Settings are not rendered correct on mobile, let this fix"
4. (the earlier report on the same day) "I dont see it" — the
   Preferences link added in R1 lives only in the identity menu
   (App.vue's userMenu behind the person chip inside the More sheet's
   sheet-extra), so on mobile it is undiscoverable.

## What Changes

1. **THE MORE-SHEET ENTRY** (asks 1 + 4): a visible Preferences row in
   the More sheet's main list — after Settings (between it and the
   sheet's bottom), the same BottomTab row grammar as Milestones /
   Storage / Settings — for EVERY auth state (anonymous included: the
   page + the local bucket are the whole point). The identity-menu
   entry stays (desktop parity). Icon: the person glyph (`user`) — the
   personal-home noun the identity cluster below the row already
   carries; the gear stays Settings' alone (two gears in one list
   would misread as duplicates). The More tab's aria-label names it.
2. **THE ANONYMOUS PATH VERIFIED** (ask 2): signed-out pref writes
   persist through the `local` bucket (localStorage), no `/me/prefs`
   call is issued (the store gates sync on login sessions), and the
   sync line reads "Saved in this browser". Verified end-to-end at 390
   (theme toggle, reload persistence, network log, the sync line).
3. **THE SETTINGS MOBILE FIX** (ask 3), diagnosed live at 390:
   - the Report defaults "Default group by" NSelect ships an inline
     `width: 260px` — with the 120px label + 12px gap it needs 392px
     inside a 366px column: the control clips 14px past the viewport
     (measured right edge 404 at width 390). Fixed with the house
     compact pattern (LinkTypesEditor's cited basis): the row wraps at
     ≤640 with the label taking its own line, the select fills the
     width; `max-width: 100%` everywhere so no raw width can overflow.
   - the SettingsView topic list stacks VERTICALLY at every compact
     width: `.nav-item { width: 100% }` defeats the intended
     ≤1023 chip-wrap row (flex-direction: row + wrap already written).
     Fixed: content-sized chips at ≤1023; at ≤640 the rail becomes the
     horizontal scroller grammar the sibling PreferencesView ratified
     (its cited @media block), the scope caption hiding like the
     prefs rail's eyebrows.
   - the scope row's project/space NSelects ship inline `width: 220px`
     (dead space to their right at 390): classed, and at ≤640 the
     select takes its own full-width line (the wrap pattern again).
4. **Visual verification** (sonnet tier per the dispatch): the More
   sheet, /preferences and /settings at 390, light + dark, before /
   after pairs into `_work/mobile-prefs-settings/`.

## Zone

`web/src/App.vue` (the More sheet rows), `web/src/components/nav/BottomBar.vue`
(if needed), `web/src/views/SettingsView.vue` + the settings components'
compact styles, `web/src/components/settings/ReportDefaultsForm.vue`.
Not touched: defects/**, report/** (the concurrent phase-E lanes own them).

## Impact

No spec deltas (pure fix lane over add-settings-redesign's surfaces);
screenshot evidence in `_work/mobile-prefs-settings/`.
