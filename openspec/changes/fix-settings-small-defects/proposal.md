# Proposal: fix-settings-small-defects

## Why

Six small defects of Settings and Preferences, queued by the reviews of
`fix-touch-floors-settings`, one class (A16): what a reader sees on a settings page and its
table. Measured on `main` `f09a18f2`, on a server, light and dark:

1. **An off row is dimmed whole, its live verbs too.** In a muted subscription the column's
   word reads 2.04:1 and "Unmute", the only way back, 2.47:1. Four more tables do the same.
2. **My notifications and My tokens are cut from 1024 up.** At 1280 My tokens stands 73 px past
   its pane and its Revoke is out of sight. Label kinds and a project's Milestone sources
   are cut at 1024.
3. **Two inks sit on or under the line**: the confirm strip's sentence at 4.38:1, the filter
   chip's remove at 4.50:1.
4. **My sessions says "just now" under Expires** for a session that is good for two more days.
5. **A touch laptop at 1440 stacks every row of Defaults**, with 868 px of room. The other way
   round, at 1024 with a mouse, the grouping switch cuts both its labels in half.
6. **The draft chip in Label kinds reads 4.36:1.**

## What changes

- **An off row is quiet by its ink, never by opacity**: its words take the muted ink (5.19:1 or
  more), its verbs stay as live as any other row's. One shared rule for the source tables and
  the subscriptions; Label kinds' hidden kind follows.
- **Four tables follow their own room, not the window**: under 664 px of room they take the row
  layout they already have on a phone. (Milestone sources: a project's; the global one fits.) In My
  tokens the dates wrap between each other, on phones and tablets too.
- **The confirm strip brings its own ground**, so its sentence reads 4.84:1 wherever it stands.
- **The chip's remove and the draft chip take the secondary ink** (6.05:1 and 5.97:1).
- **A coming moment reads forward**: "in 1d" under Expires.
- **Defaults stacks its rows only where the switch does not fit beside its label**, under a
  finger and a mouse alike.

No route, field, permission, storage format or migration. No new token, screen or control.

## Three lots

| Lot | Items | Files | May run beside |
|---|---|---|---|
| 1 | 1, 3, 6: the inks | 10 | 3 |
| 2 | 2, 5: the room | 10 | none (after 1) |
| 3 | 4: the expiry | 4 | 1, 2 |

## Not here

Eight places in Defects and on the test case page say "just now" for a coming moment too: they
are returned with the helper they need (`design.md`, "Returned").

## Impact

- Specs: `design-system` and `web-ui-settings`, six requirements added.
- The confirm strip has 26 hosts, 13 of them outside Settings: its ground moves there too.
- Order: `fix-touch-floors-rest` is open and shares `base.css` and `STYLEGUIDE.md`
  (`design.md`, "Zone and lots").
