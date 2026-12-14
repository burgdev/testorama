# Proposal: fix-compare-unified (the three compare modes, one architecture)

## Why (owner, verbatim — the full request)

> "Has many matrix versions, but I dont see any batch with the number of
> different versions. Also if I have a test without matrix it is not
> disabled until I click Matrix."

> "I dont need to see the test name (it is always the same), but the
> different parameters, and optional labels (like I can select in
> history)."

> "Then add the compare button (vs) in front and better visible, use an
> icon and on hover show compare or something (do the same change for
> history and other compare locations)."

> "Another issues is that the tabs are not in the url, for example if I
> open a compare side and go back (browser back) I am on the summary
> again and not matrix tab."

> "The matrix compare view should be very similiar, instead of different
> tests I want to select the different paramters to compare, But I also
> want Diff and side by side view plus filter (such which make sense).
> Maybe even a paramter group by (if we have many paramters)."

> "Is it possible to use the same basic compare view, but the parts
> which are custom for matrix and history (and I also want something
> very similiar for defects) are different."

> "I like the compare modes a lot, but they need imporvements (ux,
> functions, and usability)."

## What changes

### 1. Matrix tab surface (the immediate UX bugs)

- The test detail's tab strip shows a **matrix version count badge** on
  the Matrix tab (e.g. "Matrix · 18") when the test has matrix variants;
  a test with zero matrix rows renders the tab disabled (grey, not
  clickable, tooltip "no parameters").
- Inside the Matrix tab: the test name is NOT repeated (it is always the
  same); each row shows the **parameter values** (the matrix columns)
  and **selectable labels** (the same label picker the history tab has).

### 2. The compare affordance (vs)

- The "vs" link becomes a **prominent icon button** (the compare icon,
  24px hit target) placed BEFORE the row's title, with an aria-label /
  tooltip "Compare". The same treatment on: the history tab's per-row
  compare, the matrix tab's per-parameter-set compare, the defect
  detail's occurrence compare, and the runs list's Compare split-button.

### 3. Tab state in the URL

- The active tab (summary / matrix / history / defects / etc.) rides
  `?tab=` in the URL. Browser back from a compare view returns to the
  SAME tab the user was on. The compare view's back link includes the
  tab param. The compare entry preserves the originating tab.

### 4. The unified compare architecture (the core feature)

ONE compare shell, three modes:

| Aspect | History mode | Matrix mode | Defect mode |
|---|---|---|---|
| What you select | Same test, different runs | Same test, different parameter sets | Different tests (same defect) |
| Left/right pickers | Run picker (existing) | Parameter-set picker (new) | Test picker (existing) |
| Diff view | ✅ (existing) | ✅ (new: parameter diff) | ✅ (existing) |
| Side-by-side | ✅ (existing) | ✅ (new) | ✅ (existing) |
| Filters | Status, branch, labels | Parameter values, status | Status, labels |
| Group-by | (none) | Parameter group (when many params) | (none) |

The **shared shell** (one component family): the tool bar (mode switch,
left/right pickers, view toggle diff/side-by-side, filter bar), the
diff/side-by-side renderers, the navigation (back to origin with tab
preserved). The **mode-specific slots**: the picker grammar, the filter
dimensions, the entity header.

### 5. UX review (opus)

All three compare modes reviewed by the UX designer before
implementation lands. The review covers: the picker grammar per mode,
the diff rendering for parameters (not just text), the filter relevance,
the group-by ergonomics, the visual hierarchy of the mode switch, and
the compare affordance's discoverability.

## Impact

web/src/views/ (the compare views, the test detail's tabs), the
report detail's tab family, the router (the tab param), the compare
component family. The shell is NEW; the existing history compare's
diff/side-by-side engines are REUSED, not re-invented.
