import json
I=json.load(open('/tmp/iconprobe/all.json'))
def ic(k,size=14): 
    s=I[k].replace('<svg ',f'<svg width="{size}" height="{size}" style="flex:none" ',1)
    return s
STATES=[ # key, word, lane, tone-var-prefix, today icon, today tone, ruled icon, family
 ('queue','Suggested','Suggested','unknown','line-time-clock-stopwatch','unknown','lucide-circle-dashed','candidate · dashed ring'),
 ('new','New','Open','failed','line-alerts-alert-circle','failed','line-alerts-new','active · outline ring + plus (Allure "new")'),
 ('known','Open','Open','failed','line-shapes-dot-circle','broken','line-shapes-dot-circle','active · outline ring + dot'),
 ('fixed','Fixed, verifying','Closed','unstable','line-general-check','unstable','line-alerts-fixed','active · outline ring + check (Allure "fixed")'),
 ('verified','Closed: fixed','Closed','passed','lucide-shield-check','passed','solid-check-circle','settled · filled disc + check'),
 ('invalid','Closed: not a defect','Closed','skipped','line-general-check','skipped','solid-minus-circle','settled · filled disc + minus'),
 ('dismissed','Dismissed','Dismissed','neutral','line-time-clock-stopwatch','unknown','lucide-circle-off','candidate closed · broken ring'),
 ('muted','Muted','Muted','neutral','lucide-bell-off','neutral','lucide-bell-off','modifier · not a circle'),
]
def col(t,kind):
    if t=='neutral': return {'text':'var(--color-text-secondary)','bg':'var(--color-control-bg)'}[kind]
    if t=='unstable': return {'text':'var(--tor-status-unstable-text)','bg':'var(--tor-status-unstable-bg-subtle)'}[kind]
    return {'text':f'var(--color-status-{t}-text)','bg':f'var(--color-status-{t}-bg-subtle)'}[kind]
today_x = I['line-general-check']  # placeholder fix below
rows=''
for k,w,lane,t,ti,tt,ri,fam in STATES:
    today_icon = ti
    if k=='invalid': today_icon='line-general-x-close'
    tic = ic(today_icon,12) if today_icon else '<span style="font:600 12px/1 var(--tor-font-sans,inherit)">✕</span>'
    rows+=f'''<tr>
 <td class="w">{w}<div class="m">{k} · lane {lane}</div></td>
 <td><span class="mk" style="color:{col(tt,'text')}">{tic}<b>{w}</b></span></td>
 <td><span class="mk" style="color:{col(t,'text')}">{ic(ri,12)}<b>{w}</b></span></td>
 <td><span class="pill" style="background:{col(t,'bg')};color:{col(t,'text')}"><span class="disc" style="color:{col(t,'text')}">{ic(ri,11)}</span>{w}</span></td>
 <td><span class="big" style="color:{col(t,'text')}">{ic(ri,22)}</span></td>
 <td class="m">{fam}</td></tr>'''
ent=[('Dashboards','line-charts-bar-chart-square','line-charts-bar-chart-square','—'),
     ('Test runs','lucide-play','lucide-play','line-time-clock-stopwatch'),
     ('Test cases','lucide-layers','lucide-layers','line-dev-code-square'),
     ('Defects','lucide-shield-check','line-dev-bug-2','line-dev-bug-2')]
