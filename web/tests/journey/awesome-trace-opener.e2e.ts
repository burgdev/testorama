/**
 * The Awesome mount's trace opener (openspec fix-awesome-trace-popup — the
 * pins P10, P11 and P2; and, since its hardening fix-popup-guard-hardening,
 * P7, P8, P9 and P12 in the cell `guard-reads-what-the-call-names`; and, since
 * add-trace-blocked-notice, P13 to P18 in the cells `trace-blocked-notice`,
 * `trace-blocked-notice-missed` and `trace-blocked-notice-house-laws`; and, since
 * fix-trace-missed-journey-under-trust, the missed fixture's lazy
 * truth and its two lawful flags in `trace-blocked-notice-missed` and
 * `trace-blocked-notice-sweep`; and, since fix-embedded-report-download-window,
 * P20 to P26 — the shell's attachment fetch guard (D8) and the notice's refused
 * state inside the lazy law's window — in the cells
 * `attachment-download-refused`, `attachment-refused-in-modal` and
 * `attachment-guard-scope`; and, since fix-notice-state-keyboard-shield, P27,
 * P28, P29 and P32 in the cell `notice-keeps-the-keyboard` and P30 in
 * `attachment-refused-in-modal`'s third step): the
 * shell's own open guard and the trace notice beside it, read by BEHAVIOUR on
 * the standalone mount against the file's own journey-trace fixtures (made
 * here, idempotent by ref, in a dedicated project).
 *
 * THE LAW: the embedded report SHALL NOT, by an action of its own, hand an
 * attachment's bytes to a page outside the instance's origin. The vendored
 * viewer's trace action (any attachment typed
 * application/vnd.allure.playwright-trace) calls window.open("", "_blank"),
 * writes a loader into the blank window, navigates it to
 * trace.playwright.dev 750 ms later and posts the attachment's blob 1750 ms
 * after that. Under the guard the first call returns null and the viewer
 * shows ITS OWN popup-blocked dialog; nothing opens, nothing leaves.
 *
 * THE NOTICE (openspec add-trace-blocked-notice, D7 — the shell's seventh
 * recorded deviation): the vendored dialog's advice ("Allow popups and
 * retry") can never succeed under the guard, so Testorama's own notice takes
 * its place: a modal alertdialog the shell writes
 * (`[data-testid="tor-trace-notice"]`, its style, its markup and its script in
 * the boot slot beside the guard), shown by its script exactly when the
 * vendored `pw-trace-popup-blocked` dialog enters the DOM — the refused trace
 * action, the one action the viewer renders it for — with the vendored overlay
 * hidden by an inline `display: none` before the first paint and closed
 * through the viewer's own backdrop-tap handler when the notice closes. THE
 * STANDING CELL'S DIALOG BLOCK MOVED WITH IT: `trace-opener-never-leaves`
 * asserts the notice where it asserted the viewer's dialog; the zero-read, the
 * explicit-host and blank-window legs, the positive leg and P11 keep their
 * bodies.
 *
 * THE COUNTER is context-wide and counts at initiation (`context.on
 * ('request')`): every request to another http(s) origin than the mount's,
 * whatever its fate. A popup is a new page — a page-scoped listener reads
 * none of its requests (measured on the base: 0 against the host's 15), the
 * blind counter M4 names — so EVERY cell proves the counter live first with
 * a control that must be counted (the standing witness), then resets it.
 * An opaque origin (data:, about:) never leaves the box and is not counted.
 *
 * THE HOST STAYS IN THE BOX: every request to trace.playwright.dev is
 * fulfilled by a stub through the context's route — the counter still
 * counts it at its initiation, so a removed or holed guard reds here
 * exactly as it would live, while no run of this battery (and no mutant run
 * of it) fetches the real host. The stub answers the host AS THE GUARD NAMES
 * IT (after normalization: the case folded, the trailing dots and
 * percent-encoded dots stripped), so a mutant run's request to
 * `trace.playwright.dev.` is stubbed too.
 *
 * THE MUTANTS of fix-awesome-trace-popup (the change's §6), each red by its
 * named leg:
 *   M1 the guard removed, M2 empty-destination opens allowed → the trace
 *      click opens a popup (the loader, then the host's requests counted);
 *   M3 every open refused → the positive leg (a same-origin open returns
 *      null and no popup) — the links cell cannot see it, its issue link
 *      being an anchor, which the guard never touches;
 *   M4 the counter moved to page scope → the witnesses read 0 and red first;
 *   M6 the host check dropped → the explicit-host case returns a window;
 *   M2b the about: refusal narrowed to the bare about:blank → the
 *      blank-window case (about:blank?x) returns a window.
 * P11 (the download) is a regression guard: no mutant of the change reds it.
 *
 * THE HARDENING (openspec fix-popup-guard-hardening), the cell
 * `guard-reads-what-the-call-names`: the guard reads what the CALL names.
 * The host after normalization — the URL parser KEEPS a trailing dot
 * (`trace.playwright.dev.`), decodes a percent-encoded dot under https and
 * leaves an opaque host's case alone; the destination's string value, once
 * — a boxed empty string and an empty array are empty, `undefined` and
 * `null` are absent, a conversion that throws THROWS to the caller (the
 * native's own); and document.open BY ARGUMENT COUNT — three or more
 * arguments are the window-open form, read by the same rule, fewer the
 * browser's own classic form (in a window to the mount's own document,
 * where the shell boots again and the guard with it, witnessed first). A
 * same-origin window.open and a three-argument document.open are read LIVE
 * before the nulls: a context that blocked popups would make every
 * `=== null` the browser's, not the guard's. Its mutants, each red by its
 * named leg:
 *   M7 the normalization removed → the dotted and the percent-dotted host
 *      open; M7b the lower-casing removed → the upper-case opaque host
 *      returns a window;
 *   M8 the empty test back on the raw value → the boxed string and the
 *      empty array open, the throw comes back as null; M8b the conversion
 *      inside the try → the throw comes back as null; M8c the absent test
 *      dropped → a blank window and a same-origin page open;
 *   M9 the document.open wrap removed → the window-open form opens; M9b
 *      the wrap keyed on every call → document.open() returns null in the
 *      window to the mount's own document; M9c the wrap keyed on three
 *      exactly → the four-argument call opens; M9d the wrap keyed on two or
 *      more → document.open('', 'replace') returns null in that window —
 *      the two-argument classic form, a shape no standing leg called
 *      (fix-test-mechanics-batch-9, PR #31's review §F).
 *
 * THE FIXTURES of this file (idempotent by external_ref — the audit-cells
 * pills fixture's precedent — never by seed-journey.sh and never in demo; a
 * seeded run moves the visual suite's committed key views whichever project
 * it lives in, and every other journey's newest-first listing window):
 *   journey-trace#1  ONE failed result carrying THREE attachments in one tab
 *                    — the trace-typed zip, a text file, a PNG image (P16:
 *                    the viewer's own attachment modal opens from the latter
 *                    two at 3.34.1) — and two links to the loopback port that
 *                    refuses;
 *   journey-trace#2  ONE failed result whose trace-typed zip's BLOB IS
 *                    REMOVED BEHIND THE LEDGER'S BACK (openspec
 *                    fix-trace-missed-journey-under-trust; the landed law,
 *                    fix-storage-trust-registered-blobs): its stored blob is
 *                    moved away under .journey/ and the ledger's row stands
 *                    UNFLAGGED — the ledger says present because nothing has
 *                    told it otherwise (the report reads the ledger, never
 *                    the store; the eager per-attachment probe is gone). The
 *                    first lawful flag is a READ: one request for the bytes
 *                    answers 404 and flags the row (`blobstore.Reader`), or
 *                    the GC's verify flags it (`ops.verifyBlobs`); only then
 *                    does the API list the attachment missed. The blob's
 *                    bytes are this fixture's alone (the store is
 *                    content-addressed per org), so no other run's
 *                    attachment is touched. A later run finds the ref and, on
 *                    a kept world, the row flagged: its setup REPAIRS the
 *                    blob through the public door (the attachment's own
 *                    bytes re-sent alone: the ingest's repair) before it
 *                    prunes again, and `just journey-clean` unmakes the
 *                    world. The cells stage the state and read it back (the
 *                    store, the API's `missed` flag) before any flag, and
 *                    the mount's vendored row after.
 *   journey-trace#3  ONE failed result whose trace-typed zip is SMALL — a
 *                    MEMBER OF ITS BATCH'S PACK under the default world
 *                    (openspec add-ingest-batch-packs: below the pack
 *                    ceiling no standalone blob file exists; the standing
 *                    fixture's three attachments are members too, and the
 *                    cells that read them walk the mount's own doors, never
 *                    a file by path) — in its own DEDICATED project
 *                    `journey-trace-pack`, whose per-project byte ceiling
 *                    (a `projects/<id>.yaml` settings file in the journey
 *                    config dir, one byte) makes the retention ladder's
 *                    own door reach it: `admin job run quota` tombstones
 *                    the attachment exactly as the nightly ladder does
 *                    (age-blind, oldest-first, the ledger's hand-back in
 *                    the same transaction; raw bytes never count toward a
 *                    project's usage, so the run, its results and its raw
 *                    stay). The cell reads the listing (present; this read
 *                    builds the report's memoized snapshot — the reader's
 *                    common case), runs the door, reads the listing again:
 *                    missed from its tombstone AT ONCE (ruling 8: its bytes
 *                    cannot be reclaimed alone), with no read of the bytes
 *                    and no GC sweep between — the screen's pin of the
 *                    condition the evidence pair shoots
 *                    (`scripts/packs-evidence-pair.sh`). No door
 *                    un-tombstones a reference: on a kept world the
 *                    tombstone stands, the cell re-asserts it and its
 *                    fresh-world legs (the make, the listing before the
 *                    door) are named in its log as skipped.
 *   journey-trace#4  THE WINDOW FIXTURE (openspec fix-embedded-report-download-window;
 *                    the lazy law's window, fix-storage-trust-registered-blobs):
 *                    ONE failed result (`trace/window`) carrying TWO attachments —
 *                    the trace-typed zip and a text file (`console.log`) — whose
 *                    bytes are this fixture's ALONE (the store is content-addressed
 *                    per org: a byte-identical attachment would be another
 *                    fixture's blob, and a prune or a repair of one would be the
 *                    other's), each at or above the pack ceiling. Both blobs are
 *                    removed behind the ledger's back and both rows stand UNFLAGGED:
 *                    inside the window a reader's press on EITHER row's download
 *                    would, on the base, save the 404 envelope's bytes as the
 *                    attachment's file, silently (the vendored download reads no
 *                    status) — the harm the shell's attachment fetch guard (D8)
 *                    cures: the refusal is a rejected fetch the shell consumes, and
 *                    the trace notice shows its REFUSED copy. The sibling staging
 *                    helper (`stageRemovedWindowFixture`) is the missed fixture's
 *                    over two attachments; #2 and its helper are untouched (its
 *                    shape check on a kept world would red the standing cells).
 *
 * THE MISSED FIXTURE's trace is ABOVE THE PACK CEILING on purpose (the
 * landing read's fix round): under the default world (64 KiB,
 * `limits.pack_ceiling_kb`; the journey recipe sets no ceiling) the
 * fixture's zip — a real stored two-entry trace stub plus ONE padding
 * entry, a run of one character under a name no real trace uses — lands as
 * its own blob object, the standalone file `pruneTraceBlob` moves away; a
 * zip below the ceiling would be a pack member, with no file to remove and
 * the pack intact (the two red cells of the landing read). The staging
 * pins the size against the knob so a later ceiling change reds there.
 *
 * THE MUTANTS of add-trace-blocked-notice (the change's tasks 5.1), each red
 * by its named leg — the shell-side M19 (a part of D7 dropped), M20 (a token
 * line edited) and M21 ("Allow popups" in the dialog's text) by the Go pins
 * of internal/reports, the server and the export:
 *   M10 the notice's script removed → no notice in any cell: the vendored
 *      dialog visible (P13), no focus moved (P14), the lock held (P15), no
 *      download offered (P17), no ring and no tree node (P18);
 *   M11 the hide removed → P13: the vendored overlay visible behind the notice;
 *   M12 the vendored advice written as the notice's text → P13's wording legs;
 *   M12b the standing copy shown for a missed row → the missed cell, once
 *      its read has flagged the row: the no-download copy is not read;
 *   M13 the footer reversed → P14: the Close button focused at open;
 *   M13b the trigger memo removed (no capture-phase click record) → P14's
 *      two synthetic-click legs (the click that moves no focus returns the
 *      focus nowhere) and P17 (no download offered on them);
 *   M14 the explicit focus return removed → the same two legs (it SURVIVES a
 *      real click's, where the platform's own close steps return the focus);
 *   M15 the vendored close removed → P15's Close-button and backdrop legs, and
 *      Escape's leg too (since fix-notice-state-keyboard-shield the viewer's
 *      own key path no longer hears an Escape under the notice);
 *   M15b the close and the un-hide removed → P15;
 *   M16 the notice keyed on the viewer's modal → P16: the text attachment's
 *      own modal is answered by the notice;
 *   M16b the notice wired to the guard's refusal → P16: a script's refused
 *      open raises it;
 *   M17 the download armed at every close → P17: Escape, Close and the
 *      backdrop start a download;
 *   M18a the ring dropped, M18b the reduced-motion re-step dropped, M18c a
 *      raw surface → the house-laws cell's ring, motion and dark legs;
 *   M22 the backdrop read as any click on the dialog (the pointer's position
 *      never read) → P14: a plain click on the text, or a drag from the title
 *      to the text, closes the notice.
 *
 * THE MUTANTS of fix-trace-missed-journey-under-trust (the change's
 * proposal, its table), each red by its named leg:
 *   MJ1 the prune skipped (the move not executed) → the staging's read-back
 *      of the store, the file still there (the first cell's phase (a) reads
 *      the same store);
 *   MJ2 the repair skipped on a flagged world (the re-send not sent) → the
 *      staging's read-back: the API still lists the attachment missed;
 *   MG1 the reader's not-found flag removed (`blobstore.Reader`) → the
 *      first cell's phase (c): the read still answers 404 and the API still
 *      lists the attachment present;
 *   MG2 the sweep's flag removed (`ops.verifyBlobs`) → the sweep cell: the
 *      summary counts none and the API lists the attachment present;
 *   MG3 the memo's flagged-set input removed (`reports.store.attStamp`) →
 *      phase (c) reds the same way;
 *   MG4 the landing's clear removed (`blobledger.Landed`) → the kept-world
 *      staging's read-back: the API still lists the attachment missed after
 *      the re-send;
 *   MG5 the eager per-attachment probe restored (`reports.Synthesizer.Build`)
 *      → phase (a): the API lists the attachment missed at once (the old
 *      law: the CI's red on the landed tree).
 *
 * THE MUTANTS of the packed tombstone cell (add-ingest-batch-packs), each
 * red at the cell's listing after the door:
 *   M15 the tombstone rule removed (`reports.store`'s truth table: a
 *      tombstoned packed row read as present) → the listing says present;
 *   M31 the run's tombstones dropped from the memo's stamp
 *      (`reports.store.attStamp`) → the memo serves the listing read
 *      BEFORE the door: present, the cached snapshot's word.
 *
 * THE MUTANTS of fix-embedded-report-download-window (the change's design §7;
 *  the shell-side MF1, MF7, MF9 and MF3 by the Go pins of internal/reports, the
 *  server and the export, and by the three window cells below), each red by its
 *  named leg:
 *   MF1 the guard's script dropped from the shell → `attachment-download-refused`:
 *      the file is saved (`<hash>.log`, the envelope's bytes, recorded in the
 *      log); the Go pins (P24a, P24b, the counts);
 *   MF2 the scope narrowed to the trace's road (keyed on `.zip`, or raised only
 *      when the notice armed the download) → `attachment-download-refused`'s text
 *      road: the file is saved;
 *   MF3 the refused copy edited, or the standing or missed copy shown for a
 *      refusal → `attachment-download-refused`'s wording legs; the Go wording pin;
 *   MF4 the guard resolves a marked response instead of rejecting → the file is
 *      saved (or, with an erroring body, a PAGEERROR line: P25);
 *   MF5 the shell's consumption removed (no `preventDefault` on the mark) → the
 *      guard's list carries a PAGEERROR line in the first and the second cell;
 *   MF6 the refused show hides or closes the vendored attachment modal →
 *      `attachment-refused-in-modal`: the overlay styled or gone;
 *   MF7 the guard placed after the bundle → the Go pins (a browser may stay
 *      green: the bundle reads `globalThis.fetch` at call time);
 *   MF8 the reader's not-found flag removed (`blobstore.Reader`) → the API still
 *      lists the attachment present after the read (the reviewers', by mutation;
 *      the landed unit pins hold it);
 *   MF9 the event's name drifting between the two scripts → the Go coupling leg;
 *      `attachment-download-refused`: no notice;
 *   MF10 the failed copy never shown (every refusal in the refused copy) →
 *      `attachment-download-refused`'s routed leg;
 *   MF11 the scope keyed on the `?attachment` query, or on a substring of the
 *      pathname → `attachment-guard-scope`: the query-less URL passes, the
 *      longer path is refused.
 *
 * THE MUTANTS of fix-notice-state-keyboard-shield (the change's proposal, its
 * table; MK9, a second listener in the script, is the Go pin's alone,
 * TestShellNoticeKeyboardShield, which also reds on MK1 and MK4), each red by
 * its named leg of `notice-keeps-the-keyboard` unless named otherwise:
 *   MK1 the shield removed → P27 (the panel opens, the tab changes, the
 *      counter counts), P28's Enter and Space over the tree, P29's fade;
 *   MK2 the landed shape restored (Escape alone, the refused state alone) →
 *      P27;
 *   MK3 the shield also preventing the default → P28: no key closes the
 *      notice; P29: Enter starts no download;
 *   MK4 the listener on the document with a plain stopPropagation → P27;
 *   MK5 the shield exempting a mounted vendored modal →
 *      `attachment-refused-in-modal`: one Escape closes both (P30);
 *   MK6 the shield lifted when the close begins → P29's fade;
 *   MK7 the shield kept to the refused state → P29's fade;
 *   MK8 the shield never lifted → P32: `?` opens nothing after a close.
 */
import { execFile } from 'node:child_process'
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readdirSync, readFileSync, renameSync, writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { join, resolve } from 'node:path'
import type { Browser, BrowserContext, Locator, Page } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'
import { test, expect, collectFetchFailures } from './helpers'
import { storedZip } from './storedZip'

/** THE FIXTURE: journey-trace#1 in its own DEDICATED project, made by the
 *  cell itself (idempotent by external_ref — the audit-cells pills
 *  fixture's precedent), never by seed-journey.sh and never in demo. Measured:
 *  a seeded run moves the visual suite's committed key views whichever
 *  project it lives in (in demo: the `runs` list's first row and the demo
 *  card's run count; in a new project: a card on `projects-overview`) and
 *  every other journey's newest-first listing window; a fixture the cell
 *  makes lives outside the clean seed the baselines are taken on. */
const REF = 'journey-trace#1'
const PROJECT = 'journey-trace'
const RESULT_NAME = 'trace/opener'
/** THE MISSED FIXTURE: its own ref and result; the trace's bytes are this
 *  fixture's alone (a content-addressed store: moving this blob away moves no
 *  other run's) */
const MISSED_REF = 'journey-trace#2'
const MISSED_RESULT_NAME = 'trace/missed'
/** THE PACKED FIXTURE (openspec add-ingest-batch-packs, ruling 8; the landing
 *  read's fix round): its own ref, result and DEDICATED project — the byte
 *  ceiling that tombstones it is per project (a `projects/<id>.yaml`
 *  settings file in the journey config dir), and the standing and the
 *  missed fixtures' attachments must stay. Its trace is SMALL: a member of
 *  its batch's pack, no blob file. */
const PACKED_PROJECT = 'journey-trace-pack'
const PACKED_REF = 'journey-trace#3'
const PACKED_RESULT_NAME = 'trace/tombstone'
/** THE PACK CEILING of the default world (openspec add-ingest-batch-packs,
 *  ruling 1: `limits.pack_ceiling_kb`, env `TESTORAMA_PACK_CEILING_KB`,
 *  default 64): a file BELOW it is a member of its batch's pack — no
 *  standalone blob file under `org_<id>/blobs/` — and a file at or above it
 *  keeps its own blob object. The journey recipe sets no ceiling, so the
 *  default world is this one; the two fixtures below sit on either side
 *  of it ON PURPOSE, and each staging pins its side so a later ceiling
 *  change reds there, naming the knob. */
const PACK_CEILING_KB = 64
const PACK_CEILING_BYTES = PACK_CEILING_KB * 1024
/** the missed fixture's padding: ONE more stored entry — a run of one
 *  character under a name no real trace uses — carrying the zip past the
 *  ceiling with margin (72 KiB; the zip lands at about 74 KB). Nothing ever
 *  opens the stub (the trace action is the notice's and the download is
 *  refused), and the bytes are stable, so the attachment's hash is too */
const MISSED_TRACE_PADDING_BYTES = 72 * 1024
/** the trace stub: a real (stored) two-entry zip, its bytes stable across
 *  runs — nothing of it may ever leave the box */
const TRACE_ZIP = storedZip({ 'trace.trace': '{"trace":"journey-trace-stub"}\n', 'trace.network': '[]\n' })
const MISSED_TRACE_ZIP = storedZip({ 'trace.trace': '{"trace":"journey-trace-missed-stub"}\n', 'trace.network': '[]\n', 'padding.bin': 'x'.repeat(MISSED_TRACE_PADDING_BYTES) })
const PACKED_TRACE_ZIP = storedZip({ 'trace.trace': '{"trace":"journey-trace-packed-stub"}\n', 'trace.network': '[]\n' })
/** THE WINDOW FIXTURE (openspec fix-embedded-report-download-window, the design's
 *  §7; the lazy law's window, fix-storage-trust-registered-blobs): its own ref and
 *  result, in the file's project; its TWO attachments — the trace-typed zip and a
 *  text file (`console.log`) — carry bytes of THIS fixture's alone (the store is
 *  content-addressed per org: a byte-identical attachment would be another
 *  fixture's blob, and a prune or a repair of one would be the other's), each at
 *  or above the pack ceiling (a standalone blob object, the file a prune can
 *  move; the staging pins both sizes against the knob as the missed fixture's
 *  does) */
const WINDOW_REF = 'journey-trace#4'
const WINDOW_RESULT_NAME = 'trace/window'
const WINDOW_PADDING_BYTES = 72 * 1024
const WINDOW_TRACE_ZIP = storedZip({ 'trace.trace': '{"trace":"journey-trace-window-stub"}\n', 'trace.network': '[]\n', 'padding.bin': 'y'.repeat(WINDOW_PADDING_BYTES) })
const WINDOW_CONSOLE_LOG = `a console log of the window fixture, nothing else\n${'w'.repeat(WINDOW_PADDING_BYTES)}`
const WINDOW_TRACE_ATTACHMENT = { name: 'trace.zip', source: 'trace.zip', type: 'application/vnd.allure.playwright-trace' }
const WINDOW_TEXT_ATTACHMENT = { name: 'console.log', source: 'console.log', type: 'text/plain' }
/** the pack's magic (design §3: `TPK1\r\n`, the version riding the digit)
 *  — the first bytes of the pack object the packed staging reads back */
const PACK_MAGIC = Buffer.from('TPK1\r\n', 'ascii')
/** the attachments beside the trace (P16): a text file and a PNG image — at
 *  3.34.1 each row's expand opens the viewer's OWN attachment modal, which the
 *  notice must never answer and the hide must never touch */
const CONSOLE_LOG = 'a console log beside the trace, nothing else\n'
const SHOT_PNG = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8DwHwAFBQIAX8jx0gAAAABJRU5ErkJggg==', 'base64')
/** the loopback port that refuses: nothing leaves the box, and a request to
 *  it is counted at its initiation — the witness's and the links cell's URL */
const REFUSED = 'http://127.0.0.1:1'
/** the issue link's URL: the refusing loopback port — the links cell's popup goes to it */
const ISSUE_URL = `${REFUSED}/issue/TRC-1`
/** the viewer's own tooltip texts (the actions carry no test id and no
 *  accessible name: design §5 — located by the tooltip read on hover, never
 *  by their place in the row) */
const TOOLTIP_TRACE = 'Open Playwright Trace'
const TOOLTIP_DOWNLOAD = 'Download attachment'
/** the opener's own delays: the loader (750 ms), then the host and the
 *  handoff (1750 ms) — the zero-read waits past both, with a margin */
const OPENER_DELAYS_MS = 750 + 1750 + 500

/** THE NOTICE (openspec add-trace-blocked-notice, D7): Testorama's own dialog
 *  in the mount's shell, its test id and its copy as the shell writes them
 *  (design §2; the Go wording pin reads the markup, these legs read it
 *  rendered) */
const NOTICE = 'tor-trace-notice'
const TITLE = 'This trace stays on the instance'
const TEXT =
  "Testorama keeps attachments on this instance and does not open the hosted Playwright trace viewer. To view the trace, download the file, then open it with Playwright's trace viewer:"
const CMD = 'npx playwright show-trace <file>'
const MISSED_TITLE = 'This trace is no longer on the instance'
const MISSED_TEXT = 'The attachment was pruned from this instance by retention, so there is no file to download or open.'
/** the notice's REFUSED copy (openspec fix-embedded-report-download-window, design
 *  §4), as the shell writes it: the storage's not-found answer (a file removed, or
 *  a storage that did not answer: the one envelope cannot tell them apart) and the
 *  failed one for any other answer that is not ok */
const REFUSED_TITLE = 'This attachment is not available right now'
const REFUSED_TEXT =
  "The instance's storage did not give this attachment's file: it was removed, or the storage did not answer. Nothing was saved. Reload the page and try again. If the file was removed, the report then shows it as not found; for a finished test run this can take up to five minutes. To get it back, upload it again, or ask the test run's owner to upload it."
const FAILED_TITLE = 'This attachment could not be loaded'
const FAILED_TEXT = "Nothing was saved. Try again; if it still fails, ask the test run's owner for the file."
/** the vendored attachment modal's own failed-preview state (its preview loader's
 *  catch: "Failed to load attachment", naming no cause and no way out — it stays
 *  beneath the notice and after Close) */
const VENDORED_FAILED_PREVIEW = 'Failed to load attachment'
/** the file name's extension: the vendored viewer appends it to an attachment's
 *  URL (`data/attachments/<id><ext>?attachment`) and to the file it saves
 *  (`<id><ext>`); the fixture's names carry theirs (`trace.zip`, `console.log`) */
const extOf = (name: string): string => name.slice(name.lastIndexOf('.'))
/** the settle a press waits for a `download` event: the base's vendored download
 *  saves the error's body well inside it; the cure saves nothing, and the wait
 *  ends without one */
const DOWNLOAD_SETTLE_MS = 3_000
/** the mark of the modal's own download button (the row's action carries
 *  ACTION_MARK; the focus reads tell the two apart) */
