# Allure 3 rich fixture — provenance

Companion to `../allure3-report/PROVENANCE.md` (shape verification and
toolchain versions live there). Recorded 2026-11-02 for the
`add-import-formats` change.

The report bytes here are 100 % genuine `allure@3.16.0` CLI output
(`npx -y allure@3.16.0 generate <rich-results-dir> -o allure3-rich`);
the **input** results dir was handcrafted — deliberately — to exercise
every conversion the importer must handle, since no real-world suite
covers them all at once:

- per-step `start`/`stop`/`duration` and flat per-step `message`/`trace`,
- nested steps (step inside step),
- step-level and record-level attachments (one nested payload, one
  result-level text file),
- a before-fixture (`setup[]`) carrying its own attachment and an
  after-fixture (`teardown[]`),
- record parameters (`browser=chromium`), an issue link, `historyId` +
  `testCaseId`.

Trim: the bundled webpack JS/CSS/font assets were removed (the importer
never fetches them).
