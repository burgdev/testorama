// @vitest-environment node
/**
 * The pins of THE INCREMENTAL TYPE CHECK (openspec improve-build-time,
 * R1: P1 to P5). The real wrapper (web/scripts/type-check.mjs) and the
 * real vue-tsc run on a small project in a temporary directory: an app
 * and a test configuration, two sources under src, one under scripts and
 * a spec that imports some of them. The project's node_modules holds
 * links to the real packages, its own installed lockfile, and a vue-tsc
 * that runs the real one behind two hooks: it can log the sources the
 * compiler reads, and edit a file (or end the process) at a named moment
 * of the check.
 *
 * P6 (openspec incremental-landing-type-check): caches another checker or
 * configuration made are refused by name, the others reused.
 */
import { spawnSync } from 'node:child_process'
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  realpathSync,
  renameSync,
  rmSync,
  statSync,
  symlinkSync,
  unlinkSync,
  utimesSync,
  writeFileSync,
} from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { afterEach, describe, expect, it, vi } from 'vitest'

vi.setConfig({ testTimeout: 120_000 })

const web = join(dirname(fileURLToPath(import.meta.url)), '..')
const wrapper = join(web, 'scripts', 'type-check.mjs')
const APP = 'tsconfig.app.tsbuildinfo'
const TEST = 'tsconfig.vitest.tsbuildinfo'
const IDENTITY = 'type-check.identity.tsbuildinfo'
const REFUSED = 'type-check: cache refused:'

const projects: string[] = []
afterEach(() => {
  for (const dir of projects.splice(0)) rmSync(dir, { recursive: true, force: true })
})

/** An edit a hook performs: `content` takes the file's place; with
 *  `oldTime` the file keeps the modification time it had (`cp -p`). */
interface Edit {
  file: string
  content: string
  oldTime?: boolean
}

interface Hooks {
  /** A file the source reads of vue-tsc are appended to. */
  readLog?: string
  /** Performed as vue-tsc starts: between the guard and the check. */
  onStart?: Edit
  /** Performed before the first cache is written: the check has read
   *  every file of that project. */
  onFirstWrite?: Edit
  /** The check dies as it opens the second cache. */
  killOnSecondWrite?: boolean
  /** Performed in the WRAPPER, right after it read this file's times:
   *  between the guard's look and what comes after it. */
  onStat?: Edit
}

const APPLY = `
const applyEdit = (fs, e) => {
  const before = e.oldTime ? fs.statSync(e.file) : undefined
  fs.writeFileSync(e.file, e.content)
  if (before) fs.utimesSync(e.file, before.atime, before.mtime)
}`

/** The project's vue-tsc: the real one behind the hooks. */
function fakeVueTsc(real: string): string {
  return `#!/usr/bin/env node
const fs = require('node:fs')
const hooks = JSON.parse(process.env.TC_HOOKS || '{}')
${APPLY}
if (hooks.onStart) applyEdit(fs, hooks.onStart)
const read = fs.readFileSync
if (hooks.readLog) {
  fs.readFileSync = function (path, ...rest) {
    const p = String(path)
    if (p.startsWith(process.cwd() + '/') && !p.includes('/node_modules/') && p.endsWith('.ts')) {
      fs.appendFileSync(hooks.readLog, p.slice(process.cwd().length + 1) + '\\n')
    }
    return read.call(this, path, ...rest)
  }
}
const open = fs.openSync
let writes = 0
fs.openSync = function (path, flags, ...rest) {
  if (flags === 'w' && String(path).endsWith('.tsbuildinfo')) {
    writes += 1
    if (writes === 1 && hooks.onFirstWrite) applyEdit(fs, hooks.onFirstWrite)
    if (writes === 2 && hooks.killOnSecondWrite) process.kill(process.pid, 'SIGKILL')
  }
  return open.call(this, path, flags, ...rest)
}
require(${JSON.stringify(real)}).run()
`
}

/** The wrapper's own hook (onStat), loaded with --require. */
const STAT_HOOK = `
const fs = require('node:fs')
const hooks = JSON.parse(process.env.TC_HOOKS || '{}')
${APPLY}
if (hooks.onStat && String(process.argv[1]).endsWith('type-check.mjs')) {
  let done = false
  for (const name of ['statSync', 'lstatSync']) {
    const real = fs[name]
    fs[name] = function (path, ...rest) {
      const result = real.call(this, path, ...rest)
      if (!done && require('node:path').resolve(String(path)) === hooks.onStat.file) {
        done = true
        applyEdit(require('node:fs'), hooks.onStat)
        // Past a tick of the file system's clock, so that a start read
        // from here on is later than the edit.
        Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, 30)
      }
      return result
    }
  }
  require('node:module').syncBuiltinESMExports()
}
`