const MODAL_DOWNLOAD_MARK = 'data-tor-probe-modal-download'
/** the vendored package's own test ids — the notice's hooks and the legs' */
const VENDORED_BLOCKED = 'pw-trace-popup-blocked'
const VENDORED_OVERLAY = 'attachment-modal'
const ATTACHMENT_ROW = 'test-result-attachment'
const ROW_DOWNLOAD = 'attachment-download-button'
/** the notice's exit fade (the token `--tor-motion-fast`, 120ms; 80ms under
 *  reduced motion) with a margin: a close waits this long before "still open"
 *  is read */
const EXIT_SETTLE_MS = 450

/** the trace opener's hand-off target, as the guard names it: the URL
 *  parser's hostname, lower-cased, its trailing dots and percent-encoded
 *  dots stripped — the stub answers every spelling of the host */
const HOST = 'trace.playwright.dev'

function namesHost(u: string | URL): boolean {
  try {
    return new URL(String(u)).hostname.toLowerCase().replace(/(?:\.|%2e)+$/, '') === HOST
  } catch {
    return false
  }
}

/** the stub every request to the host is answered with (nothing leaves the box) */
const HOST_STUB = '<!doctype html><html><head><meta charset="utf-8"><title>stub host</title></head><body>stub</body></html>'

async function stubHost(context: BrowserContext): Promise<void> {
  await context.route(
    (u) => namesHost(u),
    (route) => route.fulfill({ status: 200, contentType: 'text/html; charset=utf-8', body: HOST_STUB }),
  )
}

/** THE COUNTER: context-wide, at initiation, every request to another
 *  http(s) origin than the mount's — the live list the cells read. The
 *  mount's origin is bound once the mount is open (`bindMount`); before
 *  that every http(s) request counts (the witness's loopback one). */
interface Counter {
  left: string[]
  bindMount: (origin: string) => void
}

function offOriginCounter(context: BrowserContext): Counter {
  const left: string[] = []
  let mountOrigin = ''
  const originOf = (u: string): string => {
    try {
      return new URL(u).origin
    } catch {
      return ''
    }
  }
  context.on('request', (r) => {
    const o = originOf(r.url())
    if (o && o !== 'null' && o !== mountOrigin) left.push(`${r.method()} ${r.url()}`)
  })
  return { left, bindMount: (o) => void (mountOrigin = o) }
}

/** THE STANDING WITNESS (every run, first): a control document with no
 *  guard opens a popup to the loopback port that refuses; the counter MUST
 *  count its request — a blind counter (M4) reds here before the cell reads
 *  the mount — and is reset afterwards. */
async function witnessCounterLive(context: BrowserContext, counter: Counter): Promise<void> {
  const control = await context.newPage()
  await control.setContent(`<!doctype html><html><body><a id="ctl" href="${REFUSED}/witness" target="_blank">control</a></body></html>`)
  const opened = context.waitForEvent('page')
  await control.click('#ctl')
  const popup = await opened
  await expect
    .poll(() => counter.left.filter((u) => u.includes(REFUSED)).length, "THE WITNESS: the context-wide counter counts the control popup's request to the refusing loopback port")
    .toBeGreaterThanOrEqual(1)
  await popup.close()
  await control.close()
  counter.left.length = 0
}

/** the fixture's run id, resolved by its external_ref through the list's
 *  filter (never by its place in the newest-first window) */
async function runIdByRef(page: Page, ref: string, project: string = PROJECT): Promise<string | undefined> {
  const res = await page.request.get(`/api/v1/projects/${project}/testruns?limit=5&filter=${encodeURIComponent(`external_ref=='${ref}'`)}`)
  const body = (await res.json()) as { data?: { id: string; externalRef?: string }[] }
  return body.data?.find((r) => r.externalRef === ref)?.id
}

/** one result's attachment as the API lists it (`reports.AttachmentInfo`):
 *  the name, the content hash, the viewer URL the bytes stream from (the
 *  mount's own `data/attachments/{hash}` door) and the `missed` flag */
interface ListedAttachment {
  name: string
  hash?: string
  size?: number
  url?: string
  missed?: boolean
}

/** one result's attachments as the API lists them: the name, the content
 *  hash, the viewer URL and the `missed` flag — THE LEDGER'S, never a
 *  probe's (openspec fix-storage-trust-registered-blobs: the report reads
 *  the blobs ledger at the snapshot's build and the flag moves with it
 *  through `reports.store.attStamp`'s flagged set; no storage request stands
 *  behind it. A blob removed behind the ledger's back is listed `missed:
 *  false` until a read through the server's store answers not-found
 *  (`blobstore.Reader`) or the GC's verify flags the row
 *  (`ops.verifyBlobs`) — fix-trace-missed-journey-under-trust). The hash
 *  comes from here, a public door: on a kept world the fixture's make does
 *  not run, so no remembered file and no make's response names it. */
async function resultAttachments(page: Page, run: string, resultName: string, project: string = PROJECT): Promise<ListedAttachment[]> {
  const results = (await (await page.request.get(`/api/v1/projects/${project}/testruns/${run}/results?limit=100`)).json() as { data?: { id: string; name?: string }[] }).data ?? []
  const rid = results.find((r) => r.name === resultName)?.id
  expect(rid, `${run}: the result ${resultName} is listed`).toBeTruthy()
  const atts = (await (await page.request.get(`/api/v1/projects/${project}/testruns/${run}/results/${rid}/attachments`)).json() as { data?: ListedAttachment[] }).data ?? []
  return atts
}

/** the journey recipe's fs storage as the cells read it: `fs://.journey/data`
 *  under the repository's root (justfile `_journey-serve`), its blobs
 *  content-addressed per org at `org_<id>/blobs/<the hash's first two
 *  characters>/<hash>` — the layout the missed fixture's recipe reads; the
 *  pluginRules cells read the same `.journey/` for their plugins */
const ROOT = resolve(fileURLToPath(new URL('../../..', import.meta.url)))
// a shard of `just journey-shards` serves a world of its own: every read,
// write and job here goes to that server's world
const JOURNEY_DIR = process.env.TOR_JOURNEY_DIR ?? '.journey'
const JOURNEY_DATA = join(ROOT, JOURNEY_DIR, 'data')
const MOVED_BLOBS = join(ROOT, JOURNEY_DIR, 'moved-blobs')

/** the paths at which a blob is stored, over every org's directory */
function storedBlobPaths(hash: string): string[] {
  if (!existsSync(JOURNEY_DATA)) return []
  const out: string[] = []
  for (const org of readdirSync(JOURNEY_DATA)) {
    if (!org.startsWith('org_')) continue
    const p = join(JOURNEY_DATA, org, 'blobs', hash.slice(0, 2), hash)
    if (existsSync(p)) out.push(p)
  }
  return out
}

/** the pack objects a testRun's batches wrote: `p/{project}/l/{run}/packs/{batch id}.tpk`
 *  under the store's root — only blob keys fan out per org
 *  (`storage.FS.path`), every other key maps 1:1 (openspec
 *  add-ingest-batch-packs, design §3; one pack per batch, a batch with
 *  nothing to store writes none) */
function storedPackPaths(project: string, run: string): string[] {
  const dir = join(JOURNEY_DATA, 'p', project, 'l', run, 'packs')
  if (!existsSync(dir)) return []
  return readdirSync(dir).filter((f) => f.endsWith('.tpk')).map((f) => join(dir, f)).sort()
}

/** THE EVIDENCE CLIPS (A18's pair; R-RL1: never committed): one clip is
 *  written to the test's own output and, under TRACE_NOTICE_PAIRS_DIR=<dir>,
 *  kept there too (ONE capture, two copies); the run's log names each
 *  file's sha256. Without the variable the clips go to the output alone. */
const PAIRS = process.env.TRACE_NOTICE_PAIRS_DIR ?? ''
if (PAIRS) mkdirSync(PAIRS, { recursive: true })
const sha256 = (buf: Buffer): string => createHash('sha256').update(buf).digest('hex')

async function clip(target: Locator | Page, name: string): Promise<void> {
  const out = test.info().outputPath(`${name}.png`)
  const bytes = await target.screenshot({ path: out })
  let kept = ''
  if (PAIRS) {
    kept = join(PAIRS, `${name}.png`)
    writeFileSync(kept, bytes)
  }
  console.log(`shot ${name}.png: ${bytes.length} bytes, sha256 ${sha256(bytes)}${kept ? `, kept at ${kept}` : ''}`)
}

/** the journey world's own binary and the recipe's three variables
 *  (justfile `_journey-serve`): the DB and storage URLs are RELATIVE to the
 *  repository root, the recipe's working directory and the child's */
const JOURNEY_BINARY = join(ROOT, JOURNEY_DIR, 'testorama')
const JOURNEY_JOB_ENV = {
  TESTORAMA_DB: `sqlite://${JOURNEY_DIR}/testorama.db`,
  TESTORAMA_STORAGE: `fs://${JOURNEY_DIR}/data`,
  TESTORAMA_CONFIG_DIR: join(ROOT, JOURNEY_DIR, 'conf'),
}
/** the sweep's allowance: the WHOLE job over the journey world (the guard
 *  projection, the ladder, the orphan links, the blob sweep, the verify — it
 *  lists the world's blobs); measured at 21 ms on a fresh world. The quota
 *  job's pass runs the same sweep first (phase 0), then its enforcement */
const GC_JOB_TIMEOUT_MS = 60_000

/** THE JOB'S OWN DOOR: `admin job run <job>` — `gc` (the sweep cell) or
 *  `quota` (the packed tombstone cell; the registry's name of the byte-quota
 *  job, `ops.JobQuota`) — awaited on the process's EXIT (never a fixed
 *  time), its summary parsed from stdout — ONE indented JSON document
 *  (`commands.full.jobRunExec` prints `Registry.RunOnce`'s map;
 *  `SetupLogging` sends the job's log lines to stderr). The three variables
 *  alone are the child's environment: the recipe's DB, storage and config
 *  dir, nothing of the runner's own. A non-zero exit still carries a summary
 *  (an `error` or `busy` outcome: the caller asserts the outcome and quotes
 *  the summary); stdout that is no JSON rejects, naming both streams. */
function runJobThroughItsOwnDoor(job: 'gc' | 'quota', ref: string): Promise<{ summary: Record<string, unknown>; exit: number | string | null; stderr: string }> {
  return new Promise((resolve, reject) => {
    execFile(JOURNEY_BINARY, ['admin', 'job', 'run', job], { cwd: ROOT, env: JOURNEY_JOB_ENV, timeout: GC_JOB_TIMEOUT_MS, maxBuffer: 16 * 1024 * 1024 }, (err, stdout, stderr) => {
      const exit = err ? (err.code ?? err.signal ?? 'unknown') : 0
      let summary: Record<string, unknown>
      try {
        summary = JSON.parse(stdout) as Record<string, unknown>
      } catch {
        reject(new Error(`${ref}: admin job run ${job} printed no JSON summary on stdout (exit ${String(exit)}); stdout: ${JSON.stringify(stdout.slice(0, 500))}; stderr (tail): ${JSON.stringify(stderr.slice(-800))}`))
        return
      }
      console.log(`${ref}: admin job run ${job} → ${JSON.stringify(summary)}; exit ${String(exit)}`)
      resolve({ summary, exit, stderr })
    })
  })
}

/** THE FIXTURE's failed result: the trace-typed zip, the text and the image
 *  attachments and two links to the loopback port that refuses */
function failedResult(name: string, attachments: { name: string; type: string }[], now: number) {
  return {
    uuid: `journey-trace-${now}`,
    historyId: `journey-trace-${now}`,
    name,
    fullName: 'com.journey.trace.OpenerTest.refusesTheHostedViewer',
    status: 'failed',
    stage: 'finished',
    start: now,
    stop: now + 900,
    labels: [{ name: 'suite', value: 'Journey / Trace' }],
    statusDetails: { message: 'AssertionError: the journey trace fixture fails on purpose' },
    links: [
      { name: 'TRC-1: the cart drops the last item', url: ISSUE_URL, type: 'issue' },
      { name: 'TRC-9', url: `${REFUSED}/tms/9`, type: 'tms' },
    ],
    attachments,
  }
}

const TRACE_ATTACHMENT = { name: 'trace.zip', source: 'trace.zip', type: 'application/vnd.allure.playwright-trace' }

/** make the fixture once (idempotent by ref): the run, ONE failed result
 *  carrying the trace-typed attachment, a text attachment and an image
 *  attachment (the multipart *-result.json part is ONE result object — an
 *  array is quarantined on this lane) and two links to the loopback port
 *  that refuses, then the explicit finish. Every uploaded file must land
 *  `stored` — a quarantined one is a red here, never a fixture that silently
 *  renders no trace action. */
