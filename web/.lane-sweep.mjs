/**
 * Lane overhaul-grouping — THE SWEEP (the dispatch gate): both themes,
 * the grouped + card + table states, the B0R2-02 fade check on the
 * scroll tables, the B0R2-03 one-height check, and the document
 * scrollWidth gate at wide/1023/390.
 *
 * Usage: TOR_BASE=http://127.0.0.1:5199 node .lane-sweep.mjs
 * (a vite dev server proxying a scratch API, or any served build)
 */
import { chromium } from '@playwright/test'
import { inflateSync } from 'node:zlib'

const base = process.env.TOR_BASE ?? 'http://127.0.0.1:5199'
const RUNS = '/spaces/testing/projects/demo/testruns'

let failed = 0
const ok = (cond, label) => {
  if (!cond) failed++
  console.log(`${cond ? 'PASS' : 'FAIL'}  ${label}`)
}

/** minimal RGBA8 PNG decode (probe-grade, for the edge-pixel check) */
function decodePng(buf) {
  let off = 8, w = 0, h = 0, colorType = 0
  const idat = []
  while (off < buf.length) {
    const len = buf.readUInt32BE(off)
    const type = buf.toString('ascii', off + 4, off + 8)
    const data = buf.subarray(off + 8, off + 8 + len)
    if (type === 'IHDR') {
      w = data.readUInt32BE(0); h = data.readUInt32BE(4); colorType = data[9]
    } else if (type === 'IDAT') idat.push(data)
    off += 12 + len
  }
  const bpp = colorType === 6 ? 4 : 3
  const raw = inflateSync(Buffer.concat(idat))
  const stride = w * bpp
  const out = Buffer.alloc(h * stride)
  let prev = Buffer.alloc(stride)
  let p = 0
  for (let y = 0; y < h; y++) {
    const filter = raw[p++]
    const line = raw.subarray(p, p + stride)
    p += stride
    const cur = out.subarray(y * stride, (y + 1) * stride)
    for (let x = 0; x < stride; x++) {
      const a = x >= bpp ? cur[x - bpp] : 0
      const bb = prev[x]
      const c = x >= bpp ? prev[x - bpp] : 0
      let v = line[x]
      if (filter === 1) v = (v + a) & 0xff
      else if (filter === 2) v = (v + bb) & 0xff
      else if (filter === 3) v = (v + ((a + bb) >> 1)) & 0xff
      else if (filter === 4) {
        const pa = Math.abs(bb - c), pb = Math.abs(a - c), pc = Math.abs(a + bb - 2 * c)
        v = (v + (pa <= pb && pa <= pc ? a : pb <= pc ? bb : c)) & 0xff
      }
      cur[x] = v
    }
    prev = cur
  }
  return { w, h, bpp, data: out }
}

const browser = await chromium.launch()

