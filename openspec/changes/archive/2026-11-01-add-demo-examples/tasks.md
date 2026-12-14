## 1. Example suite

- [x] 1.1 uv project: pyproject, uv.lock, deps (pytest, allure-pytest, pytest-rerunfailures)
- [x] 1.2 Tests: stable×3, assertion-fail, broken (RuntimeError), skipif, flaky (seeded
      random + reruns=2, DEMO_SEED override), parameterized matrix (2 browsers × 3 users,
      one combo failing), attachments (log text, JSON, CSV, stdlib PNG), labels
      (severity/epic/story), environment.properties session fixture
- [x] 1.3 alluredir wiring: results land in examples/python/.allure-results (gitignored)

## 2. Orchestration

- [x] 2.1 justfile `### demo ###` block (APPEND AT EOF ONLY — parallel lane owns other
      sections): demo-serve (bg, .demo/ dir, logs to .demo/serve.log), demo-tests (uv sync +
      pytest once), demo-live (watch bg + pytest + finish), demo-all (serve bg + watch bg +
      pytest + finish + curl counters + print viewer URL), demo-clean
- [x] 2.2 Auth story: pick localhost-free mode or bootstrap+key (read internal/config for
      the real knob names; no guessing)
- [x] 2.3 Verify end-to-end: just demo-all from clean state → counters match pytest summary,
      one SSE event observed (curl the SSE endpoint mid-run), viewer URL printed

## 3. Docs

- [x] 3.1 docs/how-to/demo.md (prereqs: uv; commands; what you should see; DEMO_SEED;
      link from index quickstart), nav entry in zensical.toml

## 4. Config switch (blocked on add-config-file)

- [ ] 4.1 Swap demo-serve env spray → --config testorama.toml (file lives in examples/),  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
      remove env vars from justfile