async function ensureTraceFixture(page: Page): Promise<string> {
  const existing = await runIdByRef(page, REF)
  if (existing) {
    // THE SHAPE, read back on a reuse: a fixture made before this change
    // carries the trace alone — a stale one is a red naming the remedy, never
    // a cell that silently skips its P16 legs
    const names = (await resultAttachments(page, existing, RESULT_NAME)).map((a) => a.name)
    expect(names.sort(), `${REF}: the fixture carries the trace, the text and the image attachments (a fixture without them predates add-trace-blocked-notice: just journey-clean, then the journey recipe)`).toEqual(['console.log', 'shot.png', 'trace.zip'])
    return existing
  }
  const base = `/api/v1/projects/${PROJECT}/testruns`
  const created = await page.request.post(base, { data: { external_ref: REF, title: 'Journey trace opener' } })
  expect(created.ok(), `${REF}: the fixture run creates in project ${PROJECT}`).toBe(true)
  const createdBody = (await created.json()) as { data?: { id: string }; id?: string }
  const run = createdBody.data?.id ?? createdBody.id
  const uploaded = await page.request.post(`${base}/${run}/results`, {
    multipart: {
      result: { name: 'journey-trace-result.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(failedResult(RESULT_NAME, [TRACE_ATTACHMENT, { name: 'console.log', source: 'console.log', type: 'text/plain' }, { name: 'shot.png', source: 'shot.png', type: 'image/png' }], Date.now()))) },
      trace: { name: 'trace.zip', mimeType: 'application/vnd.allure.playwright-trace', buffer: TRACE_ZIP },
      console: { name: 'console.log', mimeType: 'text/plain', buffer: Buffer.from(CONSOLE_LOG) },
      shot: { name: 'shot.png', mimeType: 'image/png', buffer: SHOT_PNG },
    },
  })
  expect(uploaded.ok(), `${REF}: the result uploads`).toBe(true)
  const files = ((await uploaded.json()) as { files?: { filename: string; status: string; detail?: string }[] }).files ?? []
  expect(files.map((f) => `${f.filename}: ${f.status}`), `${REF}: every uploaded file is stored`).toEqual(['journey-trace-result.json: stored', 'trace.zip: stored', 'console.log: stored', 'shot.png: stored'])
  const finished = await page.request.post(`${base}/${run}/finish`, { data: { finish_reason: 'explicit' } })
  expect(finished.ok(), `${REF}: the run finishes`).toBe(true)
  const id = await runIdByRef(page, REF)
  expect(id, `${REF}: the fixture run resolves by its ref after its making`).toBeTruthy()
  return id!
}

/** the missed fixture's trace attachment, as the API's listing carries it
 *  (its hash and its viewer URL: public doors both) */
async function missedTrace(page: Page, run: string): Promise<ListedAttachment> {
  const trace = (await resultAttachments(page, run, MISSED_RESULT_NAME)).find((a) => a.name === 'trace.zip')
  expect(trace, `${MISSED_REF}: the API lists the trace attachment`).toBeTruthy()
  return trace!
}

/** the staged state's two reads, side by side for one assertion: the
 *  journey store's files for the hash, and the listing's `missed` flag */
async function readStagedState(page: Page, run: string, hash: string): Promise<{ stored: string[]; missed: boolean | undefined }> {
  return { stored: storedBlobPaths(hash), missed: (await missedTrace(page, run)).missed }
}

/** PRUNE: the blob's file out of the journey store, behind the ledger's
 *  back — moved away under .journey/moved-blobs/ (the rename replaces an
 *  earlier copy; a spec lane stops its server to move a blob, a journey
 *  keeps its own), read back: the store holds the file once before and
 *  none after (MJ1, the move not executed, reds at that read) */
function pruneTraceBlob(hash: string): void {
  const stored = storedBlobPaths(hash)
  expect(stored.length, `${MISSED_REF}: the store holds the blob's file once (org_*/blobs/${hash.slice(0, 2)}/${hash}) — the fs store's layout this recipe reads`).toBe(1)
  mkdirSync(MOVED_BLOBS, { recursive: true })
  renameSync(stored[0]!, join(MOVED_BLOBS, hash))
  expect(storedBlobPaths(hash), `${MISSED_REF}: the prune, read back: the blob is gone from the store`).toEqual([])
}

/** STAGE the missed fixture (openspec fix-trace-missed-journey-under-trust;
 *  idempotent by ref; ONE helper for both cells, the missed cell and the
 *  sweep cell, so each runs alone on a fresh and on a kept world): the state
 *  the cells need is "the blob's file ABSENT from the journey store, the
 *  ledger's row UNFLAGGED" — an object removed from storage behind the
 *  ledger's back — reached through the PUBLIC DOORS, each step read back
 *  before the next:
 *  1. MAKE, once by ref (a fresh world): the run, ONE failed result carrying
 *     the trace-typed zip of MISSED_TRACE_ZIP, every file `stored`, the
 *     explicit finish; then THE PRUNE AT ONCE, BEFORE THE LISTING'S FIRST
 *     READ. The report snapshot is built at its first read and memoized
 *     (`reports.Synthesizer.SnapshotFor`): under the landed law it reads the
 *     ledger and the order is free, but the pin's teeth against an eager
 *     probe (MG5) need the first build to find the store EMPTY: a prune
 *     after a cached build surfaces only on the next stamp-moving change
 *     (the old law's own PRUNED-BLOB CAVEAT; the old cell's order was this
 *     one, its prune after the finish and before any read). The make's
 *     response names the hash for that prune; the listing is the authority
 *     and must agree (the hash comes from the API: on a kept world the make
 *     does not run, and no remembered file names it).
 *  2. THE LISTING: the hash (and, on a kept world, the flag).
 *  3. REPAIR, when the listing says missed (a kept world: an earlier run's
 *     read or sweep flagged the row; a fresh world's row cannot be flagged,
 *     its make just landed it): the attachment's own bytes re-sent ALONE to
 *     the fixture's run — the ingest's repair (the `ingest` letter "Lone
 *     re-send of linked attachment bytes is a blob-plane noop": the file
 *     reports noop, the blob is written once, the flag cleared; a finished
 *     run accepts it) — read back: the store holds the file again and the
 *     API lists the attachment not missed.
 *  4. PRUNE, when the store still holds the file (a kept world).
 *  5. THE STAGED STATE, read back: the store holds no file and the API
 *     STILL lists the attachment not missed — the lazy truth
 *     (`web-ui-reports` "Missing attachments follow the registry": the
 *     ledger says present because nothing has told it otherwise).
 *  Returns the run id; the cell reads the hash and the viewer URL from the
 *  listing. Every message names MISSED_REF and the state it reads. */
async function stageRemovedTraceFixture(page: Page): Promise<string> {
  // THE FIXTURE IS A STANDALONE BLOB under the default world (openspec
  // add-ingest-batch-packs): its trace sits at or above the pack ceiling, so
  // the ingest keeps it as its own blob object — the file this staging
  // prunes (`pruneTraceBlob` reads that file). A later ceiling change reds
  // HERE, naming the knob.
  expect(MISSED_TRACE_ZIP.byteLength, `${MISSED_REF}: the missed fixture's trace zip stands at or above the pack ceiling (${PACK_CEILING_BYTES} bytes: limits.pack_ceiling_kb's default, ${PACK_CEILING_KB} KiB) — below it the trace is a member of its batch's pack, with no standalone file to prune (the landing read's two red cells); the zip: ${MISSED_TRACE_ZIP.byteLength} bytes; remedy: raise MISSED_TRACE_PADDING_BYTES past the new ceiling`).toBeGreaterThanOrEqual(PACK_CEILING_BYTES)
  const base = `/api/v1/projects/${PROJECT}/testruns`
  /** the hash the make's response named (a fresh world; '' on a kept one) */
  let madeHash = ''
  if (!(await runIdByRef(page, MISSED_REF))) {
    const created = await page.request.post(base, { data: { external_ref: MISSED_REF, title: 'Journey trace missed' } })
    expect(created.ok(), `${MISSED_REF}: the fixture run creates in project ${PROJECT}`).toBe(true)
    const createdBody = (await created.json()) as { data?: { id: string }; id?: string }
    const made = createdBody.data?.id ?? createdBody.id
    const uploaded = await page.request.post(`${base}/${made}/results`, {
      multipart: {
        result: { name: 'journey-trace-missed-result.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(failedResult(MISSED_RESULT_NAME, [TRACE_ATTACHMENT], Date.now()))) },
        trace: { name: 'trace.zip', mimeType: 'application/vnd.allure.playwright-trace', buffer: MISSED_TRACE_ZIP },
      },
    })
    expect(uploaded.ok(), `${MISSED_REF}: the result uploads`).toBe(true)
    const body = (await uploaded.json()) as { files?: { filename: string; status: string; hash?: string }[] }
    expect((body.files ?? []).map((f) => `${f.filename}: ${f.status}`), `${MISSED_REF}: every uploaded file is stored`).toEqual(['journey-trace-missed-result.json: stored', 'trace.zip: stored'])
    madeHash = body.files?.find((f) => f.filename === 'trace.zip')?.hash ?? ''
    expect(madeHash, `${MISSED_REF}: the make's response names the stored trace's content hash`).not.toBe('')
    const finished = await page.request.post(`${base}/${made}/finish`, { data: { finish_reason: 'explicit' } })
    expect(finished.ok(), `${MISSED_REF}: the run finishes`).toBe(true)
    // THE PRUNE before the listing's first read (the helper's doc, step 1)
    pruneTraceBlob(madeHash)
  }
  const id = await runIdByRef(page, MISSED_REF)
  expect(id, `${MISSED_REF}: the fixture run resolves by its ref`).toBeTruthy()
  const run = id!

  // 2. THE LISTING: the hash, the public door
  const listed = await missedTrace(page, run)
  const hash = listed.hash ?? ''
  expect(hash, `${MISSED_REF}: the API's listing carries the trace's content hash`).not.toBe('')
  if (madeHash) expect(hash, `${MISSED_REF}: the listing's hash is the one the make's response named`).toBe(madeHash)
  // THE SHAPE, read back on a reuse: a fixture made before the pack ceiling
  // landed carries the unpadded zip — another hash — and the repair below
  // would link a second row instead of restoring this one; a stale one is
  // a red naming the remedy
  if (!madeHash) expect(listed.size, `${MISSED_REF}: the fixture's trace is the padded zip, at or above the pack ceiling (a fixture made before add-ingest-batch-packs predates it: just journey-clean, then the journey recipe)`).toBe(MISSED_TRACE_ZIP.byteLength)

  // 3. REPAIR, on a flagged world (a kept world an earlier run or sweep left
  // flagged): the lone re-send of the trace's own bytes
  let repaired = false
  if (!madeHash && (await missedTrace(page, run)).missed) {
    repaired = true
    const resent = await page.request.post(`${base}/${run}/results`, {
      multipart: { trace: { name: 'trace.zip', mimeType: 'application/vnd.allure.playwright-trace', buffer: MISSED_TRACE_ZIP } },
    })
    expect(resent.ok(), `${MISSED_REF}: the finished run accepts the lone re-send of the trace's own bytes`).toBe(true)
    const body = (await resent.json()) as { files?: { filename: string; status: string }[] }
    expect((body.files ?? []).map((f) => `${f.filename}: ${f.status}`), `${MISSED_REF}: the lone re-send reports noop (the ingest's repair: no raw copy, no registry row, the blob written once, the flag cleared)`).toEqual(['trace.zip: noop'])
    expect(await readStagedState(page, run, hash), `${MISSED_REF}: the repair, read back: the store holds the blob's file again and the API lists the attachment not missed`).toEqual({ stored: [expect.any(String)], missed: false })
  }

  // 4. PRUNE, when the store still holds the file (a kept world)
  let pruned = madeHash !== ''
  if (storedBlobPaths(hash).length > 0) {
    pruneTraceBlob(hash)
    pruned = true
  }

  // 5. THE STAGED STATE: the lazy truth — the ledger's row stands unflagged
  const staged = await readStagedState(page, run, hash)
  expect(staged, `${MISSED_REF}: the staged state, read back: the store holds no file for the hash and the API STILL lists the attachment not missed (the lazy truth: the ledger's row is unflagged)`).toEqual({ stored: [], missed: false })
  console.log(`${MISSED_REF}: staged through the public doors (made: ${madeHash !== ''}; repaired: ${repaired}; pruned: ${pruned}); the staged state read back: ${JSON.stringify(staged)}`)
  return run
}

/** THE MOUNT: the vendored Awesome viewer on the standalone mount, booted
 *  (its tree rendered: a leaf, or a suite's arrow to expand). The counter's
 *  mount origin is bound BEFORE the navigation — from the fixture's
 *  baseURL, the server the journey walks — so the mount's own boot fetches
 *  are the mount's from their first request. */
async function openAwesomeMount(page: Page, run: string, baseURL: string | undefined, counter: Counter): Promise<string> {
  expect(baseURL, "the journey fixture's baseURL (the config's TOR_JOURNEY_BASE)").toBeTruthy()
  const mountOrigin = new URL(baseURL!).origin
  counter.bindMount(mountOrigin)
  await page.goto(`/testruns/${run}/report/awesome/`)
  await expect(
    page.locator('[data-testid="tree-leaf"], [data-testid="tree-arrow"]').first(),
    'the Awesome viewer boots: its tree renders',
  ).toBeVisible({ timeout: 15_000 })
  expect(new URL(page.url()).origin, 'the mount is served by the journey server').toBe(mountOrigin)
  return mountOrigin
}

/** open a result in the Awesome tree: expand until its leaf is rendered,
 *  then click it (the leaf is located by its name — the fixture's data) */
async function openAwesomeResult(page: Page, name: string): Promise<void> {
  const leaf = page.locator('[data-testid="tree-leaf"]', { hasText: name })
  for (let round = 0; round < 5 && (await leaf.count()) === 0; round++) {
    for (const arrow of await page.locator('[data-testid="tree-arrow"]').all()) {
      await arrow.click({ timeout: 1_000 }).catch(() => undefined)
    }
  }
  await expect(leaf, `the result "${name}" is a leaf of the Awesome tree`).toBeVisible()
  await leaf.click()
  await expect(page.getByTestId('test-result-tab-attachments'), 'the result opens: its tab bar renders').toBeVisible()
}

/** the attachment's row in the result's attachments tab (the row's actions
 *  render expanded by default; the row is located by its file name) */
async function attachmentRow(page: Page, name: string): Promise<Locator> {
  await page.getByTestId('test-result-tab-attachments').click()
  const row = page.locator(`[data-testid="${ATTACHMENT_ROW}"]`, { hasText: name })
  await expect(row, `the attachment ${name} renders its row`).toBeVisible()
  await row.scrollIntoViewIfNeeded()
  return row
}

/** an action button of the row, located by its TOOLTIP TEXT — each button
 *  is hovered and the tooltip read; the one whose tooltip reads `text` is
 *  it (never by its position: design §5). The tooltip is the text the
 *  hover renders (the vendored build gives it a CSS-module class and no
 *  role — the text is the stable shape); a row without it is a red, never
 *  a skip. */
async function actionByTooltip(page: Page, row: Locator, text: string): Promise<Locator> {
  const buttons = row.locator('button')
  await expect(buttons.first(), 'the attachment row renders its actions').toBeVisible()
  const tip = page.getByText(text, { exact: true })
  expect(await tip.count(), `no tooltip reading "${text}" is on the page before any hover (the lookup must not be satisfied by a stray match)`).toBe(0)
  const n = await buttons.count()
  for (let i = 0; i < n; i++) {
    const button = buttons.nth(i)
    await button.hover()
    const shown = await tip.waitFor({ state: 'visible', timeout: 900 }).then(
      () => true,
      () => false,
    )
    await page.mouse.move(0, 0)
    await tip.waitFor({ state: 'hidden', timeout: 900 }).catch(() => undefined)
    if (shown) return button
  }
  throw new Error(`no action of the row shows the tooltip "${text}" (the row's ${n} buttons were hovered)`)
}

/** close every page of the context but the cell's own */
async function closeOtherPages(page: Page, context: BrowserContext): Promise<void> {
  for (const p of context.pages()) {
    if (p !== page) await p.close().catch(() => undefined)
  }
}

/** the notice, by its test id */
const notice = (page: Page): Locator => page.getByTestId(NOTICE)
/** the vendored attachment modal's overlay, by its test id */
const vendoredOverlay = (page: Page): Locator => page.getByTestId(VENDORED_OVERLAY)

/** THE ACTION MARK: the cell's own attribute on the trace action, by which
 *  "the same element" is read after a close (the vendored row keeps its node
 *  through the modal; a re-rendered action would be a focus returned to a
 *  detached node, and the focus read would red) */
const ACTION_MARK = 'data-tor-probe-action'

/** the trace action of a row — THE ACTION — located by its tooltip and marked */
async function traceAction(page: Page, row: Locator): Promise<Locator> {
  const trace = await actionByTooltip(page, row, TOOLTIP_TRACE)
  await trace.evaluate((el, mark) => el.setAttribute(mark, ''), ACTION_MARK)
  return trace
}

/** the element that holds the focus, described */
interface FocusRead {
  tag: string
  testid: string | null
  noticeButton: string | null
  isAction: boolean
  insideNotice: boolean
}

const readFocus = (page: Page): Promise<FocusRead> =>
  page.evaluate((mark) => {
    const a = document.activeElement
    if (!a || a === document.body) return { tag: 'BODY', testid: null, noticeButton: null, isAction: false, insideNotice: false }
    return {
      tag: a.tagName,
      testid: a.getAttribute('data-testid'),
      noticeButton: a.getAttribute('data-notice'),
      isAction: a.hasAttribute(mark),
      insideNotice: Boolean(a.closest('[data-testid="tor-trace-notice"]')),
    }
  }, ACTION_MARK)

/** the notice's and the vendored modal's state, read in the mount's document */
const readNoticeState = (page: Page): Promise<{ open: boolean | null; overlayPresent: boolean; overlayDisplay: string | null; overlayInline: string | null; bodyOverflow: string }> =>
  page.evaluate(
    ([noticeId, overlayId]) => {
      const d = document.getElementById(noticeId) as HTMLDialogElement | null
      const o = document.querySelector<HTMLElement>(`[data-testid="${overlayId}"]`)
      return {
        open: d ? d.open : null,
        overlayPresent: o !== null,
        overlayDisplay: o ? getComputedStyle(o).display : null,
        overlayInline: o ? o.getAttribute('style') : null,
        bodyOverflow: document.body.style.overflow,
      }
    },
    [NOTICE, VENDORED_OVERLAY] as const,
  )

/** refuse the trace action and wait for the notice: the action clicked, the
 *  notice open and visible, the entrance animation over */
async function showNotice(page: Page, trace: Locator): Promise<void> {
  await trace.click()
  await expect(notice(page), 'the refused action shows the notice').toBeVisible({ timeout: 5_000 })
  await page.waitForTimeout(350)
}

/** A CLOSE READ WHOLE: the notice hidden, the focus back on THE ACTION (the
 *  same element), the vendored modal gone from the mount and the page's
 *  scroll free (P14's return, P15's two reads). */
async function expectClosedAndReturned(page: Page, via: string): Promise<void> {
  await expect(notice(page), `${via}: the notice closes`).toBeHidden({ timeout: 3_000 })
  await page.waitForTimeout(150)
  const focus = await readFocus(page)
  expect(focus.isAction, `${via}: the focus is back on the action, the same element (read: ${JSON.stringify(focus)})`).toBe(true)
  await expect(vendoredOverlay(page), `${via}: no vendored attachment modal remains in the mount`).toHaveCount(0)
  // awaited, never read once: the viewer releases the lock in an after-paint
  // effect, so the overlay leaves the DOM up to a frame or more before the lock
  await expect.poll(async () => (await readNoticeState(page)).bodyOverflow, { message: `${via}: the page's scroll lock is released` }).not.toBe('hidden')
}

test("trace-opener-never-leaves: the Awesome trace action opens no popup, no request leaves the instance, Testorama's own notice shows in place of the viewer's dialog; the host and the blank window by name are refused; a same-origin open still opens; the download starts", async ({ page, context, baseURL, clean }) => {
  await stubHost(context)
  const counter = offOriginCounter(context)
  // THE WITNESS FIRST (M4): the counter is proven live, then reset
  await witnessCounterLive(context, counter)
  expect(counter.left, 'the counter is reset before the cell reads the mount').toEqual([])

  const run = await ensureTraceFixture(page)
  const mountOrigin = await openAwesomeMount(page, run, baseURL, counter)
  await openAwesomeResult(page, RESULT_NAME)
  const row = await attachmentRow(page, 'trace.zip')

  // THE ACTION, by its tooltip ("Open Playwright Trace", read on hover)
  const trace = await actionByTooltip(page, row, TOOLTIP_TRACE)
  const popups: Page[] = []
  page.on('popup', (p) => popups.push(p))
  const pagesBefore = context.pages().length
  await trace.click()

  // THE ZERO-READ, after the opener's own delays (750 + 1750 ms): no popup
  // ever opened, the context's page count is unchanged, no request left —
  // ONE reading of the three observables (the base's own reading, recorded
  // once in the change's handoff, was a popup and the host's requests)
  await page.waitForTimeout(OPENER_DELAYS_MS)
  const reading = { popups: popups.length, pages: context.pages().length - pagesBefore, offOriginRequests: [...counter.left] }
  expect(reading, "the trace click left no popup, no page, no request off the instance's origin (context-wide, at initiation, whatever its fate)").toEqual({ popups: 0, pages: 0, offOriginRequests: [] })
  await closeOtherPages(page, context)

  // THE NOTICE (openspec add-trace-blocked-notice — the block that read the
  // viewer's own popup-blocked dialog before it, P10's DIALOG block, MOVED):
  // Testorama's own dialog, written by the shell, in the refused action's
  // place — open and visible, a modal alert dialog named by its title and
  // described by its text and its command, with its copy; the vendored
  // dialog's overlay is in the DOM and NOT visible (the notice's script
  // hides it before the first paint), so its advice is readable nowhere
  const ours = notice(page)
  await expect(ours, "the refused opener shows Testorama's own notice").toBeVisible()
  await expect(ours, 'the notice is a modal alert dialog').toHaveAttribute('role', 'alertdialog')
  await expect(ours).toHaveAttribute('aria-modal', 'true')
  await expect(page.getByRole('alertdialog', { name: TITLE }), 'the notice is named by its title').toBeVisible()
  await expect(ours, 'the notice is described by its text and its command').toHaveAttribute('aria-describedby', 'tor-trace-notice-text tor-trace-notice-cmd')
  await expect(ours).toContainText(TITLE)
  await expect(ours).toContainText(TEXT)
  await expect(ours).toContainText(CMD)
  await expect(page.getByRole('button', { name: 'Download trace' }), 'the notice offers the row’s own download as its primary button').toBeVisible()
  await expect(page.getByRole('button', { name: 'Close' }), 'the notice offers Close').toBeVisible()
  await expect(vendoredOverlay(page), "the vendored dialog's overlay is in the DOM").toHaveCount(1)
  await expect(vendoredOverlay(page), "the vendored dialog's overlay is not visible (an empty box: hidden by an inline display: none)").not.toBeVisible()
  await expect(page.getByTestId(VENDORED_BLOCKED), "the viewer's own popup-blocked dialog is hidden with its overlay: its advice is readable nowhere").not.toBeVisible()

  // THE EXPLICIT-HOST CASE (M6): an open naming the host, from the mount's
  // own document, returns null and opens no popup
  const hostOpen = await page.evaluate(() => window.open('https://trace.playwright.dev/', '_blank') === null)
  expect(hostOpen, 'window.open naming trace.playwright.dev returns null in the mount').toBe(true)
  // THE BLANK-WINDOW CASE (M2b): about:blank?x is a blank document by PROTOCOL — refused
  const blankOpen = await page.evaluate(() => window.open('about:blank?x', '_blank') === null)
  expect(blankOpen, 'window.open("about:blank?x") returns null in the mount (the about: protocol, not the bare href)').toBe(true)
  await page.waitForTimeout(400)
  expect(popups, 'the refused opens opened no popup').toEqual([])
  expect(context.pages().length, "the context's page count is unchanged after the refused opens").toBe(pagesBefore)
  expect(counter.left, 'the refused opens left no request').toEqual([])
  await closeOtherPages(page, context)

  // THE POSITIVE LEG (M3): a same-origin open from the mount's own document
  // returns a window and a popup OPENS (the links cell cannot see this
  // mutant: its issue link is an anchor). THE ESCAPE LEG reads the notice
  // closing and the vendored dialog gone with it (the viewer's own key path)
  await page.keyboard.press('Escape')
  await expect(ours, 'the notice closes on Escape').toBeHidden({ timeout: 3_000 })
  await expect(page.getByTestId(VENDORED_BLOCKED), "the viewer's own popup-blocked dialog is gone with the notice").toHaveCount(0)
  await expect(vendoredOverlay(page), 'the vendored modal is gone with the notice').toHaveCount(0)
  const sameOriginOpened = context.waitForEvent('page', { timeout: 5_000 }).catch(() => null)
  const sameOriginOpen = await page.evaluate(() => window.open('#tor-open-guard-leg', '_blank') !== null)
  expect(sameOriginOpen, 'a same-origin window.open returns a window in the mount (a guard refusing EVERY open reds here — M3)').toBe(true)
  const sameOriginPage = await sameOriginOpened
  expect(sameOriginPage, 'the same-origin open opened a popup on the mount').toBeTruthy()
  await expect(sameOriginPage!, 'the same-origin popup is the mount\'s own document').toHaveURL((u) => u.origin === mountOrigin)
  await sameOriginPage!.close()
  expect(counter.left, 'a same-origin popup leaves no request off the origin').toEqual([])

  // THE DOWNLOAD (P11): the attachment row's download starts
  const download = page.waitForEvent('download')
  const downloadButton = await actionByTooltip(page, row, TOOLTIP_DOWNLOAD)
  await downloadButton.click()
  expect(await download, "the attachment's download starts").toBeTruthy()
  await closeOtherPages(page, context)
  clean('the Awesome mount under the guard: the trace action refused, the notice, the download')
})

test("awesome-links-still-open: the result's issue link opens a popup from the Awesome mount and the counter counts its request (the guard refuses only what it must)", async ({ page, context, baseURL, clean }) => {
  await stubHost(context)
  const counter = offOriginCounter(context)
  // THE WITNESS FIRST (M4): the counter is proven live, then reset
  await witnessCounterLive(context, counter)
  expect(counter.left, 'the counter is reset before the cell reads the mount').toEqual([])

  const run = await ensureTraceFixture(page)
  await openAwesomeMount(page, run, baseURL, counter)
  await openAwesomeResult(page, RESULT_NAME)

  // THE ISSUE LINK: an <a target="_blank"> — the guard wraps window.open
  // alone, so the browser's own opens it; its popup's request is the
  // counter's positive leg
  const link = page.locator('[data-testid="test-result-meta-link"] a', { hasText: 'TRC-1' })
  await expect(link, "the result's issue link renders in the Awesome mount").toBeVisible()
  await expect(link).toHaveAttribute('href', ISSUE_URL)
  await expect(link).toHaveAttribute('target', '_blank')
  const opened = context.waitForEvent('page')
  await link.click()
  const popup = await opened
  await expect
    .poll(() => counter.left.filter((u) => u.includes(ISSUE_URL)).length, "the issue link's popup request is COUNTED by the context-wide counter (the blind counter M4 reds here)")
    .toBeGreaterThanOrEqual(1)
  await popup.close().catch(() => undefined)
  await closeOtherPages(page, context)
  clean("the Awesome mount under the guard: the result's issue link opens")
})

/** THE HARDENING's cell (openspec fix-popup-guard-hardening — P7, P8, P9,
 *  P12 and the live open): the guard reads what the CALL names. Every
 *  refused call is read by its RETURN (`=== null`), each on its own line so
 *  a mutant reds on ITS leg; the throwing conversion by its throw. After
 *  each pin the three observables are read together: the context's page
 *  count unchanged, no page event, the counter at zero. */
test("guard-reads-what-the-call-names: a same-origin window.open and a three-argument document.open are live first; then the guard reads what the call names — the host after normalization (a trailing dot, a percent-encoded dot, the case folded), the string value once (a boxed empty string, an empty array, an absent destination; a throwing conversion throws), document.open by argument count (three or more refused, fewer the browser's own in a window to the mount's own document, the guard witnessed there first)", async ({ page, context, baseURL, clean }) => {
  await stubHost(context)
  const counter = offOriginCounter(context)
  // THE WITNESS FIRST (M4): the counter is proven live, then reset
  await witnessCounterLive(context, counter)
  expect(counter.left, 'the counter is reset before the cell reads the mount').toEqual([])

  const run = await ensureTraceFixture(page)
  const mountOrigin = await openAwesomeMount(page, run, baseURL, counter)
  const mountPath = new URL(page.url()).pathname
  const pagesBefore = context.pages().length
  /** every page the context gains once the live opens are done: none until P12 opens its own */
  const openedWhileRefusing: Page[] = []
  /** the three observables of a refused pin, read together after a settle */
  const readNothingOpened = async (where: string): Promise<void> => {
    await page.waitForTimeout(400)
    expect(context.pages().length, `${where}: the context's page count is unchanged`).toBe(pagesBefore)
    expect(openedWhileRefusing, `${where}: no window opened`).toEqual([])
    expect(counter.left, `${where}: no request left the instance's origin`).toEqual([])
  }

  // THE LIVE OPEN, FIRST (the nulls' proof): from the mount's own document,
  // BEFORE any refusal — a same-origin window.open (the standing cell's M3
  // leg) and a three-argument document.open to a same-origin URL each
  // return a window and OPEN A POPUP. A context that blocked popups would
  // make every `=== null` below the browser's, not the guard's.
  const liveWindowOpened = context.waitForEvent('page', { timeout: 5_000 }).catch(() => null)
  const liveWindow = await page.evaluate(() => window.open('#', '_blank') !== null)
  const liveWindowPage = await liveWindowOpened
  expect(liveWindow, 'THE LIVE OPEN: a same-origin window.open returns a window in the mount').toBe(true)
  expect(liveWindowPage, 'THE LIVE OPEN: the same-origin window.open opened a popup').toBeTruthy()
  await expect(liveWindowPage!, 'the live window.open popup is the mount\'s own document').toHaveURL((u) => u.origin === mountOrigin)
  await liveWindowPage!.close()
  const liveDocumentOpened = context.waitForEvent('page', { timeout: 5_000 }).catch(() => null)
  const liveDocument = await page.evaluate(() => document.open('#', '_blank', '') !== null)
  const liveDocumentPage = await liveDocumentOpened
  expect(liveDocument, 'THE LIVE OPEN: a three-argument document.open to a same-origin URL returns a window in the mount').toBe(true)
  expect(liveDocumentPage, 'THE LIVE OPEN: the three-argument document.open opened a popup').toBeTruthy()
  await expect(liveDocumentPage!, 'the live document.open popup is the mount\'s own document').toHaveURL((u) => u.origin === mountOrigin)
  await liveDocumentPage!.close()
  expect(counter.left, 'the live popups, same-origin, left no request off the origin').toEqual([])
  context.on('page', (p) => openedWhileRefusing.push(p))

  // P7 — THE HOST AFTER NORMALIZATION (M7 the normalization removed; M7b
  // the lower-casing removed): the URL parser keeps a trailing dot, decodes
  // a percent-encoded dot under https, and leaves an opaque host's case
  // alone — each names the host
  const dotted = await page.evaluate(() => window.open('https://trace.playwright.dev./', '_blank') === null)
  expect(dotted, 'P7: window.open naming trace.playwright.dev. (a trailing dot) returns null').toBe(true)
  const percentDotted = await page.evaluate(() => window.open('https://trace.playwright.dev%2e/', '_blank') === null)
  expect(percentDotted, 'P7: window.open naming trace.playwright.dev%2e (a percent-encoded dot) returns null').toBe(true)
  const upperCase = await page.evaluate(() => window.open('foo://TRACE.PLAYWRIGHT.DEV./', '_blank') === null)
  expect(upperCase, 'P7: window.open naming foo://TRACE.PLAYWRIGHT.DEV. (an opaque host, its case kept) returns null').toBe(true)
  await readNothingOpened('P7')

  // P8 — THE STRING VALUE, ONCE (M8 the empty test back on the raw value;
  // M8b the conversion inside the try; M8c the absent test dropped): a
  // boxed empty string and an empty array are the EMPTY destination;
  // undefined and null are the ABSENT destination; a conversion that
  // throws THROWS to the caller, as the browser's own open does. The DOM's
  // types forbid each of these arguments on purpose; the page's own open
  // is read with its arguments widened to `unknown`, so what is passed is
  // the runtime value the guard must read — never a value the types let by.
  const boxed = await page.evaluate(() => {
    const open = window.open as (url?: unknown, target?: string) => Window | null
    return open(new String(''), '_blank') === null
  })
  expect(boxed, 'P8: window.open(new String("")) returns null (a boxed empty string is empty)').toBe(true)
  const emptyArray = await page.evaluate(() => {
    const open = window.open as (url?: unknown, target?: string) => Window | null
    return open([], '_blank') === null
  })
  expect(emptyArray, 'P8: window.open([]) returns null (an empty array is empty)').toBe(true)
  const absentUndefined = await page.evaluate(() => window.open(undefined, '_blank') === null)
  expect(absentUndefined, 'P8: window.open(undefined) returns null (the absent destination)').toBe(true)
  const absentNull = await page.evaluate(() => {
    const open = window.open as (url?: unknown, target?: string) => Window | null
    return open(null, '_blank') === null
  })
  expect(absentNull, 'P8: window.open(null) returns null (the absent destination)').toBe(true)
  const thrown = await page.evaluate(() => {
    const open = window.open as (url?: unknown, target?: string) => Window | null
    try {
      const w = open(
        {
          toString() {
            throw new RangeError('tor-p8')
          },
        },
        '_blank',
      )
      return w === null ? 'null' : 'window'
    } catch (e) {
      return `throws ${(e as Error).name}`
    }
  })
  expect(thrown, 'P8: a destination whose toString throws THROWS to the caller (never null)').toBe('throws RangeError')
  await readNothingOpened('P8')

  // P9 — document.open BY ARGUMENT COUNT (M9 the wrap removed; M9c the wrap
  // keyed on three exactly): three arguments are the window-open form — the
  // host, then an empty string, each with a window name and the features —
  // and a fourth argument changes nothing
  const documentHost = await page.evaluate(() => document.open('https://trace.playwright.dev/', '_blank', '') === null)
  expect(documentHost, 'P9: document.open naming trace.playwright.dev with three arguments returns null').toBe(true)
  const documentEmpty = await page.evaluate(() => document.open('', '_blank', '') === null)
  expect(documentEmpty, 'P9: document.open("", "_blank", "") with three arguments returns null').toBe(true)
  const documentFour = await page.evaluate(() => {
    // a fourth argument: the DOM's type stops at three, the browser does not
    const open = document.open as (...args: unknown[]) => Document | Window | null
    return open('', '_blank', '', 'x') === null
  })
  expect(documentFour, 'P9: document.open("", "_blank", "", "x") with four arguments returns null').toBe(true)
  await readNothingOpened('P9')

  // P12 — THE CLASSIC FORM, UNTOUCHED (M9b the wrap keyed on every call):
  // a same-origin window the cell opens FROM the mount TO THE MOUNT'S OWN
  // DOCUMENT — `#`, the mount's URL with an empty fragment: the viewer
  // reads a named fragment as a result id and fetches it (never the mount
  // itself: the classic form replaces the document) — where the shell
  // boots again and the guard with it. THE WITNESS FIRST — a three-argument
  // document.open to the host returns null THERE (a window without the wrap
  // would pass the classic form vacuously under M9b); then, in it,
  // document.open() hands the document back and a write lands. The RETURN
  // is read: a write alone proves nothing — document.write after load opens
  // the document natively by itself.
  const mountOpened = context.waitForEvent('page', { timeout: 5_000 }).catch(() => null)
  const mountWindow = await page.evaluate(() => window.open('#', '_blank') !== null)
  const mountPage = await mountOpened
  expect(mountWindow, 'P12: the cell opens a window from the mount').toBe(true)
  expect(mountPage, 'P12: the window opened').toBeTruthy()
  await expect(mountPage!, 'P12: the window is the mount\'s own document').toHaveURL((u) => u.origin === mountOrigin && u.pathname === mountPath)
  // the shell boots in the window as it boots in the mount: its tree renders
  await expect(
    mountPage!.locator('[data-testid="tree-leaf"], [data-testid="tree-arrow"]').first(),
    'P12: the shell boots in the window (its tree renders)',
  ).toBeVisible({ timeout: 15_000 })
  const witnessed = await mountPage!.evaluate(() => document.open('https://trace.playwright.dev/', '_blank', '') === null)
  expect(witnessed, 'P12: THE WITNESS — a three-argument document.open to the host returns null in the window (the guard boots there)').toBe(true)
  // P12 — THE TWO-ARGUMENT CLASSIC FORM (fix-test-mechanics-batch-9, M9d the
  // wrap keyed on two or more): `document.open('', 'replace')` is the
  // browser's own call to reopen a document for writing — two arguments, an
  // empty first argument. The standing legs call document.open with no
  // argument or with three or four, so a wrap keyed on `>= 2` survived every
  // one of them: it mis-reads only this shape, whose empty first argument
  // `refused` answers true. The RETURN is read (a write alone opens a loaded
  // document natively): the document comes back, never null; no window opens,
  // no request leaves the instance's origin.
  const pagesAtTwo = context.pages().length
  const classicTwo = await mountPage!.evaluate(() => {
    const handed = document.open('', 'replace')
    const isDocument = handed !== null && typeof handed === 'object' && handed === document
    document.write('<i id="tor-p12-two">written by the two-argument form</i>')
    document.close()
    return { isDocument, wrote: document.getElementById('tor-p12-two') !== null }
  })
  expect(classicTwo, "P12: document.open('', 'replace') — the classic form with two arguments — hands the document back and a write lands (the browser's own; a wrap keyed on two or more answers null)").toEqual({ isDocument: true, wrote: true })
  expect(context.pages().length, 'P12 (two arguments): no window opened').toBe(pagesAtTwo)
  expect(counter.left, "P12 (two arguments): no request left the instance's origin").toEqual([])
  const classic = await mountPage!.evaluate(() => {
    const handed = document.open()
    const isDocument = handed !== null && typeof handed === 'object' && handed === document
    document.write('<i id="tor-p12-written">written</i>')
    document.close()
    return { isDocument, wrote: document.getElementById('tor-p12-written') !== null }
  })
  expect(classic, "P12: document.open() with no argument hands the document back and a write lands (the browser's own classic form)").toEqual({ isDocument: true, wrote: true })
  await mountPage!.close()
  expect(counter.left, "P12: no request left the instance's origin").toEqual([])
  clean('the Awesome mount under the hardened guard: the guard reads what the call names')
})

/** THE NOTICE's cell (openspec add-trace-blocked-notice — P13, P14, P15, P16
 *  and P17 on the standing fixture, light 1440): the refused action shows
 *  Testorama's own notice in the vendored dialog's place; the focus moves in
 *  and returns by every close; a click inside closes nothing; the vendored
 *  modal is gone and the page unlocked after each; the download starts by
 *  the notice's button alone; and no other action raises the notice. */
test("trace-blocked-notice: the refused trace action shows Testorama's own notice (P13: a modal alert dialog named by its title, described by its text and command; the vendored overlay hidden, its advice readable nowhere); the focus in and back by Escape, Close and the backdrop, by a synthetic click too, Tab inside, a click inside closes nothing (P14); the vendored modal gone and the page unlocked, the notice again on a second refusal (P15); the download by the button alone (P17); never on another action (P16)", async ({ page, context, baseURL, clean }) => {
  await stubHost(context)
  const counter = offOriginCounter(context)
  // THE WITNESS FIRST (M4): the counter is proven live, then reset
  await witnessCounterLive(context, counter)
  expect(counter.left, 'the counter is reset before the cell reads the mount').toEqual([])

  const run = await ensureTraceFixture(page)
  await openAwesomeMount(page, run, baseURL, counter)
  await openAwesomeResult(page, RESULT_NAME)
  const row = await attachmentRow(page, 'trace.zip')
  const trace = await traceAction(page, row)
  /** every download the page starts, in order (P17 reads the list) */
  const downloads: string[] = []
  page.on('download', (d) => downloads.push(d.suggestedFilename()))

  // P13 — THE NOTICE on the refused action
  await showNotice(page, trace)
  await expect(notice(page), 'P13: the notice is a modal alert dialog').toHaveAttribute('role', 'alertdialog')
  await expect(notice(page)).toHaveAttribute('aria-modal', 'true')
  await expect(page.getByRole('alertdialog', { name: TITLE }), 'P13: named by its title').toBeVisible()
  await expect(notice(page), 'P13: described by its text and its command').toHaveAttribute('aria-describedby', 'tor-trace-notice-text tor-trace-notice-cmd')
  await expect(notice(page).locator('[data-notice-copy="title"]'), 'P13: the title (the standing copy, shown)').toHaveText(TITLE)
  await expect(notice(page).locator('[data-notice-copy="title"]')).toBeVisible()
  await expect(notice(page).locator('[data-notice-copy="text"]'), 'P13: the text (the standing copy, shown)').toHaveText(TEXT)
  await expect(notice(page).locator('[data-notice-copy="text"]')).toBeVisible()
  await expect(notice(page).locator('[data-notice-copy="missed-title"]'), 'P13: the no-download title is hidden for a trace that is on the instance').toBeHidden()
  await expect(notice(page).locator('[data-notice-copy="missed-text"]'), 'P13: the no-download text is hidden for a trace that is on the instance').toBeHidden()
  await expect(notice(page).locator('code'), 'P13: the command').toHaveText(CMD)
  await expect(notice(page).getByRole('button'), 'P13: two buttons, the download first').toHaveText(['Download trace', 'Close'])
  const shown = await readNoticeState(page)
  expect(shown.overlayPresent, 'P13: the vendored overlay is in the DOM (its modal is still mounted, hidden)').toBe(true)
  expect(shown.overlayDisplay, 'P13: the vendored overlay is not visible (an inline display: none)').toBe('none')
  await expect(vendoredOverlay(page), 'P13: the vendored overlay paints nothing').not.toBeVisible()
  await expect(page.getByTestId(VENDORED_BLOCKED), "P13: the viewer's advice is readable nowhere").not.toBeVisible()
  await expect(page.getByText('Browser blocked opening Playwright Trace Viewer.'), 'P13: the advice paints nowhere on the page (its node sits in the hidden overlay)').not.toBeVisible()
  expect(downloads, 'P13: no download started by the refusal').toEqual([])

  // P14 — THE PRIMARY HOLDS THE FOCUS at open (M13: the footer reversed
  // lands it on Close), and Tab never leaves the notice: past the last
  // control the focus passes to the browser's own UI (the document's body)
  // and comes back — the rest of the document is inert under a modal dialog
  const atOpen = await readFocus(page)
  expect(atOpen.noticeButton, `P14: the primary control ("Download trace") holds the focus at open (read: ${JSON.stringify(atOpen)})`).toBe('download')
  expect(atOpen.insideNotice, 'P14: the focus is inside the notice').toBe(true)
  await page.keyboard.press('Tab')
  expect((await readFocus(page)).noticeButton, 'P14: Tab moves to Close').toBe('close')
  await page.keyboard.press('Tab')
  const past = await readFocus(page)
  expect(past.tag === 'BODY' || past.insideNotice, `P14: Tab past the last control reaches no element of the page (the browser's own UI; read: ${JSON.stringify(past)})`).toBe(true)
  await page.keyboard.press('Tab')
  expect((await readFocus(page)).noticeButton, 'P14: Tab comes back to the first control').toBe('download')

  // P14 — A CLICK INSIDE THE NOTICE CLOSES NOTHING (M22: the backdrop read
  // as any click on the dialog): a plain click on the text; then, from a
  // fresh open and an unselected text (a press on selected text is a text
  // drag and fires no click — the leg would pass vacuously), a drag from
  // the title to the text, WITNESSED a selection (its click fires at the
  // common ancestor, the dialog)
  await notice(page).locator('.tor-trace-notice-text').click()
  await page.waitForTimeout(EXIT_SETTLE_MS)
  expect((await readNoticeState(page)).open, 'P14: a plain click on the text closes nothing').toBe(true)
  await expect(notice(page), 'P14: the notice is still visible after a click on its text').toBeVisible()
  await page.keyboard.press('Escape')
  await expect(notice(page)).toBeHidden({ timeout: 3_000 })
  await page.evaluate(() => window.getSelection()?.removeAllRanges())
  await showNotice(page, trace)
  const titleBox = await notice(page).locator('.tor-trace-notice-title').boundingBox()
  const textBox = await notice(page).locator('.tor-trace-notice-text').boundingBox()
  expect(titleBox && textBox, 'the title and the text are measured').toBeTruthy()
  await page.mouse.move(titleBox!.x + titleBox!.width / 2, titleBox!.y + titleBox!.height / 2)
  await page.mouse.down()
  await page.mouse.move(textBox!.x + textBox!.width * 0.6, textBox!.y + textBox!.height * 2.2, { steps: 10 })
  await page.mouse.up()
  const selected = await page.evaluate(() => window.getSelection()?.toString() ?? '')
  expect(selected.length, 'P14: the drag selected the text (the witness: the leg’s click fired)').toBeGreaterThan(0)
  await page.waitForTimeout(EXIT_SETTLE_MS)
  expect((await readNoticeState(page)).open, 'P14: a drag from the title to the text closes nothing').toBe(true)
  await expect(notice(page), 'P14: the notice is still visible after the drag').toBeVisible()
  await page.evaluate(() => window.getSelection()?.removeAllRanges())

  // P14, P15, P17 — THE THREE CLOSES, each read whole: the notice hidden,
  // the focus back on THE ACTION, the vendored modal gone and the page
  // unlocked, and no download started
  await page.keyboard.press('Escape')
  await expectClosedAndReturned(page, 'Escape')
  await showNotice(page, trace)
  await notice(page).getByRole('button', { name: 'Close' }).click()
  await expectClosedAndReturned(page, 'Close')
  await showNotice(page, trace)
  const noticeBox = await notice(page).boundingBox()
  expect(noticeBox, 'the notice is measured for the backdrop tap').toBeTruthy()
  expect(noticeBox!.x, 'the tap point (10, 10) lies outside the notice (its left edge is right of 10)').toBeGreaterThan(10)
  await page.mouse.click(10, 10)
  await expectClosedAndReturned(page, 'the backdrop')
  expect(downloads, 'P17: Escape, Close and the backdrop started no download').toEqual([])
  // P15 — THE ACTION REFUSED AGAIN shows the notice again
  await showNotice(page, trace)
  await expect(notice(page), 'P15: the action refused again shows the notice again').toBeVisible()

  // P17 — THE DOWNLOAD BY ITS BUTTON ALONE: "Download trace" starts the
  // row's own download (the event P11 reads) and returns the focus
  const download = page.waitForEvent('download', { timeout: 8_000 })
  await notice(page).getByRole('button', { name: 'Download trace' }).click()
  const started = await download
  expect(started, 'P17: "Download trace" starts the row’s own download').toBeTruthy()
  expect(started.suggestedFilename(), 'P17: the download is the trace attachment').toMatch(/\.zip$/)
  await expectClosedAndReturned(page, 'Download')
  expect(downloads, 'P17: exactly the one download the button asked for').toHaveLength(1)
  await closeOtherPages(page, context)

  // P14 — A CLICK THAT MOVES NO FOCUS (the shape of a browser that focuses
  // no button on a click: a synthetic click; M13b and M14 red here, M14
  // surviving a real click's leg by the platform's own close steps): once
  // with the DOCUMENT focused, once with ANOTHER CONTROL focused (the
  // Attachments tab) — the focus still lands in the notice at the show and
  // comes back to THE ACTION, never to the control that held it
  await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())
  expect((await readFocus(page)).tag, 'the precondition of the first synthetic click: the document holds the focus').toBe('BODY')
  await trace.dispatchEvent('click')
  await expect(notice(page), 'P14: the synthetic click (the document focused) shows the notice').toBeVisible({ timeout: 5_000 })
  expect((await readFocus(page)).noticeButton, 'P14: the primary holds the focus after the synthetic click').toBe('download')
  await page.keyboard.press('Escape')
  await expectClosedAndReturned(page, 'Escape after the synthetic click, the document focused')
  const tab = page.getByTestId('test-result-tab-attachments')
  await tab.focus()
  expect((await readFocus(page)).testid, 'the precondition of the second synthetic click: the Attachments tab holds the focus').toBe('test-result-tab-attachments')
  await trace.dispatchEvent('click')
  await expect(notice(page), 'P14: the synthetic click (the tab focused) shows the notice').toBeVisible({ timeout: 5_000 })
  expect((await readFocus(page)).noticeButton, 'P14: the primary holds the focus after the second synthetic click').toBe('download')
  await notice(page).getByRole('button', { name: 'Close' }).click()
  await expectClosedAndReturned(page, 'Close after the synthetic click, the tab focused')
  expect((await readFocus(page)).testid, 'P14: the focus never returned to the control that held it (the Attachments tab)').not.toBe('test-result-tab-attachments')
  await tab.focus()
  expect((await readFocus(page)).testid, 'the precondition again: the Attachments tab holds the focus').toBe('test-result-tab-attachments')
  await trace.dispatchEvent('click')
  await expect(notice(page), 'P14: the synthetic click (the tab focused) shows the notice again').toBeVisible({ timeout: 5_000 })
  expect((await readFocus(page)).noticeButton, 'P14: the primary holds the focus at the show').toBe('download')
  await page.keyboard.press('Escape')
  await expectClosedAndReturned(page, 'Escape after a synthetic click, the tab focused')
  expect((await readFocus(page)).testid, 'P14: the focus never returned to the control that held it').not.toBe('test-result-tab-attachments')
  expect(downloads, 'P17: the synthetic-click legs started no download').toHaveLength(1)

  // P17 — THE DOWNLOAD OFFERED through a synthetic click too (M13b: with
  // the trigger's memory removed the notice finds no row and offers none)
  await tab.focus()
  await trace.dispatchEvent('click')
  await expect(notice(page), 'P14: the notice shows for the synthetic click').toBeVisible({ timeout: 5_000 })
  await expect(notice(page).getByRole('button', { name: 'Download trace' }), 'P17: the download is offered after a synthetic click (the trigger’s memory finds the row)').toBeVisible()
  await page.keyboard.press('Escape')
  await expectClosedAndReturned(page, 'Escape')

  // P16 — NEVER ON ANOTHER ACTION: each leg reads the notice closed and the
  // vendored modal where the action leaves it (M16: keyed on the viewer's
  // modal, the text attachment's modal is answered; M16b: wired to the
  // guard's refusal, a script's refused open raises it)
  const noNotice = async (leg: string): Promise<void> => {
    await page.waitForTimeout(300)
    const state = await readNoticeState(page)
    expect(state.open, `P16: ${leg} raises no notice`).toBe(false)
  }
  const rowDownload = page.waitForEvent('download', { timeout: 8_000 })
  await row.getByTestId(ROW_DOWNLOAD).click()
  expect(await rowDownload, "P16: the row's own download starts (P11)").toBeTruthy()
  await noNotice("the row's own download")
  const textRow = page.locator(`[data-testid="${ATTACHMENT_ROW}"]`, { hasText: 'console.log' })
  await textRow.scrollIntoViewIfNeeded()
  await textRow.getByTestId('attachment-expand-button').click()
  await expect(vendoredOverlay(page), "P16: the text attachment's expand opens the viewer's own attachment modal").toBeVisible({ timeout: 5_000 })
  await expect(vendoredOverlay(page), "P16: the viewer's own modal is untouched (no inline style on its overlay)").not.toHaveAttribute('style', /display/)
  await expect(vendoredOverlay(page).getByTestId(VENDORED_BLOCKED), 'P16: no blocked dialog inside it').toHaveCount(0)
  await noNotice("the text attachment's own modal")
  await page.keyboard.press('Escape')
  await expect(vendoredOverlay(page), "P16: the text attachment's modal closes on Escape as before").toHaveCount(0)
  const imageRow = page.locator(`[data-testid="${ATTACHMENT_ROW}"]`, { hasText: 'shot.png' })
  await imageRow.scrollIntoViewIfNeeded()
  await imageRow.getByTestId('attachment-expand-button').click()
  await expect(vendoredOverlay(page), "P16: the image attachment's expand opens the viewer's own attachment modal").toBeVisible({ timeout: 5_000 })
  await noNotice("the image attachment's own modal")
  await page.keyboard.press('Escape')
  await expect(vendoredOverlay(page), "P16: the image attachment's modal closes on Escape as before").toHaveCount(0)
  const emptyRefused = await page.evaluate(() => window.open('', '_blank') === null)
  const hostRefused = await page.evaluate(() => window.open('https://trace.playwright.dev/', '_blank') === null)
  expect({ emptyRefused, hostRefused }, 'P16: the script’s refused opens return null (the guard)').toEqual({ emptyRefused: true, hostRefused: true })
  await noNotice("a script's refused opens (the empty destination, the host)")
  await page.keyboard.press('Escape')
  await noNotice('an Escape on the document with no notice open')
  // the issue link: an anchor, the browser's own (the counter's positive
  // leg is the links cell's); the viewer's Escape shortcut may have left the
  // result above, so the result is opened again for it
  await openAwesomeResult(page, RESULT_NAME)
  const link = page.locator('[data-testid="test-result-meta-link"] a', { hasText: 'TRC-1' })
  const linkOpened = context.waitForEvent('page', { timeout: 5_000 }).catch(() => null)
  await link.click()
  const linkPage = await linkOpened
  expect(linkPage, "P16: the result's issue link opens a popup (the anchor is the browser's own)").toBeTruthy()
  await linkPage?.close()
  await closeOtherPages(page, context)
  await noNotice("the result's issue link")
  expect(downloads, 'P16/P17: only the two downloads the legs asked for (the row’s own, the notice’s button)').toHaveLength(2)
  await noNotice('the end of the cell')
  clean("the Awesome mount under the guard: Testorama's own notice on the refused trace action")
})

/** THE BEFORE-FLAG CLIPS: the report with the attachment row as a reader
 *  sees it while the ledger still says present (the lazy truth on screen:
 *  the trace action and an ENABLED download), shot in a context of the
 *  cell's own — never the cell's page (the mount opens there only after the
 *  flag: its cache would else carry the present data file into phase (c)) —
 *  and closed before the flag, its cache discarded with it. The row's state
 *  is READ and logged, never asserted: the window's harm (a download that
 *  saves the 404's body) is the queued item Q1's to pin when fixed. The
 *  page's fetch guard and the counter are asserted empty, as every page's. */
async function clipRowBeforeTheFlag(browser: Browser, baseURL: string | undefined, run: string): Promise<void> {
  const context = await browser.newContext({ baseURL, viewport: { width: 1440, height: 900 } })
  try {
    await stubHost(context)
    const counter = offOriginCounter(context)
    const page = await context.newPage()
    const failures = collectFetchFailures(page)
    await openAwesomeMount(page, run, baseURL, counter)
    await openAwesomeResult(page, MISSED_RESULT_NAME)
    const row = await attachmentRow(page, 'trace.zip')
    const read = { missedMarker: await row.getByTestId('test-result-attachment-missed').count(), downloadDisabled: await row.getByTestId(ROW_DOWNLOAD).isDisabled() }
    console.log(`${MISSED_REF}: the row BEFORE the flag, read (evidence, never asserted): ${JSON.stringify(read)}`)
    await clip(page, 'missed-before-flag-page')
    await clip(row, 'missed-before-flag-row')
    expect(failures, 'the before-flag context: zero failed fetches').toEqual([])
    expect(counter.left, 'the before-flag context: nothing left the instance').toEqual([])
  } finally {
    await context.close()
  }
}

/** THE NO-DOWNLOAD STATE (openspec add-trace-blocked-notice — P13's missed
 *  leg on the missed fixture; re-cut by fix-trace-missed-journey-under-trust
 *  to the landed law, fix-storage-trust-registered-blobs): a trace
 *  attachment whose blob was REMOVED BEHIND THE LEDGER'S BACK is listed
 *  PRESENT until a read flags the row, and a flagged attachment reaches the
 *  notice like any other, where the notice reads its own copy — the title
 *  and the text of the missed state, the command and the primary hidden,
 *  Close alone holding the focus, the description naming the text alone
 *  (M12b: the standing copy shown for a missed row). THREE PHASES, each
 *  read back before the next:
 *  (a) THE LAZY TRUTH: the store holds no file for the hash and the API
 *      lists the attachment not missed — the ledger's row stands unflagged
 *      (`web-ui-reports` "Missing attachments follow the registry": report
 *      synthesis reads the ledger and issues no storage request). With the
 *      eager per-attachment probe restored (MG5) this phase reds: the old
 *      law, the CI's red on the landed tree.
 *  (b) THE FIRST LAWFUL FLAG, the read (`storage` "A registered-but-absent
 *      blob is flagged, never probed for": a blob read through the server's
 *      store that answers not-found flags the row — `blobstore.Reader`):
 *      ONE request for the bytes, to the viewer URL the API's listing hands
 *      out, answers 404 with the `report-attachment-unavailable` envelope,
 *      and that read flags the row before the 404 leaves the server.
 *  (c) The API now lists the attachment missed (the memo followed the flag:
 *      `reports.store.attStamp` folds the run's flagged set), and every
 *      assertion of the standing cell holds as before.
 *  WHY THE READ IS THE CELL'S OWN REQUEST: it is made by `page.request`
 *  (the context's request context, outside the page's network stack), never
 *  by the page — the fetch guard counts every HTTP 400 or more a page makes,
 *  and this 404 is the designed answer; and the vendored download does not
 *  read the status (it would save the 404's body as the attachment's file:
 *  the queued item Q1, not this cell's to stage).
 *  WHY THE MOUNT OPENS ONLY AFTER THE FLAG: a finished run's data files are
 *  served `private, max-age=300` (`server.serveSynthesized`); a mount opened
 *  before the flag would cache the present data file, and phase (c) would
 *  read the cache, not the server. The BEFORE-flag clips are taken in a
 *  context of their own (`clipRowBeforeTheFlag`), closed before phase (b).
 *  THE MUTANTS: MG1 (the reader's not-found flag removed): (b) still answers
 *  404 and (c) reds, the API still listing the attachment present; MG3 (the
 *  memo's flagged-set input removed): (c) reds the same way; MG5: (a) reds;
 *  MJ1 (the prune skipped): the staging's read-back of the store; MJ2 (the
 *  repair skipped on a flagged world): the staging's read-back of the API. */
test("trace-blocked-notice-missed: a trace attachment whose blob was removed behind the ledger (listed present until the first read flags it) reaches the notice with its no-download copy: the title and the text of the missed state, the command and the primary hidden, Close alone focused, described by the text alone; Escape returns the focus to the action; no download", async ({ page, context, browser, baseURL, clean }) => {
  await stubHost(context)
  const counter = offOriginCounter(context)
  // THE WITNESS FIRST (M4): the counter is proven live, then reset
  await witnessCounterLive(context, counter)
  expect(counter.left, 'the counter is reset before the cell reads the mount').toEqual([])

  const run = await stageRemovedTraceFixture(page)
  const listed = (await resultAttachments(page, run, MISSED_RESULT_NAME)).find((a) => a.name === 'trace.zip')!
  const hash = listed.hash!
  const url = listed.url!
  expect(url, `${MISSED_REF}: the listing hands out the viewer URL for the hash (the mount's own data/attachments door)`).toBe(`/testruns/${run}/report/awesome/data/attachments/${hash}`)

  // (a) THE LAZY TRUTH (MG5's red falls on these two reads; under the eager
  // probe the staging's own read-back of them, a step above, answers first)
  expect(await readStagedState(page, run, hash), '(a) THE LAZY TRUTH: the store holds no file for the hash and the API lists the attachment not missed (the ledger\'s row stands unflagged: nothing has told it otherwise)').toEqual({ stored: [], missed: false })

  // THE BEFORE-FLAG CLIPS (evidence; a context of their own, closed here)
  await clipRowBeforeTheFlag(browser, baseURL, run)

  // (b) THE FIRST LAWFUL FLAG, the read: ONE request by the cell's own
  // request context to the URL the listing hands out — never through the
  // page (the fetch guard counts the designed 404; the vendored download
  // would save its body as the file: Q1). `page.request` is the context's
  // APIRequestContext, issued outside the page's network stack, so the
  // guard never sees it (MG1: with the flag removed the read still answers
  // 404 — the error flows on — and (c) reds)
  const read = await page.request.get(url)
  const envelope = (await read.json()) as { status?: number; error?: string; message?: string; guidance?: string }
  expect({ status: read.status(), error: envelope.error }, '(b) THE FIRST LAWFUL FLAG, the read: one request for the bytes to the listing\'s viewer URL answers 404 report-attachment-unavailable (the storage\'s not-found; the read that answers it flags the row)').toEqual({ status: 404, error: 'report-attachment-unavailable' })

  // (c) THE FLAG REACHED THE LISTING: the memo's stamp moved (MG1, MG3 red here)
  expect((await missedTrace(page, run)).missed, '(c) the API now lists the attachment missed (the read flagged the row and the memo followed: reports.store.attStamp folds the run\'s flagged set)').toBe(true)
  await openAwesomeMount(page, run, baseURL, counter)
  await openAwesomeResult(page, MISSED_RESULT_NAME)
  const row = await attachmentRow(page, 'trace.zip')
  // THE AFTER-FLAG CLIPS, taken before the pins (a red still leaves a picture)
  await clip(page, 'missed-after-flag-page')
  await clip(row, 'missed-after-flag-row')
  // THE STATE IS THE VENDORED ROW'S OWN TO TELL: its missed marker and its
  // disabled download (what the notice's script reads)
  await expect(row.getByTestId('test-result-attachment-missed'), 'the vendored row marks the attachment missed').toBeVisible()
  await expect(row.getByTestId(ROW_DOWNLOAD), 'the vendored row disables its download for a missed attachment').toBeDisabled()
  const trace = await traceAction(page, row)
  const downloads: string[] = []
  page.on('download', (d) => downloads.push(d.suggestedFilename()))

  await showNotice(page, trace)
  const ours = notice(page)
  await expect(ours, 'the missed trace reaches the notice').toHaveAttribute('role', 'alertdialog')
  await expect(ours, 'the no-download state: the notice carries the missed class').toHaveClass(/is-missed/)
  await expect(page.getByRole('alertdialog', { name: MISSED_TITLE }), 'the notice is named by the missed title').toBeVisible()
  await expect(ours, 'the notice is described by the text alone').toHaveAttribute('aria-describedby', 'tor-trace-notice-text')
  await expect(ours.locator('[data-notice-copy="missed-title"]'), 'the missed title shows').toHaveText(MISSED_TITLE)
  await expect(ours.locator('[data-notice-copy="missed-title"]')).toBeVisible()
  await expect(ours.locator('[data-notice-copy="missed-text"]'), 'the missed text shows').toHaveText(MISSED_TEXT)
  await expect(ours.locator('[data-notice-copy="title"]'), 'the standing title is hidden').toBeHidden()
  await expect(ours.locator('[data-notice-copy="text"]'), 'the standing text is hidden').toBeHidden()
  await expect(ours.locator('code'), 'the command is hidden').toBeHidden()
  await expect(ours.getByRole('button', { name: 'Download trace' }), 'the primary is hidden').toBeHidden()
  await expect(ours.getByRole('button', { name: 'Close' }), 'Close is the one control').toBeVisible()
  await expect(page.getByRole('alertdialog', { name: TITLE }), 'the standing copy names no dialog').toHaveCount(0)
  const focus = await readFocus(page)
  expect(focus.noticeButton, `Close alone holds the focus (read: ${JSON.stringify(focus)})`).toBe('close')
  const state = await readNoticeState(page)
  expect(state.overlayPresent && state.overlayDisplay === 'none', 'the vendored overlay is in the DOM and hidden').toBe(true)
  // THE ARRIVAL CLIPS: the screen reached inside the condition (the notice's
  // no-download state), after the assertions above read it whole
  await clip(notice(page), 'missed-after-flag-notice')
  await clip(page, 'missed-after-flag-notice-page')

  // THE DESCRIPTION names the text alone: read from Chrome's own
  // accessibility tree (CDP), the one alert dialog of the tree
  const cdp = await context.newCDPSession(page)
  const { nodes } = await cdp.send('Accessibility.getFullAXTree')
  const alerts = nodes.filter((n) => !n.ignored && n.role?.value === 'alertdialog')
  expect(alerts.length, 'the accessibility tree carries ONE alert dialog').toBe(1)
  expect(alerts[0]?.name?.value, 'named by the missed title').toBe(MISSED_TITLE)
  expect(alerts[0]?.description?.value, 'described by the missed text alone (never the command)').toBe(MISSED_TEXT)
  await cdp.detach()

  await page.keyboard.press('Escape')
  await expectClosedAndReturned(page, 'Escape')
  await showNotice(page, trace)
  await notice(page).getByRole('button', { name: 'Close' }).click()
  await expectClosedAndReturned(page, 'Close')
  expect(downloads, 'no download: none is offered where the row has none').toEqual([])
  await closeOtherPages(page, context)
  clean("the Awesome mount: the notice's no-download state for a trace attachment removed behind the ledger")
})

/** THE SWEEP FLAGS THE ROW THROUGH ITS OWN DOOR (openspec
 *  fix-trace-missed-journey-under-trust): the same staged state (the file
 *  removed behind the ledger, the row unflagged — the shared staging; the
 *  cell runs alone, on a fresh and on a kept world), then the GC's verify
 *  called by name: `admin job run gc`, the journey world's own binary under
 *  the journey recipe's three variables. The server offers no route for the
 *  job: the registry's doors are the CLI and the server's own daily schedule
 *  (anchored at 02:00, which a kept world already lives under), so this
 *  cell — the battery's first cell-started process — adds no class of
 *  mutation the world does not nightly see. THE SWEEP IS THE WHOLE JOB over
 *  the journey world (the guard projection, the ladder, the orphan links,
 *  the blob sweep, the verify): on a fresh world it purges nothing and
 *  deletes no blob; on a kept world older than a window it prunes exactly
 *  what the world's own 02:00 pass prunes nightly, and the mass-deletion
 *  guard refuses rather than delete more than half the org's runs —
 *  `just journey-clean` is the remedy when a kept world's fixture dies of
 *  it. The cell waits on the process's EXIT (never a fixed time), parses the
 *  summary the CLI prints on stdout, and asserts: the outcome `ok` (a
 *  `skipped` claim, an `error` or a `busy` is a red, never a pass: the
 *  message quotes the summary and names the remedy), `blobs_missing_flagged`
 *  at least one (the fixture is the only blob the battery removes behind the
 *  ledger's back, so a fresh world counts exactly one; a kept world may
 *  carry rows of its own flagged, and the API's listing, not the count,
 *  names the fixture's row), the API's `missed: true`, and the mount's
 *  vendored row missed with its download disabled — the screen's proof that
 *  the sweep's flag reaches the reader. The notice's copy is not re-walked
 *  (one behaviour, one pin: the first cell owns the notice). MG2 (the
 *  sweep's flag removed, `ops.verifyBlobs`) reds both legs: the count falls
 *  to none and the API still lists the attachment present. */
test("trace-blocked-notice-sweep: a trace attachment whose blob was removed behind the ledger (the row unflagged) is flagged by the GC's verify through the job's own door: the run's outcome is ok and counts the row flagged, the API lists the attachment missed, and the mount's vendored row marks it missed and disables its download", async ({ page, context, baseURL, clean }) => {
  test.setTimeout(120_000)
  await stubHost(context)
  const counter = offOriginCounter(context)
  // THE WITNESS FIRST (M4): the counter is proven live, then reset
  await witnessCounterLive(context, counter)
  expect(counter.left, 'the counter is reset before the cell reads the mount').toEqual([])

  const run = await stageRemovedTraceFixture(page)

  // THE SWEEP through the job's own door (MG2 reds on both reads below)
  const { summary } = await runJobThroughItsOwnDoor('gc', MISSED_REF)
  expect(summary.outcome, `${MISSED_REF}: the gc job ran (outcome ok; a skipped claim, an error or a busy is a red. Summary: ${JSON.stringify(summary)}; remedy: a skipped claim is another holder's live lease (the server's own 02:00 pass, an operator) — run again; a kept world the guard or the ladder refused — just journey-clean)`).toBe('ok')
  expect(summary.blobs_missing_flagged, `${MISSED_REF}: the gc summary counts at least one row flagged missing (blobs_missing_flagged; read: ${JSON.stringify(summary)})`).toBeGreaterThanOrEqual(1)

  // THE FLAG REACHED THE LISTING (the stamp is a database read: another
  // process's flag is seen at the server's next read) and the reader's row
  expect((await missedTrace(page, run)).missed, `${MISSED_REF}: the API lists the attachment missed after the sweep (MG2: still present)`).toBe(true)
  await openAwesomeMount(page, run, baseURL, counter)
  await openAwesomeResult(page, MISSED_RESULT_NAME)
  const row = await attachmentRow(page, 'trace.zip')
  // THE CLIPS, taken before the pins (a red still leaves a picture)
  await clip(page, 'sweep-after-flag-page')
  await clip(row, 'sweep-after-flag-row')
  await expect(row.getByTestId('test-result-attachment-missed'), 'the vendored row marks the attachment missed after the sweep').toBeVisible()
  await expect(row.getByTestId(ROW_DOWNLOAD), 'the vendored row disables its download after the sweep').toBeDisabled()
  await closeOtherPages(page, context)
  clean('the Awesome mount: the sweep\'s flag reaches the vendored row')
})

/** the packed fixture's trace, as the API's listing carries it (its hash
 *  and its viewer URL: public doors both) */
async function packedTrace(page: Page, run: string): Promise<ListedAttachment> {
  const trace = (await resultAttachments(page, run, PACKED_RESULT_NAME, PACKED_PROJECT)).find((a) => a.name === 'trace.zip')
  expect(trace, `${PACKED_REF}: the API lists the trace attachment`).toBeTruthy()
  return trace!
}

/** STAGE the packed tombstone fixture (openspec add-ingest-batch-packs,
 *  ruling 8; idempotent by ref) — the state the cell needs is "a SMALL trace
 *  attachment, a member of its batch's pack, its row TOMBSTONED by the
 *  retention ladder's own door", reached through the PUBLIC DOORS, each step
 *  read back before the next:
 *  1. THE CEILING'S PIN: the fixture's trace is below the pack ceiling (a
 *     later ceiling change reds here, naming the knob — the missed
 *     fixture's pin is the mirror).
 *  2. MAKE, once by ref (a fresh world): the run in PACKED_PROJECT, ONE
 *     failed result carrying the small trace-typed zip, every file
 *     `stored`, the explicit finish; READ BACK that the trace is PACKED: no
 *     blob file for its hash under the store's blobs/ prefix, and one pack
 *     object under the run's packs/ prefix, its first bytes the pack's magic.
 *  3. THE LISTING BEFORE THE DOOR (a fresh world): not missed — and this
 *     read builds the report's memoized snapshot (the listing answers from
 *     `SnapshotFor`), so the door's effect below is read past a CACHED
 *     build: the reader's common case, and M31's red.
 *  4. THE CEILING: PACKED_PROJECT's settings file in the journey config
 *     dir (`projects/journey-trace-pack.yaml`, `storage.quota_bytes: 1`),
 *     written idempotently and read back — the condition the ladder's
 *     enforcement reads (`ops.RunQuota`: an explicit per-project ceiling;
 *     a project without one is never walked, so no other fixture is
 *     touched). Written AFTER step 3 so the server's own hourly pass can
 *     never take the row before the listing read it present.
 *  5. THE DOOR: `admin job run quota`, the journey world's own binary under
 *     the recipe's three variables, awaited on its exit. The job's phase 0
 *     is the retention sweep (the gc cell's own door: nothing to prune on
 *     a fresh world, the nightly pass's own work on a kept one), then the
 *     enforcement walks PACKED_PROJECT alone: its one attachment is its
 *     oldest and its whole usage, so it is tombstoned — the ladder's own
 *     statement and the ledger's hand-back in one transaction — and the
 *     project stands under its ceiling; the run, its results and its raw
 *     stay (raw bytes never count toward a project's usage).
 *  6. THE LISTING AFTER THE DOOR: missed — with NO read of the bytes and
 *     NO gc run between the two listings.
 *  On a kept world the ref is found and its tombstone stands (no door
 *  un-tombstones a reference): steps 2 and 3 are skipped and named in the
 *  log, the ceiling file and the door are idempotent, and step 6
 *  re-asserts the standing truth. Returns the run id. */
async function stagePackedTombstoneFixture(page: Page): Promise<string> {
  // 1. THE CEILING'S PIN
  expect(PACKED_TRACE_ZIP.byteLength, `${PACKED_REF}: the packed fixture's trace zip stands below the pack ceiling (${PACK_CEILING_BYTES} bytes: limits.pack_ceiling_kb's default, ${PACK_CEILING_KB} KiB) — at or above it the trace keeps its own blob object, and a tombstoned BLOB whose row stands is not missed (its grace window: web-ui-reports "Missing attachments follow the registry"); the zip: ${PACKED_TRACE_ZIP.byteLength} bytes; remedy: lower the knob in .journey/conf, or shrink the stub`).toBeLessThan(PACK_CEILING_BYTES)
  const base = `/api/v1/projects/${PACKED_PROJECT}/testruns`
  /** made on this run (a fresh world); false on a kept one */
  const made = !(await runIdByRef(page, PACKED_REF, PACKED_PROJECT))

  // 2. MAKE, then the read-back: PACKED
  if (made) {
    const created = await page.request.post(base, { data: { external_ref: PACKED_REF, title: 'Journey trace packed tombstone' } })
    expect(created.ok(), `${PACKED_REF}: the fixture run creates in project ${PACKED_PROJECT}`).toBe(true)
    const createdBody = (await created.json()) as { data?: { id: string }; id?: string }
    const run = createdBody.data?.id ?? createdBody.id
    const uploaded = await page.request.post(`${base}/${run}/results`, {
      multipart: {
        result: { name: 'journey-trace-packed-result.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(failedResult(PACKED_RESULT_NAME, [TRACE_ATTACHMENT], Date.now()))) },
        trace: { name: 'trace.zip', mimeType: 'application/vnd.allure.playwright-trace', buffer: PACKED_TRACE_ZIP },
      },
    })
    expect(uploaded.ok(), `${PACKED_REF}: the result uploads`).toBe(true)
    const body = (await uploaded.json()) as { files?: { filename: string; status: string; hash?: string }[] }
    expect((body.files ?? []).map((f) => `${f.filename}: ${f.status}`), `${PACKED_REF}: every uploaded file is stored`).toEqual(['journey-trace-packed-result.json: stored', 'trace.zip: stored'])
    const finished = await page.request.post(`${base}/${run}/finish`, { data: { finish_reason: 'explicit' } })
    expect(finished.ok(), `${PACKED_REF}: the run finishes`).toBe(true)
    const id = await runIdByRef(page, PACKED_REF, PACKED_PROJECT)
    expect(id, `${PACKED_REF}: the fixture run resolves by its ref after its making`).toBeTruthy()
  }
  const id = await runIdByRef(page, PACKED_REF, PACKED_PROJECT)
  expect(id, `${PACKED_REF}: the fixture run resolves by its ref`).toBeTruthy()
  const run = id!
  if (made) {
    const hash = (await packedTrace(page, run)).hash ?? ''
    expect(hash, `${PACKED_REF}: the API's listing carries the trace's content hash`).not.toBe('')
    expect(storedBlobPaths(hash), `${PACKED_REF}: the trace is PACKED — no standalone blob file for its hash under org_*/blobs/ (a blob object there means the ceiling moved past the stub: the pin above names the knob)`).toEqual([])
    const packs = storedPackPaths(PACKED_PROJECT, run)
    expect(packs.length, `${PACKED_REF}: the trace is PACKED — the run's batch wrote ONE pack object under p/${PACKED_PROJECT}/l/${run}/packs/ (read: ${JSON.stringify(packs)})`).toBe(1)
    expect(readFileSync(packs[0]!).subarray(0, PACK_MAGIC.length).equals(PACK_MAGIC), `${PACKED_REF}: the pack object carries the pack's magic (TPK1)`).toBe(true)
  }

  // 3. THE LISTING BEFORE THE DOOR: present — and the memoized snapshot built
  const before = (await packedTrace(page, run)).missed
  if (made) expect(before, `${PACKED_REF}: (before the door) the API lists the attachment not missed (the tombstone has not happened)`).toBe(false)

  // 4. THE CEILING: the project's settings file in the journey config dir
  const confDir = join(ROOT, JOURNEY_DIR, 'conf', 'projects')
  mkdirSync(confDir, { recursive: true })
  const ceilingFile = join(confDir, `${PACKED_PROJECT}.yaml`)
  writeFileSync(ceilingFile, 'storage:\n  quota_bytes: 1\n')
  expect(readFileSync(ceilingFile, 'utf8'), `${PACKED_REF}: the project's one-byte ceiling is written in the journey config dir (${ceilingFile})`).toBe('storage:\n  quota_bytes: 1\n')

  // 5. THE DOOR
  const { summary, exit } = await runJobThroughItsOwnDoor('quota', PACKED_REF)
  expect(exit, `${PACKED_REF}: admin job run quota exits 0 (a non-zero exit is a red, never a pass; the summary is quoted above)`).toBe(0)
  expect(summary.sweep_refused, `${PACKED_REF}: the quota pass's retention sweep was not refused by the mass-deletion guard (a refused sweep skips enforcement; read: ${JSON.stringify(summary)}; remedy: just journey-clean)`).toBe(false)
  if (made) expect(summary.attachments_tombstoned, `${PACKED_REF}: the quota pass counts the fixture's attachment tombstoned (read: ${JSON.stringify(summary)})`).toBeGreaterThanOrEqual(1)

  // 6. THE LISTING AFTER THE DOOR: missed — no read, no gc run between
  const after = (await packedTrace(page, run)).missed
  expect(after, `${PACKED_REF}: (after the door) the API lists the attachment missed from its tombstone — with no read of the bytes and no gc run since the listing read it present (M15: the tombstone rule removed; M31: the memo's stamp blind to the tombstone)`).toBe(true)
  console.log(`${PACKED_REF}: staged through the public doors (made: ${made}; before: ${before}; after: ${after}; tombstoned by this pass: ${String(summary.attachments_tombstoned)})`)
  return run
}

/** A TOMBSTONED PACKED ATTACHMENT IS MISSED FROM ITS TOMBSTONE, AT ONCE
 *  (openspec add-ingest-batch-packs, ruling 8; the landing read's fix
 *  round): the evidence pair's condition (`scripts/packs-evidence-pair.sh`:
 *  a testrun past its attachments TTL inside the grace window — the row
 *  tombstoned, the object still there) staged through the ladder's own door
 *  and read at the API and at the screen. The listing is read BEFORE the
 *  door (present; the read builds the memoized snapshot), the door runs, the
 *  listing is read again: missed — no read of the bytes and no gc run
 *  between (the lazy cells' flags). The mount's vendored row marks it missed
 *  and disables its download: the screen's proof. The notice's copy is not
 *  re-walked (one behaviour, one pin: the missed cell owns the notice). M15
 *  (the tombstone rule removed) and M31 (the tombstones dropped from the
 *  memo's stamp) red at the listing after the door: present. */
test("trace-blocked-notice-tombstone: a SMALL trace attachment (a member of its batch's pack) tombstoned by the retention ladder's own door — the quota job under the project's one-byte ceiling in the journey config dir — is missed from its tombstone at once: the listing said present, the door ran with no read of the bytes and no GC sweep, the listing says missed; the mount's vendored row marks it missed and disables its download", async ({ page, context, baseURL, clean }) => {
  test.setTimeout(120_000)
  await stubHost(context)
  const counter = offOriginCounter(context)
  // THE WITNESS FIRST (M4): the counter is proven live, then reset
  await witnessCounterLive(context, counter)
  expect(counter.left, 'the counter is reset before the cell reads the mount').toEqual([])

  const run = await stagePackedTombstoneFixture(page)

  await openAwesomeMount(page, run, baseURL, counter)
  await openAwesomeResult(page, PACKED_RESULT_NAME)
  const row = await attachmentRow(page, 'trace.zip')
  // THE CLIPS, taken before the pins (a red still leaves a picture)
  await clip(page, 'tombstone-page')
  await clip(row, 'tombstone-row')
  await expect(row.getByTestId('test-result-attachment-missed'), 'the vendored row marks the tombstoned packed attachment missed').toBeVisible()
  await expect(row.getByTestId(ROW_DOWNLOAD), 'the vendored row disables its download for a tombstoned packed attachment').toBeDisabled()
  await closeOtherPages(page, context)
  clean('the Awesome mount: a tombstoned packed attachment missed from its tombstone')
})

/** A CONTEXT of the notice's own for the house laws (the default context is
 *  light 1440 and fine-pointer; the laws read the dark theme, the reduced
 *  motion and the coarse pointer in contexts of their own): the host stubbed,
 *  the counter live and reset, the mount booted on the standing fixture, the
 *  result open on its attachments tab. */
async function noticeWorld(browser: Browser, baseURL: string | undefined, options: { colorScheme: 'light' | 'dark'; reducedMotion?: 'reduce'; viewport?: { width: number; height: number }; hasTouch?: boolean; isMobile?: boolean; deviceScaleFactor?: number }) {
  const context = await browser.newContext({ baseURL, viewport: options.viewport ?? { width: 1440, height: 900 }, colorScheme: options.colorScheme, reducedMotion: options.reducedMotion, hasTouch: options.hasTouch, isMobile: options.isMobile, deviceScaleFactor: options.deviceScaleFactor })
  await stubHost(context)
  const counter = offOriginCounter(context)
  await witnessCounterLive(context, counter)
  const page = await context.newPage()
  const failures = collectFetchFailures(page)
  const run = await runIdByRef(page, REF)
  expect(run, `${REF}: the standing fixture exists (the cells before this one make it)`).toBeTruthy()
  await openAwesomeMount(page, run!, baseURL, counter)
  await openAwesomeResult(page, RESULT_NAME)
  const row = await attachmentRow(page, 'trace.zip')
  const trace = await traceAction(page, row)
  return { context, page, counter, failures, trace }
}

/** THE NOTICE's computed read for the house laws: the tokens, the surfaces
 *  (the computed colours and type of its parts, and the binding's slots they
 *  read), the focused control's ring, and the contrast pairs composited
 *  over the surfaces each sits on. */
const readHouse = (page: Page) =>
  page.evaluate((noticeId) => {
    const d = document.getElementById(noticeId) as HTMLElement
    const q = (s: string) => d.querySelector(s) as HTMLElement
    const cs = (el: Element) => getComputedStyle(el)
    const slot = (name: string) => cs(d).getPropertyValue(name).trim()
    const active = document.activeElement as HTMLElement | null
    const ring = active && d.contains(active) ? { text: active.textContent, visible: active.matches(':focus-visible'), style: cs(active).outlineStyle, width: cs(active).outlineWidth, color: cs(active).outlineColor, offset: cs(active).outlineOffset } : null
    const cv = document.createElement('canvas')
    cv.width = cv.height = 1
    const cx = cv.getContext('2d', { willReadFrequently: true })!
    const rgba = (css: string): number[] => {
      cx.clearRect(0, 0, 1, 1)
      cx.fillStyle = '#000'
      cx.fillStyle = css
      cx.fillRect(0, 0, 1, 1)
      const p = cx.getImageData(0, 0, 1, 1).data
      return [p[0], p[1], p[2], p[3] / 255]
    }
    const over = (top: number[], under: number[]): number[] => [0, 1, 2].map((i) => Math.round(top[i]! * top[3]! + under[i]! * (1 - top[3]!))).concat(1)
    const lum = (c: number[]): number => {
      const f = (v: number): number => {
        v /= 255
        return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4)
      }
      return 0.2126 * f(c[0]!) + 0.7152 * f(c[1]!) + 0.0722 * f(c[2]!)
    }
    const ratio = (a: number[], b: number[]): number => {
      const [l1, l2] = [lum(a), lum(b)].sort((x, y) => y - x)
      return Math.round(((l1 + 0.05) / (l2 + 0.05)) * 100) / 100
    }
    const bgOf = (el: Element): number[] => {
      const layers: number[][] = []
      for (let e: Element | null = el; e; e = e.parentElement) {
        const c = rgba(cs(e).backgroundColor)
        if (c[3]! > 0) {
          layers.push(c)
          if (c[3] === 1) break
        }
      }
      let base = [255, 255, 255, 1]
      if (layers.length && layers[layers.length - 1]![3]! < 1) base = rgba(cs(document.body).backgroundColor)
      let acc = base
      for (const l of layers.reverse()) acc = over(l, acc)
      return acc
    }
    const pair = (fg: Element): number => ratio(over(rgba(cs(fg).color), bgOf(fg)), bgOf(fg))
    // the ring's colour against the binding's focus-ring slot, both read as rgba (a slot may resolve to a hex)
    const ringFromSlot = ring ? rgba(cs(d).getPropertyValue('--color-focus-ring').trim()) : null
    const ringColor = ring ? rgba(ring.color) : null
    // the colour slots as the browser computes colours (rgb(r, g, b)), so a computed
    // surface and its slot compare like with like whatever the binding's spelling
    const rgbOf = (css: string): string => {
      const c = rgba(css)
      return `rgb(${c[0]}, ${c[1]}, ${c[2]})`
    }
    const slotsRgb = { overlay: rgbOf(slot('--color-bg-overlay')), primary: rgbOf(slot('--color-intent-primary-bg')), ring: rgbOf(slot('--color-focus-ring')) }
    return {
      theme: document.documentElement.getAttribute('data-theme'),
      reducedMotion: matchMedia('(prefers-reduced-motion: reduce)').matches,
      coarse: matchMedia('(pointer: coarse)').matches,
      tokens: { base: slot('--tor-motion-base'), fast: slot('--tor-motion-fast'), shift: slot('--tor-shift'), scalePop: slot('--tor-scale-pop') },
      slots: { overlay: slot('--color-bg-overlay'), primary: slot('--color-intent-primary-bg'), ring: slot('--color-focus-ring'), font: slot('--font-family'), mono: slot('--font-family-mono') },
      slotsRgb,
      surface: cs(d).backgroundColor,
      primary: cs(q('[data-notice="download"]')).backgroundColor,
      font: cs(d).fontFamily,
      mono: cs(q('code')).fontFamily,
      ring,
      ringFromSlot: ringFromSlot && ringColor ? ringFromSlot.join(',') === ringColor.join(',') : null,
      contrast: { title: pair(q('.tor-trace-notice-title')), text: pair(q('.tor-trace-notice-text')), cmd: pair(q('code')), download: pair(q('[data-notice="download"]')), close: pair(q('[data-notice="close"]')) },
    }
  }, NOTICE)

type HouseRead = Awaited<ReturnType<typeof readHouse>>

/** the ring of the house (DESIGN.md §5.1.7, the one treatment; the mount
 *  carries the two declarations base.css's global rule holds): 1px of the
 *  focus-ring slot at a 2px offset, on the focused control */
function expectHouseRing(read: HouseRead, where: string): void {
  expect(read.ring, `${where}: a control of the notice holds the focus`).not.toBeNull()
  expect(read.ring?.text, `${where}: the primary holds the focus`).toBe('Download trace')
  expect(read.ring?.visible, `${where}: the focus is visible (opened from the keyboard)`).toBe(true)
  expect(read.ring?.style, `${where}: the ring is drawn (M18a: the ring dropped)`).toBe('solid')
  expect(read.ring?.width, `${where}: 1px`).toBe('1px')
  expect(read.ring?.offset, `${where}: at a 2px offset`).toBe('2px')
  expect(read.ringFromSlot, `${where}: the ring's colour is the binding's focus-ring slot as it resolves it (M18a: a raw colour is not the binding's)`).toBe(true)
}

/** THE HOUSE LAWS in the mount (openspec add-trace-blocked-notice — P18,
 *  design §6 and §7): the ring opened from the keyboard; the reduced-motion
 *  re-step (80ms, nothing moved) and the motion without it (200ms, a 0.98
 *  scale, a 4px rise); the dark surfaces and type reading the binding's
 *  slots (M18c: a raw surface); every text pair at 4.5:1 or better; the
 *  coarse-pointer hit floor of 44; the accessibility tree through CDP (one
 *  alert dialog, named and described, no node of the vendored dialog); axe. */
test("trace-blocked-notice-house-laws: opened from the keyboard the focused control wears the house ring (1px of the focus-ring slot at a 2px offset); under prefers-reduced-motion the entrance is 80ms and moves nothing (200ms, 0.98 and 4px otherwise); in the dark theme the surface, the primary and the type read the binding's slots; every text pair at 4.5:1 or better, both themes; each button hits 44 tall on a coarse pointer; the accessibility tree carries one alert dialog, named and described, and no node of the vendored dialog; axe: zero violations", async ({ browser, baseURL, clean }) => {
  test.setTimeout(180_000)
  /** the entrance's animations, recorded from before the show (a 80ms
   *  entrance is over before a round trip): every animation of the notice's
   *  element, once, with its keyframes */
  const recordEntrance = (page: Page): Promise<void> =>
    page.evaluate((noticeId) => {
      const w = window as unknown as { __torNoticeAnims: { pseudo: string; name: string; duration: number; transform: string[]; opacity: string[] }[] }
      w.__torNoticeAnims = []
      const d = document.getElementById(noticeId) as HTMLElement
      const tick = (): void => {
        for (const a of d.getAnimations({ subtree: true })) {
          const effect = a.effect as KeyframeEffect
          const name = (a as CSSAnimation).animationName
          if (!effect || w.__torNoticeAnims.some((x) => x.name === name)) continue
          const k = effect.getKeyframes()
          const t = effect.getTiming()
          w.__torNoticeAnims.push({ pseudo: effect.pseudoElement ?? '', name, duration: Number(t.duration), transform: k.map((f) => String(f.transform ?? '')), opacity: k.map((f) => String(f.opacity ?? '')) })
        }
        if (w.__torNoticeAnims.length < 2) requestAnimationFrame(tick)
      }
      requestAnimationFrame(tick)
    }, NOTICE)
  const readEntrance = (page: Page): Promise<{ pseudo: string; name: string; duration: number; transform: string[]; opacity: string[] }[]> =>
    page.evaluate(() => (window as unknown as { __torNoticeAnims: { pseudo: string; name: string; duration: number; transform: string[]; opacity: string[] }[] }).__torNoticeAnims)
  /** one entrance read: the tokens and the recorded animations, settled */
  const readMotion = async (page: Page, trace: Locator): Promise<{ tokens: HouseRead['tokens']; anims: Awaited<ReturnType<typeof readEntrance>> }> => {
    await recordEntrance(page)
    await showNotice(page, trace)
    await page.waitForTimeout(400)
    const read = await readHouse(page)
    return { tokens: read.tokens, anims: await readEntrance(page) }
  }

  // (a) LIGHT 1440, a fine pointer, the motion WITHOUT the preference, the
  // ring opened from the KEYBOARD, the contrast pairs at rest and hovered
  {
    const { context, page, counter, failures, trace } = await noticeWorld(browser, baseURL, { colorScheme: 'light' })
    await trace.focus()
    await recordEntrance(page)
    await page.keyboard.press('Enter')
    await expect(notice(page), 'the notice shows for the keyboard-opened action').toBeVisible({ timeout: 5_000 })
    await page.waitForTimeout(400)
    const light = await readHouse(page)
    expect(light.theme, 'the mount reads the light theme').toBe('light')
    expect(light.reducedMotion, 'no reduced-motion preference in this context').toBe(false)
    expect(light.tokens, 'P18: without the preference the tokens are tokens.css\'s (200ms, a 4px shift, a 0.98 scale)').toEqual({ base: '200ms', fast: '120ms', shift: '4px', scalePop: '0.98' })
    expectHouseRing(light, 'P18: opened from the keyboard')
    const anims = await readEntrance(page)
    expect(anims.map((a) => a.pseudo).sort(), 'the entrance animates the dialog and its backdrop').toEqual(['', '::backdrop'])
    for (const a of anims) {
      expect(a.duration, `P18: the ${a.pseudo || 'dialog'} entrance lasts --tor-motion-base`).toBe(200)
    }
    expect(anims.find((a) => a.pseudo === '')?.transform.join(' -> '), 'P18: the dialog rises from the 0.98 scale and the 4px shift').toBe('scale(0.98) translateY(4px) -> none')
    expect(light.surface, "the surface reads the binding's overlay slot").toBe(light.slotsRgb.overlay)
    expect(light.primary, "the primary reads the binding's primary slot").toBe(light.slotsRgb.primary)
    expect(light.font.replace(/\s+/g, ' '), "the type is the binding's stack").toBe(light.slots.font.replace(/\s+/g, ' '))
    expect(light.mono.replace(/\s+/g, ' '), 'the command is the binding’s mono stack').toBe(light.slots.mono.replace(/\s+/g, ' '))
    const atRest = { ...light.contrast }
    await page.hover('[data-testid="tor-trace-notice"] [data-notice="download"]')
    const hoveredDownload = (await readHouse(page)).contrast.download
    await page.hover('[data-testid="tor-trace-notice"] [data-notice="close"]')
    const hoveredClose = (await readHouse(page)).contrast.close
    await page.mouse.move(0, 0)
    for (const [name, value] of Object.entries({ ...atRest, 'download hovered': hoveredDownload, 'close hovered': hoveredClose })) {
      expect(value, `P18: the ${name} pair reads 4.5:1 or better (light)`).toBeGreaterThanOrEqual(4.5)
    }
    await page.keyboard.press('Escape')
    await expect(notice(page)).toBeHidden({ timeout: 3_000 })
    expect(counter.left, 'nothing left the instance').toEqual([])
    expect(failures, 'zero failed fetches (the cell’s own context)').toEqual([])
    await context.close()
  }

  // (b) DARK 1440 under prefers-reduced-motion: the tokens re-stepped, an
  // opacity-only fade of 80ms (M18b: the re-step dropped)
  {
    const { context, page, counter, failures, trace } = await noticeWorld(browser, baseURL, { colorScheme: 'dark', reducedMotion: 'reduce' })
    const dark = await readMotion(page, trace)
    const read = await readHouse(page)
    expect(read.reducedMotion, 'the precondition: the preference is on').toBe(true)
    expect(dark.tokens, 'P18: under the preference the tokens are re-stepped (80ms, no shift, scale 1)').toEqual({ base: '80ms', fast: '80ms', shift: '0px', scalePop: '1' })
    expect(dark.anims.length, 'the entrance was recorded (the dialog and its backdrop)').toBeGreaterThanOrEqual(1)
    for (const a of dark.anims) {
      expect(a.duration, `P18: the ${a.pseudo || 'dialog'} entrance is 80ms under the preference`).toBe(80)
      for (const t of a.transform) expect(t === '' || t === 'none' || t === 'scale(1) translateY(0px)', `P18: the entrance moves nothing under the preference (read: ${t})`).toBe(true)
    }
    // (c) THE DARK SURFACES AND TYPE read the binding's slots (M18c: a raw
    // surface is not the binding's), and the slots are the palette's dark
    // values (design §6)
    expect(read.theme, 'the mount reads the dark theme').toBe('dark')
    expect(read.slotsRgb.overlay, 'the binding’s overlay slot in the dark theme is the palette’s (#212c2c)').toBe('rgb(33, 44, 44)')
    expect(read.slotsRgb.primary, 'the binding’s primary slot in the dark theme is the palette’s (#1fa96c)').toBe('rgb(31, 169, 108)')
    expect(read.surface, "P18: the dark surface reads the binding's overlay slot (M18c: a raw surface is not the binding's)").toBe(read.slotsRgb.overlay)
    expect(read.primary, "P18: the dark primary reads the binding's primary slot").toBe(read.slotsRgb.primary)
    expect(read.font.replace(/\s+/g, ' '), "P18: the dark type is the binding's stack").toBe(read.slots.font.replace(/\s+/g, ' '))
    expect(read.font, 'the binding’s stack is the app’s (IBM Plex Sans)').toContain('IBM Plex Sans')
    expect(read.mono.replace(/\s+/g, ' '), 'the command is the binding’s mono stack').toBe(read.slots.mono.replace(/\s+/g, ' '))
    await page.hover('[data-testid="tor-trace-notice"] [data-notice="download"]')
    const hoveredDownload = (await readHouse(page)).contrast.download
    await page.hover('[data-testid="tor-trace-notice"] [data-notice="close"]')
    const hoveredClose = (await readHouse(page)).contrast.close
    await page.mouse.move(0, 0)
    for (const [name, value] of Object.entries({ ...read.contrast, 'download hovered': hoveredDownload, 'close hovered': hoveredClose })) {
      expect(value, `P18: the ${name} pair reads 4.5:1 or better (dark)`).toBeGreaterThanOrEqual(4.5)
    }
    // THE DELAY THE NOTICE REQUESTS, never the time that passed: a busy box
    // stretches the clock (115 and 127ms read for the 80ms step), not the ask.
    // The shell's close waits on setTimeout(finishClose, --tor-motion-fast).
    // THE RECORDER IS IN PLACE BEFORE THE PRESS (awaited): sent together, the
    // key can reach the page before the script that records
    await page.evaluate(() => {
      const d = document.getElementById('tor-trace-notice') as HTMLDialogElement
      const w = window as unknown as {
        setTimeout: (handler: () => void, delay?: number, ...args: unknown[]) => number
        __torExit: Promise<{ exitMs: number; requested: number[] }>
      }
      const real = w.setTimeout
      const requested: number[] = []
      w.setTimeout = (handler, delay, ...args) => {
        if (handler.name === 'finishClose') requested.push(delay ?? 0)
        return real.call(window, handler, delay, ...args)
      }
      w.__torExit = new Promise((resolve) => {
        const t0 = performance.now()
        const done = (exitMs: number): void => {
          w.setTimeout = real
          resolve({ exitMs, requested })
        }
        d.addEventListener('close', () => done(Math.round(performance.now() - t0)), { once: true })
        real.call(window, () => done(-1), 2_000)
      })
    })
    await page.keyboard.press('Escape')
    const { exitMs, requested } = await page.evaluate(() => (window as unknown as { __torExit: Promise<{ exitMs: number; requested: number[] }> }).__torExit)
    console.log(`P18: the exit under the preference: requested ${JSON.stringify(requested)}ms, ${exitMs}ms elapsed`)
    expect(exitMs, 'P18: the notice closes on Escape').toBeGreaterThanOrEqual(0)
    expect(requested, 'P18: the exit under the preference asks for one delay, the instant step of 80ms, never the 120ms fade').toEqual([80])
    expect(counter.left, 'nothing left the instance').toEqual([])
    expect(failures, 'zero failed fetches (the cell’s own context)').toEqual([])
    await context.close()
  }

  // (d) 390 WITH A COARSE POINTER (hasTouch): each button's hit area is 44
  // tall — measured with elementFromPoint at the edges of the painted box
  // (a sweep out from the centre, never a pseudo-element's computed height)
  {
    const { context, page, counter, failures, trace } = await noticeWorld(browser, baseURL, { colorScheme: 'dark', viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, deviceScaleFactor: 2 })
    await showNotice(page, trace)
    const hits = await page.evaluate((noticeId) => {
      const d = document.getElementById(noticeId) as HTMLElement
      const probe = (b: HTMLElement): Record<string, string> => {
        const r = b.getBoundingClientRect()
        const at = (dy: number): string => {
          const el = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2 + dy)
          return el === b ? 'BUTTON' : el ? `${el.tagName}.${String(el.className).slice(0, 24)}` : 'null'
        }
        return { height: String(r.height), centre: at(0), '7 beyond the top': at(-(r.height / 2 + 7)), '7 beyond the bottom': at(r.height / 2 + 7), '9 beyond the top': at(-(r.height / 2 + 9)), '9 beyond the bottom': at(r.height / 2 + 9) }
      }
      const box = d.getBoundingClientRect()
      return { coarse: matchMedia('(pointer: coarse)').matches, box: { left: box.left, right: box.right, width: box.width }, vw: document.documentElement.clientWidth, download: probe(d.querySelector('[data-notice="download"]') as HTMLElement), close: probe(d.querySelector('[data-notice="close"]') as HTMLElement) }
    }, NOTICE)
    expect(hits.coarse, 'the precondition: the pointer is coarse').toBe(true)
    expect(hits.box.left, 'the notice lies inside the 390 viewport (its left edge)').toBeGreaterThanOrEqual(0)
    expect(hits.box.right, 'the notice lies inside the 390 viewport (its right edge)').toBeLessThanOrEqual(hits.vw)
    for (const name of ['download', 'close'] as const) {
      const b = hits[name]
      expect(b.height, `P18: the ${name} button's painted box is the 28px control on both pointers`).toBe('28')
      expect(b.centre, `P18: the ${name} button's centre hits it`).toBe('BUTTON')
      expect(b['7 beyond the top'], `P18: the ${name} button's hit area reaches 7px beyond its top (the 44 floor; a 28px hit reds — M18)`).toBe('BUTTON')
      expect(b['7 beyond the bottom'], `P18: the ${name} button's hit area reaches 7px beyond its bottom`).toBe('BUTTON')
      expect(b['9 beyond the top'], `P18: the ${name} button's hit area ends inside 9px beyond its top (44 = 28 + 2 x 8)`).not.toBe('BUTTON')
      expect(b['9 beyond the bottom'], `P18: the ${name} button's hit area ends inside 9px beyond its bottom`).not.toBe('BUTTON')
    }
    const axe390 = await new AxeBuilder({ page }).include(`[data-testid="${NOTICE}"]`).analyze()
    expect(axe390.violations.map((v) => v.id), 'P18: axe on the notice at 390 with a coarse pointer').toEqual([])
    expect(counter.left, 'nothing left the instance').toEqual([])
    expect(failures, 'zero failed fetches (the cell’s own context)').toEqual([])
    await context.close()
  }

  // (e) THE ACCESSIBILITY TREE through CDP (Chromium) and axe, light 1440
  {
    const { context, page, counter, failures, trace } = await noticeWorld(browser, baseURL, { colorScheme: 'light' })
    await showNotice(page, trace)
    const cdp = await context.newCDPSession(page)
    const { nodes } = await cdp.send('Accessibility.getFullAXTree')
    const alerts = nodes.filter((n) => !n.ignored && n.role?.value === 'alertdialog')
    expect(alerts.length, 'P18: the accessibility tree carries ONE alert dialog').toBe(1)
    expect(alerts[0]?.name?.value, 'P18: named by its title').toBe(TITLE)
    expect(alerts[0]?.description?.value, 'P18: described by its text and its command').toBe(`${TEXT} ${CMD}`)
    expect(alerts[0]?.properties?.some((p) => p.name === 'modal' && p.value.value === true), 'P18: modal in the tree').toBe(true)
    const buttons = alerts[0] ? nodes.filter((n) => !n.ignored && n.role?.value === 'button').map((n) => n.name?.value) : []
    expect(buttons, 'P18: the tree carries the two buttons of the notice and the page behind it is inert (no other button in the tree)').toEqual(['Download trace', 'Close'])
    const backendOf = async (selector: string): Promise<number | undefined> => {
      const obj = await cdp.send('Runtime.evaluate', { expression: `document.querySelector(${JSON.stringify(selector)})` })
      if (!obj.result.objectId) return undefined
      const described = await cdp.send('DOM.describeNode', { objectId: obj.result.objectId })
      return described.node.backendNodeId
    }
    for (const [what, selector] of [['the vendored overlay', `[data-testid="${VENDORED_OVERLAY}"]`], ['the vendored blocked dialog', `[data-testid="${VENDORED_BLOCKED}"]`]] as const) {
      const id = await backendOf(selector)
      expect(id, `P18: ${what} is in the DOM (hidden)`).toBeTruthy()
      const node = nodes.find((n) => n.backendDOMNodeId === id)
      expect(node === undefined || node.ignored, `P18: no node of ${what} in the accessibility tree`).toBe(true)
    }
    await cdp.detach()
    const axeNotice = await new AxeBuilder({ page }).include(`[data-testid="${NOTICE}"]`).analyze()
    expect(axeNotice.violations.map((v) => v.id), 'P18: axe on the notice').toEqual([])
    const axePage = await new AxeBuilder({ page }).analyze()
    expect(axePage.violations.map((v) => `${v.id} x${v.nodes.length}`), 'P18: axe on the whole mount with the notice open').toEqual([])
    expect(counter.left, 'nothing left the instance').toEqual([])
    expect(failures, 'zero failed fetches (the cell’s own context)').toEqual([])
    await context.close()
  }
  clean('the Awesome mount: the notice under the house laws')
})

