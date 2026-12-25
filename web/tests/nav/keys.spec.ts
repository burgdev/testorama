/**
 * ui/keys.ts law tests (add-design-system S-N, DESIGN.md §8.3): the
 * registry's field suppression, the layer-scope routing (the top
 * modal layer wins), the sequence grammar (g + letter), conflict
 * detection, the generated help, and the dispatch contract (a
 * consumed event is never re-fired; a consuming binding marks
 * preventDefault — the legacy-bubbling-handler contract).
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  GO_KEYS,
  __clearRegisteredKeys,
  installGlobalKeys,
  installKeyRegistry,
  isEditableTarget,
  keyHelp,
  registerKey,
  registeredKeys,
  type GlobalKeyActions,
} from '@/components/ui/keys'
import { openLayers, popLayer, pushLayer } from '@/components/ui/layers'

function key(k: string, opts: KeyboardEventInit = {}): KeyboardEvent {
  return new KeyboardEvent('keydown', { key: k, bubbles: true, cancelable: true, ...opts })
}

/** dispatch on window (the registry's bubble-phase listener) */
function fire(k: string, opts: KeyboardEventInit = {}, target: EventTarget = window): boolean {
  const ev = key(k, opts)
  target.dispatchEvent(ev)
  return ev.defaultPrevented
}

beforeEach(() => {
  installKeyRegistry()
  __clearRegisteredKeys() // every test starts from an empty registry
})

describe('field suppression (§8.3)', () => {
  it('single keys never fire while focus is in a text entry — typing f types f', () => {
    const run = vi.fn()
    registerKey({ id: 'test:f', key: 'f', scope: 'global', label: 'F', run })
    const input = document.createElement('input')
    document.body.append(input)
    expect(isEditableTarget(input)).toBe(true)
    const consumed = fire('f', {}, input)
    expect(run).not.toHaveBeenCalled()
    expect(consumed).toBe(false)
    input.remove()
  })

  it('the same key fires when focus is outside a field, and consumes', () => {
    const run = vi.fn()
    registerKey({ id: 'test:f2', key: 'f', scope: 'global', label: 'F', run })
    const consumed = fire('f')
    expect(run).toHaveBeenCalledTimes(1)
    expect(consumed).toBe(true) // preventDefault is the contract
  })

  it('the filter law: an input WITH a value consumes the first Escape itself', () => {
    const run = vi.fn()
    registerKey({ id: 'test:esc', key: 'Escape', scope: 'global', label: 'E', run })
    const input = document.createElement('input')
    input.value = 'typed'
    document.body.append(input)
    fire('Escape', {}, input)
    expect(run).not.toHaveBeenCalled()
    input.value = ''
    fire('Escape', {}, input)
    expect(run).toHaveBeenCalledTimes(1)
    input.remove()
  })

  it('modifier combos are never field-suppressed', () => {
    const run = vi.fn()
    registerKey({ id: 'test:modk', key: 'k', mod: true, scope: 'global', label: 'K', run })
    const input = document.createElement('input')
    document.body.append(input)
    fire('k', { ctrlKey: true }, input)
    expect(run).toHaveBeenCalledTimes(1)
    input.remove()
  })
})

