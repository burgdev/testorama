## REMOVED Requirements

### Requirement: A letter after a Tab walk waits for the letters to be live
**Reason**: the product keeps the list's letter keys live the moment the
focus leaves the filter bar (`web-ui-defects`, "Group expansion defaults and
j/k roving focus"); no wait is owed, and the helper `filterAtRest` is retired
with its two call sites.
**Migration**: the two `list-keys.e2e.ts` cells press their letter straight
after the Tab walk and it acts; a third presses `j` at once after Escape in
the filter. Each is red at the base, untraced.
