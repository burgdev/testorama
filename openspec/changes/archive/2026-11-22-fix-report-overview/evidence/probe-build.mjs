import pw from '../../../../web/node_modules/@playwright/test/index.js'
import { arc, pie } from '../../../../web/node_modules/.pnpm/d3-shape@3.2.0/node_modules/d3-shape/src/index.js'
const ORDER=['failed','broken','passed','skipped','unknown']
const A=arc().innerRadius(40).outerRadius(50).cornerRadius(2).padAngle(0.03)
const P=pie().value(d=>d.count).padAngle(0.03).sortValues((a,b)=>a-b)
const slices=c=>P(ORDER.filter(s=>c[s]).map(s=>({status:s,count:c[s]}))).map(a=>({d:A(a),s:a.data.status}))
const FIXED={failed:'#ffaca5',broken:'#e68a80',passed:'#8ef2a0',skipped:'#c3cbd4',unknown:'#efbcff'}
const pct=c=>{const t=ORDER.reduce((x,s)=>x+(c[s]||0),0);const v=Math.floor(c.passed/t*1e4)/100;return `${v}%`}
const donut=(c,size,fill,{caption=true}={})=>{
  const fs=size>=144?'var(--tor-text-xl)':size>=104?'var(--tor-text-lg)':'var(--tor-text-sm)'
  return `<div class="dn" style="width:${size}px;height:${size}px"><svg viewBox="0 0 100 100" aria-hidden="true"><g transform="translate(50,50)">${slices(c).map(x=>`<path d="${x.d}" fill="${fill==='tok'?`var(--color-status-${x.s}-chart-fill)`:FIXED[x.s]}"/>`).join('')}</g></svg><div class="dc"><b style="font-size:${fs}">${pct(c)}</b>${caption&&size>=120?'<span>passed</span>':''}</div></div>`}
const MARK={failed:'<path d="M5.6 5.6 10.4 10.4"/><path d="M10.4 5.6 5.6 10.4"/>',broken:'<path d="M8 4.6v4.2"/><circle class="f" cx="8" cy="11.4" r="1"/>',passed:'<path d="m4.8 8.2 2.2 2.2 4.4-4.8"/>',skipped:'<path d="M5 8h6"/>',unknown:'<path d="M6.3 6.2a1.8 1.8 0 1 1 2.4 1.7c-.5.2-.7.6-.7 1v.3"/><circle class="f" cx="8" cy="11.4" r="1"/>'}
const SIGMA='<svg class="ic" viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 7V5a1 1 0 0 0-1-1H6.5a.5.5 0 0 0-.4.8l4.5 6a2 2 0 0 1 0 2.4l-4.5 6a.5.5 0 0 0 .4.8H17a1 1 0 0 0 1-1v-2"/></svg>'
const disc=(s,px=16)=>s==='total'?SIGMA.replace(/16/g,px):`<svg class="ic disc" viewBox="0 0 16 16" width="${px}" height="${px}" style="--bg:var(--color-status-${s}-bg);--fg:var(--color-status-${s}-on-bg)"><circle cx="8" cy="8" r="7.5" class="b"/>${MARK[s]}</svg>`
const bare=(s)=>s==='total'?SIGMA.replace(/16/g,13):`<svg class="ic bare" viewBox="0 0 16 16" width="14" height="14">${MARK[s]}</svg>`
const NAME={total:'Total',failed:'Failed',broken:'Broken',passed:'Passed',skipped:'Skipped',unknown:'Unknown'}
const C={total:42,failed:4,broken:1,passed:36,skipped:1}
const BIG={total:12480,failed:312,broken:41,passed:11980,skipped:147}
// THE CHIP variant: [name?] [capsule: icon + count]
const chip=(s,n,mode='auto')=>`<span class="tsc chip" data-name="${mode}" title="${n} ${NAME[s].toLowerCase()}"><span class="nm">${NAME[s]}</span><span class="cap ${s}">${bare(s)}<b data-c="${n>=10000?cpt(n):n.toLocaleString('en-US')}">${n.toLocaleString('en-US')}</b></span></span>`
const chips=(c,mode='auto')=>`<span class="tscg" data-name="${mode}">${['total','failed','broken','passed','skipped'].filter(s=>c[s]).map(s=>chip(s,c[s],mode)).join('')}</span>`
// THE STAT variant: name above, icon-as-swatch + bold count
const cpt=n=>new Intl.NumberFormat('en-US',{notation:'compact',maximumSignificantDigits:3,roundingMode:'trunc'}).format(n)
const stat=(s,n,how)=>{
  const mark=how==='allure'?`<i class="sw" style="background:var(--color-status-${s}-bg)"></i>`:how==='both'?`<i class="sw" style="background:var(--color-status-${s}-bg)"></i>${disc(s)}`:disc(s)
  const m= s==='total'&&how==='allure'?'':mark
  return `<span class="tsc stat ${s}" title="${n} ${NAME[s].toLowerCase()}"><span class="nm">${NAME[s]}</span><span class="v">${m}<b data-c="${cpt(n)}">${n.toLocaleString('en-US')}</b></span></span>`}