describe('the dispatch contract (§7.3)', () => {
  it('a binding never fires on an already-consumed event (the stack won)', () => {
    const run = vi.fn()
    registerKey({ id: 'test:consumed', key: 'x', scope: 'global', label: 'X', run })
    const ev = key('x')
    ev.preventDefault() // the capture-phase stack consumed it first
    window.dispatchEvent(ev)
    expect(run).not.toHaveBeenCalled()
  })

  it('scope order: the TOP MODAL LAYER wins over surface and global', () => {
    const layerRun = vi.fn()
    const globalRun = vi.fn()
    const l = pushLayer({ close: () => {}, modal: true })
    registerKey({ id: 'test:in-layer', key: 'y', scope: 'layer', layer: l, label: 'L', run: layerRun })
    registerKey({ id: 'test:global-y', key: 'y', scope: 'global', label: 'G', run: globalRun })
    fire('y')
    expect(layerRun).toHaveBeenCalledTimes(1)
    expect(globalRun).not.toHaveBeenCalled()
    // a DIFFERENT modal layer on top: the stale layer binding goes inert
    const l2 = pushLayer({ close: () => {}, modal: true })
    fire('y')
    expect(layerRun).toHaveBeenCalledTimes(1) // still once
    popLayer(l2)
    popLayer(l)
  })

  it('a when()-gated binding is inert and hidden from the help', () => {
    const run = vi.fn()
    const off = registerKey({
      id: 'test:gated',
      key: 'z',
      scope: 'global',
      label: 'Z',
      when: () => false,
      run,
    })
    fire('z')
    expect(run).not.toHaveBeenCalled()
    expect(keyHelp().some((g) => g.entries.some((e) => e.keys === 'z'))).toBe(false)
    off()
  })

  it('the reserved palette binding stays registered and never runs', () => {
    const off = installGlobalKeys(fakeActions())
    const palette = registeredKeys().find((b) => b.id === 'tor:palette')
    expect(palette).toMatchObject({ key: 'k', mod: true, reserved: true })
    const run = vi.spyOn(palette!, 'run')
    expect(fire('k', { ctrlKey: true })).toBe(false) // nobody consumed it
    expect(run).not.toHaveBeenCalled()
    off()
  })
})

describe('THE INTERIM ROUTE GATE (§7.6/§8.3, the fix round)', () => {
  it('yieldSurface gates the global f/?//g bindings off a legacy-keymap surface', () => {
    const acts = { ...fakeActions(), zen: vi.fn(), help: vi.fn(), goTo: vi.fn() }
    const off = installGlobalKeys({ ...acts, yieldSurface: () => true })
    // f, ? and / are the surface's own letters there — never zen/help
    fire('f')
    fire('?')
    fire('/')
    expect(acts.zen).not.toHaveBeenCalled()
    expect(acts.help).not.toHaveBeenCalled()
    // the g sequences never arm or complete
    fire('g')
    fire('r')
    expect(acts.goTo).not.toHaveBeenCalled()
    // and the gated bindings are hidden from the generated help (a
    // dead binding must not be listed)
    const keysList = keyHelp().flatMap((g) => g.entries.map((e) => e.keys))
    expect(keysList).not.toContain('f')
    expect(keysList).not.toContain('g r')
    off()
  })

  it('the gate lifted: the same bindings fire off the legacy routes', () => {
    const acts = { ...fakeActions(), zen: vi.fn(), goTo: vi.fn() }
    const off = installGlobalKeys({ ...acts, yieldSurface: () => false })
    fire('f')
    expect(acts.zen).toHaveBeenCalledTimes(1)
    fire('g')
    fire('r')
    expect(acts.goTo).toHaveBeenCalledWith('testruns')
    off()
  })

  it('the zen Esc EXIT is NOT gated (one Esc, one action — the legacy keymap bails on defaultPrevented)', () => {
    const acts = { ...fakeActions(), zen: vi.fn(), zenEsc: () => true }
    const off = installGlobalKeys({ ...acts, yieldSurface: () => true })
    fire('Escape')
    expect(acts.zen).toHaveBeenCalledTimes(1)
    off()
  })
})

describe('GLOBAL KEYS YIELD UNDER A MODAL LAYER (the fix round)', () => {
  it('f and the g sequences never fire through an open dialog; the layer binding does', () => {
    const acts = { ...fakeActions(), zen: vi.fn(), goTo: vi.fn() }
    const off = installGlobalKeys(acts)
    const l = pushLayer({ close: () => {}, modal: true })
    const inLayer = vi.fn()
    registerKey({ id: 'test:layer-x', key: 'x', scope: 'layer', layer: l, label: 'X', run: inLayer })
    fire('f')
    fire('g')
    fire('r')
    expect(acts.zen).not.toHaveBeenCalled()
    expect(acts.goTo).not.toHaveBeenCalled()
    fire('x')
    expect(inLayer).toHaveBeenCalledTimes(1) // the layer's own keys stay
    popLayer(l)
    fire('f') // the dialog is gone: the global works again
    expect(acts.zen).toHaveBeenCalledTimes(1)
    off()
  })
})

