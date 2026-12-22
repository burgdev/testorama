#!/usr/bin/env node
/**
 * docs-include-freshness.mjs — the include-freshness probe of the
 * committed-tree battery's docs leg (openspec fix-docs-build-stale-include,
 * design R3 and R5).
 *
 * Usage:
 *   node scripts/docs-include-freshness.mjs plant  <clone>
 *   node scripts/docs-include-freshness.mjs verify <clone>
 *
 * THE FACT: a handbook page's snippet include is read by a plain file read
 * inside the site's bundler (docs-site/remark/snippets.mjs), and the
 * bundler's persistent cache keys the compiled page on its markdown alone.
 * A build that reuses an earlier build's cache therefore shows an include
 * as it WAS, not as the tree HAS it, and the search index, which the search
 * plugin builds from the built pages, inherits the lie. The strict docs
 * build is cold on every run (`_docs-build`: the docs framework's
 * persistent-cache switch on its build line). This probe is the proof that
 * the cure holds; `just battery-docs` runs it after its drift check:
 *
 *   plant   reads the include's anchor line and the FIRST build's page,
 *           reds naming the pair when the page does not show the anchor (a
 *           rotted pair, or a build that embeds nothing: never a pass),
 *           then appends the marker to the anchor line's tag in the clone;
 *   verify  reads the SECOND build's page with its tags stripped and its
 *           search-index.json, and reds naming the page, the include and
 *           the marker when the marker is absent from either.
 *
 * THE PAIR IS ONE COMMITTED PAIR, and it rots loudly (design R5): a
 * discovery walk over every page and every snippet was ruled out, since a
 * discovery bug walks nothing and passes silently (law L4). The table
 * below names the page, the include and its section, and the built page; a
 * pair that no longer holds reds naming itself and is re-pinned in one
 * line. Nothing in the docs build parses the include (the snippet plugin
 * reads it as text), so the marked file builds as the tree's does.
 *
 * THE READS: the syntax highlighter splits a tag across spans, so a page
 * is read with its tags stripped (`<br>` kept as a line break). The search
 * plugin extracts a page's text with its whitespace run together, so the
 * index is read as text and asked for the marked tag, which carries no
 * whitespace to run together.
 *
 * THE LEG ASSERTS NOTHING about a pack's presence under the clone's
 * node_modules/.cache (design R3; the review of record's Q3): a cache-aware
 * include may one day bring the cache back on, correctly, and the
 * behavioural pin alone is the bar.
 *
 * Exit 0: green, on stdout. Exit 1: a refusal, on stderr, every line
 * carrying the leg's `battery-docs:` prefix. Exit 2: a usage error.
 */
