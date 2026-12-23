# allure2-container — the container fixtures of one pytest test

Seven files, handcrafted in allure-pytest's shape and key order
(`allure_commons.model2`: `ExecutableItem`'s fields first, then
`TestResult`'s or `TestResultContainer`'s own; falsy fields absent, as
`AllureFileLogger._report_item` writes them). Checked against the genuine
allure-pytest output the tree carries at
`internal/reports/testdata/conformance/allure-pytest` (the parity sample
the reports package's conformance test reads): the corpus's three
`*-container.json` files and four `*-result.json` files show the same
shape, and every one of those files is named by a uuid that differs from
its content's.

| file | role | content `uuid` |
|---|---|---|
| `a1b2c3d4-…-000000000001-result.json` | the test `test_container_fixtures` (passed; one body step `place order`, 2000 to 2400; start 2000, stop 2500; no attachment of its own) | `9f8e7d6c-1111-4111-8111-00000000000a` |
| `b2c3d4e5-…-000000000002-container.json` | the container: `children` name the test's content uuid; `befores` `login session` (passed, 1900 to 1990; step `open browser` 1905 to 1950; attachment `session.log`) and `afters` `logout session` (passed, 2505 to 2590; step `close browser` 2510 to 2550; attachment `teardown.log`) | `7a6b5c4d-2222-4222-8222-00000000000b` |
| `c3d4e5f6-…-000000000003-attachment.txt` | `session.log`'s bytes (`session opened`) | — |
| `d4e5f6a7-0000-4000-8000-000000000004-attachment.txt` | `teardown.log`'s bytes (`session closed`) | — |
| `9f8e7d6c-…-00000000000a-result.json` | decoy A: FILE-named like the child, its content another uuid (`test_decoy_named_like_the_child`) | `5e000000-0000-4000-8000-00000000000c` |
| `e5f6a7b8-…-000000000005-result.json` | decoy B: content uuid EQUAL to the container's own wire uuid (`test_decoy_uuid_like_the_container`) | `7a6b5c4d-2222-4222-8222-00000000000b` |
| `f6a7b8c9-…-000000000006-result.json` | decoy C: content uuid EQUAL to the container's FILE-NAME uuid (`test_decoy_uuid_like_the_container_filename`) | `b2c3d4e5-0000-4000-8000-000000000002` |

## Why the file names and the content uuids differ

allure-pytest's `AllureFileLogger._report_item`
(`allure-python-commons/src/allure_commons/logger.py`) names every file
with a FRESH `uuid.uuid4()`: `filename = item.file_pattern.format(prefix=uuid.uuid4())`.
The item's own `uuid` (the `TestResult`'s) is written inside the file and
is never the file name's. A container's `children` therefore name the
results' CONTENT uuids, which is the only key a container-to-test pairing
can use: the file name carries another uuid, the container's own uuid
names the container, and a file-name rule pairs nothing
(openspec add-allure2-container-ingest, design §4). The three decoys pin
exactly that: A's file name equals the child (its content does not), B's
content equals the container's uuid, C's content equals the container's
file-name uuid — none of them is the test the container's `children`
name.

The replacement's second version (the before `failed` with a
`statusDetails`, one step more in the after) is built by the cells that
need it; it is not a file here.

`model2.py` writes falsy fields away: the container carries no `name`,
`description`, `links`, `start` or `stop` because the adapter left them
empty; a status-less, stop-less after would carry `start` alone (the
corpus's `tmp_path_factory::<lambda>` shows it).