describe('the go sequences (§8.3)', () => {
  it('g then a letter dispatches; a miss cancels and never double-fires', () => {
    const went: string[] = []
    const off = installGlobalKeys({
      ...fakeActions(),
      goTo: (p) => went.push(p),
    })
    fire('g')
    fire('r')
    expect(went).toEqual(['testruns'])
    // a miss: g then q does nothing (and q is not a single binding)
    fire('g')
    fire('q')
    expect(went).toEqual(['testruns'])
    off()
  })

  it('the prefix window expires (an 800ms miss is a no-op)', async () => {
    vi.useFakeTimers()
    const went: string[] = []
    const off = installGlobalKeys({ ...fakeActions(), goTo: (p) => went.push(p) })
    fire('g')
    vi.advanceTimersByTime(900)
    fire('r') // too late — the prefix expired; r alone is nothing
    expect(went).toEqual([])
    off()
    vi.useRealTimers()
  })

  it('GO_KEYS covers the five places', () => {
    expect(Object.keys(GO_KEYS).sort()).toEqual(['boards', 'defects', 'milestones', 'testcases', 'testruns'])
  })
})

describe('conflict detection + the help (dev)', () => {
  it('two same-key same-scope bindings warn in dev', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const off1 = registerKey({ id: 'test:c1', key: '9', scope: 'global', label: 'A', run: () => {} })
    const off2 = registerKey({ id: 'test:c2', key: '9', scope: 'global', label: 'B', run: () => {} })
    expect(warn).toHaveBeenCalled()
    off1()
    off2()
    warn.mockRestore()
  })

  it('the help is generated from the live registry, grouped', () => {
    const off = installGlobalKeys(fakeActions())
    const groups = keyHelp().map((g) => g.group)
    expect(groups).toContain('Everywhere')
    const everywhere = keyHelp().find((g) => g.group === 'Everywhere')!
    const keysList = everywhere.entries.map((e) => e.keys)
    expect(keysList).toContain('f')
    expect(keysList).toContain('?')
    expect(keysList).toContain('/')
    expect(keysList).toContain('g r')
    // the sheet lists only keys that do something: the reserved palette
    // binding is registered and left out, in every group
    const all = keyHelp().flatMap((g) => g.entries)
    expect(all.map((e) => e.keys)).not.toContain('Ctrl+k')
    expect(all.filter((e) => /reserved|palette/i.test(e.label))).toEqual([])
    off()
  })
})