/** the window fixture's two attachments, as the API's listing carries them (the
 *  hash and the viewer URL: public doors both; the `missed` flag: the ledger's) */
interface WindowAttachments {
  trace: ListedAttachment
  text: ListedAttachment
}

async function windowAttachments(page: Page, run: string): Promise<WindowAttachments> {
  const atts = await resultAttachments(page, run, WINDOW_RESULT_NAME)
  const trace = atts.find((a) => a.name === WINDOW_TRACE_ATTACHMENT.name)
  const text = atts.find((a) => a.name === WINDOW_TEXT_ATTACHMENT.name)
  expect(trace && text, `${WINDOW_REF}: the API lists the trace and the text attachments`).toBeTruthy()
  return { trace: trace!, text: text! }
}

/** PRUNE, the missed fixture's `pruneTraceBlob` over either of the window
 *  fixture's blobs (that helper stays as it is: the standing cells' staging is
 *  the landed law's pin): the blob's file out of the journey store behind the
 *  ledger's back — moved away under .journey/moved-blobs/ (the rename replaces
 *  an earlier copy), read back: the store holds the file once before and none
 *  after (MF- prune skipped reds at that read) */
function pruneStoredBlob(hash: string, ref: string): void {
  const stored = storedBlobPaths(hash)
  expect(stored.length, `${ref}: the store holds the blob's file once (org_*/blobs/${hash.slice(0, 2)}/${hash}) — the fs store's layout this recipe reads`).toBe(1)
  mkdirSync(MOVED_BLOBS, { recursive: true })
  renameSync(stored[0]!, join(MOVED_BLOBS, hash))
  expect(storedBlobPaths(hash), `${ref}: the prune, read back: the blob is gone from the store`).toEqual([])
}