const LIB = 'export function double(n: number): number {\n  return n * 2\n}\n'
const ONLY_APP = "export const label: string = 'label'\n"
const ONLY_APP_BROKEN = 'export const label: string = 1\n'
const HELPER = 'export const step = 1\n'
const SPEC = `import { double } from '../src/lib'
import { step } from '../scripts/helper'
export const out: number = double(step)
`

function write(dir: string, file: string, content: string): void {
  mkdirSync(dirname(join(dir, file)), { recursive: true })
  writeFileSync(join(dir, file), content)
}

function tsconfig(include: string): string {
  return JSON.stringify({
    include: [include],
    compilerOptions: {
      target: 'ES2022',
      module: 'ESNext',
      moduleResolution: 'bundler',
      lib: ['ES2022'],
      types: [],
      strict: true,
      noEmit: true,
      incremental: true,
      skipLibCheck: true,
    },
  })
}

/** A project of the two configurations, or of the app's alone. */
function project(configs: ('app' | 'vitest')[] = ['app', 'vitest']): string {
  const dir = realpathSync(mkdtempSync(join(tmpdir(), 'type-check-')))
  projects.push(dir)
  write(dir, 'package.json', '{ "name": "p", "private": true, "type": "module" }\n')
  write(dir, 'pnpm-lock.yaml', "lockfileVersion: '9.0'\n")
  write(dir, 'node_modules/.pnpm/lock.yaml', "lockfileVersion: '9.0'\n")
  write(dir, 'node_modules/vue-tsc/package.json', '{ "name": "vue-tsc", "version": "0.0.0" }\n')
  const real = realpathSync(join(web, 'node_modules', 'vue-tsc'))
  write(dir, 'node_modules/vue-tsc/bin/vue-tsc.js', fakeVueTsc(join(real, 'index.js')))
  symlinkSync(realpathSync(join(web, 'node_modules', 'typescript')), join(dir, 'node_modules', 'typescript'))
  write(dir, 'stat-hook.cjs', STAT_HOOK)
  write(
    dir,
    'tsconfig.json',
    JSON.stringify({ files: [], references: configs.map((c) => ({ path: `./tsconfig.${c}.json` })) }),
  )
  if (configs.includes('app')) write(dir, 'tsconfig.app.json', tsconfig('src/**/*.ts'))
  if (configs.includes('vitest')) write(dir, 'tsconfig.vitest.json', tsconfig('tests/**/*.ts'))
  write(dir, 'src/lib.ts', LIB)
  write(dir, 'src/only-app.ts', ONLY_APP)
  write(dir, 'scripts/helper.ts', HELPER)
  write(dir, 'tests/lib.spec.ts', SPEC)
  return dir
}

interface Run {
  status: number | null
  out: string
}

function check(dir: string, hooks: Hooks = {}, ...args: string[]): Run {
  const run = spawnSync(process.execPath, [wrapper, ...args], {
    cwd: dir,
    encoding: 'utf8',
    env: {
      ...process.env,
      NODE_OPTIONS: `--require ${join(dir, 'stat-hook.cjs')}`,
      TC_HOOKS: JSON.stringify(hooks),
    },
  })
  return { status: run.status, out: `${run.stdout}${run.stderr}` }
}

function green(dir: string, hooks: Hooks = {}, ...args: string[]): Run {
  const run = check(dir, hooks, ...args)
  expect(run.out).not.toContain('error TS')
  expect(run.status, run.out).toBe(0)
  return run
}

function red(dir: string, naming: string): Run {
  const run = check(dir)
  expect(run.out, 'the check passed, or failed on something else').toContain(naming)
  expect(run.status).not.toBe(0)
  return run
}

const cacheTime = (dir: string, cache: string): number => statSync(join(dir, cache)).mtimeMs

/** `file` with a type error, carrying the old file's times (`cp -p`). */
function swapKeepingTime(dir: string, file: string, content: string): void {
  const before = statSync(join(dir, file))
  writeFileSync(join(dir, file), content)
  utimesSync(join(dir, file), before.atime, before.mtime)
}

/** The sources one more run reads. */
function sourcesRead(dir: string): string[] {
  const log = join(dir, 'reads.log')
  rmSync(log, { force: true })
  const run = green(dir, { readLog: log })
  expect(run.out).not.toContain('comparing contents')
  return existsSync(log) ? readFileSync(log, 'utf8').split('\n').filter(Boolean) : []
}

