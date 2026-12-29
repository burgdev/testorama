#!/usr/bin/env node
/**
 * The web app's type check: an incremental `vue-tsc -b` behind a guard
 * that never trusts a timestamp (openspec improve-build-time, R1).
 * `pnpm run check` is this script and `pnpm run build` runs it before the
 * bundle. It works on the directory it is run in; its arguments go to
 * vue-tsc, and vue-tsc's output and exit code are its own.
 *
 * WHY A GUARD. `vue-tsc -b` compares a cache's modification time with the
 * times of the project's root files and its configuration, and nothing
 * else. So it passes a file put back under an old time (`cp -p`), a
 * changed dependency, an edit under src that breaks only a spec (the test
 * project does not date what it imports) and an edit made while the check
 * ran (the cache is written at the end and is the newer one).
 *
 * THE THREE STEPS. The start is read first, before the guard looks at any
 * file.
 *  1. GUARD: every cache's time goes to the epoch when the caches do not
 *     all carry one time, or one is missing beside another, or anything a
 *     project reads changed since that time by its CHANGE time (which no
 *     `cp -p`, `touch`, `mv` or `tar` sets back). At the epoch vue-tsc
 *     compares contents in every project. The installed lockfile alone is
 *     judged by its content: pnpm rewrites it at every install, one with
 *     nothing to do included.
 *  2. CHECK: vue-tsc -b. `--force` reads no cache and skips the guard.
 *  3. STAMP: after a green check, and only then, every cache takes the
 *     check's start time, and the installed lockfile's hash, read at that
 *     start, is recorded beside them. A run with any argument but `--force` checked
 *     something else or nothing (`--dry` exits 0) and stamps nothing.
 *
 * A false alarm costs one content check; no alarm is a wrong pass.
 *
 * WHAT MADE A CACHE (openspec incremental-landing-type-check). A cache may
 * come from another clone or an older install, so the checker and the
 * configuration are recorded beside the caches, before the check, and
 * caches under another record are removed: every cache that stands was
 * written under the record that stands. Every run that checks ends with a
 * verdict line: reused or full, its time, its peak memory.
 *
 * Node, not a shell script: one of the images that builds the app has no
 * bash.
 */
import { spawnSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { lstatSync, readdirSync, readFileSync, realpathSync, rmSync, statSync, utimesSync, writeFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { constants } from 'node:os'
import { join, posix, relative, resolve } from 'node:path'

const INSTALLED = 'node_modules/.pnpm/lock.yaml'
/** What the installed lockfile held at the last green check. */
const RECORD = 'type-check.installed.tsbuildinfo'
/** What made the caches. scripts/web-types-seed.sh carries it with them. */
const IDENTITY = 'type-check.identity.tsbuildinfo'
/** The installed lockfile's entries that are the checker itself. */
const CHECKER = /^ {2}'?(typescript|vue-tsc|@vue\/language-core|@volar\/[^@]+)@/
/** Loaded into vue-tsc's process: its peak resident set, in kbytes, on
 *  descriptor 3 as it exits. */
const PEAK = `data:text/javascript,${encodeURIComponent(
  "import { writeSync } from 'node:fs'; process.on('exit', () => writeSync(3, String(process.resourceUsage().maxRSS)))",
)}`

const args = process.argv.slice(2)
const isForce = (arg) => arg === '--force' || arg === '-f'

const read = (file) => JSON.parse(readFileSync(file, 'utf8'))
const require = createRequire(resolve('package.json'))
/** A TypeScript configuration, read as vue-tsc reads it: comments,
 *  trailing commas and what it extends included. One it cannot read is
 *  vue-tsc's to report. */
function readConfig(file) {
  if (!stat(file)) return { bases: [] }
  const ts = require('typescript')
  const source = ts.readJsonConfigFile(file, ts.sys.readFile)
  const { raw } = ts.parseJsonSourceFileConfigFileContent(source, ts.sys, resolve(posix.dirname(file)))
  return { ...raw, bases: (source.extendedSourceFiles ?? []).map((base) => relative('.', base)) }
}
const stat = (file) => statSync(file, { throwIfNoEntry: false })

/** The start, in whole milliseconds, from the clock the file system dates
 *  its changes with (it lags the process clock by up to a tick, so
 *  Date.now() would be later than an edit that follows it). The
 *  millisecond taken off covers the rounding of the stamp. */
function startTime() {
  const probe = `type-check.${process.pid}.tsbuildinfo`
  writeFileSync(probe, '')
  try {
    return new Date(Math.floor(statSync(probe).ctimeMs) - 1)
  } finally {
    rmSync(probe, { force: true })
  }
}

const sha256 = (data) => createHash('sha256').update(data).digest('hex')
const hashFile = (file) => (stat(file) ? sha256(readFileSync(file)) : 'none')
const hashInstalled = () => hashFile(INSTALLED)
const recorded = () => (stat(RECORD) ? readFileSync(RECORD, 'utf8') : '')

/** Whether a file or directory changed at or after `since`: its own entry,
 *  or what a link leads to. A missing one has changed. */
function changed(path, since) {
  const entry = lstatSync(path, { throwIfNoEntry: false })
  if (!entry || entry.ctimeMs >= since) return true
  if (!entry.isSymbolicLink()) return false
  const target = stat(path)
  return !target || target.ctimeMs >= since
}

/** The first change under `dir` since `since`: a file where one changed,
 *  else a directory, `dir` itself included. A deleted file shows only in
 *  its directory, and an editor that saves by a rename changes both. */
function firstChanged(dir, since) {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    if (entry.name === 'node_modules') continue
    const path = join(dir, entry.name)
    if (entry.isDirectory() || (entry.isSymbolicLink() && stat(path)?.isDirectory())) {
      const found = firstChanged(path, since)
      if (found) return found
    } else if (changed(path, since)) {
      return path
    }
  }
  return changed(dir, since) ? dir : undefined
}

/** The first input of any project that changed since `since`: the lockfile,
 *  every TypeScript configuration and what one names, the source directories, and anything else a cache lists as read. */
function changedInput(configs, caches, since) {
  const files = new Set(['package.json', 'pnpm-lock.yaml'])
  const dirs = new Set(['src', 'tests', 'scripts'])
  for (const name of readdirSync('.')) {
    if (/^tsconfig.*\.json$/.test(name)) files.add(name)
  }
  for (const config of configs) {
    files.add(config)
    const { include = [], files: named = [], bases } = readConfig(config)
    for (const base of bases) files.add(base)
    for (const pattern of [...include, ...named]) {
      const glob = pattern.search(/[*?]/)
      if (glob < 0) files.add(posix.normalize(pattern))
      // The directory above the first wildcard.
      else dirs.add(posix.dirname(`${posix.normalize(pattern.slice(0, glob))}x`))
    }
  }
  const walked = [...dirs].filter((dir) => stat(dir))
  // A file imported from outside those directories is no root file and
  // nothing above names it: the caches do. Packages are the lockfiles'.
  for (const cache of caches) {
    let listed
    try {
      listed = read(cache).fileNames ?? []
    } catch {
      return cache
    }
    for (const name of listed) {
      const file = posix.normalize(name)
      if (file.includes('node_modules/')) continue
      if (!walked.some((dir) => dir === '.' || file.startsWith(`${dir}/`))) files.add(file)
    }
  }
  for (const file of files) {
    if (changed(file, since)) return file
  }
  for (const dir of walked) {
    const found = firstChanged(dir, since)
    if (found) return found
  }
  return undefined
}

/** Why the caches' times may not be trusted, or nothing. */
function distrust(configs, caches, dependencies) {
  const times = caches.map((cache) => stat(cache)?.mtimeMs)
  // No cache at all: a cold check reads everything anyway.
  if (times.every((time) => time === undefined)) return undefined
  const missing = times.indexOf(undefined)
  if (missing >= 0) return `${caches[missing]} is missing`
  const other = times.findIndex((time) => time !== times[0])
  if (other >= 0) return `${caches[other]} does not carry the time of ${caches[0]}`
  if (times[0] === 0) return 'the caches are at the epoch (a seed, or a check that did not end green)'
  const file = recorded() === dependencies ? changedInput(configs, caches, times[0]) : INSTALLED
  return file && `${file} changed after the last green check`
}

/** The checker's own entries of the installed lockfile, each with the
 *  versions it depends on, as one hash. */
function hashChecker() {
  if (!stat(INSTALLED)) return 'none'
  let own = false
  const lines = readFileSync(INSTALLED, 'utf8')
    .split('\n')
    .filter((line) => {
      // An entry starts at two spaces, a section at none.
      if (/^ {0,2}\S/.test(line)) own = CHECKER.test(line)
      return own && line !== ''
    })
  return sha256(lines.join('\n'))
}

/** What a cache written now is made by. */
function identity(configs) {
  const version = (name) => {
    const manifest = `node_modules/${name}/package.json`
    return stat(manifest) ? read(manifest).version : 'none'
  }
  const made = {
    // vue-tsc stamps this path into a cache and reads none from another.
    node_modules: stat('node_modules') ? relative(process.cwd(), realpathSync('node_modules')) : 'none',
    typescript: version('typescript'),
    'vue-tsc': version('vue-tsc'),
    toolchain: hashChecker(),
  }
  const files = readdirSync('.').filter((name) => /^tsconfig.*\.json$/.test(name))
  for (const config of configs) files.push(config, ...readConfig(config).bases)
  for (const file of [...new Set(files)].sort()) made[file] = hashFile(file)
  return made
}

/** Why the caches may not be read at all, or nothing. */
function refusal(made, caches) {
  if (!caches.some((cache) => stat(cache))) return undefined
  let held
  try {
    held = read(IDENTITY)
  } catch {
    return 'the caches do not say what made them'
  }
  const named = ['node_modules', 'typescript', 'vue-tsc']
  return [...new Set([...Object.keys(held), ...Object.keys(made)])]
    .filter((key) => held[key] !== made[key])
    .map((key) => (named.includes(key) ? `${key} was ${held[key]}, here ${made[key]}` : `${key} differs`))
    .join('; ')
}

const setTimes = (caches, time) => {
  for (const cache of caches) {
    if (stat(cache)) utimesSync(cache, time, time)
  }
}

const start = startTime()
const dependencies = hashInstalled()
const configs = (readConfig('tsconfig.json').references ?? []).filter((r) => r?.path).map(({ path }) => posix.normalize(path))
const caches = configs.map((config) => config.replace(/\.json$/, '.tsbuildinfo'))

const forced = args.some(isForce)
const made = identity(configs)
const refused = refusal(made, caches)
if (refused) {
  for (const cache of caches) rmSync(cache, { force: true })
  console.log(`type-check: cache refused: ${refused}; a full check runs`)
}
// With no project read, the caches that stand are unknown: their record stays.
if (configs.length) writeFileSync(IDENTITY, JSON.stringify(made))
const found = forced ? 0 : caches.filter((cache) => stat(cache)).length

/** Which caches this check reads. */
function reuse() {
  if (refused) return 'full check (the cache was refused)'
  if (forced) return 'full check (--force)'
  if (!found) return 'full check (no cache)'
  return found === caches.length ? 'reused the cache' : `reused ${found} of ${caches.length} caches`
}

if (!forced) {
  const why = distrust(configs, caches, dependencies)
  if (why) {
    setTimes(caches, 0)
    console.log(`type-check: comparing contents: ${why}`)
  }
}

const bin = require.resolve('vue-tsc/bin/vue-tsc.js')
const began = performance.now()
const run = spawnSync(process.execPath, ['--import', PEAK, bin, '-b', ...args], {
  stdio: ['inherit', 'inherit', 'inherit', 'pipe'],
})
if (run.error) throw run.error
// Any argument but --force checked something else or nothing.
if (args.every(isForce)) {
  if (run.status === 0) {
    writeFileSync(RECORD, dependencies)
    setTimes(caches, start)
  }
  const seconds = ((performance.now() - began) / 1000).toFixed(1)
  const kbytes = Number(run.output[3]?.toString())
  const peak = kbytes ? `${(kbytes / 1e6).toFixed(2)} GB` : 'not read'
  console.log(
    `type-check: verdict: ${run.status === 0 ? 'green' : 'red'}, ${reuse()}, ${seconds} s, peak ${peak}`,
  )
}
process.exit(run.status ?? 128 + (constants.signals[run.signal] ?? 0))