/** STAGE the window fixture (openspec fix-embedded-report-download-window; the
 *  missed fixture's staging over TWO attachments — a sibling helper,
 *  `stageRemovedTraceFixture`'s steps and its laws, which stays as it is; a new
 *  fixture, never #2 extended: its shape check on a kept world would red the
 *  standing cells; idempotent by ref; ONE helper for the three window cells, so
 *  each runs alone on a fresh and on a kept world): the state the cells need is
 *  "BOTH blobs' files ABSENT from the journey store, BOTH the ledger's rows
 *  UNFLAGGED” — two objects removed from storage behind the ledger's back —
 *  reached through the PUBLIC DOORS, each step read back before the next:
 *  1. MAKE, once by ref (a fresh world): the run, ONE failed result (`trace/window`)
 *     carrying the trace-typed zip of WINDOW_TRACE_ZIP and the text file of
 *     WINDOW_CONSOLE_LOG, every file `stored`, the explicit finish; then THE
 *     PRUNE OF BOTH AT ONCE, BEFORE THE LISTING'S FIRST READ (the report
 *     snapshot is built at its first read and memoized: the pin's teeth against
 *     an eager probe need the first build to find the store EMPTY). The make's
 *     response names both hashes for that prune; the listing is the authority
 *     and must agree.
 *  2. THE LISTING: both hashes (and, on a kept world, both flags); on a reuse
 *     both sizes are the fixture's bytes (a stale fixture is a red naming the
 *     remedy).
 *  3. REPAIR, per attachment the listing says missed (a kept world: an earlier
 *     cell's read flagged it): that attachment's own bytes re-sent ALONE to the
 *     fixture's run — the ingest's repair (the `ingest` letter "Lone re-send of
 *     linked attachment bytes is a blob-plane noop": the file reports noop, the
 *     blob written once, the flag cleared; a finished run accepts it) — read
 *     back: the store holds the file again and the API lists it not missed.
 *  4. PRUNE, per attachment the store still holds (a kept world).
 *  5. THE STAGED STATE, read back for both: the store holds no file and the API
 *     STILL lists each not missed — the lazy truth (`web-ui-reports` "Missing
 *     attachments follow the registry").
 *  Returns the run id; the cells read the hashes and the viewer URLs from the
 *  listing. Every message names WINDOW_REF and the state it reads. */