describe('P1: a change is seen whatever time it carries', () => {
  it('a type error under its old timestamp', () => {
    const dir = project()
    green(dir)
    swapKeepingTime(dir, 'src/only-app.ts', ONLY_APP_BROKEN)
    const run = red(dir, 'src/only-app.ts')
    expect(run.out).toContain('type-check: comparing contents: src/only-app.ts changed')
  })

  it('an edit saved by a rename names the file, not its directory', () => {
    const dir = project()
    green(dir)
    write(dir, 'src/only-app.ts.new', ONLY_APP_BROKEN)
    renameSync(join(dir, 'src/only-app.ts.new'), join(dir, 'src/only-app.ts'))
    expect(red(dir, 'src/only-app.ts').out).toContain('type-check: comparing contents: src/only-app.ts changed')
  })

  it('a plain edit under src that breaks only a spec', () => {
    const dir = project()
    green(dir)
    write(dir, 'src/lib.ts', LIB.replace('double', 'twice'))
    red(dir, 'tests/lib.spec.ts')
  })

  it('a deletion under src that breaks only a spec', () => {
    const dir = project()
    write(dir, 'src/dep/only-spec.ts', 'export const one = 1\n')
    write(dir, 'tests/dep.spec.ts', "import { one } from '../src/dep/only-spec'\nexport const n: number = one\n")
    green(dir)
    unlinkSync(join(dir, 'src/dep/only-spec.ts'))
    red(dir, 'tests/dep.spec.ts')
  })

  it('a plain edit under scripts that breaks only a spec', () => {
    const dir = project()
    green(dir)
    write(dir, 'scripts/helper.ts', "export const step = 'one'\n")
    red(dir, 'tests/lib.spec.ts')
  })

  it('a deletion under scripts that breaks only a spec', () => {
    const dir = project()
    green(dir)
    unlinkSync(join(dir, 'scripts/helper.ts'))
    red(dir, 'tests/lib.spec.ts')
  })

  // No cache has heard of the new file: only the walk of its directory.
  it('a new file under scripts that shadows what a spec imports', () => {
    const dir = project()
    write(dir, 'scripts/kit/index.ts', 'export const size = 1\n')
    write(dir, 'tests/kit.spec.ts', "import { size } from '../scripts/kit'\nexport const s: number = size\n")
    green(dir)
    write(dir, 'scripts/kit.ts', "export const size = 'one'\n")
    red(dir, 'tests/kit.spec.ts')
  })

  it('a file a project reads from outside src, tests and scripts', () => {
    const dir = project()
    write(dir, 'extra/kind.ts', 'export const kind = 1\n')
    write(dir, 'tests/kind.spec.ts', "import { kind } from '../extra/kind'\nexport const k: number = kind\n")
    green(dir)
    swapKeepingTime(dir, 'extra/kind.ts', "export const kind = 'k'\n")
    red(dir, 'tests/kind.spec.ts')
  })
})

describe('P2: a changed dependency makes the next check read contents', () => {
  it.each(['pnpm-lock.yaml', 'node_modules/.pnpm/lock.yaml'])('%s', (file) => {
    const dir = project()
    green(dir)
    writeFileSync(join(dir, file), readFileSync(join(dir, file), 'utf8') + '\n')
    const run = green(dir)
    expect(run.out).toContain(`type-check: comparing contents: ${file} changed`)
  })
})

describe('P2: the installed lockfile is judged by its content', () => {
  it('an install that rewrites it unchanged does not reset the cache', () => {
    const dir = project()
    green(dir)
    const lock = join(dir, 'node_modules/.pnpm/lock.yaml')
    const held = readFileSync(lock, 'utf8')
    unlinkSync(lock)
    writeFileSync(lock, held)
    expect(sourcesRead(dir)).toEqual([])
  })

  it('a change of it during a check is seen by the next', () => {
    const dir = project()
    green(dir)
    write(dir, 'src/lib.ts', LIB + '\n')
    const file = join(dir, 'node_modules/.pnpm/lock.yaml')
    green(dir, { onFirstWrite: { file, content: "lockfileVersion: '9.1'\n" } })
    expect(green(dir).out).toContain('type-check: comparing contents: node_modules/.pnpm/lock.yaml changed')
  })
})

