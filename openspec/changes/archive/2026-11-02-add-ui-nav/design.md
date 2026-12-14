## Port references (PoC extracted at /home/tobias/tmp/poc-testorama)

- Filter builder: PoC static/components/FilterInput.vue + FilterHelpDialog.vue (the
  UX the user praised; TestOps screenshots confirm the same chip-pair pattern) —
  port interactions: type-in-bar suggestions (keys -> operators -> values), help
  dialog, saved filters interplay. Our FilterBar keeps its RSQL core; the builder
  popover adopts the PoC flows.
- Settings UI: PoC ConfigView.vue as reference for the template-vars section
  (lands with add-link-templates).
- StatusBadge/StatusFilter patterns inform the defects view badges.