async function stageRemovedWindowFixture(page: Page): Promise<string> {
  const ref = WINDOW_REF
  // THE FIXTURE IS TWO STANDALONE BLOBS under the default world (openspec
  // add-ingest-batch-packs): each attachment sits at or above the pack ceiling,
  // so the ingest keeps it as its own blob object — the file this staging
  // prunes. A later ceiling change reds HERE, naming the knob.
  expect(WINDOW_TRACE_ZIP.byteLength, `${ref}: the window fixture's trace zip stands at or above the pack ceiling (${PACK_CEILING_BYTES} bytes: limits.pack_ceiling_kb's default, ${PACK_CEILING_KB} KiB) — below it the trace is a member of its batch's pack, with no standalone file to prune; the zip: ${WINDOW_TRACE_ZIP.byteLength} bytes; remedy: raise WINDOW_PADDING_BYTES past the new ceiling`).toBeGreaterThanOrEqual(PACK_CEILING_BYTES)
  expect(Buffer.byteLength(WINDOW_CONSOLE_LOG), `${ref}: the window fixture's text file stands at or above the pack ceiling (${PACK_CEILING_BYTES} bytes) — below it the file is a member of its batch's pack, with no standalone file to prune; the file: ${Buffer.byteLength(WINDOW_CONSOLE_LOG)} bytes; remedy: raise WINDOW_PADDING_BYTES past the new ceiling`).toBeGreaterThanOrEqual(PACK_CEILING_BYTES)
  const base = `/api/v1/projects/${PROJECT}/testruns`
  /** the window fixture's two attachments as the staging walks them: the part
   *  name of the multipart, the file, the buffer of its own bytes */
  const members = [
    { key: 'trace' as const, part: 'trace', file: WINDOW_TRACE_ATTACHMENT, buffer: WINDOW_TRACE_ZIP, size: WINDOW_TRACE_ZIP.byteLength },
    { key: 'text' as const, part: 'console', file: WINDOW_TEXT_ATTACHMENT, buffer: Buffer.from(WINDOW_CONSOLE_LOG), size: Buffer.byteLength(WINDOW_CONSOLE_LOG) },
  ]
  /** the hashes the make's response named (a fresh world; '' on a kept one) */
  const madeHashes: Record<'trace' | 'text', string> = { trace: '', text: '' }
  if (!(await runIdByRef(page, ref))) {
    const created = await page.request.post(base, { data: { external_ref: ref, title: 'Journey trace window' } })
    expect(created.ok(), `${ref}: the fixture run creates in project ${PROJECT}`).toBe(true)
    const createdBody = (await created.json()) as { data?: { id: string }; id?: string }
    const made = createdBody.data?.id ?? createdBody.id
    const uploaded = await page.request.post(`${base}/${made}/results`, {
      multipart: {
        result: { name: 'journey-trace-window-result.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(failedResult(WINDOW_RESULT_NAME, [WINDOW_TRACE_ATTACHMENT, WINDOW_TEXT_ATTACHMENT], Date.now()))) },
        trace: { name: WINDOW_TRACE_ATTACHMENT.name, mimeType: WINDOW_TRACE_ATTACHMENT.type, buffer: WINDOW_TRACE_ZIP },
        console: { name: WINDOW_TEXT_ATTACHMENT.name, mimeType: WINDOW_TEXT_ATTACHMENT.type, buffer: Buffer.from(WINDOW_CONSOLE_LOG) },
      },
    })
    expect(uploaded.ok(), `${ref}: the result uploads`).toBe(true)
    const body = (await uploaded.json()) as { files?: { filename: string; status: string; hash?: string }[] }
    expect((body.files ?? []).map((f) => `${f.filename}: ${f.status}`), `${ref}: every uploaded file is stored`).toEqual(['journey-trace-window-result.json: stored', 'trace.zip: stored', 'console.log: stored'])
    for (const m of members) {
      madeHashes[m.key] = body.files?.find((f) => f.filename === m.file.name)?.hash ?? ''
      expect(madeHashes[m.key], `${ref}: the make's response names the stored ${m.file.name}'s content hash`).not.toBe('')
    }
    const finished = await page.request.post(`${base}/${made}/finish`, { data: { finish_reason: 'explicit' } })
    expect(finished.ok(), `${ref}: the run finishes`).toBe(true)
    // THE PRUNE of both, before the listing's first read (the helper's doc, step 1)
    for (const m of members) pruneStoredBlob(madeHashes[m.key], ref)
  }
  const id = await runIdByRef(page, ref)
  expect(id, `${ref}: the fixture run resolves by its ref`).toBeTruthy()
  const run = id!

  // 2. THE LISTING: both hashes, the public door
  const listed = await windowAttachments(page, run)
  const hashes: Record<'trace' | 'text', string> = { trace: listed.trace.hash ?? '', text: listed.text.hash ?? '' }
  for (const m of members) {
    expect(hashes[m.key], `${ref}: the API's listing carries the ${m.file.name}'s content hash`).not.toBe('')
    if (madeHashes[m.key]) expect(hashes[m.key], `${ref}: the listing's ${m.file.name} hash is the one the make's response named`).toBe(madeHashes[m.key])
    // THE SHAPE, read back on a reuse: the padded bytes (a fixture of another shape
    // is a red naming the remedy)
    else expect((m.key === 'trace' ? listed.trace.size : listed.text.size), `${ref}: the fixture's ${m.file.name} is the padded file, at or above the pack ceiling (a fixture of another shape predates this staging: just journey-clean, then the journey recipe)`).toBe(m.size)
  }

  // 3. REPAIR, per attachment the listing says missed (a kept world an earlier
  // cell's read left flagged): the lone re-send of that attachment's own bytes
  const repaired: string[] = []
  if (!madeHashes.trace) {
    for (const m of members) {
      const missed = (await windowAttachments(page, run))[m.key].missed
      if (!missed) continue
      repaired.push(m.file.name)
      const resent = await page.request.post(`${base}/${run}/results`, {
        multipart: { [m.part]: { name: m.file.name, mimeType: m.file.type, buffer: m.buffer } },
      })
      expect(resent.ok(), `${ref}: the finished run accepts the lone re-send of the ${m.file.name}'s own bytes`).toBe(true)
      const body = (await resent.json()) as { files?: { filename: string; status: string }[] }
      expect((body.files ?? []).map((f) => `${f.filename}: ${f.status}`), `${ref}: the lone re-send of the ${m.file.name} reports noop (the ingest's repair: no raw copy, no registry row, the blob written once, the flag cleared)`).toEqual([`${m.file.name}: noop`])
      expect({ stored: storedBlobPaths(hashes[m.key]), missed: (await windowAttachments(page, run))[m.key].missed }, `${ref}: the ${m.file.name}'s repair, read back: the store holds its file again and the API lists it not missed`).toEqual({ stored: [expect.any(String)], missed: false })
    }
  }

  // 4. PRUNE, per attachment the store still holds (a kept world)
  const pruned: string[] = madeHashes.trace ? members.map((m) => m.file.name) : []
  for (const m of members) {
    if (storedBlobPaths(hashes[m.key]).length > 0) {
      if (!pruned.includes(m.file.name)) pruned.push(m.file.name)
      pruneStoredBlob(hashes[m.key], ref)
    }
  }

  // 5. THE STAGED STATE: the lazy truth — both the ledger's rows stand unflagged
  const after = await windowAttachments(page, run)
  for (const m of members) {
    const read = { stored: storedBlobPaths(hashes[m.key]), missed: (m.key === 'trace' ? after.trace : after.text).missed }
    expect(read, `${ref}: the staged state of the ${m.file.name}, read back: the store holds no file for the hash and the API STILL lists it not missed (the lazy truth: the ledger's row is unflagged)`).toEqual({ stored: [], missed: false })
  }
  console.log(`${ref}: staged through the public doors (made: ${madeHashes.trace !== ''}; repaired: ${JSON.stringify(repaired)}; pruned: ${JSON.stringify(pruned)}); the staged state read back for both: the store holds no file, the API lists each not missed`)
  return run
}

/** THE NOTICE's refused state READ WHOLE (P20, P22 and the failed leg of the
 *  first cell): the same dialog in its refused state — a modal alertdialog
 *  carrying `is-refused` (never `is-missed`), the variant's title and text shown
 *  verbatim and every other copy hidden, the command and the primary hidden,
 *  Close the one control and the one holding the focus, described by the text
 *  alone (the missed state's precedent); ONE alert dialog in the role query,
 *  named by its title. MF3 (a refused copy edited, or the standing or the
 *  missed copy shown for a refusal) and MF10 (the failed copy never shown) red
 *  on the copy legs; MF9 (the event's name drifted: no notice) on the first. */
async function expectRefusedNotice(page: Page, variant: 'refused' | 'failed', where: string): Promise<void> {
  const ours = notice(page)
  const [title, text] = variant === 'refused' ? [REFUSED_TITLE, REFUSED_TEXT] : [FAILED_TITLE, FAILED_TEXT]
  await expect(ours, `${where}: the notice is a modal alert dialog`).toHaveAttribute('role', 'alertdialog')
  await expect(ours, `${where}: the notice is modal`).toHaveAttribute('aria-modal', 'true')
  await expect(ours, `${where}: the refused state: the notice carries the refused class`).toHaveClass(/(?:^|\s)is-refused(?:\s|$)/)
  await expect(ours, `${where}: the refused state is never the missed one`).not.toHaveClass(/is-missed/)
  if (variant === 'failed') await expect(ours, `${where}: the failed variant carries its class`).toHaveClass(/is-refused-failed/)
  else await expect(ours, `${where}: the storage's not-found is the refused copy, never the failed one (MF10)`).not.toHaveClass(/is-refused-failed/)
  await expect(page.getByRole('alertdialog'), `${where}: ONE alert dialog`).toHaveCount(1)
  await expect(page.getByRole('alertdialog', { name: title }), `${where}: named by the ${variant} title`).toBeVisible()
  await expect(ours, `${where}: described by the text alone`).toHaveAttribute('aria-describedby', 'tor-trace-notice-text')
  await expect(ours.locator(`[data-notice-copy="${variant}-title"]`), `${where}: the ${variant} title shows, verbatim`).toHaveText(title)
  await expect(ours.locator(`[data-notice-copy="${variant}-title"]`)).toBeVisible()
  await expect(ours.locator(`[data-notice-copy="${variant}-text"]`), `${where}: the ${variant} text shows, verbatim`).toHaveText(text)
  await expect(ours.locator(`[data-notice-copy="${variant}-text"]`)).toBeVisible()
  for (const copy of ['title', 'text', 'missed-title', 'missed-text', 'refused-title', 'refused-text', 'failed-title', 'failed-text']) {
    if (copy === `${variant}-title` || copy === `${variant}-text`) continue
    await expect(ours.locator(`[data-notice-copy="${copy}"]`), `${where}: the ${copy} copy is hidden (MF3: the standing or the missed copy shown for a refusal)`).toBeHidden()
  }
  await expect(ours.locator('code'), `${where}: the command is hidden`).toBeHidden()
  await expect(ours.getByRole('button', { name: 'Download trace' }), `${where}: the primary is hidden`).toBeHidden()
  await expect(ours.getByRole('button'), `${where}: Close is the one control`).toHaveText(['Close'])
  const focus = await readFocus(page)
  expect(focus.noticeButton, `${where}: Close alone holds the focus (read: ${JSON.stringify(focus)})`).toBe('close')
}

/** the accessibility tree's alert dialog through CDP (Chromium), the notice's:
 *  ONE, named by its title, described by its text alone, its buttons the list
 *  given (the page behind a modal dialog is inert) */
async function expectTreeAlert(context: BrowserContext, page: Page, where: string, title: string, description: string, buttons: string[]): Promise<void> {
  const cdp = await context.newCDPSession(page)
  const { nodes } = await cdp.send('Accessibility.getFullAXTree')
  const alerts = nodes.filter((n) => !n.ignored && n.role?.value === 'alertdialog')
  expect(alerts.length, `${where}: the accessibility tree carries ONE alert dialog`).toBe(1)
  expect(alerts[0]?.name?.value, `${where}: named by the title`).toBe(title)
  expect(alerts[0]?.description?.value, `${where}: described by the text alone`).toBe(description)
  expect(alerts[0]?.properties?.some((p) => p.name === 'modal' && p.value.value === true), `${where}: modal in the tree`).toBe(true)
  const read = alerts[0] ? nodes.filter((n) => !n.ignored && n.role?.value === 'button').map((n) => n.name?.value) : []
  expect(read, `${where}: the tree's buttons (the notice's alone: the page behind is inert)`).toEqual(buttons)
  await cdp.detach()
}

/** the `data-tor-probe-*` marks the focused element carries (the element a leg
 *  marked before the press: the same element, read after the close) */
const focusMarks = (page: Page): Promise<string[]> =>
  page.evaluate(() => {
    const a = document.activeElement
    return a ? Array.from(a.attributes).map((at) => at.name).filter((n) => n.startsWith('data-tor-probe-')).sort() : []
  })

/** the row's state as the vendored row tells it: its missed marker and its
 *  download's disabled flag (what the notice's script reads) */
const readRowState = async (row: Locator): Promise<{ missedMarker: number; downloadDisabled: boolean }> => ({
  missedMarker: await row.getByTestId('test-result-attachment-missed').count(),
  downloadDisabled: await row.getByTestId(ROW_DOWNLOAD).isDisabled(),
})

/** THE BEFORE-FLAG CLIPS of the window fixture's two rows (the standing
 *  `clipRowBeforeTheFlag`'s shape, over both rows; the evidence pair's before
 *  side, and the idle mount's shot on both sides): the report as a reader sees
 *  it while the ledger still says present — the trace row and the text row,
 *  their downloads ENABLED — shot in a context of the cell's own, never the
 *  cell's page (the mount opens there only once, before the flag; a second
 *  open would else carry the present data file past the flag), closed before
 *  any flag, its cache discarded with it. The rows' state is READ and logged. */
async function clipWindowRowsBeforeTheFlag(browser: Browser, baseURL: string | undefined, run: string): Promise<void> {
  const context = await browser.newContext({ baseURL, viewport: { width: 1440, height: 900 } })
  try {
    await stubHost(context)
    const counter = offOriginCounter(context)
    const page = await context.newPage()
    const failures = collectFetchFailures(page)
    await openAwesomeMount(page, run, baseURL, counter)
    await openAwesomeResult(page, WINDOW_RESULT_NAME)
    const traceRow = await attachmentRow(page, WINDOW_TRACE_ATTACHMENT.name)
    const textRow = page.locator(`[data-testid="${ATTACHMENT_ROW}"]`, { hasText: WINDOW_TEXT_ATTACHMENT.name })
    await textRow.scrollIntoViewIfNeeded()
    const reads = [
      { name: WINDOW_TRACE_ATTACHMENT.name, ...(await readRowState(traceRow)) },
      { name: WINDOW_TEXT_ATTACHMENT.name, ...(await readRowState(textRow)) },
    ]
    console.log(`${WINDOW_REF}: the rows BEFORE the flag, read: ${JSON.stringify(reads)}`)
    await clip(page, 'window-before-flag-page')
    await clip(traceRow, 'window-before-flag-trace-row')
    await clip(textRow, 'window-before-flag-text-row')
    expect(failures, 'the before-flag context: zero failed fetches').toEqual([])
    expect(counter.left, 'the before-flag context: nothing left the instance').toEqual([])
  } finally {
    await context.close()
  }
}

/** THE HARM's ROAD (openspec fix-embedded-report-download-window — P20, P21,
 *  P23 and P25; the design's §7, cell 1): inside the lazy law's window — an
 *  attachment removed from the storage behind the ledger's back, still listed
 *  present by the report's data — the row's own download saves NO file and
 *  shows the trace notice in its REFUSED state; the read is the lawful flag;
 *  the notice's own primary road reaches the refused copy too; any other answer
 *  that is not ok shows the FAILED copy. THE MOUNT OPENS BEFORE ANY FLAG: the
 *  page's rows stay as the present data listed them for the whole cell (the
 *  viewer fetches a result's data once; a finished run's data files are served
 *  `private, max-age=300`), which is the reader's window itself.
 *  THE HARM'S RECORD: the press is read by a `download` listener; every file
 *  the page saves is logged with its name and its bytes' sha256 beside the
 *  envelope's BEFORE the first assertion — on the base (no guard) the vendored
 *  download saves `<hash>.log` with the 404 envelope's bytes and the cell reds
 *  at that assertion, the record in its log (MF1 the guard's script dropped;
 *  MF2 the scope narrowed to the trace's road; MF4 a marked response resolved:
 *  the file saved; MF9: no notice).
 *  THE GUARD'S LIST IS READ BY NAME (the `journey-battery` letter): exactly the
 *  designed lines — each refused read's status, method and URL, and the routed
 *  500 — never `clean` (MF5: with the shell's consumption removed the list
 *  carries a PAGEERROR line). */
test("attachment-download-refused: an attachment removed behind the ledger (listed present inside the window): the row's download of the TEXT attachment saves no file and shows the notice in its refused state (named by the refused title, described by the text alone, the other copies, the command and the primary hidden, Close focused, one alert dialog, axe clean, no vendored modal), Close returns the focus to the same download button, the API lists it missed and the trace not; the notice's own primary road reaches the refused copy (the standing copy first, Download trace, no file, the refused notice again, Escape, the focus on the row's download, the trace missed); a routed 500 shows the failed copy; three guard lines by name, no PAGEERROR, nothing leaves the instance", async ({ page, context, browser, baseURL, fetchFailures }) => {
  test.setTimeout(150_000)
  await stubHost(context)
  const counter = offOriginCounter(context)
  // THE WITNESS FIRST (M4): the counter is proven live, then reset
  await witnessCounterLive(context, counter)
  expect(counter.left, 'the counter is reset before the cell reads the mount').toEqual([])

  const run = await stageRemovedWindowFixture(page)
  const listed = await windowAttachments(page, run)
  const hashes = { trace: listed.trace.hash!, text: listed.text.hash! }
  expect(listed.text.url, `${WINDOW_REF}: the listing hands out the viewer URL for the text hash (the mount's own data/attachments door)`).toBe(`/testruns/${run}/report/awesome/data/attachments/${hashes.text}`)
  expect(listed.trace.url, `${WINDOW_REF}: the listing hands out the viewer URL for the trace hash`).toBe(`/testruns/${run}/report/awesome/data/attachments/${hashes.trace}`)

  // (a) THE LAZY TRUTH, read for both before any flag
  expect({ text: { stored: storedBlobPaths(hashes.text), missed: listed.text.missed }, trace: { stored: storedBlobPaths(hashes.trace), missed: listed.trace.missed } }, '(a) THE LAZY TRUTH: the store holds no file for either hash and the API lists both not missed (the ledger\'s rows stand unflagged)').toEqual({ text: { stored: [], missed: false }, trace: { stored: [], missed: false } })

  // THE BEFORE-FLAG CLIPS (evidence; the idle mount, both rows; a context of their own, closed here)
  await clipWindowRowsBeforeTheFlag(browser, baseURL, run)

  /** the road's URL as the vendored viewer builds it (`<id><ext>?attachment`,
   *  resolved against the mount's base) and the guard's list line for it */
  const road = (key: 'trace' | 'text'): string => `/testruns/${run}/report/awesome/data/attachments/${hashes[key]}${extOf(key === 'trace' ? WINDOW_TRACE_ATTACHMENT.name : WINDOW_TEXT_ATTACHMENT.name)}?attachment`
  const mountOrigin = new URL(baseURL!).origin
  const line = (status: number, url: string): string => `${status} GET ${mountOrigin}${url}`

  // THE MOUNT, opened BEFORE any flag: both rows present, both downloads enabled
  await openAwesomeMount(page, run, baseURL, counter)
  await openAwesomeResult(page, WINDOW_RESULT_NAME)
  const traceRow = await attachmentRow(page, WINDOW_TRACE_ATTACHMENT.name)
  const textRow = page.locator(`[data-testid="${ATTACHMENT_ROW}"]`, { hasText: WINDOW_TEXT_ATTACHMENT.name })
  await textRow.scrollIntoViewIfNeeded()
  for (const [name, row] of [[WINDOW_TRACE_ATTACHMENT.name, traceRow], [WINDOW_TEXT_ATTACHMENT.name, textRow]] as const) {
    await expect(row.getByTestId('test-result-attachment-missed'), `${WINDOW_REF}: the ${name} row, inside the window, carries no missed marker (the ledger says present)`).toHaveCount(0)
    await expect(row.getByTestId(ROW_DOWNLOAD), `${WINDOW_REF}: the ${name} row's download is enabled inside the window`).toBeEnabled()
  }

  /** every download the page starts, in order */
  const downloads: string[] = []
  page.on('download', (d) => downloads.push(d.suggestedFilename()))
  /** ONE PRESS, ONE READ: the download event waited for a settle (the base's
   *  vendored download saves the error's body well inside it; the cure saves
   *  nothing and the wait ends without one), every saved file recorded — its
   *  name, its bytes and their sha256 beside the envelope's — BEFORE the
   *  assertion that reads the list */
  const pressForDownload = async (where: string, press: () => Promise<void>): Promise<void> => {
    const started = page.waitForEvent('download', { timeout: DOWNLOAD_SETTLE_MS }).catch(() => null)
    await press()
    const d = await started
    if (!d) {
      console.log(`${where}: no download event within ${DOWNLOAD_SETTLE_MS}ms`)
      return
    }
    const p = await d.path()
    const bytes = p ? readFileSync(p) : Buffer.alloc(0)
    let envelopeSha256: string | null = null
    if (listed.text.url) {
      const r = await page.request.get(listed.text.url)
      if (r.status() === 404) envelopeSha256 = sha256(await r.body())
    }
    const record = { name: d.suggestedFilename(), bytes: bytes.length, sha256: sha256(bytes), envelopeSha256, equalsEnvelope: envelopeSha256 === sha256(bytes) }
    console.log(`${where}: THE HARM'S RECORD — a file was saved: ${JSON.stringify(record)}`)
  }

  // P20 — THE TEXT ROW'S DOWNLOAD, pressed inside the window
  const textDownload = textRow.getByTestId(ROW_DOWNLOAD)
  await textDownload.evaluate((el, mark) => el.setAttribute(mark, ''), ACTION_MARK)
  await pressForDownload("P20: the text row's download pressed inside the window", () => textDownload.click())
  expect(downloads, `P20: NO download — the vendored download saved no file (the base, without the guard: the 404 envelope's bytes saved as ${hashes.text}${extOf(WINDOW_TEXT_ATTACHMENT.name)}, the record above; MF1 the guard dropped, MF2 the scope narrowed to the trace's road, MF4 a marked response resolved)`).toEqual([])
  await expect(notice(page), 'P20: the refused download shows the notice').toBeVisible({ timeout: 5_000 })
  await page.waitForTimeout(350)
  await expectRefusedNotice(page, 'refused', 'P20')
  await expect(vendoredOverlay(page), 'P20: no vendored modal is in the mount').toHaveCount(0)
  await expect(page.getByTestId(VENDORED_BLOCKED), 'P20: no vendored blocked dialog is in the mount').toHaveCount(0)
  // THE ARRIVAL CLIPS (the notice in its refused state, 1440 light), before the tree's read
  await clip(page, 'window-refused-page-1440-light')
  await clip(notice(page), 'window-refused-notice-1440-light')
  await expectTreeAlert(context, page, 'P20', REFUSED_TITLE, REFUSED_TEXT, ['Close'])
  const axeNotice = await new AxeBuilder({ page }).include(`[data-testid="${NOTICE}"]`).analyze()
  expect(axeNotice.violations.map((v) => `${v.id} x${v.nodes.length}`), 'P20: axe on the notice').toEqual([])
  // P25 — THE GUARD'S LIST, by name: exactly the one 404 line of the refused read
  expect(fetchFailures, 'P25: the guard\'s list carries exactly the one 404 line of the refused read (no PAGEERROR: the shell consumes its own rejection — MF5), never clean').toEqual([line(404, road('text'))])
  // P23 — THE READ IS THE FLAG: the API lists the text attachment missed, the trace not
  const flagged = await windowAttachments(page, run)
  expect({ text: flagged.text.missed, trace: flagged.trace.missed }, 'P23: the API lists the text attachment missed after the read and the trace not (the refused read is the lawful flag: blobstore.Reader; MF8, the reviewers\': the flag removed, still present)').toEqual({ text: true, trace: false })
  expect(await readRowState(textRow), 'P23: the open page\'s row is unchanged (the viewer fetches a result\'s data once: no missed marker, the download enabled)').toEqual({ missedMarker: 0, downloadDisabled: false })
  // CLOSE: the focus back on the same download button
  await notice(page).getByRole('button', { name: 'Close' }).click()
  await expect(notice(page), 'P20: Close closes the notice').toBeHidden({ timeout: 3_000 })
  await page.waitForTimeout(150)
  const back = await readFocus(page)
  expect(back.isAction && back.testid === ROW_DOWNLOAD, `P20: Close returns the focus to the same download button the refusal was pressed on (read: ${JSON.stringify(back)})`).toBe(true)

  // P21 — THE NOTICE'S OWN PRIMARY ROAD: the trace row's action (the standing copy
  // shown first: the trace is listed present), "Download trace" pressed, no file,
  // the notice AGAIN in its refused state; Escape returns the focus to the row's
  // download button the notice's script pressed for the reader
  const traceDownload = traceRow.getByTestId(ROW_DOWNLOAD)
  await traceDownload.evaluate((el, mark) => el.setAttribute(mark, ''), ACTION_MARK)
  const trace = await actionByTooltip(page, traceRow, TOOLTIP_TRACE)
  await showNotice(page, trace)
  await expect(notice(page), 'P21: the trace action shows the notice in its STANDING state (the row is listed present): no refused class').not.toHaveClass(/is-refused/)
  await expect(notice(page).locator('[data-notice-copy="title"]'), 'P21: the standing title shows').toHaveText(TITLE)
  await expect(notice(page).locator('[data-notice-copy="title"]'), 'P21: the standing title is visible').toBeVisible()
  await expect(notice(page).locator('[data-notice-copy="refused-title"]'), 'P21: the refused title is hidden on the standing show').toBeHidden()
  await expect(page.getByRole('alertdialog', { name: TITLE }), 'P21: named by the standing title').toBeVisible()
  await expect(notice(page).getByRole('button', { name: 'Download trace' }), 'P21: the primary is offered').toBeVisible()
  await pressForDownload('P21: "Download trace" pressed on the standing notice', () => notice(page).getByRole('button', { name: 'Download trace' }).click())
  expect(downloads, 'P21: NO download through the notice\'s own primary either (MF1, MF2, MF4)').toEqual([])
  await expect(notice(page), 'P21: the notice shows AGAIN after the primary road (the row\'s download was pressed for the reader and refused)').toBeVisible({ timeout: 5_000 })
  await page.waitForTimeout(350)
  await expectRefusedNotice(page, 'refused', 'P21')
  await page.keyboard.press('Escape')
  await expect(notice(page), 'P21: Escape closes the notice').toBeHidden({ timeout: 3_000 })
  await page.waitForTimeout(150)
  const backAgain = await readFocus(page)
  expect(backAgain.isAction && backAgain.testid === ROW_DOWNLOAD, `P21: Escape returns the focus to the ROW's download button the notice's script pressed (read: ${JSON.stringify(backAgain)})`).toBe(true)
  expect(((await windowAttachments(page, run)).trace.missed), 'P23: the API lists the trace attachment missed after its read').toBe(true)
  expect(fetchFailures, 'P25: the guard\'s list carries the two 404 lines by name').toEqual([line(404, road('text')), line(404, road('trace'))])

  // THE FAILED COPY — a routed 500 on the text attachment's road (an answer that
  // is not ok and not the storage's envelope; the cell's own staged condition,
  // read by name): the failed title and text, the refused copy hidden (MF10:
  // every refusal in the refused copy)
  const routedUrl = `${mountOrigin}${road('text')}`
  const routedBody = JSON.stringify({ status: 500, error: 'internal-error', message: 'routed by the journey cell: an answer that is not ok and not the storage\'s envelope', guidance: 'none' })
  const routed = (route: import('@playwright/test').Route) => route.fulfill({ status: 500, contentType: 'application/json; charset=utf-8', body: routedBody })
  const routedMatch = (u: URL): boolean => u.href === routedUrl
  await page.route(routedMatch, routed)
  await textDownload.click()
  await expect(notice(page), 'the routed 500 shows the notice in its FAILED state').toBeVisible({ timeout: 5_000 })
  await page.waitForTimeout(350)
  await expectRefusedNotice(page, 'failed', 'the routed 500')
  await clip(page, 'window-failed-page-1440-light')
  await clip(notice(page), 'window-failed-notice-1440-light')
  await notice(page).getByRole('button', { name: 'Close' }).click()
  await expect(notice(page), 'Close closes the failed notice').toBeHidden({ timeout: 3_000 })
  await page.unroute(routedMatch, routed)
  await page.waitForTimeout(DOWNLOAD_SETTLE_MS)
  expect(downloads, 'the routed 500 saved no file either').toEqual([])

  // THE END: nothing left the instance; the guard's list equals the three designed lines
  expect(counter.left, 'nothing left the instance').toEqual([])
  expect(fetchFailures, 'P25: the guard\'s list equals exactly the three designed lines (two refused reads\' 404s and the routed 500), no PAGEERROR, nothing else').toEqual([line(404, road('text')), line(404, road('trace')), line(500, road('text'))])

  // THE PAIR'S OTHER WORLDS (A18, the design's §8): the house-laws cell's
  // `noticeWorld` shape over the refused state — a context of its own, the
  // mount booted, the refusal raised by a script's fetch of the text
  // attachment's road (the answer is the storage's not-found whether the row is
  // flagged or not: the store holds no file) — at 390 light and at 1440 dark:
  // the shots, axe, the computed pairs RE-READ, the Close hit floor at 390
  const refusedWorld = async (options: { colorScheme: 'light' | 'dark'; viewport?: { width: number; height: number }; hasTouch?: boolean; isMobile?: boolean; deviceScaleFactor?: number }, name: string) => {
    const world = await browser.newContext({ baseURL, viewport: options.viewport ?? { width: 1440, height: 900 }, colorScheme: options.colorScheme, hasTouch: options.hasTouch, isMobile: options.isMobile, deviceScaleFactor: options.deviceScaleFactor })
    try {
      await stubHost(world)
      const worldCounter = offOriginCounter(world)
      await witnessCounterLive(world, worldCounter)
      const p = await world.newPage()
      const failures = collectFetchFailures(p)
      await openAwesomeMount(p, run, baseURL, worldCounter)
      const read = await p.evaluate(async (url) => {
        try {
          const r = await window.fetch(url)
          return { settled: 'resolved', ok: r.ok, status: r.status }
        } catch (e) {
          return { settled: 'rejected', name: (e as Error).name, marked: Boolean((e as { 'tor-attachment-fetch-guard'?: boolean })['tor-attachment-fetch-guard']) }
        }
      }, routedUrl)
      expect(read, `${name}: the script's fetch of the removed attachment's road is REFUSED (a rejected promise carrying the guard's mark)`).toEqual({ settled: 'rejected', name: 'Error', marked: true })
      await expect(notice(p), `${name}: the refused fetch shows the notice`).toBeVisible({ timeout: 5_000 })
      await p.waitForTimeout(400)
      await expectRefusedNotice(p, 'refused', name)
      const house = await readHouse(p)
      const axe = await new AxeBuilder({ page: p }).include(`[data-testid="${NOTICE}"]`).analyze()
      await clip(p, `window-refused-page-${name}`)
      await clip(notice(p), `window-refused-notice-${name}`)
      console.log(`${name}: the computed pairs re-read: ${JSON.stringify(house.contrast)}; the surface ${house.surface} (the binding's overlay slot ${house.slotsRgb.overlay}); the ring on Close: ${JSON.stringify(house.ring)}; axe: ${JSON.stringify(axe.violations.map((v) => v.id))}`)
      for (const slot of ['title', 'text', 'close'] as const) {
        expect(house.contrast[slot], `${name}: the ${slot} pair reads 4.5:1 or better (re-read: ${house.contrast[slot]})`).toBeGreaterThanOrEqual(4.5)
      }
      expect(house.surface, `${name}: the surface reads the binding's overlay slot`).toBe(house.slotsRgb.overlay)
      expect(axe.violations.map((v) => `${v.id} x${v.nodes.length}`), `${name}: axe on the notice`).toEqual([])
      if (options.hasTouch) {
        // THE CLOSE BUTTON'S HIT FLOOR on a coarse pointer (the house-laws cell's
        // probe): 44 tall, measured with elementFromPoint at the edges of the
        // painted 28px control (a sweep out from the centre, never a computed
        // style); then a real tap on it closes the notice (the interaction works)
        const hits = await p.evaluate((noticeId) => {
          const b = (document.getElementById(noticeId) as HTMLElement).querySelector('[data-notice="close"]') as HTMLElement
          const r = b.getBoundingClientRect()
          const at = (dy: number): string => {
            const el = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2 + dy)
            return el === b ? 'BUTTON' : el ? `${el.tagName}.${String(el.className).slice(0, 24)}` : 'null'
          }
          const box = (document.getElementById(noticeId) as HTMLElement).getBoundingClientRect()
          return { coarse: matchMedia('(pointer: coarse)').matches, box: { left: box.left, right: box.right }, vw: document.documentElement.clientWidth, height: String(r.height), centre: at(0), '7 beyond the top': at(-(r.height / 2 + 7)), '7 beyond the bottom': at(r.height / 2 + 7), '9 beyond the top': at(-(r.height / 2 + 9)), '9 beyond the bottom': at(r.height / 2 + 9) }
        }, NOTICE)
        expect(hits.coarse, `${name}: the pointer is coarse`).toBe(true)
        expect(hits.box.left, `${name}: the notice lies inside the 390 viewport (its left edge)`).toBeGreaterThanOrEqual(0)
        expect(hits.box.right, `${name}: the notice lies inside the 390 viewport (its right edge)`).toBeLessThanOrEqual(hits.vw)
        expect(hits.height, `${name}: Close's painted box is the 28px control`).toBe('28')
        expect([hits.centre, hits['7 beyond the top'], hits['7 beyond the bottom']], `${name}: Close's hit area reaches 7px beyond its top and bottom (the 44 floor)`).toEqual(['BUTTON', 'BUTTON', 'BUTTON'])
        expect([hits['9 beyond the top'], hits['9 beyond the bottom']], `${name}: Close's hit area ends inside 9px beyond (44 = 28 + 2 x 8)`).not.toContain('BUTTON')
        console.log(`${name}: Close's hit floor measured: ${JSON.stringify(hits)}`)
        await notice(p).getByRole('button', { name: 'Close' }).tap()
        await expect(notice(p), `${name}: a tap on Close closes the notice`).toBeHidden({ timeout: 3_000 })
      }
      expect(failures, `${name}: the one designed 404 line`).toEqual([line(404, road('text'))])
      expect(worldCounter.left, `${name}: nothing left the instance`).toEqual([])
      return house
    } finally {
      await world.close()
    }
  }
  const light390 = await refusedWorld({ colorScheme: 'light', viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, deviceScaleFactor: 2 }, '390-light')
  expect(light390.theme, 'the 390 world reads the light theme').toBe('light')
  expect(light390.coarse, 'the 390 world\'s pointer is coarse').toBe(true)
  const dark1440 = await refusedWorld({ colorScheme: 'dark' }, '1440-dark')
  expect(dark1440.theme, 'the dark world reads the dark theme').toBe('dark')
  expect(dark1440.slotsRgb.overlay, 'the binding\'s overlay slot in the dark theme is the palette\'s (#212c2c)').toBe('rgb(33, 44, 44)')
})

