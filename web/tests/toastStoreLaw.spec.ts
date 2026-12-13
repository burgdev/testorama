/**
 * The mounted-view toast store law (openspec fix-test-mechanics-batch-5, Item 1;
 * test-harness "A vitest spec waits on a fact the component publishes" &
 * test-strategy "A cell restores what it stubs").
 *
 * Every mounted-view spec under `web/tests/` MUST read, assert absence on, and
 * invoke `useToastStore` through the mount's own Pinia (`toastsOf(w)` /
 * `useToastStore(piniaOf(w))`), NEVER via zero-argument `useToastStore()`.
 * An orphaned real-clock auto-dismissal timer from an earlier cell calls
 * Pinia's `wrappedAction` -> `setActivePinia(deadPinia)`, silently redirecting
 * bare `useToastStore()` to a dead cell's store under load.
 *
 * Static AST reach (`ts.createSourceFile`, per-file):
 *  - Catches direct `useToastStore()` calls;
 *  - Catches static named-import aliases (`import { useToastStore as foo }`);
 *  - Catches dynamic import destructured aliases
 *    (`const { useToastStore: foo } = await import('@/stores/toast')`);
 *  - Catches namespace/member calls (`toastMod.useToastStore()`,
 *    `(await import('@/stores/toast')).useToastStore()`,
 *    `toastMod['useToastStore']()`).
 *  - Boundary (stated honestly): cross-file renamed barrel re-exports (e.g.
 *    `export { useToastStore as getToast }` in another file) sit beyond a
 *    per-file AST; zero barrel re-exports of `useToastStore` exist in the repo.
 *
 * The ratchet list is EMPTY and stays empty. Only `tests/helpers/stableFact.spec.ts`
 * is allowlisted (the hijack pin itself, asserted present so the allowlist
 * cannot silently rot).
 */
import { describe, expect, it } from 'vitest'
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join, relative, sep } from 'node:path'
import ts from 'typescript'

const WEB_ROOT = join(import.meta.dirname, '..')
const TESTS_DIR = join(WEB_ROOT, 'tests')

/** The sole allowlisted mounted-view spec: pins the bare-vs-mount Pinia hijack directly. */
const ALLOWLIST = new Set<string>(['tests/helpers/stableFact.spec.ts'])

interface BareCall {
  file: string
  line: number
  text: string
}

function walkSpecFiles(dir: string): string[] {
  const out: string[] = []
  for (const entry of readdirSync(dir)) {
    if (entry === 'node_modules' || entry === '.artifacts' || entry.startsWith('.')) continue
    const full = join(dir, entry)
    const st = statSync(full)
    if (st.isDirectory()) {
      out.push(...walkSpecFiles(full))
    } else if (/\.(spec|test)\.ts$/.test(entry)) {
      out.push(full)
    }
  }
  return out.sort()
}

function isToastStoreSpecifier(spec: string): boolean {
  return (
    spec === '@/stores/toast' ||
    spec.endsWith('/stores/toast') ||
    spec.endsWith('/stores/toast.ts')
  )
}

function isMountHostSpecifier(spec: string): boolean {
  return (
    spec === '@vue/test-utils' ||
    spec.endsWith('/helpers/trackedMount') ||
    spec.endsWith('/helpers/trackedMount.ts')
  )
}

function extractDynamicImportSpecifier(expr: ts.Expression): string | null {
  let inner: ts.Expression = expr
  while (ts.isAwaitExpression(inner) || ts.isParenthesizedExpression(inner)) {
    inner = inner.expression
  }
  if (
    ts.isCallExpression(inner) &&
    inner.expression.kind === ts.SyntaxKind.ImportKeyword &&
    inner.arguments.length >= 1 &&
    ts.isStringLiteralLike(inner.arguments[0]!)
  ) {
    return inner.arguments[0]!.text
  }
  return null
}

/**
 * Inspects one TypeScript source text: reports whether it is a mounted-view
 * spec and lists every zero-argument `useToastStore()` call (direct, aliased,
 * or namespace/member).
 */
