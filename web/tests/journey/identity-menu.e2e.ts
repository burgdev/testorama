/**
 * fix-user-menu-name-only (the owner, Dec 25: "Improve user drop down (top
 * tight). Show only name."): the identity trigger shows the display name
 * alone, the chip wears the house style in its four states, and the menu
 * runs on TorPopover. `/api/v1/me` is STAGED (the scratch server is
 * auth=none, so no session exists to sign in with); the anonymous chip is
 * the server's own answer. At 390 the cluster lives in the More sheet.
 *
 * THE EVIDENCE PAIR (A18) comes out of these cells: 20 shots per side (five
 * states, two widths, two themes), each taken BEFORE its cell asserts (the
 * base reds), written under IDENTITY_SHOTS when set, each line of the log
 * naming IDENTITY_COMMIT and the shot's sha256.
 */
import AxeBuilder from '@axe-core/playwright'
import { createHash } from 'node:crypto'
import { join } from 'node:path'
import { test, expect, appReady } from './helpers'
import type { Locator, Page } from '@playwright/test'

const NAME = 'Ada Lovelace'
const EMAIL = 'ada@example.test'
const LONG_NAME = 'Maximiliana Konstantinopolska-Wetterstein Junior of Lower Saxony'
const LONG_EMAIL = 'maximiliana.konstantinopolska-wetterstein@subdomain.example.test'

const session = (displayName: string, email: string) => ({
  data: {
    user: { id: 'usr_01JADA0000000000000000000', login: 'ada', display_name: displayName, email, is_admin: true, created_at: 1 },
    global_admin: true,
    groups: [],
    projects: [],
  },
})
const KEY_PRINCIPAL = { data: { kind: 'key', id: 'k1', name: 'ci-laptop', scopes: ['read:*'], projects: ['demo'] } }

const isMe = (url: URL) => url.pathname === '/api/v1/me'
const stageMe = (page: Page, body: unknown) => page.route(isMe, (route) => route.fulfill({ json: body }))

async function shot(page: Page, name: string): Promise<void> {
  const dir = process.env.IDENTITY_SHOTS
  const path = dir ? join(dir, `${name}.png`) : test.info().outputPath(`${name}.png`)
  const png = await page.screenshot({ path, animations: 'disabled' })
  console.log(`shot ${name}.png sha256=${createHash('sha256').update(png).digest('hex')} commit=${process.env.IDENTITY_COMMIT ?? 'unstated'}`)
}

const CELLS = [
  { w: 1440, h: 900, touch: false },
  { w: 390, h: 844, touch: true },
].flatMap((v) => (['light', 'dark'] as const).map((theme) => ({ ...v, theme, name: `${v.w} ${theme}`, tag: `${v.w}-${theme}` })))

type Cell = (typeof CELLS)[number]

const sheet = (page: Page) => page.getByTestId('bottombar-more-sheet')
const toggle = (page: Page) => page.locator('.identity-cluster:visible .theme-toggle')

/** open Preferences, Appearance and stand where the identity cluster is visible */
async function arrive(page: Page, c: Cell): Promise<void> {
  await page.goto('/preferences/appearance')
  await appReady(page)
  await expect(page).toHaveURL((u) => u.pathname === '/preferences/appearance')
  if (c.w === 390) {
    await page.getByTestId('bottombar-more').click()
    await expect(sheet(page)).toBeVisible()
  }
}

/** a computed colour of `el` beside the token it must equal, both resolved
 *  by the browser */
async function chipStyle(chip: Locator, token: string) {
  return chip.evaluate((el, name) => {
    const s = getComputedStyle(el)
    const probe = document.createElement('i')
    probe.style.color = `var(${name})`
    document.body.appendChild(probe)
    const want = getComputedStyle(probe).color
    probe.remove()
    return {
      border: `${s.borderTopWidth} ${s.borderTopStyle} ${s.borderTopColor}`,
      want: `1px solid ${want}`,
      height: el.getBoundingClientRect().height,
    }
  }, token)
}

async function expectHouseChip(chip: Locator, token: string, state: string): Promise<void> {
  await expect(chip, `${state}: the chip`).toBeVisible()
  await expect
    .poll(async () => {
      const s = await chipStyle(chip, token)
      return { border: s.border === s.want ? 'token' : s.border, height: s.height }
    }, { message: `${state}: 1px solid ${token}, 28px tall` })
    .toEqual({ border: 'token', height: 28 })
}