erows=''.join(f'<tr><td class="w">{n}</td><td>{ic(a,18)}</td><td>{ic(c,18) if c!="—" else "—"}</td><td>{ic(b,18)}</td></tr>' for n,a,b,c in ent)
html=f'''
<style>
#probe{{position:fixed;inset:0;z-index:99999;overflow:auto;background:var(--color-bg-canvas);color:var(--color-text-primary);font-family:var(--tor-font-sans, 'IBM Plex Sans', sans-serif);padding:20px 28px;font-size:13px}}
#probe h2{{font-size:15px;margin:14px 0 8px}} #probe table{{border-collapse:collapse;background:var(--color-bg-raised);border-radius:10px}}
#probe td,#probe th{{padding:6px 12px;border-bottom:1px solid var(--color-border-subtle);text-align:left;vertical-align:middle}}
#probe th{{font-size:12px;color:var(--color-text-secondary);font-weight:600}}
#probe .w{{font-weight:600}} #probe .m{{font-size:12px;color:var(--color-text-secondary);font-weight:400}}
#probe .mk{{display:inline-flex;align-items:center;gap:4px;font-size:12px;white-space:nowrap}} #probe .mk b{{font-weight:500}}
#probe .pill{{display:inline-flex;align-items:center;gap:5px;padding:2px 10px 2px 3px;border-radius:999px;font-size:13px;font-weight:600;white-space:nowrap}}
#probe .disc{{display:inline-flex;width:18px;height:18px;border-radius:50%;background:var(--color-bg-primary);align-items:center;justify-content:center}}
#probe .flex{{display:flex;gap:28px;align-items:flex-start;flex-wrap:wrap}}
#probe .nav{{width:240px;background:var(--color-bg-canvas);border:1px solid var(--color-border-subtle);border-radius:10px;padding:8px}}
#probe .ni{{display:flex;align-items:center;gap:12px;padding:10px 12px;border-radius:8px;font-size:16px;color:var(--color-text-primary)}}
#probe .ni.on{{background:var(--color-nav-item-bg-active, var(--color-accent-bg-subtle))}}
#probe .ico{{position:relative;display:inline-flex;width:20px;height:20px;align-items:center;justify-content:center;color:var(--color-text-secondary)}}
#probe .chip{{display:inline-flex;align-items:center;gap:3px;min-width:20px;padding:0 5px;border-radius:999px;font-size:12px;font-weight:600;line-height:16px;font-variant-numeric:tabular-nums}}
#probe .chip.open{{background:var(--color-status-failed-bg-subtle);color:var(--color-status-failed-text)}}
#probe .chip.sug{{background:var(--color-status-unknown-bg-subtle);color:var(--color-status-unknown-text)}}
#probe .chip.new{{background:var(--color-accent-bg-subtle);color:var(--color-intent-primary-text);border-radius:6px}}
#probe .dot{{position:absolute;right:-5px;width:8px;height:8px;border-radius:999px;box-shadow:0 0 0 2px var(--color-bg-canvas)}}
#probe .dot.o{{top:-3px;background:var(--color-status-failed-text)}} #probe .dot.s{{bottom:-3px;background:var(--color-status-unknown-text)}}
#probe .mini{{width:56px;background:var(--color-bg-canvas);border:1px solid var(--color-border-subtle);border-radius:10px;padding:10px 0;display:flex;flex-direction:column;align-items:center;gap:22px}}
#probe .bb{{display:flex;gap:0;width:390px;border:1px solid var(--color-border-subtle);border-radius:10px;background:var(--color-bg-raised)}}
#probe .bb div{{flex:1;display:flex;flex-direction:column;align-items:center;gap:4px;padding:8px 0;font-size:12px;color:var(--color-text-secondary)}}
</style>
<div id="probe">
<div class="flex"><div>
<h2>1 · The defect lifecycle: today vs ruled (real tokens, {{THEME}})</h2>
<table><tr><th>State</th><th>Today: row mark</th><th>Ruled: row mark</th><th>Ruled: state pill</th><th>Glyph @22</th><th>Shape family</th></tr>{rows}</table>
</div><div>
<h2>2 · Entity icons</h2>
<table><tr><th>Entity</th><th>Main menu today</th><th>Defect/case tabs today</th><th>Ruled (everywhere)</th></tr>{erows}</table>
<h2>3 · The collisions</h2>
<table>
<tr><td class="w">Suggested (today)</td><td style="color:var(--color-status-unknown-text)">{ic('line-time-clock-stopwatch',18)}</td><td class="w">Report "Set up" / History / slow</td><td>{ic('line-time-clock-stopwatch',18)}</td></tr>
<tr><td class="w">Closed: fixed (today)</td><td style="color:var(--color-status-passed-text)">{ic('lucide-shield-check',18)}</td><td class="w">Defects (main menu)</td><td>{ic('lucide-shield-check',18)}</td></tr>
<tr><td class="w">Test runs tab (today)</td><td>{ic('line-time-clock-stopwatch',18)}</td><td class="w">Suggested (today)</td><td style="color:var(--color-status-unknown-text)">{ic('line-time-clock-stopwatch',18)}</td></tr>
</table>
</div></div>
<h2>4 · The nav badges (ruled): expanded · mini rail · 390 bottom bar</h2>
<div class="flex">
<div class="nav">
 <div class="ni"><span class="ico">{ic('lucide-play',20)}</span>Test runs <span class="chip new">8</span></div>
 <div class="ni"><span class="ico">{ic('lucide-layers',20)}</span>Test cases <span class="chip new">99+</span></div>
 <div class="ni on"><span class="ico">{ic('line-dev-bug-2',20)}</span>Defects <span class="chip open" title="1 open defect">{ic('line-shapes-dot-circle',12)}1</span><span class="chip sug" title="1211 suggestions">{ic('lucide-circle-dashed',12)}99+</span></div>
 <div class="ni"><span class="ico">{ic('line-dev-bug-2',20)}</span>Defects <span class="chip sug" title="4 suggestions">{ic('lucide-circle-dashed',12)}4</span></div>
</div>
<div class="mini">
 <span class="ico">{ic('lucide-play',20)}<span class="dot o" style="background:var(--color-intent-primary-bg)"></span></span>
 <span class="ico">{ic('line-dev-bug-2',20)}<span class="dot o"></span><span class="dot s"></span></span>
 <span class="ico">{ic('line-dev-bug-2',20)}<span class="dot s" style="top:-3px;bottom:auto"></span></span>
</div>
<div class="bb">
 <div><span class="ico">{ic('line-charts-bar-chart-square',20)}</span>Dashboards</div>
 <div><span class="ico">{ic('lucide-play',20)}<span class="dot o" style="background:var(--color-intent-primary-bg)"></span></span>Test runs</div>
 <div><span class="ico">{ic('lucide-layers',20)}</span>Test cases</div>
 <div><span class="ico">{ic('line-dev-bug-2',20)}<span class="dot o"></span><span class="dot s"></span></span>Defects</div>
</div>
</div>
</div>'''
js="() => { document.getElementById('probe')?.remove(); const d=document.createElement('div'); d.innerHTML="+json.dumps(html)+".replace('{THEME}', document.documentElement.dataset.theme); document.body.appendChild(d); return 'ok' }"
open('/tmp/iconprobe/probe.js','w').write(js)
open('/tmp/iconprobe/probe.html','w').write(html)
print(len(js))