import { existsSync, readFileSync, statSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const PREFIX = 'battery-docs:'
const MARKER = '-docs-freshness-probe'
const CHANGE = 'fix-docs-build-stale-include'

// THE PAIR (design R5): the handbook page, the include it names in a
// snippet line (the file and its section), and the page's built route. The
// anchor is the section's image line, read from the tree when the leg runs;
// the marker appends to that line's tag.
const PAIR = {
  page: 'docs-site/docs/send-results/volume.md',
  include: 'examples/config/volume-watch/docker-compose.yml',
  section: 'compose',
  built: 'docs-site/build/send-results/volume/index.html',
}
const INDEX = 'docs-site/build/search-index.json'
const ANCHOR_RE = /^(\s*image:\s*ghcr\.io\/burgdev\/testorama:)(\S+)(\s*(?:#.*)?)$/
// the snippet plugin's own section markers (docs-site/remark/snippets.mjs)
const SECTION_START_RE = /--8<--\s*\[start:([^\]]+)\]/
const SECTION_END_RE = /--8<--\s*\[end:([^\]]+)\]/

const say = (line) => process.stdout.write(`${PREFIX} ${line}\n`)
const refuse = (lines) => {
  for (const line of lines) process.stderr.write(`${PREFIX} ${line}\n`)
  process.exit(1)
}
const usage = (why) => {
  process.stderr.write(`${PREFIX} ${why}\nusage: node scripts/docs-include-freshness.mjs plant|verify <clone>\n`)
  process.exit(2)
}

/** A file of the clone, or the refusal a missing one is. */
function readOrRefuse(clone, rel, whenAbsent) {
  const path = join(clone, rel)
  if (!existsSync(path)) refuse(whenAbsent(rel))
  return readFileSync(path, 'utf8')
}

/** A built page as a reader sees it: `<br>` keeps its line break, every other tag goes. */
function stripTags(html) {
  return html.replace(/<br\s*\/?>/gi, '\n').replace(/<[^>]*>/g, '')
}

/**
 * The include's anchor line, inside the pair's section: the section as the
 * snippet plugin extracts it (the `[start:id]` line up to the `[end:id]`
 * line, or the file's end), and the ONE image line in it. Reds naming the
 * pair when the section or the line is missing, or when the line is not
 * unique. Every refusal is the verb's (plant or verify).
 */
function anchorLine(clone, verb) {
  const ref = `${PAIR.include}:${PAIR.section}`
  const pair = `the page ${PAIR.page} and its include "${ref}"`
  const text = readOrRefuse(clone, PAIR.include, (p) => [
    `${verb} refused: the included file ${p} is missing in the clone — ${pair} rotted; re-pin scripts/docs-include-freshness.mjs's PAIR (${CHANGE}, R5)`,
  ])
  const lines = text.split('\n')
  const start = lines.findIndex((l) => SECTION_START_RE.test(l) && l.match(SECTION_START_RE)[1] === PAIR.section)
  if (start === -1) {
    refuse([
      `${verb} refused: the include ${PAIR.include} carries no \`--8<-- [start:${PAIR.section}]\` marker — ${pair} rotted; re-pin scripts/docs-include-freshness.mjs's PAIR (${CHANGE}, R5)`,
    ])
  }
  let end = lines.length
  for (let i = start + 1; i < lines.length; i++) {
    if (SECTION_END_RE.test(lines[i]) && lines[i].match(SECTION_END_RE)[1] === PAIR.section) {
      end = i
      break
    }
  }
  const found = []
  for (let i = start + 1; i < end; i++) {
    const m = lines[i].match(ANCHOR_RE)
    if (m) found.push({ index: i, text: lines[i], tag: m[2] })
  }
  if (found.length !== 1) {
    refuse([
      `${verb} refused: the \`${PAIR.section}\` section of the include ${PAIR.include} carries ${found.length} \`image: ghcr.io/burgdev/testorama:\` lines; the pair pins exactly one (the anchor) — ${pair}; re-pin scripts/docs-include-freshness.mjs's PAIR (${CHANGE}, R5)`,
    ])
  }
  return { lines, ...found[0] }
}

/**
 * plant <clone>: the three checks (the page's source names the include;
 * the include carries the anchor line; the first build's page shows the
 * anchor, its tags stripped), then the marker on the anchor line's tag.
 */
function plant(clone) {
  const ref = `${PAIR.include}:${PAIR.section}`
  const source = readOrRefuse(clone, PAIR.page, (p) => [
    `plant refused: the page ${p} is missing in the clone — the pair of "${ref}" rotted; re-pin scripts/docs-include-freshness.mjs's PAIR (${CHANGE}, R5)`,
  ])
  if (!source.includes(`--8<-- "${ref}"`)) {
    refuse([
      `plant refused: the page ${PAIR.page} no longer names the include "${ref}" in a snippet line — the pair rotted; re-pin scripts/docs-include-freshness.mjs's PAIR (${CHANGE}, R5)`,
    ])
  }
  const { lines, index, text, tag } = anchorLine(clone, 'plant')
  if (tag.endsWith(MARKER)) {
    refuse([
      `plant refused: the include ${PAIR.include} already carries the marker "${MARKER}" on its anchor line — the probe runs once; a second plant would double it (${CHANGE}, R5)`,
    ])
  }
  const anchor = text.trim()
  const firstPage = stripTags(
    readOrRefuse(clone, PAIR.built, (p) => [
      `plant refused: the first build's page ${p} is missing in the clone — the page ${PAIR.page} and its include "${ref}" could not be read: never a pass (${CHANGE}, R3)`,
    ]),
  )
  if (!firstPage.includes(anchor)) {
    refuse([
      `plant refused: the first build's page ${PAIR.built} does not show the anchor line "${anchor}" of the include ${PAIR.include} (the page ${PAIR.page} embeds it) — a rotted pair, or a build that embeds nothing: never a pass (${CHANGE}, R3)`,
    ])
  }
  lines[index] = text.replace(ANCHOR_RE, (_m, pre, at, post) => `${pre}${at}${MARKER}${post}`)
  writeFileSync(join(clone, PAIR.include), lines.join('\n'))
  say(
    `planted "${MARKER}" on the anchor line of ${PAIR.include} ("${lines[index].trim()}"; the page ${PAIR.page} embeds the \`${PAIR.section}\` section, and the first build's page shows the anchor)`,
  )
}

/**
 * verify <clone>: the second build's page (its tags stripped) and its
 * search-index.json both carry the marked tag, or a red naming the page,
 * the include and the marker.
 */
function verify(clone) {
  const { text, tag } = anchorLine(clone, 'verify')
  if (!tag.endsWith(MARKER)) {
    refuse([
      `verify refused: the include ${PAIR.include} carries no marker on its anchor line ("${text.trim()}") — nothing was planted: the plant step runs between the two builds (${CHANGE}, R3)`,
    ])
  }
  const marked = text.trim()
  const named = [
    `the page ${PAIR.page} embeds "${PAIR.include}:${PAIR.section}"; the marker is "${MARKER}" (planted: "${marked}")`,
  ]
  const page = stripTags(
    readOrRefuse(clone, PAIR.built, (p) => [
      `verify refused: the second build's page ${p} is missing in the clone — it cannot carry the marker "${MARKER}" (${CHANGE}, R3)`,
      ...named,
    ]),
  )
  const onPage = page.includes(marked)
  const index = readOrRefuse(clone, INDEX, (p) => [
    `verify refused: the search index ${p} is missing in the clone — the marker "${MARKER}" of the include ${PAIR.include} is absent from it, while the page ${PAIR.built} ${onPage ? 'shows' : 'does not show'} the marked line "${marked}" (the page ${PAIR.page} embeds the include; ${CHANGE}, R3)`,
  ])
  const inIndex = index.includes(`ghcr.io/burgdev/testorama:${tag}`)
  if (!onPage || !inIndex) {
    const where = !onPage && !inIndex ? 'both' : !onPage ? 'the page' : 'the index'
    refuse([
      `verify refused: the second build kept the first build's content of the include ${PAIR.include} — the marker "${MARKER}" is absent from ${where}:`,
      `  the page ${PAIR.built} ${onPage ? 'shows' : 'does not show'} the marked line "${marked}"`,
      `  the index ${INDEX} ${inIndex ? 'carries' : 'does not carry'} the marked tag "${tag}"`,
      `  the page ${PAIR.page} embeds the include, and the clone's tree carries the marker`,
      `  the docs build reused an earlier build's cache: on a tree whose _docs-build carries DOCUSAURUS_NO_PERSISTENT_CACHE=1, this red means the docs framework stopped honouring the switch (${CHANGE}, design 2)`,
    ])
  }
  say(
    `fresh: the second build's page ${PAIR.built} and the index ${INDEX} carry "${tag}" of the include ${PAIR.include} (the page ${PAIR.page} embeds it)`,
  )
}

const [verb, clone, ...rest] = process.argv.slice(2)
if (verb !== 'plant' && verb !== 'verify') usage(`unknown verb ${JSON.stringify(verb ?? '')}`)
if (!clone || rest.length) usage(`plant and verify take one argument: the clone's root`)
if (!existsSync(clone) || !statSync(clone).isDirectory()) usage(`${JSON.stringify(clone)} is not a directory`)
if (verb === 'plant') plant(clone)
else verify(clone)