/** THE COPY'S PAIR (openspec fix-batch-queued-small-1224, A18's cheap form):
 *  the refused and the failed notice at 1440 and at 390, raised by a script's
 *  fetch of the removed text attachment's road (the storage's not-found) and by
 *  a routed 500. EVERY clip is taken before any copy is read for judgement, so
 *  the base shoots the same four states and reds after them. */
test('attachment-notice-copy-pair: the refused and the failed notice at 1440 and at 390 read the two texts whole (the storage\'s not-found and a routed 500), each state shot before its copy is judged', async ({ page, browser, baseURL }) => {
  const run = await stageRemovedWindowFixture(page)
  const listed = await windowAttachments(page, run)
  const routed = new URL(`/testruns/${run}/report/awesome/data/attachments/${listed.text.hash!}${extOf(WINDOW_TEXT_ATTACHMENT.name)}?attachment`, baseURL).href
  const body = JSON.stringify({ status: 500, error: 'internal-error', message: 'routed by the journey cell', guidance: 'none' })
  const read: Record<string, string> = {}
  for (const width of [1440, 390]) {
    const phone = width === 390
    const world = await browser.newContext({ baseURL, viewport: { width, height: phone ? 844 : 900 }, colorScheme: 'light', reducedMotion: 'reduce', hasTouch: phone, isMobile: phone, deviceScaleFactor: phone ? 2 : 1 })
    try {
      await stubHost(world)
      const counter = offOriginCounter(world)
      await witnessCounterLive(world, counter)
      const p = await world.newPage()
      await openAwesomeMount(p, run, baseURL, counter)
      for (const state of ['refused', 'failed'] as const) {
        if (state === 'failed') await p.route((u) => u.href === routed, (route) => route.fulfill({ status: 500, contentType: 'application/json; charset=utf-8', body }))
        await p.evaluate((url) => window.fetch(url).then(() => 'resolved', () => 'rejected'), routed)
        await expect(notice(p), `${state} ${width}: the notice shows`).toBeVisible({ timeout: 5_000 })
        // one dialog serves every state: its class names the one it shows
        await expect(notice(p), `${state} ${width}: the notice is the ${state} one`).toHaveClass(state === 'failed' ? 'tor-trace-notice is-refused is-refused-failed' : 'tor-trace-notice is-refused')
        await p.waitForTimeout(400)
        await clip(p, `copy-${state}-page-${width}-light`)
        await clip(notice(p), `copy-${state}-notice-${width}-light`)
        read[`${state} ${width}`] = await notice(p).locator(`[data-notice-copy="${state}-text"]`).innerText()
        await notice(p).getByRole('button', { name: 'Close' }).click()
        await expect(notice(p), `${state} ${width}: Close closes the notice`).toBeHidden({ timeout: 3_000 })
        // hidden is not yet closed: the shell drops a refusal raised before it has
        // heard the dialog's close event, and that handler lifts is-closing
        await expect(notice(p), `${state} ${width}: the close is heard before the next refusal`).not.toHaveClass(/is-closing/, { timeout: 3_000 })
      }
      expect(counter.left, `${width}: nothing left the instance`).toEqual([])
    } finally {
      await world.close()
    }
  }
  expect(read).toEqual({ 'refused 1440': REFUSED_TEXT, 'failed 1440': FAILED_TEXT, 'refused 390': REFUSED_TEXT, 'failed 390': FAILED_TEXT })
})

/** THE VENDORED MODAL STAYS (openspec fix-embedded-report-download-window — P22
 *  and P25; the design's §7, cell 2): inside the window the text row's expand
 *  opens the viewer's OWN attachment modal and its preview's read is refused:
 *  the notice rises ABOVE the modal (a modal dialog: the top layer) with the
 *  overlay carrying no inline style; the modal keeps its own "Failed to load
 *  attachment" state beneath and after the notice (the vendored words name no
 *  cause and no way out: the notice does); Close returns the focus to the
 *  element the refused action was pressed on — the expand button, then the
 *  modal's own download button; the third refusal closed by Escape closes the
 *  notice ALONE (openspec fix-notice-state-keyboard-shield, P30: one Escape,
 *  one layer — the shield keeps the key from the modal's own document listener
 *  too), the modal still open and the focus on its download button; the next
 *  Escape is the modal's: it closes, the scroll lock is released and THE
 *  RESULT STAYS. MF6 (the refused show hides or closes the vendored modal)
 *  reds on the overlay's style and its presence; MF5 on the guard's list's
 *  PAGEERROR line; MK5 (the shield exempting a mounted modal) on the first
 *  Escape. */