const statRow=(c,how,mode='auto')=>`<div class="srow tscg" data-name="${mode}">${stat('total',c.total,how)}<i class="div"></i>${['failed','broken','passed','skipped'].filter(s=>c[s]).map(s=>stat(s,c[s],how)).join('')}</div>`
const ALL={failed:2,broken:1,passed:6,skipped:1,total:10}
const html=th=>`
<style>
#pr{position:fixed;inset:0;z-index:99999;overflow:auto;background:var(--color-bg-canvas);color:var(--color-text-primary);font-family:var(--tor-font-ui,inherit);padding:18px 26px;font-size:13px}
#pr h2{font-size:15px;margin:18px 0 8px;font-weight:650} #pr h3{font-size:12px;margin:10px 0 6px;color:var(--color-text-secondary);font-weight:600}
#pr .card{background:var(--color-bg-primary);border:1px solid var(--color-border-subtle);border-radius:12px;padding:14px 16px}
#pr .flex{display:flex;gap:22px;align-items:flex-start;flex-wrap:wrap}
#pr .lab{font-size:12px;color:var(--color-text-muted);margin-top:6px}
.dn{position:relative}.dn svg{width:100%;height:100%;display:block}.dc{position:absolute;inset:0;display:flex;flex-direction:column;align-items:center;justify-content:center;pointer-events:none}
.dc b{font-weight:650;line-height:1.1;font-variant-numeric:tabular-nums}.dc span{font-size:var(--tor-text-min);color:var(--color-text-muted)}
.ic{flex:none;display:block}.disc .b{fill:var(--bg)}.disc path{fill:none;stroke:var(--fg);stroke-width:2;stroke-linecap:round;stroke-linejoin:round;vector-effect:non-scaling-stroke}.disc .f{fill:var(--fg)}
.bare path{fill:none;stroke:currentColor;stroke-width:2;stroke-linecap:round;stroke-linejoin:round;vector-effect:non-scaling-stroke}.bare .f{fill:currentColor}
.tscg{display:flex;align-items:center;gap:10px;min-width:0;flex-wrap:nowrap}
.tsc.chip{display:inline-flex;align-items:center;gap:6px;white-space:nowrap;flex:none}
.tsc.chip .nm{font-size:var(--tor-text-xs);color:var(--color-text-secondary)}
.cap{display:inline-flex;align-items:center;gap:4px;min-height:20px;padding:0 7px;border-radius:999px;font-size:var(--tor-text-min);font-weight:600;font-variant-numeric:tabular-nums;color:var(--tor-status-on-fill)}
.cap.total{background:color-mix(in oklab,var(--color-text-primary) 10%,var(--color-bg-primary));color:var(--color-text-primary)}
${['failed','broken','passed','skipped','unknown'].map(s=>`.cap.${s}{background:var(--color-status-${s}-bg);color:var(--color-status-${s}-on-bg)}`).join('')}
.tscg.wrap{display:grid;grid-template-columns:repeat(3,max-content);column-gap:20px;row-gap:12px}.tscg.wrap .div{display:none}.tscg.off .nm,.tscg[data-name=hide] .nm{position:absolute;width:1px;height:1px;overflow:hidden;clip-path:inset(50%)}
.srow{gap:16px}
.tsc.stat{display:inline-flex;flex-direction:column;gap:6px;flex:none}
.tsc.stat .nm{font-size:var(--tor-text-min);color:var(--color-text-secondary);line-height:1.2}
.tsc.stat .v{display:inline-flex;align-items:center;gap:6px}
.tsc.stat .v b{font-size:var(--tor-text-md);font-weight:700;font-variant-numeric:tabular-nums;line-height:1}
.tsc.stat.total .ic{color:var(--color-text-secondary)}
.sw{display:inline-block;width:4px;height:12px;border-radius:2px;margin-right:2px}
.div{width:1px;align-self:stretch;background:var(--color-border-default);margin:0 2px}
.frame{border:1px dashed var(--color-border-strong);border-radius:8px;padding:10px 12px;overflow:hidden;background:var(--color-bg-primary)}
.ovc{display:grid;grid-template-columns:auto 1fr;gap:20px;align-items:center}
</style>
<div id="pr" data-theme-probe="${th}">
<h2>1 · The donut — Allure's own geometry (inner 40 / outer 50 of 100, cornerRadius 2, padAngle .03 rad, slices ascending)</h2>
<div class="flex">
 <div class="card"><h3>ours today (ECharts 70/90%, 180px, no gap)</h3><div id="cur" style="width:180px;height:180px;background:url(cur-${th}.png) center/180px 180px no-repeat"></div><div class="lab">86% (Math.round)</div></div>
 <div class="card"><h3>RULED · 88px (Allure size) · chart-fill tokens</h3>${donut(ALL,88,'tok')}<div class="lab">Allure's run: 60%</div></div>
 <div class="card"><h3>RULED · 144px overview · chart-fill tokens</h3>${donut(C,144,'tok')}<div class="lab">85.71% (floor, 2 dp)</div></div>
 <div class="card"><h3>alt · 144px · fixed chart palette (11-22)</h3>${donut(C,144,'fixed')}<div class="lab">the pastel ring the owner compared</div></div>
 <div class="card"><h3>RULED · 144 · 1 fail in 1000</h3>${donut({failed:1,passed:999},144,'tok')}<div class="lab">99.9% never rounds to 100%</div></div>
</div>
<h2>2 · The overview number row — Allure anatomy (name above, mark + bold count)</h2>
<div class="flex">
 <div class="card"><h3>A · Allure exact (4×12 swatch)</h3>${statRow(C,'allure','show')}</div>
 <div class="card"><h3>B · RULED: icon AS swatch (status disc 16, Σ for total)</h3>${statRow(C,'icon','show')}</div>
 <div class="card"><h3>C · swatch AND icon (rejected: hue twice)</h3>${statRow(C,'both','show')}</div>
</div>
<h3>B in the overview card — RULED stacked: donut centered, row beneath, name=auto (card 460 · 390 phone · 320 phone)</h3>
<div class="flex">
 ${[[460,144],[358,144],[288,120]].map(([w,d])=>`<div class="card ov" style="width:${w}px"><div style="font-weight:650;font-size:var(--tor-text-md);margin-bottom:12px">Run totals</div><div style="display:flex;justify-content:center;margin-bottom:16px">${donut(w>300?C:BIG,d,'tok')}</div>${statRow(w>300?C:BIG,'icon','auto')}</div>`).join('')}
 <div class="card ov" style="width:358px"><div style="font-weight:650;font-size:var(--tor-text-md);margin-bottom:12px">Run totals · big counts @390</div><div style="display:flex;justify-content:center;margin-bottom:16px">${donut(BIG,144,'tok')}</div>${statRow(BIG,'icon','auto')}</div>
</div>
<h2>3 · TorStatusCount chip — [name?] + capsule(icon + count) · name show | auto | hide</h2>
<div class="flex"><div class="card"><h3>show</h3>${chips(C,'show')}</div><div class="card"><h3>hide</h3>${chips(C,'hide')}</div><div class="card"><h3>big counts, show</h3>${chips(BIG,'show')}</div></div>
<h3>auto at three container widths (group-level: all names or none)</h3>
${[1024,390,320].map(w=>`<div class="frame" style="width:${w}px;margin-bottom:8px"><div class="lab" style="margin:0 0 6px">${w}px</div>${chips(C,'auto')}</div><div class="frame" style="width:${w}px;margin-bottom:8px">${chips(BIG,'auto')}</div><div class="frame" style="width:${w}px;margin-bottom:14px">${statRow(BIG,'icon','auto')}</div>`).join('')}
</div>`
const b = await pw.chromium.launch()
const url='http://localhost:8670/spaces/general/projects/examples-huge/testruns/run_01M7YNWBENS6BZ9WCCXYH6S5VY/report'
for (const th of ['light','dark']) {
  const p = await b.newPage({viewport:{width:1500,height:1600},deviceScaleFactor:2,colorScheme:th})
  await p.goto(url); await p.waitForTimeout(3000)
  // crop of today's ring for the side-by-side
  const ring = await p.$('.donut-wrap'); if (ring) await ring.screenshot({path:`cur-${th}.png`})
  const curB64 = ring ? (await import('node:fs')).readFileSync(`cur-${th}.png`).toString('base64') : ''
  await p.evaluate(([t,h,img])=>{document.documentElement.setAttribute('data-theme',t);document.body.insertAdjacentHTML('beforeend',h.replace(`url(cur-${t}.png)`,`url(data:image/png;base64,${img})`))
    // the auto mechanism, as ruled: measure the group with names on; overflow → names off for the whole group
    for (const g of document.querySelectorAll('#pr .tscg[data-name=auto]')) { g.classList.remove('off'); const box=g.closest('.frame,.card'); const cs=getComputedStyle(box); const avail=box.clientWidth-parseFloat(cs.paddingLeft)-parseFloat(cs.paddingRight); if (g.scrollWidth>avail+0.5) g.classList.add('off'); if (g.scrollWidth>avail+0.5) { g.classList.add('compact'); g.querySelectorAll('b[data-c]').forEach(b=>{ if(b.textContent.replace(/,/g,'').length>=5) b.textContent=b.dataset.c }) } if (g.scrollWidth>avail+0.5) g.classList.add('wrap') }
  },[th,html(th),curB64])
  await p.waitForTimeout(300)
  await p.locator('#pr').screenshot({path:`probe-${th}.png`})
  await p.close()
}
await b.close()