/** the height of the column a tap reaches the element through, walked out
 *  from its centre with elementFromPoint */
async function hitHeight(el: Locator): Promise<{ height: number; x: number; top: number }> {
  return el.evaluate((node) => {
    const r = node.getBoundingClientRect()
    const x = r.left + r.width / 2
    const mid = r.top + r.height / 2
    const hits = (y: number) => {
      const h = document.elementFromPoint(x, y)
      return h !== null && (h === node || node.contains(h))
    }
    let top = mid
    let bottom = mid
    while (hits(top - 0.5)) top -= 0.5
    while (hits(bottom + 0.5)) bottom += 0.5
    return { height: bottom - top, x, top }
  })
}

/** contrast of each element's ink on the menu's surface, for the UI review */
async function contrasts(page: Page, selectors: string[]): Promise<string> {
  return page.evaluate((list) => {
    const canvas = document.createElement('canvas')
    canvas.width = canvas.height = 1
    const ctx = canvas.getContext('2d', { willReadFrequently: true })!
    /** the colours painted one over the next, onto white */
    const paint = (colors: string[]) => {
      for (const color of ['#fff', ...colors]) {
        ctx.fillStyle = color
        ctx.fillRect(0, 0, 1, 1)
      }
      return Array.from(ctx.getImageData(0, 0, 1, 1).data.slice(0, 3))
    }
    const lum = (c: number[]) => {
      const [r, g, b] = c.map((v) => (v / 255 <= 0.04045 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4))
      return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!
    }
    return list
      .map((sel) => {
        const el = Array.from(document.querySelectorAll<HTMLElement>(sel)).find((e) => e.getClientRects().length > 0)
        if (!el) return `${sel}: absent`
        // every ancestor's background, the page's first: a hover fill is
        // translucent and reads against what stands under it
        const stack: string[] = []
        for (let at: HTMLElement | null = el; at; at = at.parentElement) stack.unshift(getComputedStyle(at).backgroundColor)
        const back = paint(stack)
        const ink = paint([`rgb(${back.join(',')})`, getComputedStyle(el).color])
        const [hi, lo] = [lum(ink), lum(back)].sort((a, b) => b - a)
        return `${sel}: ${((hi! + 0.05) / (lo! + 0.05)).toFixed(2)}`
      })
      .join('; ')
  }, selectors)
}

/** the open menu's box inside the viewport at the 8px gutter, the page no
 *  wider, rows at the coarse floor */
async function expectMenuFits(page: Page, c: Cell): Promise<void> {
  const menu = page.getByRole('menu')
  await expect
    .poll(async () => {
      const box = await menu.boundingBox()
      if (!box) return 'no box'
      const wide = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
      const out = [
        box.x >= 7.5 ? '' : `left ${box.x}`,
        box.x + box.width <= c.w - 7.5 ? '' : `right ${box.x + box.width}`,
        box.y >= 7.5 ? '' : `top ${box.y}`,
        box.y + box.height <= c.h - 7.5 ? '' : `bottom ${box.y + box.height}`,
        box.width >= 239.5 ? '' : `narrow ${box.width}`,
        box.width <= Math.min(320, c.w * 0.9) + 0.5 ? '' : `wide ${box.width}`,
        wide <= 0 ? '' : `page +${wide}`,
      ].filter(Boolean)
      return out.join(', ') || 'fits'
    }, { message: `${c.name}: the menu inside the viewport` })
    .toBe('fits')
  if (c.touch) {
    for (const item of await page.getByRole('menuitem').all()) {
      expect((await item.boundingBox())!.height, `${c.name}: a 44px row`).toBeGreaterThanOrEqual(43.9)
    }
  }
}