describe('composition entry gate (fix-inline-cancels-composition-guard, P12)', () => {
  it('P12(a): surface and global Escape bindings stand down on isComposing even inside an empty <input>; non-composing empty fires and non-empty is held by escHeldByTextValue', () => {
    const surfaceRun = vi.fn()
    const globalRun = vi.fn()
    registerKey({ id: 'test:surface-esc', key: 'Escape', scope: 'surface', label: 'Close surface', run: surfaceRun })
    registerKey({ id: 'test:global-esc', key: 'Escape', scope: 'global', label: 'Close global', run: globalRun })
    const input = document.createElement('input')
    input.value = ''
    document.body.append(input)
    try {
      // IME Escape on an empty input: escHeldByTextValue returns false on '',
      // so the entry gate's ev.isComposing check is the only barrier
      const imeConsumed = fire('Escape', { isComposing: true }, input)
      expect(imeConsumed, 'isComposing Escape on empty input is not prevented by the registry').toBe(false)
      expect(surfaceRun, 'surface Escape stands down during composition').not.toHaveBeenCalled()
      expect(globalRun, 'global Escape stands down during composition').not.toHaveBeenCalled()

      // guard: non-empty input still holds a real Escape per the filter law
      input.value = 'typed'
      const nonEmptyConsumed = fire('Escape', {}, input)
      expect(nonEmptyConsumed).toBe(false)
      expect(surfaceRun).not.toHaveBeenCalled()

      // guard: non-composing Escape on empty input fires the surface binding
      input.value = ''
      const realConsumed = fire('Escape', {}, input)
      expect(realConsumed).toBe(true)
      expect(surfaceRun).toHaveBeenCalledTimes(1)
      expect(globalRun).not.toHaveBeenCalled()
    } finally {
      input.remove()
    }
  })

  it('P12(b): open pushLayer coexistence — real Escape closes the layer via capture-phase layers.ts without firing the binding, while isComposing leaves both untouched', () => {
    const bindingRun = vi.fn()
    const layerClose = vi.fn(() => {
      popLayer(layer)
    })
    const layer = pushLayer({ id: 'p12-layer', modal: true, close: layerClose })
    const input = document.createElement('input')
    input.value = ''
    layer.root.append(input)
    registerKey({ id: 'test:layer-esc-guard', key: 'Escape', scope: 'surface', label: 'Surface Esc', run: bindingRun })
    try {
      // dispatch on a DOM element inside the layer so capture (layers.ts) runs before bubble (ui/keys.ts)
      const imeEv = key('Escape', { isComposing: true })
      input.dispatchEvent(imeEv)
      expect(imeEv.defaultPrevented, 'IME Escape stays unprevented for the input method').toBe(false)
      expect(layerClose, 'layers.ts stands down on isComposing').not.toHaveBeenCalled()
      expect(openLayers().some((l) => l.id === 'p12-layer'), 'layer stays open on isComposing').toBe(true)
      expect(bindingRun, 'bubble-phase key registry stands down on isComposing').not.toHaveBeenCalled()

      // guard (non-blinding invariant): real cancelable Escape closes the layer via capture-phase layers.ts
      // and marks defaultPrevented before bubble-phase ui/keys.ts runs
      const realEv = key('Escape')
      input.dispatchEvent(realEv)
      expect(realEv.defaultPrevented, 'layers.ts marks defaultPrevented when closing the layer').toBe(true)
      expect(layerClose, 'layers.ts closes the open layer on real Escape').toHaveBeenCalledTimes(1)
      expect(openLayers().some((l) => l.id === 'p12-layer'), 'layer is popped').toBe(false)
      expect(bindingRun, 'key registry does not double-fire after layers.ts consumed the key').not.toHaveBeenCalled()
    } finally {
      if (!layer.closed) popLayer(layer)
    }
  })

  it('P12(c): a mod: true binding (Ctrl+S / Ctrl+Z class) stands down under isComposing and still runs non-composing inside an <input>', () => {
    const saveRun = vi.fn()
    registerKey({ id: 'test:mod-save', key: 's', mod: true, scope: 'surface', label: 'Save', run: saveRun })
    const input = document.createElement('input')
    input.value = 'draft'
    document.body.append(input)
    try {
      const imeConsumed = fire('s', { ctrlKey: true, isComposing: true }, input)
      expect(imeConsumed, 'mod: true binding does not prevent default during composition').toBe(false)
      expect(saveRun, 'mod: true binding stands down during composition').not.toHaveBeenCalled()

      // guard: non-composing Ctrl+S still fires inside an input
      const realConsumed = fire('s', { ctrlKey: true }, input)
      expect(realConsumed).toBe(true)
      expect(saveRun).toHaveBeenCalledTimes(1)
    } finally {
      input.remove()
    }
  })
})

/** minimal GlobalKeyActions stand-in */
function fakeActions(): GlobalKeyActions {
  return {
    help: () => {},
    filter: () => {},
    zen: () => {},
    zenEsc: () => openLayers().length === 0,
    goTo: () => {},
  }
}
