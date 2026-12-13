# web-ui-reports

## ADDED Requirements

### Requirement: ECharts attachment error alerts name the reader's available roads

`AttachmentChip.vue` SHALL append the house's precedent sentence
`Source code and download remain available.` (sentence case, no em
dash) to both pre-existing ECharts error alert messages (`Invalid JSON
in echarts attachment: …` in `loadText` and `Invalid chart option` on
both inline and fullscreen `<VChart>` `@error` handlers) whenever
`effectiveKind` resolves to `'echarts'`, `hasRenderedView` is true,
and both the `Source code` toggle and `Download` action remain
available in that state. Both alerts SHALL wrap cleanly with no
horizontal clipping or viewport overflow at 390 and 1440 in light and
dark themes across inline and fullscreen surfaces.

#### Scenario: Malformed JSON in a declared ECharts attachment names both roads

- **WHEN** a reader expands or opens fullscreen a declared
  `application/vnd.echarts+json` (`*.echarts.json`) attachment whose
  body fails `JSON.parse` with a non-`RangeError` error
- **THEN** `AttachmentChip` renders the `role="alert"` message
  `Invalid JSON in echarts attachment: <parse message>. Source code and download remain available.`
  with clean wrapping and no clipping at 390 and 1440 in light and dark
  themes, while both `Source code` (rendering raw bytes in
  `CodeViewer`) and `Download` remain available in the row and
  fullscreen header

#### Scenario: Chart render error names both roads for declared and shape-probed charts

- **WHEN** an inline or fullscreen `<VChart>` inside `AttachmentChip`
  emits `error` for either a declared ECharts attachment or a
  shape-probed `application/json` attachment
- **THEN** `AttachmentChip` renders the `role="alert"` message
  `Invalid chart option. Source code and download remain available.`
  (sentence case, no em dash) while `effectiveKind` remains `'echarts'`,
  `hasRenderedView` remains true, and both `Source code` and `Download`
  remain available in the row and fullscreen header
