## 1. Server: project-scoped identity lane

- [x] 1.1 `POST /api/v1/projects/{p}/remote-import` (body: url, format?, ref?,
      finish?, include_report?, max_attachment_bytes?, credential?) — 202 + job id;
      shared enqueue validation with the run-scoped route (secret scan, strict
      decode, URL/userinfo checks, gate, preflight)
- [x] 1.2 Ref tiers, in order: explicit body ref (resolve-or-create, batch-lane
      `--testrun-ref` semantics) → executor-derived `job#buildOrder` (pre-stream
      probe of the classified source: results executor.json / allure2 widgets
      single+array, latest buildOrder / allure3 shell options — late-batch safe)
      → server-assigned `UP-<8hex>` = hex(sha256(normalized-url))[:8]
- [x] 1.3 URL normalization (recorded): scheme+host lowercased, default ports
      dropped, non-default kept, path as-is (case-sensitive, no slash folding),
      query sorted keys+values, fragment dropped
- [x] 1.4 Late run binding: first ingest batch resolves-or-creates the run
      (`Live: true` — the JOB owns the finish, honoring finish:false);
      TestRunID/Ref captured from the first batch result
- [x] 1.5 Returned-ref contract: `ref` on the 202 (explicit tier), the job
      status GET, the final SSE done frame, the job.run audit summary
- [x] 1.6 `GET /api/v1/projects/{p}/remote-import/{id}` — project-bound
      ownership (anti-oracle 404 parity), durable jobs-table/audit fallbacks
      (extracted `writeImportJobDurable`, shared with the run-scoped route)
- [x] 1.7 Run-scoped route unchanged (explicit-bind path; status now also
      carries the path ref)

## 2. CLI: ref-optional URL uploads

- [x] 2.1 `--testrun-ref` optional for URL sources; required for
      `--results-dir` (pointed error)
- [x] 2.2 Ref-less URL → server lane: enqueue + poll the project-scoped job,
      print outcome + completion line ("Imported as ref X — reuse
      --testrun-ref X …"); `--format json` → {jobId, externalRef, testrunId,
      lifecycle, verdict, counts}
- [x] 2.3 `--header` refused on the ref-less lane (client-held secrets never
      cross the API); `--title` warned+ignored; thin closure unchanged
      (ref-omitted lane is plain HTTP+JSON; thin still refuses URL sources)

## 3. Tests + docs + spec

- [x] 3.1 Server it-tests: each tier (explicit resolve-or-create / executor
      late-batch derived / assigned), explicit-beats-executor, same-URL
      convergence (one run, dedupe), UP- format + normalization matrix,
      returned-ref in job GET + SSE done frame, project-bound status +
      cross-project anti-oracle, durability (fresh process), scope
      (imports:write), idempotent re-POST, run list + RSQL by assigned ref
- [x] 3.2 CLI tests: completion line + JSON shape (fake job server), explicit
      ref rides the streaming lane, --header refusal, job-error mapping,
      results-dir ref still required; e2e: executor-derived and UP-assigned
      ref-less uploads against the real binary+server (convergence re-run)
- [x] 3.3 Docs: how-to page (tiers, normalization decision, returned-ref
      contract, CLI usage); openapi rows for both new routes; auth scope rows
- [x] 3.4 Review, fix, commit (orchestrator)  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