for (const c of CELLS) {
  test.describe(c.name, () => {
    test.use({ viewport: { width: c.w, height: c.h }, hasTouch: c.touch, isMobile: c.touch, colorScheme: c.theme, reducedMotion: 'reduce' })

    const chipOf = (page: Page) => page.locator('[data-testid="identity-chip"]:visible')

    test('signed in: the name alone, and the menu', async ({ page, clean }) => {
      await stageMe(page, session(NAME, EMAIL))
      await arrive(page, c)
      const chip = chipOf(page)
      await expect(chip).toBeVisible()
      await shot(page, `signed-rest-${c.tag}`)
      await chip.click()
      await expect(page.getByText('Sign out')).toBeVisible()
      await shot(page, `signed-menu-${c.tag}`)
      await page.keyboard.press('Escape')
      await expect(page.getByText('Sign out')).toBeHidden()
      if (c.w === 390 && !(await sheet(page).isVisible())) {
        // the base closes the whole sheet on this Escape: open it again
        await page.getByTestId('bottombar-more').click()
      }

      await expect(chip, 'the whole text is the name').toHaveText(NAME)
      await expect(chip.locator('svg'), 'no icon').toHaveCount(0)
      await expect(chip).toHaveAccessibleName(NAME)
      await expect(chip).toHaveAttribute('title', NAME)
      await expect(chip).toHaveAttribute('aria-haspopup', 'menu')
      await expect(chip).toHaveAttribute('aria-expanded', 'false')
      await expectHouseChip(chip, '--color-border-default', 'signed in')

      if (c.touch) {
        const hit = await hitHeight(chip)
        expect(hit.height, `${c.name}: the trigger's hit column`).toBeGreaterThanOrEqual(43)
        await page.touchscreen.tap(hit.x, hit.top + 1)
      } else {
        await chip.click()
      }
      const menu = page.getByRole('menu', { name: `Signed in as ${NAME}, ${EMAIL}` })
      await expect(menu).toBeVisible()
      await expect(chip).toHaveAttribute('aria-expanded', 'true')
      await expect(menu).toContainText(NAME)
      await expect(menu).toContainText(EMAIL)
      await expect(menu).toContainText('Admin · all projects')
      await expect(menu.getByRole('menuitem')).toHaveText(['Preferences', 'Settings', 'Sign out'])
      await expect(menu.getByRole('separator')).toHaveCount(1)
      await expect(menu.getByRole('menuitem', { name: 'Preferences' })).toBeFocused()
      await expectMenuFits(page, c)
      const axe = await new AxeBuilder({ page }).include('[role="menu"]').analyze()
      const bad = axe.violations.filter((v) => v.impact === 'serious' || v.impact === 'critical')
      console.log(`axe ${c.name}: ${axe.violations.length} violations, ${bad.length} serious or critical ${JSON.stringify(bad.map((v) => v.id))}`)
      expect(bad).toEqual([])
      console.log(`contrast ${c.name}: ${await contrasts(page, ['[data-testid="identity-chip"] .chip-name', '.idmenu-name', '.idmenu-email', '.idmenu-roles'])}`)
      clean(`${c.name}: signed in`)
    })

    test('a long name: one line at rest, whole in the menu', async ({ page, clean }) => {
      await stageMe(page, session(LONG_NAME, LONG_EMAIL))
      await arrive(page, c)
      const chip = chipOf(page)
      await expect(chip).toBeVisible()
      await shot(page, `long-rest-${c.tag}`)

      const read = await chip.evaluate((el) => {
        const name = el.querySelector<HTMLElement>('.chip-name')
        const s = name ? getComputedStyle(name) : null
        const row = el.closest('.identity-cluster')!.parentElement!.getBoundingClientRect()
        const theme = el.closest('.identity-cluster')!.querySelector('.theme-toggle')!.getBoundingClientRect()
        const r = el.getBoundingClientRect()
        return {
          cut: !!name && name.scrollWidth > name.clientWidth,
          ellipsis: s?.textOverflow,
          nowrap: s?.whiteSpace,
          nameWidth: name?.getBoundingClientRect().width ?? 0,
          height: r.height,
          left: r.left,
          right: r.right,
          rowRight: row.right,
          themeLeft: theme.left,
          themeRight: theme.right,
          themeWidth: theme.width,
          over: document.documentElement.scrollWidth - document.documentElement.clientWidth,
        }
      })
      console.log(`long ${c.name}: ${JSON.stringify(read)}`)
      expect(read.cut, 'the name is cut').toBe(true)
      expect(read.ellipsis).toBe('ellipsis')
      expect(read.nowrap).toBe('nowrap')
      expect(read.height, 'one line').toBe(28)
      expect(read.over, 'the page no wider than its viewport').toBeLessThanOrEqual(0)
      if (c.w === 1440) expect(read.nameWidth).toBeLessThanOrEqual(160.5)
      expect(read.right, 'the trigger stops before the theme toggle').toBeLessThanOrEqual(read.themeLeft)
      expect(read.themeRight, 'the toggle stays in its row').toBeLessThanOrEqual(read.rowRight + 0.5)
      expect(read.themeWidth, 'the toggle keeps its width').toBe(30)
      await expect(chip).toHaveAttribute('title', LONG_NAME)

      await chip.click()
      const menu = page.getByRole('menu', { name: `Signed in as ${LONG_NAME}, ${LONG_EMAIL}` })
      await expect(menu).toBeVisible()
      await expectMenuFits(page, c)
      const whole = await menu.evaluate((el) => {
        const panel = el.getBoundingClientRect()
        return Array.from(el.querySelectorAll<HTMLElement>('.idmenu-name, .idmenu-email')).map((line) => {
          const r = line.getBoundingClientRect()
          return line.scrollWidth <= line.clientWidth && r.left >= panel.left && r.right <= panel.right
        })
      })
      expect(whole, 'the name and the email readable whole').toEqual([true, true])
      clean(`${c.name}: long name`)
    })

    test('the anonymous chip', async ({ page, clean }) => {
      await arrive(page, c)
      const chip = page.locator('[data-testid="user-chip"]:visible')
      await expect(chip).toBeVisible()
      await shot(page, `anon-${c.tag}`)
      await expectHouseChip(chip, '--color-border-default', 'anonymous')
      clean(`${c.name}: anonymous`)
    })

    test('the API key chip', async ({ page, clean }) => {
      await stageMe(page, KEY_PRINCIPAL)
      await arrive(page, c)
      const chip = page.locator('[data-testid="user-chip"].keyed:visible')
      await expect(chip).toBeVisible()
      await shot(page, `key-${c.tag}`)
      await expectHouseChip(chip, '--color-accent-border', 'API key')
      clean(`${c.name}: API key`)
    })

    test('the Sign in door, while the first /me is held', async ({ page }) => {
      let release = () => {}
      const held = new Promise<void>((resolve) => (release = resolve))
      await page.route(isMe, async (route) => {
        await held
        await route.fulfill({ json: session(NAME, EMAIL) })
      })
      await arrive(page, c)
      await expectHouseChip(page.locator('[data-testid="signin-chip"]:visible'), '--color-accent-border', 'signed out')
      release()
      await expect(chipOf(page)).toBeVisible()
    })

    test('the keyboard: arrows, Home, End, Tab and Escape', async ({ page, clean }) => {
      await stageMe(page, session(NAME, EMAIL))
      await arrive(page, c)
      const chip = chipOf(page)
      const menu = page.getByRole('menu')
      const item = (name: string) => page.getByRole('menuitem', { name })

      await chip.focus()
      await page.keyboard.press('Enter')
      await expect(item('Preferences'), 'opening focuses the first item').toBeFocused()
      await page.keyboard.press('ArrowDown')
      await expect(item('Settings')).toBeFocused()
      await page.keyboard.press('End')
      await expect(item('Sign out')).toBeFocused()
      await page.keyboard.press('ArrowUp')
      await expect(item('Settings')).toBeFocused()
      await page.keyboard.press('Home')
      await expect(item('Preferences')).toBeFocused()
      await page.keyboard.press('Tab')
      await expect(menu, 'Tab from the first item closes the menu').toHaveCount(0)
      await expect(toggle(page), 'and lands on the theme toggle').toBeFocused()

      await chip.focus()
      await page.keyboard.press('ArrowDown')
      await expect(item('Preferences'), 'Down on the trigger opens at the first item').toBeFocused()
      await page.keyboard.press('Escape')
      await expect(menu).toHaveCount(0)
      await expect(chip, 'Escape returns to the trigger').toBeFocused()

      await page.keyboard.press('ArrowUp')
      await expect(item('Sign out'), 'Up on the trigger opens at the last item').toBeFocused()
      await page.keyboard.press('Home')
      await expect(item('Preferences')).toBeFocused()
      await page.keyboard.press('Escape')
      await expect(menu).toHaveCount(0)
      await expect(chip).toBeFocused()
      if (c.w === 390) {
        await expect(sheet(page), 'one Escape closes the menu alone').toBeVisible()
        await page.keyboard.press('Escape')
        await expect(sheet(page), 'the second closes the sheet').toBeHidden()
      }
      clean(`${c.name}: keyboard`)
    })
  })
}