export function scanToastStoreSource(
  relPath: string,
  sourceText: string,
): { isMountedView: boolean; violations: BareCall[] } {
  const sf = ts.createSourceFile(relPath, sourceText, ts.ScriptTarget.Latest, true, ts.ScriptKind.TS)
  let isMountedView = false
  const bareCalleeNames = new Set<string>(['useToastStore'])
  const violations: BareCall[] = []

  // Pass 1: discover mount imports and toast aliases.
  const collectBindings = (node: ts.Node) => {
    if (ts.isImportDeclaration(node) && ts.isStringLiteralLike(node.moduleSpecifier)) {
      const spec = node.moduleSpecifier.text
      const clause = node.importClause
      if (isMountHostSpecifier(spec) && clause?.namedBindings) {
        if (ts.isNamedImports(clause.namedBindings)) {
          for (const el of clause.namedBindings.elements) {
            const orig = (el.propertyName ?? el.name).text
            if (orig === 'mount' || orig === 'shallowMount' || orig === 'createTrackedMount') {
              isMountedView = true
            }
          }
        } else if (ts.isNamespaceImport(clause.namedBindings)) {
          isMountedView = true
        }
      }
      if (isToastStoreSpecifier(spec) && clause?.namedBindings && ts.isNamedImports(clause.namedBindings)) {
        for (const el of clause.namedBindings.elements) {
          const orig = (el.propertyName ?? el.name).text
          if (orig === 'useToastStore') {
            bareCalleeNames.add(el.name.text)
          }
        }
      }
    }

    if (ts.isVariableDeclaration(node) && node.initializer) {
      const dynSpec = extractDynamicImportSpecifier(node.initializer)
      if (dynSpec) {
        if (isMountHostSpecifier(dynSpec)) {
          isMountedView = true
        }
        if (isToastStoreSpecifier(dynSpec) && ts.isObjectBindingPattern(node.name)) {
          for (const el of node.name.elements) {
            const prop = el.propertyName
              ? ts.isIdentifier(el.propertyName) || ts.isStringLiteralLike(el.propertyName)
                ? el.propertyName.text
                : ''
              : ts.isIdentifier(el.name)
                ? el.name.text
                : ''
            if (prop === 'useToastStore' && ts.isIdentifier(el.name)) {
              bareCalleeNames.add(el.name.text)
            }
          }
        }
      }
    }
    ts.forEachChild(node, collectBindings)
  }
  collectBindings(sf)

  // Pass 2: inspect every CallExpression for 0-arg toast store invocation.
  const inspectCalls = (node: ts.Node) => {
    if (ts.isCallExpression(node) && node.arguments.length === 0) {
      const expr = node.expression
      let hit = false
      if (ts.isIdentifier(expr) && bareCalleeNames.has(expr.text)) {
        hit = true
      } else if (ts.isPropertyAccessExpression(expr) && expr.name.text === 'useToastStore') {
        hit = true
      } else if (
        ts.isElementAccessExpression(expr) &&
        ts.isStringLiteralLike(expr.argumentExpression) &&
        expr.argumentExpression.text === 'useToastStore'
      ) {
        hit = true
      }
      if (hit) {
        const { line } = sf.getLineAndCharacterOfPosition(node.getStart(sf))
        violations.push({
          file: relPath,
          line: line + 1,
          text: node.getText(sf).trim(),
        })
      }
    }
    ts.forEachChild(node, inspectCalls)
  }
  if (isMountedView) inspectCalls(sf)

  return { isMountedView, violations }
}

describe('mounted-view toast store law (zero bare useToastStore() calls)', () => {
  it('scanner catches direct, aliased, dynamic, and namespace/member 0-arg calls while passing mount-scoped calls and vi.mock factories', () => {
    const sample = `
      import { mount } from '@vue/test-utils'
      import { useToastStore, useToastStore as getToast } from '@/stores/toast'
      import * as toastNs from '@/stores/toast'
      async function f(pinia: unknown) {
        useToastStore()
        getToast()
        toastNs.useToastStore()
        toastNs['useToastStore']()
        const { useToastStore: dynToast } = await import('@/stores/toast')
        dynToast()
        const dynNs = await import('@/stores/toast')
        dynNs.useToastStore()
        ;(await import('@/stores/toast')).useToastStore()
        // Legal forms:
        useToastStore(pinia)
        getToast(pinia)
        toastNs.useToastStore(pinia)
        const mock = { useToastStore: () => ({ toasts: [] }) }
        void mount
        void mock
      }
      void f
    `
    const res = scanToastStoreSource('tests/synthetic.spec.ts', sample)
    expect(res.isMountedView).toBe(true)
    expect(res.violations.map((v) => v.text)).toEqual([
      'useToastStore()',
      'getToast()',
      'toastNs.useToastStore()',
      "toastNs['useToastStore']()",
      'dynToast()',
      'dynNs.useToastStore()',
      "(await import('@/stores/toast')).useToastStore()",
    ])
  })

  it('zero mounted-view specs under web/tests/ call bare useToastStore() (empty ratchet list)', () => {
    const files = walkSpecFiles(TESTS_DIR)
    // Anti-vacuous floor: ensures the walk cannot silently scan nothing.
    expect(files.length, 'must scan at least 200 spec files under web/tests/').toBeGreaterThanOrEqual(200)

    let mountedCount = 0
    const seenAllowlisted = new Set<string>()
    const allViolations: BareCall[] = []

    for (const full of files) {
      const rel = relative(WEB_ROOT, full).split(sep).join('/')
      const src = readFileSync(full, 'utf8')
      const { isMountedView, violations } = scanToastStoreSource(rel, src)
      if (!isMountedView) continue
      mountedCount++
      if (ALLOWLIST.has(rel)) {
        seenAllowlisted.add(rel)
        continue
      }
      allViolations.push(...violations)
    }

    expect(mountedCount, 'must find at least 50 mounted-view specs').toBeGreaterThanOrEqual(50)
    expect([...seenAllowlisted].sort(), 'every allowlisted spec must remain present').toEqual([...ALLOWLIST].sort())

    const formatted = allViolations.map((v) => `${v.file}:${v.line}: ${v.text}`)
    expect(
      formatted,
      `Found ${formatted.length} bare useToastStore() call(s) in mounted-view spec(s); use toastsOf(wrapper) or useToastStore(piniaOf(wrapper)) instead`,
    ).toEqual([])
  })
})
