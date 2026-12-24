# Tasks

## 1. The notice's copy
- [ ] 1.1 Put the two texts of the proposal into `traceNoticeDialog`
- [ ] 1.2 Re-cut the quoting cells (`shell_trace_notice_test.go`, both journeys) and the guide's sentence in `testruns.md`; the old words back red the cells
- [ ] 1.3 Evidence pair: refused and failed notice at 1440 and 390, before at base, after at tip, each side's log naming commit and sha256s

## 2. The manifest
- [ ] 2.1 Drop `manifest.txt` from the listing; emit the last log line before the manifest block; keep the block out of the log
- [ ] 2.2 Shoot one side into a scratch `RUN_BACKPRESSURE_PAIR_OUT`; `sha256sum -c manifest.txt` exits 0. Mutants: the block piped into the log again fails the log's entry; `manifest.txt` listed again fails its own

## 3. The drain
- [ ] 3.1 Pin the four scenarios of the `cli` delta with a slow fake server, `drainAll` and `flushAll`, the budget shortened in the test
- [ ] 3.2 Implement; run the named mutants
- [ ] 3.3 The CLI guide: the drain's wait, the "not sent" line, `--once`'s exit

## 4. The shutdown grace
- [ ] 4.1 Pin the `server-ops` scenarios (inside the grace, past it, the server-only binary), the grace shortened in tests; give the standing pins that cancel a held batch a short grace
- [ ] 4.2 Implement the wait before the lifecycle ends; close in `cmd/testorama-srv` on the late-shutdown path; run the named mutants
- [ ] 4.3 The three upload routes' `Desc`: "A server shutdown cancels an in-flight batch" becomes "A server shutdown gives an in-flight batch ten seconds to finish, then cancels it"; regenerate the artifacts; `ingestDetached`'s comment names the grace
- [ ] 4.4 Correct the worst-case comments (`server.go`, `full/serve.go`, `offline.go`) and the storage page (grace, stop timeout of 50 s for the 47 s worst case)

## 5. The mobile check
- [ ] 5.1 Tile clips under `--shots`, listed in the manifest; the usage header and the `justfile` comment say so
- [ ] 5.2 Re-make the pair of `/reference/cli/` (`a0068c98`, `2be06f96`) at 1280 and 390: the `testo run` and `testo watch` blocks differ, `testo upload`'s clips are identical. Mutant: unscrolled clips only give identical sides

## 6. Gates
- [ ] 6.1 Focused tests, `openspec validate --strict`, vocabulary, typos; `dev lint` once at the end; the journeys of item 1
