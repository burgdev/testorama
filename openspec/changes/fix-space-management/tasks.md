# Tasks

- [ ] 1. Red: the Spaces section renders member project NAMES inline per
      space (not just counts) — the owner's exact complaint
- [ ] 2. The move/unassign controls per member row (unassign immediate
      with confirm; move = the assign picker showing the CURRENT space
      and the honest "moves out of" wording for cross-space assignment)
- [ ] 3. The ungrouped bucket visible in the same table (which projects
      have no space)
- [ ] 4. The list API gap if that's what hides members (detail rows
      carry them today — either fetch details or extend the list
      payload; prefer the smallest server change)
- [ ] 5. Gates: the settings specs green; a capture pair showing the
      before/after management view; copy laws
- [ ] 6. Owner follow-up: the member list updates reactively after
      assign/unassign/move (no page refresh; red test: assign then
      assert the row appears without reload)
- [ ] 7. Owner follow-up: the assign picker is a typed autocomplete
      select (filter by name as typed, keyboard navigation, works with
      large project counts)