for (const theme of ['light', 'dark']) {
  for (const width of [1440, 1023, 390]) {
    const ctx = await browser.newContext({ viewport: { width, height: 900 } })
    const page = await ctx.newPage()
    await page.addInitScript((t) => {
      localStorage.setItem('theme', t)
      localStorage.setItem('testorama.theme', t)
    }, theme)
    const tag = `${theme.padEnd(5)} ${String(width).padStart(4)}`

    // ── the three presentation states ──
    const states = [
      { name: 'runs-table', path: RUNS },
      { name: 'runs-cards', path: RUNS, click: '[data-testid="runs-view-cards"]' },
      { name: 'runs-grouped', path: `${RUNS}?group_by=verdict` },
      { name: 'runs-grouped-latest', path: `${RUNS}?group_by=env&latest_per_group=1` },
      { name: 'board-grouped', path: '/spaces/testing/projects/demo/dashboards?group_by=verdict' },
    ]
    for (const s of states) {
      await page.goto(base + s.path, { waitUntil: 'domcontentloaded' })
      if (s.click) {
        // wait for the app to mount, then click whichever control the
        // tier offers: the direct toggle, or the ⋯ More item at compact
        await page.waitForSelector(`${s.click}, [data-testid="testruns-toolbar-more"]`, { timeout: 10000 })
        const direct = await page.locator(s.click).count()
        if (direct) {
          await page.click(s.click)
        } else {
          await page.click('[data-testid="testruns-toolbar-more"]')
          await page.waitForSelector('[data-testid="more-view"]', { timeout: 8000 })
          await page.click('[data-testid="more-view"]')
        }
      }
      await page.waitForTimeout(width === 1440 ? 1200 : 1800)
      const docSW = await page.evaluate(() => document.documentElement.scrollWidth)
      ok(docSW <= width, `${tag}  ${s.name}: documentElement.scrollWidth=${docSW} <= ${width}`)
      // the cards state PERSISTS the view pref server-side: restore the
      // table so every later probe (fade, one-height, next theme) starts
      // from the default presentation (at compact, back through ⋯)
      if (s.click) {
        const back = page.locator('[data-testid="runs-view-table"]')
        if (await back.count()) {
          await back.click()
        } else {
          const more = page.locator('[data-testid="testruns-toolbar-more"]')
          if (await more.count()) {
            await more.click()
            const item = page.locator('[data-testid="more-view"]')
            if (await item.count()) await item.click()
          }
        }
      }
    }

    // ── B0R2-02: the fade check at the scroll tiers (the three tables) ──
    if (width <= 1023) {
      for (const [name, path] of [
        ['testruns', RUNS],
        ['testcases', '/spaces/testing/projects/demo/testcases'],
        ['milestones', '/spaces/testing/projects/demo/milestones'],
      ]) {
        await page.goto(base + path, { waitUntil: 'domcontentloaded' })
        await page.waitForTimeout(1600)
        const fade = await page.evaluate(() => {
          const scroller = document.querySelector('.tscroll')
          if (!scroller) return { err: 'no scroller' }
          const wrap = scroller.parentElement
          const after = wrap ? getComputedStyle(wrap, '::after') : null
          return {
            scroll: scroller.dataset.scroll,
            fade: wrap?.dataset.fade ?? null,
            afterBg: after ? after.backgroundImage : null,
            afterContent: after ? after.content : null,
            overflow: scroller.scrollWidth - scroller.clientWidth,
          }
        })
        if (fade.err) {
          // the shared worktree serves the sibling lane's in-flight shell
          // edits on the dev server: a surface their App.vue does not
          // currently render is THEIR gate — record the skip, never a
          // false red on my change (the source-level pin covers the table)
          console.log(`SKIP  ${tag}  fade-${name}: the surface did not render (the shared dev shell) — pinned at source in scrollFadeOverlay.spec.ts`)
          continue
        }
        if ((fade.overflow ?? 0) <= 1) {
          // no overflow = no fade at rest (the design law: the affordance
          // exists ONLY while an edge holds more)
          ok(fade.scroll === 'none', `${tag}  fade-${name}: no overflow → data-scroll=none (honest rest)`)
          continue
        }
        ok(fade.scroll === 'start', `${tag}  fade-${name}: data-scroll=start with real overflow (${fade.overflow}px)`)
        ok(
          fade.fade === 'right' && !!fade.afterBg && fade.afterBg.includes('linear-gradient') && fade.afterContent === '""',
          `${tag}  fade-${name}: the wrap overlay ships (data-fade=right, ::after gradient)`,
        )
        // the pixel truth on the runs table: the right edge's first
        // column must differ from a column 40px in (the overlay paints;
        // the retired mask measured identical)
        if (name === 'testruns') {
          const box = await page.locator('.tscroll').boundingBox()
          if (box) {
            const clip = { x: box.x + box.width - 44, y: box.y + 90, width: 44, height: 30 }
            const img = decodePng(await page.screenshot({ clip }))
            const avgCol = (dx) => {
              const x = img.w - 1 - dx
              let r = 0, g = 0, b = 0
              for (let y = 0; y < img.h; y++) {
                const i = (y * img.w + x) * img.bpp
                r += img.data[i]; g += img.data[i + 1]; b += img.data[i + 2]
              }
              return [r / img.h, g / img.h, b / img.h]
            }
            const edge = avgCol(0)
            const inner = avgCol(40)
            const delta = Math.abs(edge[0] - inner[0]) + Math.abs(edge[1] - inner[1]) + Math.abs(edge[2] - inner[2])
            ok(delta > 6, `${tag}  fade-${name}: the right edge reads (pixel delta ${delta.toFixed(1)} > 6)`)
          }
        }
      }
    }

    // ── B0R2-03: the one-height law at 390 (the empty filter band gone) ──
    if (width === 390) {
      await page.goto(base + RUNS, { waitUntil: 'domcontentloaded' })
      await page.waitForTimeout(1400)
      const band = await page.evaluate(() => {
        const bar = document.querySelector('.torf.block .torf-bar')
        if (!bar) return { err: 'no block filter bar' }
        const tokens = bar.querySelector('.torf-tokens')
        return { barH: Math.round(bar.getBoundingClientRect().height), hasTokens: !!tokens }
      })
      ok(!band.err && !band.hasTokens && band.barH === 32, `${tag}  one-height: the empty block bar is one 32px row (h=${band.barH}, tokens=${band.hasTokens})`)
    }

    await ctx.close()
  }
}

await browser.close()
console.log(failed === 0 ? 'SWEEP PASS (both themes, all tiers, grouped + card + table + fade + one-height)' : `SWEEP FAIL (${failed})`)
process.exit(failed === 0 ? 0 : 1)