describe('a configuration is read as vue-tsc reads it', () => {
  it('a comment and a trailing comma in a tsconfig', () => {
    const dir = project()
    green(dir)
    for (const file of ['tsconfig.json', 'tsconfig.app.json']) {
      const held = readFileSync(join(dir, file), 'utf8')
      writeFileSync(join(dir, file), `// a note\n${held.replace(/}$/, ',}')}\n`)
    }
    green(dir)
    expect(sourcesRead(dir)).toEqual([])
  })

  it('what it extends: the settings and the directories a base names', () => {
    const dir = project()
    const base = (strict: boolean) =>
      JSON.stringify({ include: ['../src/**/*.ts', '../extra/**/*.ts'], compilerOptions: { strict } })
    const { compilerOptions } = JSON.parse(tsconfig(''))
    delete compilerOptions.strict
    write(dir, 'conf/base.json', base(false))
    write(dir, 'tsconfig.mid.json', '{ "extends": "./conf/base.json" }')
    write(dir, 'tsconfig.app.json', JSON.stringify({ extends: './tsconfig.mid.json', compilerOptions }))
    write(dir, 'extra/one.ts', 'export const one = (x) => x\n')
    green(dir)
    expect(sourcesRead(dir)).toEqual([])
    swapKeepingTime(dir, 'conf/base.json', base(true))
    red(dir, 'extra/one.ts')
    write(dir, 'extra/one.ts', ONLY_APP)
    green(dir)
    write(dir, 'extra/two.ts', ONLY_APP_BROKEN)
    utimesSync(join(dir, 'extra/two.ts'), 1, 1)
    red(dir, 'extra/two.ts')
  })

  it('one that is missing or malformed is named', () => {
    for (const file of ['tsconfig.json', 'tsconfig.app.json']) {
      const dir = project()
      write(dir, file, '{ "files": [], "references": [{ "path":')
      red(dir, `${file}(1,`)
      unlinkSync(join(dir, file))
      red(dir, `${file}'`)
    }
  })
})

describe('P3: after a green check nothing is read again', () => {
  it('the second check after caches at the epoch reads no source', () => {
    const dir = project()
    green(dir)
    // A seeded clone: the caches at the epoch.
    for (const cache of [APP, TEST]) utimesSync(join(dir, cache), 0, 0)
    const log = join(dir, 'first.log')
    green(dir, { readLog: log })
    expect(readFileSync(log, 'utf8')).toContain('src/lib.ts')
    expect(sourcesRead(dir)).toEqual([])
    expect(cacheTime(dir, APP)).toBe(cacheTime(dir, TEST))
  })

  it('--force reads no cache, skips the guard and stamps when green', () => {
    const dir = project()
    green(dir)
    write(dir, 'src/only-app.ts', ONLY_APP + '\n')
    const run = green(dir, {}, '--force')
    expect(run.out).not.toContain('comparing contents')
    expect(cacheTime(dir, APP)).toBe(cacheTime(dir, TEST))
    expect(sourcesRead(dir)).toEqual([])
  })
})

describe('P4: only a green check is stamped, with the time it started', () => {
  it('a red check stamps nothing', () => {
    const dir = project()
    green(dir)
    write(dir, 'src/only-app.ts', ONLY_APP_BROKEN)
    red(dir, 'src/only-app.ts')
    // The next check still distrusts the caches and reads contents.
    expect(red(dir, 'src/only-app.ts').out).toContain('type-check: comparing contents')
  })

  it('a --dry run stamps nothing', () => {
    const dir = project()
    green(dir)
    swapKeepingTime(dir, 'src/only-app.ts', ONLY_APP_BROKEN)
    expect(check(dir, {}, '--dry').status).toBe(0)
    red(dir, 'src/only-app.ts')
  })

  it('an edit made during a check that rewrites the cache is seen by the next', () => {
    const dir = project(['app'])
    green(dir)
    write(dir, 'src/lib.ts', LIB + '\n')
    const file = join(dir, 'src/only-app.ts')
    green(dir, { onFirstWrite: { file, content: ONLY_APP_BROKEN } })
    expect(readFileSync(file, 'utf8')).toBe(ONLY_APP_BROKEN)
    // Fresh from the START: a cache the check rewrote too.
    expect(cacheTime(dir, APP)).toBeLessThan(statSync(file).ctimeMs)
    red(dir, 'src/only-app.ts')
  })

  it('an edit made between the guard and vue-tsc is seen by the next', () => {
    const dir = project()
    green(dir)
    const file = join(dir, 'src/only-app.ts')
    // Under its old time and with nothing else changed: vue-tsc finds
    // the project up to date and passes.
    green(dir, { onStart: { file, content: ONLY_APP_BROKEN, oldTime: true } })
    red(dir, 'src/only-app.ts')
  })

  it('an edit made while the guard looks is seen by the next: the start is read first', () => {
    const dir = project()
    green(dir)
    const file = join(dir, 'src/only-app.ts')
    green(dir, { onStat: { file, content: ONLY_APP_BROKEN, oldTime: true } })
    expect(readFileSync(file, 'utf8')).toBe(ONLY_APP_BROKEN)
    red(dir, 'src/only-app.ts')
  })

  it('an edit made during a first check killed after one cache is seen by the next', () => {
    const dir = project()
    const file = join(dir, 'src/only-app.ts')
    const killed = check(dir, {
      onFirstWrite: { file, content: ONLY_APP_BROKEN },
      killOnSecondWrite: true,
    })
    expect(killed.status).not.toBe(0)
    expect(existsSync(join(dir, APP))).toBe(true)
    expect(existsSync(join(dir, TEST))).toBe(false)
    expect(red(dir, 'src/only-app.ts').out).toContain(`type-check: comparing contents: ${TEST} is missing`)
  })
})