test("attachment-refused-in-modal: inside the window the text row's expand opens the viewer's own attachment modal and its preview's read is refused: the notice above the modal (the overlay with no inline style), Close keeps the modal with its own Failed-to-load state and the focus on the expand button; the modal's own download refused the same, the focus on that button; Escape closes the notice alone, the modal open and the focus on that button, and the next Escape closes the modal, releases the scroll lock and keeps the result; three 404 lines by name, no download", async ({ page, context, baseURL, fetchFailures }) => {
  test.setTimeout(120_000)
  await stubHost(context)
  const counter = offOriginCounter(context)
  // THE WITNESS FIRST (M4): the counter is proven live, then reset
  await witnessCounterLive(context, counter)
  expect(counter.left, 'the counter is reset before the cell reads the mount').toEqual([])

  const run = await stageRemovedWindowFixture(page)
  const listed = await windowAttachments(page, run)
  const textHash = listed.text.hash!
  const mountOrigin = new URL(baseURL!).origin
  const road = `/testruns/${run}/report/awesome/data/attachments/${textHash}${extOf(WINDOW_TEXT_ATTACHMENT.name)}?attachment`
  const line = `404 GET ${mountOrigin}${road}`

  await openAwesomeMount(page, run, baseURL, counter)
  await openAwesomeResult(page, WINDOW_RESULT_NAME)
  const textRow = await attachmentRow(page, WINDOW_TEXT_ATTACHMENT.name)
  const downloads: string[] = []
  page.on('download', (d) => downloads.push(d.suggestedFilename()))
  /** one press, the download event waited for a settle: the cure saves nothing */
  const pressWithoutDownload = async (where: string, press: () => Promise<void>): Promise<void> => {
    const started = page.waitForEvent('download', { timeout: DOWNLOAD_SETTLE_MS }).catch(() => null)
    await press()
    const d = await started
    if (d) console.log(`${where}: A FILE WAS SAVED: ${d.suggestedFilename()} (the harm: MF1, MF2, MF4)`)
    expect(d, `${where}: no download event`).toBeNull()
  }

  // 1. THE EXPAND: the viewer's own modal opens; its preview's read is refused
  const expand = textRow.getByTestId('attachment-expand-button')
  await expand.evaluate((el, mark) => el.setAttribute(mark, ''), ACTION_MARK)
  const previewDownload = page.waitForEvent('download', { timeout: DOWNLOAD_SETTLE_MS }).catch(() => null)
  await expand.click()
  await expect(vendoredOverlay(page), "P22: the expand opens the viewer's own attachment modal").toBeVisible({ timeout: 5_000 })
  await expect(notice(page), 'P22: the preview\'s refused read raises the notice').toBeVisible({ timeout: 5_000 })
  await page.waitForTimeout(350)
  const above = await readNoticeState(page)
  expect({ present: above.overlayPresent, display: above.overlayDisplay, inline: above.overlayInline }, 'P22: the notice is ABOVE the vendored modal: the overlay is in the DOM, painted, with NO inline style (MF6: the refused show hides or styles it)').toEqual({ present: true, display: 'flex', inline: null })
  await expect(vendoredOverlay(page), 'P22: the overlay carries no inline style (MF6)').not.toHaveAttribute('style', /display/)
  await expect(vendoredOverlay(page).getByText(VENDORED_FAILED_PREVIEW), "P22: the vendored modal's own failed-preview state is beneath the notice (the vendored words stay; the notice names the cause and the way out)").toBeVisible()
  await expectRefusedNotice(page, 'refused', 'P22 (the preview\'s refusal)')
  await clip(page, 'window-refused-in-modal-page-1440-light')
  await clip(notice(page), 'window-refused-in-modal-notice-1440-light')
  expect((await previewDownload), "P22: the preview's read saved no file").toBeNull()
  expect(fetchFailures, "P25: the guard's list carries the preview's 404 line by name").toEqual([line])
  // CLOSE: the modal stays with its own state; the focus on the expand button
  await notice(page).getByRole('button', { name: 'Close' }).click()
  await expect(notice(page), 'P22: Close closes the notice').toBeHidden({ timeout: 3_000 })
  await page.waitForTimeout(150)
  await expect(vendoredOverlay(page), 'P22: after Close the vendored modal is STILL OPEN (MF6: closed by the notice)').toBeVisible()
  await expect(vendoredOverlay(page).getByText(VENDORED_FAILED_PREVIEW), 'P22: the modal keeps its own failed-preview state after Close').toBeVisible()
  expect(await focusMarks(page), 'P22: the focus is on the EXPAND button the refused action was pressed on').toEqual([ACTION_MARK])

  // 2. THE MODAL'S OWN DOWNLOAD, pressed: refused again; Close; the modal still
  // open, the focus on that download button
  const modalDownload = vendoredOverlay(page).getByTestId(ROW_DOWNLOAD)
  await expect(modalDownload, "P22: the modal's own download is enabled (the row is listed present)").toBeEnabled()
  await modalDownload.evaluate((el, mark) => el.setAttribute(mark, ''), MODAL_DOWNLOAD_MARK)
  await pressWithoutDownload("P22: the modal's own download pressed", () => modalDownload.click())
  await expect(notice(page), "P22: the modal's own download refused shows the notice again").toBeVisible({ timeout: 5_000 })
  await page.waitForTimeout(350)
  await expectRefusedNotice(page, 'refused', "P22 (the modal's download)")
  await notice(page).getByRole('button', { name: 'Close' }).click()
  await expect(notice(page), 'P22: the second Close').toBeHidden({ timeout: 3_000 })
  await page.waitForTimeout(150)
  await expect(vendoredOverlay(page), 'P22: after the second Close the vendored modal is still open').toBeVisible()
  expect(await focusMarks(page), "P22: the focus is on the MODAL's download button the refused action was pressed on").toEqual([MODAL_DOWNLOAD_MARK])

  // 3. THE THIRD REFUSAL and ESCAPE (P30): one Escape, one layer — the first
  // closes the notice alone, the second the vendored modal; the result stays
  expect((await readNoticeState(page)).bodyOverflow, 'P22: the vendored modal holds the scroll lock while open').toBe('hidden')
  await pressWithoutDownload("P22: the modal's own download pressed a third time", () => modalDownload.click())
  await expect(notice(page), 'P22: the third refusal shows the notice').toBeVisible({ timeout: 5_000 })
  await page.waitForTimeout(350)
  const resultUrl = page.url()
  await page.keyboard.press('Escape')
  await expect(notice(page), 'P30: Escape closes the notice').toBeHidden({ timeout: 3_000 })
  await page.waitForTimeout(150)
  await expect(vendoredOverlay(page), 'P30: the first Escape closes the notice ALONE: the vendored modal is still open (MK5: the key reaches the modal too)').toBeVisible()
  expect(await focusMarks(page), "P30: the focus is on the MODAL's download button after the first Escape").toEqual([MODAL_DOWNLOAD_MARK])
  await page.keyboard.press('Escape')
  await expect(vendoredOverlay(page), 'P30: the next Escape closes the vendored modal').toHaveCount(0)
  // awaited, never read once: the viewer releases the lock in an after-paint
  // effect, so the overlay leaves the DOM up to a frame or more before the lock
  await expect.poll(async () => (await readNoticeState(page)).bodyOverflow, { message: 'P30: the scroll lock is released' }).not.toBe('hidden')
  await page.waitForTimeout(300)
  expect(page.url(), 'P30: THE RESULT STAYS (the same route)').toBe(resultUrl)
  await expect(page.getByTestId('test-result-tab-attachments'), 'P30: THE RESULT STAYS on the screen').toBeVisible()

  // THE END: no file ever, three 404 lines by name, the API's flag, nothing left
  expect(downloads, 'P22: no download ever').toEqual([])
  expect(fetchFailures, 'P25: three 404 lines by name (the preview, the modal\'s download twice), no PAGEERROR (MF5), nothing else').toEqual([line, line, line])
  expect(((await windowAttachments(page, run)).text.missed), 'P23: the API lists the text attachment missed').toBe(true)
  expect(counter.left, 'nothing left the instance').toEqual([])
  await closeOtherPages(page, context)
})

/** THE GUARD READS WHAT THE CALL NAMES (openspec fix-embedded-report-download-window
 *  — P26 and P25; the design's §7, cell 3): script-made calls through the mount's
 *  own `window.fetch`, inside the window, each caught inside the page (no
 *  unhandled rejection of the cell's own): the removed text attachment's URL
 *  WITHOUT the `?attachment` query is in scope (refused: the notice, a 404 line
 *  by name); a `data:` URL is out of scope, and the served mount's CSP
 *  (`connect-src 'self'`) refuses it before any answer — a rejected promise the
 *  cell's script catches, no notice, no line in the guard's list; the mount's
 *  nonexistent data file and a path with a segment after the file pass to the
 *  browser's own fetch with their own 404 and no notice (two 404 lines by
 *  name). MF11 (the scope keyed on the query: the first passes; keyed on a
 *  substring of the pathname: the last is refused) reds on the first and the
 *  last leg. The guard's list is read by name; `clean` is never called. */
test("attachment-guard-scope: the guard reads what the call names — inside the window a script's fetch of the removed attachment's URL without the query is refused (the notice, a 404 line); a data: URL is out of scope (the mount's CSP refuses it: a rejected promise caught in the page; no notice, no line); the mount's nonexistent data file and a path with a segment after the file pass with their own 404 and no notice", async ({ page, context, baseURL, fetchFailures }) => {
  test.setTimeout(90_000)
  await stubHost(context)
  const counter = offOriginCounter(context)
  // THE WITNESS FIRST (M4): the counter is proven live, then reset
  await witnessCounterLive(context, counter)
  expect(counter.left, 'the counter is reset before the cell reads the mount').toEqual([])

  const run = await stageRemovedWindowFixture(page)
  const listed = await windowAttachments(page, run)
  const textHash = listed.text.hash!
  const mountOrigin = new URL(baseURL!).origin
  const mountPath = `/testruns/${run}/report/awesome/`
  /** one script-made fetch, caught inside the page: how it settled */
  const scriptFetch = (url: string): Promise<{ settled: 'resolved' | 'rejected'; status?: number; name?: string; marked?: boolean }> =>
    page.evaluate(async (u) => {
      try {
        const r = await window.fetch(u)
        return { settled: 'resolved' as const, status: r.status }
      } catch (e) {
        return { settled: 'rejected' as const, name: (e as Error).name, marked: Boolean((e as { 'tor-attachment-fetch-guard'?: boolean })['tor-attachment-fetch-guard']) }
      }
    }, url)
  /** the notice's state after a call, after a settle */
  const noticeOpen = async (): Promise<boolean | null> => {
    await page.waitForTimeout(400)
    return (await readNoticeState(page)).open
  }

  await openAwesomeMount(page, run, baseURL, counter)

  // (1) THE REMOVED ATTACHMENT'S URL, WITHOUT THE QUERY: in scope — refused
  const withoutQuery = `${mountOrigin}${mountPath}data/attachments/${textHash}${extOf(WINDOW_TEXT_ATTACHMENT.name)}`
  expect(await scriptFetch(withoutQuery), 'P26: the removed attachment\'s URL WITHOUT the query is refused (a rejected promise carrying the guard\'s mark; MF11, the scope keyed on the query: it resolves)').toEqual({ settled: 'rejected', name: 'Error', marked: true })
  expect(await noticeOpen(), 'P26: the refusal shows the notice').toBe(true)
  await expectRefusedNotice(page, 'refused', 'P26 (the query-less road)')
  await notice(page).getByRole('button', { name: 'Close' }).click()
  await expect(notice(page), 'P26: Close closes the notice').toBeHidden({ timeout: 3_000 })
  await page.waitForTimeout(150)
  const first = `404 GET ${withoutQuery}`
  expect(fetchFailures, 'P25: the guard\'s list carries the query-less road\'s 404 line by name').toEqual([first])

  // (2) A data: URL — out of scope; the served mount's CSP refuses it before any
  // answer (a rejected promise, caught in the page), no notice, no line
  const data = await scriptFetch('data:text/plain,a%20data%20url%20of%20the%20window%20cell')
  expect(data.settled, 'P26: a data: URL is out of scope, and the mount\'s CSP (connect-src \'self\') refuses it before any answer: a rejected promise').toBe('rejected')
  expect(data.marked, 'P26: the data: rejection is the CSP\'s (TypeError: Failed to fetch), never the guard\'s mark').toBe(false)
  expect(await noticeOpen(), 'P26: no notice for the data: URL').toBe(false)
  expect(fetchFailures, 'P25: no line in the guard\'s list for the data: URL (no response, no request failed of the network\'s, no page error)').toEqual([first])

  // (3) THE MOUNT'S NONEXISTENT DATA FILE: passes to the browser's own fetch,
  // its own 404, no notice
  const noFile = await scriptFetch(`${mountOrigin}${mountPath}data/no-such-file.json`)
  expect(noFile, 'P26: the mount\'s nonexistent data file passes to the browser\'s own fetch (its own 404)').toEqual({ settled: 'resolved', status: 404 })
  expect(await noticeOpen(), 'P26: no notice for the synthesized data door').toBe(false)
  // (4) A PATH WITH A SEGMENT AFTER THE FILE: the same
  const longer = await scriptFetch(`${mountOrigin}${mountPath}data/attachments/${textHash}/more`)
  expect(longer, 'P26: a path with a segment after the file passes to the browser\'s own fetch (its own 404; MF11, the scope keyed on a substring of the pathname: it is refused)').toEqual({ settled: 'resolved', status: 404 })
  expect(await noticeOpen(), 'P26: no notice for the longer path').toBe(false)

  // THE END: nothing left the instance; the guard's list equals the three designed lines
  expect(counter.left, 'nothing left the instance').toEqual([])
  expect(fetchFailures, 'P25: the guard\'s list equals exactly the three designed 404 lines (the query-less road refused; the two passed doors), nothing else').toEqual([first, `404 GET ${mountOrigin}${mountPath}data/no-such-file.json`, `404 GET ${mountOrigin}${mountPath}data/attachments/${textHash}/more`])
})

/** THE SCREEN UNDER A NOTICE, as the reader sees it (openspec
 *  fix-notice-state-keyboard-shield, P27): the route, the result's selected
 *  tab, the layout, the tree's current row and its rendered leaves, and the
 *  shortcuts panel */
const readViewer = (page: Page) =>
  page.evaluate(() => ({
    route: location.pathname + location.hash,
    tab: Array.from(document.querySelectorAll('[data-testid^="test-result-tab-"][aria-current="true"]'), (e) => e.getAttribute('data-testid')).join(' '),
    layout: document.querySelector('[data-testid="split-layout"]') ? 'split' : 'base',
    treeRow: Array.from(document.querySelectorAll('[data-testid^="tree-"][class*="-focused"]'), (e) => `${e.getAttribute('data-testid')} ${e.getAttribute('data-tree-node-id')}`).join(' '),
    treeLeaves: document.querySelectorAll('[data-testid="tree-leaf"]').length,
    shortcutsPanel: document.querySelectorAll('[data-testid="keyboard-shortcuts-panel"]').length,
  }))

/** THE VIEWER'S KEYS (the change's design §2, the entry bundle's bindings), as
 *  Playwright names them — every one but Escape, Enter and Space, which are the
 *  notice's own too and are pressed in P28's legs under the same counter */
const VIEWER_KEYS = [
  // global: the panel, the search, the layout (both), the panes, the tabs
  'Shift+Slash', 's', 'Shift+L', 'Control+\\', 'Meta+\\', '[', ']', '1', '2', '3', '4', '5', '6',
  // the tree
  'ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'k', 'j', 'h', 'l', 'p', 'u', 'o', '-', 'Shift+Equal', '=', 'v', 'Shift+V', 'm', 'Shift+M', 'c', 'Shift+C', 'a', 'Shift+A', 'f', 'Shift+Period', 'Home', 'End', 'z', 't', 'g', 'Shift+G',
  // the result
  'n', 'Shift+N', 'i',
]

/** the fade the cell holds open for P29: the dialog reads its exit's length
 *  from its own computed `--tor-motion-fast` */
const HELD_FADE_MS = 3_000

/** THE KEYDOWN COUNTER: on the document, in the capture phase — the viewer's
 *  own node and phase; reset by each install */
const countKeydowns = (page: Page): Promise<void> =>
  page.evaluate(() => {
    const w = window as unknown as { torKeydowns: number }
    w.torKeydowns = 0
    document.addEventListener('keydown', () => void w.torKeydowns++, true)
  })
const keydownsHeard = (page: Page): Promise<number> => page.evaluate(() => (window as unknown as { torKeydowns: number }).torKeydowns)

/** THE KEYBOARD IS THE NOTICE'S (openspec fix-notice-state-keyboard-shield —
 *  P27, P28, P29 and P32): while a notice of the shell is open, its fade
 *  included, no keydown reaches the vendored viewer, and the notice's own keys
 *  stay the platform's defaults. THE REFUSED STATE is raised by the page's own
 *  road on journey-trace#1: the console row's download answered by a routed
 *  500 (the failed copy), the answer HELD until the reader stands where the
 *  leg reads — over the result, or back at the tree. Every leg loads the mount
 *  afresh and the legs' reads are SOFT, so one run reads every leg (a mutant
 *  reds each pin it breaks, by name). THE EVIDENCE PAIR's three arrival shots
 *  (A18, the change's ruling 11) are taken before their asserts. That run has
 *  ONE result: `n` and a result's vertical arrows load nothing there even
 *  without the shield, so the legs that read the screen press `?`, `1`, the
 *  layout's key, the tree's arrows and Enter. */
test("notice-keeps-the-keyboard: with a notice of the shell open — refused over a result and over the tree, standing through its fade — no keydown reaches the viewer and its screen does not move; Escape, Enter and Space close it and open nothing, Tab reaches no element of the page; Enter starts the one download; the viewer's shortcuts act before the first notice and after a close", async ({ page, context, baseURL, fetchFailures }) => {
  test.setTimeout(180_000)
  await stubHost(context)
  const counter = offOriginCounter(context)
  // THE WITNESS FIRST (M4): the counter is proven live, then reset
  await witnessCounterLive(context, counter)
  expect(counter.left, 'the counter is reset before the cell reads the mount').toEqual([])

  const run = await ensureTraceFixture(page)
  const attachments = await resultAttachments(page, run, RESULT_NAME)
  const consoleHash = attachments.find((a) => a.name === 'console.log')!.hash!
  const road = `/testruns/${run}/report/awesome/data/attachments/${consoleHash}.log?attachment`
  const line = `500 GET ${new URL(baseURL!).origin}${road}`

  /** the held answer's release: the routed 500 is fulfilled when it is called */
  let release: () => void = () => undefined
  let held: Promise<void> = Promise.resolve()
  const routedMatch = (u: URL): boolean => u.pathname + u.search === road
  const routed = async (route: import('@playwright/test').Route) => {
    await held
    await route.fulfill({ status: 500, contentType: 'application/json; charset=utf-8', body: JSON.stringify({ status: 500, error: 'internal-error', message: 'routed by the journey cell: a refusal for the keyboard legs', guidance: 'none' }) })
  }
  await page.route(routedMatch, routed)

  /** a fresh document of the mount, the layout's memory dropped */
  const freshResult = async (): Promise<void> => {
    await page.evaluate(() => localStorage.clear()).catch(() => undefined)
    await openAwesomeMount(page, run, baseURL, counter)
    await openAwesomeResult(page, RESULT_NAME)
  }
  let refusals = 0
  /** THE REFUSED NOTICE, over a result or over the tree, the counter installed */
  const raiseRefused = async (over: 'result' | 'tree'): Promise<void> => {
    await freshResult()
    const row = await attachmentRow(page, 'console.log')
    const download = row.getByTestId(ROW_DOWNLOAD)
    await download.evaluate((el, mark) => el.setAttribute(mark, ''), ACTION_MARK)
    held = new Promise<void>((done) => (release = done))
    await download.click()
    refusals++
    if (over === 'tree') {
      // the viewer's own key back to the results, with no notice open yet
      await page.keyboard.press('Escape')
      await expect(page.getByTestId('tree-leaf'), 'back at the tree before the answer').toBeVisible()
    }
    release()
    await expect(notice(page), `${over}: the refused answer shows the notice`).toBeVisible({ timeout: 5_000 })
    await page.waitForTimeout(350)
    expect((await readFocus(page)).noticeButton, `${over}: Close holds the focus`).toBe('close')
    await countKeydowns(page)
  }
  /** a press, settled, and the screen read after it */
  const pressAndRead = async (key: string) => {
    await page.keyboard.press(key)
    await page.waitForTimeout(EXIT_SETTLE_MS)
    return readViewer(page)
  }

  // P32 — THE WITNESS, before the first notice: the panel's key opens the panel
  // (the reads below are not blind, and the counter counts)
  await freshResult()
  await countKeydowns(page)
  await page.keyboard.press('Shift+Slash')
  await expect(page.getByTestId('keyboard-shortcuts-panel'), 'P32: before any notice `?` opens the shortcuts panel').toBeVisible()
  expect(await keydownsHeard(page), 'the witness: the keydown counter counts').toBeGreaterThanOrEqual(1)

  // THE ARRIVAL SHOTS (ruling 11), each before its asserts
  for (const [key, shot] of [['Shift+Slash', 'shield-result-after-help'], ['1', 'shield-result-after-1']] as const) {
    await raiseRefused('result')
    const before = await readViewer(page)
    const after = await pressAndRead(key)
    await clip(page, shot)
    expect.soft(after, `P27 (over a result): \`${key}\` moves nothing behind the notice`).toEqual(before)
    expect.soft(await keydownsHeard(page), `P27 (over a result): \`${key}\` reaches no document listener`).toBe(0)
  }
  {
    await raiseRefused('tree')
    const before = await readViewer(page)
    const after = await pressAndRead('Enter')
    await clip(page, 'shield-tree-after-enter')
    await expect.soft(notice(page), 'P28 (over the tree): Enter on the focused Close closes the notice').toBeHidden({ timeout: 3_000 })
    expect.soft(after, 'P28 (over the tree): Enter on Close opens nothing').toEqual(before)
    expect.soft(await keydownsHeard(page), 'P28 (over the tree): Enter reaches no document listener').toBe(0)
  }

  // P27 — THE KEY TABLE, over a result and over the tree
  for (const over of ['result', 'tree'] as const) {
    await raiseRefused(over)
    const before = await readViewer(page)
    for (const key of VIEWER_KEYS) await page.keyboard.press(key)
    await page.waitForTimeout(EXIT_SETTLE_MS)
    expect.soft(await keydownsHeard(page), `P27 (over the ${over}): the keydown counter on the document stays at zero through the whole table`).toBe(0)
    expect.soft(await readViewer(page), `P27 (over the ${over}): the route, the tab, the layout, the tree's current row and the shortcuts panel do not move`).toEqual(before)
    await expect.soft(notice(page), `P27 (over the ${over}): the notice stays open`).toBeVisible()
  }

  // P28 — THE NOTICE'S OWN KEYS, the platform's defaults
  for (const over of ['result', 'tree'] as const) {
    for (const key of ['Escape', 'Enter', 'Space']) {
      const where = `P28 (over the ${over}, ${key})`
      await raiseRefused(over)
      const before = await readViewer(page)
      await page.keyboard.press(key)
      await expect.soft(notice(page), `${where}: the notice closes`).toBeHidden({ timeout: 3_000 })
      await page.waitForTimeout(150)
      expect.soft(await readViewer(page), `${where}: nothing opens, nothing moves`).toEqual(before)
      expect.soft(await keydownsHeard(page), `${where}: the key reaches no document listener`).toBe(0)
      if (over === 'result') {
        const focus = await readFocus(page)
        expect.soft(focus.isAction, `${where}: the focus is back on the download button the refused action was pressed on (read: ${JSON.stringify(focus)})`).toBe(true)
        // P32 — THE SHIELD ENDS WITH THE NOTICE (MK8: never lifted)
        await page.keyboard.press('Shift+Slash')
        await expect.soft(page.getByTestId('keyboard-shortcuts-panel'), `${where}: P32: after the close \`?\` opens the shortcuts panel`).toBeVisible({ timeout: 3_000 })
      }
    }
    await raiseRefused(over)
    const before = await readViewer(page)
    for (const key of ['Tab', 'Tab', 'Tab', 'Shift+Tab', 'Shift+Tab', 'Shift+Tab']) {
      await page.keyboard.press(key)
      const focus = await readFocus(page)
      expect.soft(focus.insideNotice || focus.tag === 'BODY', `P28 (over the ${over}): ${key} reaches no element of the page (read: ${JSON.stringify(focus)})`).toBe(true)
    }
    expect.soft(await readViewer(page), `P28 (over the ${over}): Tab moves nothing behind the notice`).toEqual(before)
    expect.soft(await keydownsHeard(page), `P28 (over the ${over}): Tab reaches no document listener`).toBe(0)
  }
  expect(counter.left, 'nothing left the instance').toEqual([])
  expect(fetchFailures, "the guard's list carries the routed 500s by name, one for each refusal, and nothing else (no PAGEERROR)").toEqual(Array<string>(refusals).fill(line))
  await page.unroute(routedMatch, routed)

  // P29 — THE STANDING NOTICE: Enter on "Download trace" starts the one download
  await freshResult()
  const trace = await traceAction(page, await attachmentRow(page, 'trace.zip'))
  const downloads: string[] = []
  page.on('download', (d) => downloads.push(d.suggestedFilename()))
  await showNotice(page, trace)
  expect((await readFocus(page)).noticeButton, 'P29: "Download trace" holds the focus').toBe('download')
  await page.keyboard.press('Enter')
  await expect.soft(notice(page), 'P29: Enter on "Download trace" closes the notice').toBeHidden({ timeout: 3_000 })
  await page.waitForTimeout(DOWNLOAD_SETTLE_MS)
  expect.soft(downloads.length, `P29: exactly one download starts (read: ${JSON.stringify(downloads)})`).toBe(1)

  // P29 — THE FADE, held open: the dialog is witnessed open at each further press
  await freshResult()
  const again = await traceAction(page, await attachmentRow(page, 'trace.zip'))
  await showNotice(page, again)
  await notice(page).evaluate((el, ms) => (el as HTMLElement).style.setProperty('--tor-motion-fast', `${ms}ms`), HELD_FADE_MS)
  const standing = await readViewer(page)
  await page.keyboard.press('Escape')
  await page.waitForTimeout(EXIT_SETTLE_MS)
  expect((await readNoticeState(page)).open, 'P29: the fade is held: the dialog is open at the `1`').toBe(true)
  expect.soft(await pressAndRead('1'), 'P29: a `1` in the fade leaves the reader on the same result and tab (MK6: lifted when the close begins; MK7: the refused state alone)').toEqual(standing)
  const beforeEscape = await readViewer(page)
  expect((await readNoticeState(page)).open, 'P29: the fade is held: the dialog is open at the second Escape').toBe(true)
  expect.soft(await pressAndRead('Escape'), 'P29: a second Escape in the fade leaves the reader on the same result and tab').toEqual(beforeEscape)
  await expect(notice(page), 'P29: the fade ends and the notice closes').toBeHidden({ timeout: HELD_FADE_MS + 2_000 })
  // P32 — and after the standing notice's close the shortcuts are the viewer's
  await page.keyboard.press('Shift+Slash')
  await expect.soft(page.getByTestId('keyboard-shortcuts-panel'), 'P32: after the standing notice closed `?` opens the shortcuts panel').toBeVisible({ timeout: 3_000 })
  expect(counter.left, 'nothing left the instance').toEqual([])
  await closeOtherPages(page, context)
})