/** A lockfile with one entry of the checker and one of another package. */
const lockfile = (checker: string, other: string): string => `lockfileVersion: '9.0'

packages:

  '@volar/typescript@${checker}':
    resolution: {integrity: sha512-a}

  diff@${other}:
    resolution: {integrity: sha512-b}
`

/** What every run that checks ends with. */
const verdict = (outcome: string, kind: string): RegExp =>
  new RegExp(`type-check: verdict: ${outcome}, ${kind}, \\d+\\.\\d s, peak \\d+\\.\\d\\d GB\n`)

/** The next check refuses the caches for exactly `why`, and reads every
 *  source again although none changed. */
function refused(dir: string, why: string): void {
  const log = join(dir, 'refused.log')
  rmSync(log, { force: true })
  const run = green(dir, { readLog: log })
  expect(run.out).toContain(`${REFUSED} ${why}; a full check runs\n`)
  expect(run.out).toMatch(verdict('green', 'full check \\(the cache was refused\\)'))
  expect(run.out).not.toContain('comparing contents')
  expect(readFileSync(log, 'utf8')).toContain('src/only-app.ts')
  // And the new caches are this checker's.
  expect(green(dir).out).toMatch(verdict('green', 'reused the cache'))
}

/** One value of the record beside the caches, forged. */
function forge(dir: string, key: string, value: string): void {
  const held = JSON.parse(readFileSync(join(dir, IDENTITY), 'utf8'))
  expect(held).toHaveProperty([key])
  writeFileSync(join(dir, IDENTITY), JSON.stringify({ ...held, [key]: value }))
}

describe('P6: a cache is trusted only from the same checker and configuration', () => {
  it('another vue-tsc version is refused by name', () => {
    const dir = project()
    green(dir)
    write(dir, 'node_modules/vue-tsc/package.json', '{ "name": "vue-tsc", "version": "0.0.1" }\n')
    refused(dir, 'vue-tsc was 0.0.0, here 0.0.1')
  })

  it.each([
    ['typescript', '1.0.0'],
    ['node_modules', '../elsewhere/node_modules'],
  ])('a forged %s is refused by name', (key, value) => {
    const dir = project()
    green(dir)
    const here = JSON.parse(readFileSync(join(dir, IDENTITY), 'utf8'))[key]
    forge(dir, key, value)
    refused(dir, `${key} was ${value}, here ${here}`)
  })

  it('another build of the checker under one vue-tsc version', () => {
    const dir = project()
    write(dir, 'node_modules/.pnpm/lock.yaml', lockfile('2.0.0', '9.0.0'))
    green(dir)
    write(dir, 'node_modules/.pnpm/lock.yaml', lockfile('2.0.1', '9.0.0'))
    refused(dir, 'toolchain differs')
  })

  it('a lockfile entry outside the checker is compared, not refused', () => {
    const dir = project()
    write(dir, 'node_modules/.pnpm/lock.yaml', lockfile('2.0.0', '9.0.0'))
    green(dir)
    write(dir, 'node_modules/.pnpm/lock.yaml', lockfile('2.0.0', '9.0.1'))
    const run = green(dir)
    expect(run.out).not.toContain(REFUSED)
    expect(run.out).toContain('type-check: comparing contents: node_modules/.pnpm/lock.yaml changed')
    expect(run.out).toMatch(verdict('green', 'reused the cache'))
  })

  it('another configuration is refused by name', () => {
    const dir = project()
    green(dir)
    writeFileSync(join(dir, 'tsconfig.app.json'), readFileSync(join(dir, 'tsconfig.app.json'), 'utf8') + '\n')
    refused(dir, 'tsconfig.app.json differs')
  })

  it('a configuration that one extends', () => {
    const dir = project()
    write(dir, 'conf/base.json', '{}')
    write(dir, 'tsconfig.app.json', JSON.stringify({ extends: './conf/base.json', ...JSON.parse(tsconfig('src/**/*.ts')) }))
    green(dir)
    write(dir, 'conf/base.json', '{ }')
    refused(dir, 'conf/base.json differs')
  })

  it('caches that do not say what made them', () => {
    const dir = project()
    green(dir)
    unlinkSync(join(dir, IDENTITY))
    refused(dir, 'the caches do not say what made them')
  })

  it('--force replaces a refused cache', () => {
    const dir = project()
    green(dir)
    forge(dir, 'typescript', '1.0.0')
    const run = green(dir, {}, '--force')
    expect(run.out).toContain(REFUSED)
    expect(green(dir).out).not.toContain(REFUSED)
  })

  it('a red first check leaves caches the next one reuses', () => {
    const dir = project()
    write(dir, 'src/only-app.ts', ONLY_APP_BROKEN)
    expect(red(dir, 'src/only-app.ts').out).toMatch(verdict('red', 'full check \\(no cache\\)'))
    const run = red(dir, 'src/only-app.ts')
    expect(run.out).not.toContain(REFUSED)
    expect(run.out).toMatch(verdict('red', 'reused the cache'))
  })
})

/** What a landing's clone takes from the implementer's: the caches, at
 *  the epoch, and the record (scripts/web-types-seed.sh apply). */
function adopt(from: string, to: string): void {
  for (const cache of [APP, TEST]) {
    writeFileSync(join(to, cache), readFileSync(join(from, cache)))
    utimesSync(join(to, cache), 0, 0)
  }
  writeFileSync(join(to, IDENTITY), readFileSync(join(from, IDENTITY)))
}

describe('P7: another clone reuses the caches, and the verdict line says so', () => {
  it('the same sources', () => {
    const lane = project()
    green(lane)
    const landing = project()
    adopt(lane, landing)
    const run = green(landing)
    expect(run.out).not.toContain(REFUSED)
    expect(run.out).toMatch(verdict('green', 'reused the cache'))
  })

  it('a source that differs is checked', () => {
    const lane = project()
    green(lane)
    const landing = project()
    adopt(lane, landing)
    write(landing, 'src/only-app.ts', ONLY_APP_BROKEN)
    expect(red(landing, 'src/only-app.ts').out).toMatch(verdict('red', 'reused the cache'))
  })

  it('a full check says why, and a part of the caches is counted', () => {
    const dir = project()
    expect(green(dir).out).toMatch(verdict('green', 'full check \\(no cache\\)'))
    expect(green(dir, {}, '--force').out).toMatch(verdict('green', 'full check \\(--force\\)'))
    unlinkSync(join(dir, TEST))
    expect(green(dir).out).toMatch(verdict('green', 'reused 1 of 2 caches'))
    expect(check(dir, {}, '--dry').out).not.toContain('type-check: verdict:')
  })
})

describe('P5: the real project is incremental and goes through the wrapper', () => {
  const json = (file: string) => JSON.parse(readFileSync(join(web, file), 'utf8'))

  it.each(['tsconfig.app.json', 'tsconfig.vitest.json'])('%s is incremental', (file) => {
    expect(json(file).compilerOptions.incremental).toBe(true)
  })

  it('check and build go through the wrapper', () => {
    const { scripts } = json('package.json')
    expect(scripts.check).toBe('node scripts/type-check.mjs')
    expect(scripts.build).toBe('node scripts/type-check.mjs && vite build')
  })

  // An older vue-tsc takes the forced check over its memory bar (3.4.2: 3.5 GB).
  it('vue-tsc is held at 3.4.5 or later', () => {
    const range: string = json('package.json').devDependencies['vue-tsc']
    const [major = 0, minor = 0, patch = 0] =
      /^[\^~]?(\d+)\.(\d+)\.(\d+)$/.exec(range)?.slice(1).map(Number) ?? []
    expect(major * 1_000_000 + minor * 1_000 + patch, range).toBeGreaterThanOrEqual(3_004_005)
  })
})
