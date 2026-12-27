(()=>{
const endpoint='/_410/usage', $=id=>root.querySelector('#'+id)
const card=document.createElement('div'),root=card.attachShadow({mode:'open'})
card.id='flow410'
root.innerHTML=`<style>
*{box-sizing:border-box} :host{display:block;--blue:#0d84c1;--sub:#52647a;--line:#dbe6ef;--bg:#fff;--soft:#edf8ff;--fg:#0f172a;--warn:#b45309;font:inherit;line-height:1.5;color:var(--fg)}
:host([dark]){--fg:#e5edf7;--blue:#57c4ff;--bg:#0f1b2e;--line:#30415b;--soft:#18334e;--sub:#abbed5;--warn:#ffc15b}
section,dialog{background:var(--bg);border:1px solid var(--line);border-radius:12px;padding:18px 20px;color:var(--fg);font-size:14px}
header,.row,.metrics,footer{display:flex;align-items:center;gap:10px;flex-wrap:wrap}header strong{font-size:16px}svg{color:#1296db}button,input,select{font:inherit;color:inherit}button{border:0;background:var(--soft);color:var(--blue);border-radius:8px;padding:7px 13px;cursor:pointer;font-weight:600}button:hover{filter:brightness(.95)}header button,.right{margin-left:auto}
small,span{color:var(--sub);font-size:13px}#pill{color:var(--blue);background:var(--soft);padding:2px 9px;border-radius:20px;font-size:12px;font-weight:600}
.metrics{display:grid;grid-template-columns:2fr 1fr 1fr 1fr;margin:14px 0 10px;gap:12px}
b{display:block;font-size:20px;font-weight:650;font-variant-numeric:tabular-nums;line-height:1.45}
#used{color:var(--blue)}.track{height:7px;border-radius:9px;background:var(--line);overflow:hidden;margin-bottom:10px}#bar{height:100%;background:#1296db;transition:width .3s;width:0}
#note,#error{color:var(--warn);font-size:13px;margin-top:8px}#note:empty,#error:empty{display:none}
dialog{margin:auto;width:min(500px,94vw);max-height:90dvh;padding:22px;box-shadow:0 20px 80px #06193244}dialog::backdrop{background:#07193266}h3{margin:0 0 12px;font-size:19px}label{display:block;margin:12px 0;font-weight:600}input:not([type=checkbox]),select{display:block;background:var(--bg);border:1px solid var(--line);border-radius:8px;padding:9px;width:100%;margin-top:5px;font-size:16px}
input[type=checkbox]{accent-color:#1296db;vertical-align:middle;width:17px;height:17px;margin:0 8px 2px 0}footer{justify-content:flex-end;margin-top:18px}#save{background:#087cb7;color:white}
@media(max-width:620px){section{padding:14px}.metrics{grid-template-columns:1fr 1fr;gap:9px}b{font-size:18px}.right{margin:0}.row{gap:3px 12px}header{gap:6px}header button{padding:6px 9px}}

[hidden]{display:none!important}nav{display:flex;gap:4px;border-bottom:1px solid var(--line);margin-bottom:14px}nav button{flex:1;background:none;color:var(--sub);padding:10px 1px;border-radius:0;border-bottom:2px solid transparent;font-size:14px}nav button.active{border-color:var(--blue);color:var(--blue)}
.split{display:grid;grid-template-columns:1fr 1fr;gap:12px}.split label{margin:4px 0 8px}.pools{display:grid;grid-template-columns:repeat(3,1fr);gap:10px;padding:12px 0;border-top:1px solid var(--line);margin:12px 0 0}
.pools button{padding:0;text-align:left;background:none;font-weight:500}.pools strong{display:block;font-size:15px;font-variant-numeric:tabular-nums}.pools span{display:block;font-size:12px}
.entry{padding:12px 0;border-bottom:1px solid var(--line);overflow-wrap:anywhere}.entry small{display:block;margin-top:3px}.entry button{margin-left:auto;font-size:12px}
#cancel{padding:5px 9px}h3{margin:0}dialog header{margin-bottom:10px}dialog small{display:block}
@media(max-width:480px){dialog{padding:16px}.pools strong{font-size:14px}.pools{gap:6px}.pools span{font-size:12px}nav button{font-size:13px}}
#radioLink{display:flex;align-items:center;gap:7px;text-decoration:none;color:var(--blue);font-size:14px;font-weight:600;border-top:1px solid var(--line);margin-top:12px;padding-top:12px}#radioLink small{margin-left:auto;font-weight:400}
</style>
<section><header><svg width="22" height="22" viewBox="0 0 24 24" fill="currentColor"><path d="M3 20V9h4v11H3zm7 0V3h4v17h-4zm7 0v-7h4v7h-4z"/></svg><strong>流量管理</strong><span id="pill">读取中</span><button id="edit" disabled>套餐设置</button></header>
<div class="metrics"><div><span>本期已用</span><b id="used">—</b></div><div><span>剩余流量</span><b id="left">—</b></div><div><span>↓ 下载</span><b id="rx">—</b></div><div><span>↑ 上传</span><b id="tx">—</b></div></div>
<div class="pools"><button id="regular"><span>月套餐剩余</span><strong id="base">—</strong></button><button id="carryBtn"><span>结转剩余</span><strong id="carried">—</strong></button><button id="packBtn"><span>加油包剩余 ＋</span><strong id="extra">—</strong></button></div>
<div class="track" id="track" hidden><div id="bar"></div></div><div class="row"><small id="period"></small><small class="right" id="info"></small></div><div id="note" role="status"></div><a id="radioLink" href="/_410/wifi"><svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M2 8Q12 0 22 8M5.5 12Q12 6.5 18.5 12M9 16Q12 13 15 16"/><circle cx="12" cy="20" r="1"/></svg>无线诊断<small>实时速率 · 连接记录</small> ›</a></section>
<dialog id="dialog"><header><h3>流量管理</h3><button id="cancel">关闭</button></header>
<nav><button data-page="plan">月套餐</button><button data-page="roll">流量结转</button><button data-page="pack">加油包</button><button data-page="past">历史账单</button></nav>
<form id="form">
<small>按设备合计上下行，换卡继续累计。1 GB = 1000 MB。</small>
<div class="split"><label>月额度（GB）<input id="limit" type="number" step="0.001" min="0" max="1000000" required></label>
<label>期初已用（GB）<input id="offset" type="number" step="0.001" min="0" max="1000000" required></label></div>
<div class="split"><label>重置日（1–28）<input type="number" min="1" max="28" id="day" required></label><label>用量提醒（%）<input type="number" min="1" max="100" id="warn" required></label></div>
<label>扣减顺序<select id="priority"><option value="expiry">先到期先用，同期结转优先于月套餐</option><option value="base">月套餐 → 结转 → 加油包</option><option value="packs">加油包 → 结转 → 月套餐</option></select></label>
<label><input type="checkbox" id="enabled">所有余额用完时拦截 4G 流量</label>
<small>开启保护需设置月额度。规则仅影响后续用量。每约 3 秒检查，建议预留余量。取消勾选并保存可恢复联网。</small>
<footer><button id="save">保存设置</button></footer></form>
<form id="rollForm" hidden>
<small id="carrySummary"></small>
<label><input type="checkbox" id="rollover">月套餐剩余流量结转到下一期</label>
<label>每期结转上限（GB）<input id="cap" type="number" min="0" max="1000000" step="0.001" required></label>
<small>填 0 不限结转量。只结转一次，加油包按自身期限使用。关闭自动结转不会清空当前余额。</small>
<footer><button>保存结转规则</button></footer></form>
<form id="adjustForm" hidden>
<label>校准本期结转剩余（GB）<input id="adjust" type="number" step="0.001" min="0" max="1000000" required placeholder="按运营商当前余额填写"></label>
<small>替换现有结转余额，重置日自动失效。</small>
<footer><button>校准余额</button></footer></form>
<form id="packForm" hidden>
<small>仅登记已购买的流量，不会下单。新增额度立即可用，不追溯之前的消耗。</small>
<label>加油包名称<input id="name" maxlength="30" required placeholder="例如 7 天通用流量"></label>
<div class="split"><label>剩余额度（GB）<input id="amount" min="0.001" max="10000" step="0.001" type="number" required></label>
<label>有效至（含当天）<input type="date" id="expiry" required></label></div>
<small>按北京时间到期。可同时登记多个加油包。</small>
<footer><button>登记加油包</button></footer><div id="packs"></div></form>
<div id="history" hidden></div>
<div id="error" role="alert"></div></dialog>`
let last,waiting=false
const fmt=n=>{let i=0;while(n>=1000&&i<4){n/=1000;i++}return Number(n.toFixed(2))+' '+['B','KB','MB','GB','TB'][i]}
function render(x){
 last=x
 const bal=x.Balance,total=x.RX+x.TX+x.Offset,quota=bal.Left+total,known=x.Limit||x.Carry||x.Packs?.length,p=known&&quota?100*total/quota:0
 $('base').textContent=x.Limit?fmt(bal.BaseLeft):'未设额度'
 $('carried').textContent=fmt(bal.CarryLeft)
 $('extra').textContent=fmt(bal.PackLeft)
 $('used').textContent=fmt(total);$('left').textContent=known?fmt(bal.Left):'未设额度'
 $('rx').textContent=fmt(x.RX);$('tx').textContent=fmt(x.TX)
 $('pill').textContent=x.Error?'统计异常':x.Blocked?'已拦截':x.Enabled?'保护中':'仅统计'
 $('track').hidden=!known;$('bar').style.width=Math.min(100,p)+'%';$('bar').style.background=p>=x.Warn?'#f59e0b':'#1296db'
 $('info').textContent=known?'可用总量 '+fmt(quota)+' · 已用 '+p.toFixed(1)+'%':'4G · IPv4 + IPv6'
 $('period').textContent=x.Since+' 起统计 · '+x.Next+' 重置'
 $('note').textContent=x.Error?'计数器异常，请检查扩展服务。':x.Blocked?'余额已用完，4G 已拦截。登记加油包或关闭保护可恢复。':p>=x.Warn?'已达到用量提醒阈值，请核对运营商剩余流量。':''
 $('edit').disabled=false
}
async function refresh(){
 if(waiting||!card.isConnected||document.hidden||$('dialog').open)return
 waiting=true
 try{const r=await fetch(endpoint,{cache:'no-store'});if(!r.ok)throw Error();render(await r.json())}
 catch{$('pill').textContent='暂不可用';$('note').textContent='请确认已登录并启用密码保护，或检查扩展服务。';$('edit').disabled=true}
 finally{waiting=false}
}
let snapshot,busy=false
function row(parent,title,detail){
 const box=document.createElement('div');box.className='entry'
 const h=document.createElement('div');h.className='row'
 const strong=document.createElement('strong');strong.textContent=title;h.append(strong)
 const sub=document.createElement('small');sub.textContent=detail
 box.append(h,sub);$(parent).append(box);return h
}
function tab(page){
 if(busy)return
 $('error').textContent=''
 root.querySelectorAll('nav button').forEach(btn=>btn.classList.toggle('active',btn.dataset.page===page))
 for(const [id,key] of Object.entries({form:'plan',rollForm:'roll',adjustForm:'roll',packForm:'pack',history:'past'}))$(id).hidden=page!==key
 $('dialog').scrollTop=0
}
root.querySelectorAll('nav button').forEach(btn=>btn.onclick=()=>tab(btn.dataset.page))
function open(page){
 if(!last||$('edit').disabled)return
 const x=snapshot=last
 $('limit').value=x.Limit/1e9;$('offset').value=x.Offset/1e9;$('day').value=x.Day;$('warn').value=x.Warn;$('enabled').checked=x.Enabled
 $('priority').value=x.Priority||'expiry';$('rollover').checked=x.Rollover;$('cap').value=x.Cap/1e9
 $('carrySummary').textContent='本期结转剩余 '+fmt(x.Balance.CarryLeft)+' · 按当前用量预计下期结转 '+fmt(x.Balance.CarryOut)
 $('adjust').value='';$('packForm').reset();$('expiry').min=x.Today
 $('expiry').value=new Date(Date.parse(x.Next)-86400000).toISOString().slice(0,10)
 $('packs').replaceChildren()
 for(const p of x.Packs||[]){
 const status=p.Closed?'已停用':p.Expiry<x.Today?'已过期':p.Used>=p.Amount?'已用完':'余 '+fmt(p.Amount-p.Used)
 const h=row('packs',p.Name+' · '+status,p.Expiry+' 到期 · 已用 '+fmt(p.Used)+' / '+fmt(p.Amount))
 if(status.startsWith('余')){
 const btn=document.createElement('button');btn.type='button';btn.textContent='停用'
 btn.onclick=()=>{if(confirm('停用后剩余额度失效，已用记录保留。确认停用？'))submit({Action:'close',ID:p.ID})};h.append(btn)
 }}
 $('history').replaceChildren()
 if(!x.History?.length)row('history','还没有已结算的账期','首次结算日为 '+x.Next+'，最多保留 12 期。')
 for(const v of x.History||[])row('history',v.Period+' 起 · 已用 '+fmt(v.RX+v.TX+v.Offset),'月套餐及超出 '+fmt(v.BaseUsed)+' · 结转抵扣 '+fmt(v.CarryUsed)+' · 加油包抵扣 '+fmt(v.PackUsed)+' · 转入下期 '+fmt(v.CarryOut))
 tab(page);$('dialog').showModal()
}
$('edit').onclick=$('regular').onclick=()=>open('plan')
$('carryBtn').onclick=()=>open('roll');$('packBtn').onclick=()=>open('pack')
$('cancel').onclick=()=>{if(!busy)$('dialog').close()}
$('dialog').oncancel=e=>{if(busy)e.preventDefault()}
const gb=id=>Math.round(1e9*$(id).value)
function plan(){const {Limit,Offset,Day,Warn,Enabled,Priority,Rollover,Cap}=snapshot;return {Action:'plan',Limit,Offset,Day,Warn,Enabled,Priority,Rollover,Cap}}
$('form').onsubmit=e=>{
 e.preventDefault()
 const p={...plan(),Limit:gb('limit'),Offset:gb('offset'),Day:+$('day').value,Warn:+$('warn').value,Enabled:$('enabled').checked,Priority:$('priority').value}
 if(p.Enabled&&!p.Limit){$('error').textContent='开启拦截前请设置大于 0 的月额度。';return}
 if(p.Enabled&&snapshot.RX+snapshot.TX+p.Offset>=p.Limit+snapshot.Carry+snapshot.Balance.PackLeft+snapshot.Balance.PackUsed&&!confirm('新额度可能立即触发拦截，继续吗？'))return
 submit(p)
}
$('rollForm').onsubmit=e=>{e.preventDefault();submit({...plan(),Rollover:$('rollover').checked,Cap:gb('cap')})}
$('adjustForm').onsubmit=e=>{e.preventDefault();if(confirm('替换当前结转余额？'))submit({Action:'carry',Amount:gb('adjust')})}
$('packForm').onsubmit=e=>{e.preventDefault();submit({Action:'add',Name:$('name').value.trim(),Amount:gb('amount'),Expiry:$('expiry').value})}
async function submit(p){
 if(busy)return
 busy=true;$('error').textContent='正在保存…'
 try{const r=await fetch(endpoint,{method:'POST',headers:{'Content-Type':'application/json','X-Flow':'1'},body:JSON.stringify({...p,Revision:snapshot.Revision})})
 if(!r.ok){$('error').textContent=r.status===409?await r.text():'保存失败，请检查登录和流量服务。';return}
 render(await r.json());$('dialog').close()}
 catch{$('error').textContent='未确认保存结果，请刷新后检查。'}finally{busy=false}
}
function mount(){
 for(const node of document.querySelectorAll('.MuiDrawer-paper .MuiListItemText-primary')){
  if(node.textContent.trim()!=='设备网络')continue
  const li=node.closest('li')
  if(!li||li.parentElement.querySelector('[data-flow-link]'))continue
  const item=document.createElement('li'),link=document.createElement('a')
  item.dataset.flowLink='true'
  link.href='/_410/wifi'
  link.style.cssText='display:flex;align-items:center;min-height:44px;font-size:14px;text-decoration:none;color:inherit;margin-bottom:4px'
  link.innerHTML='<svg width="48" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-width="2"><path d="M2 8Q12 0 22 8M5.5 12Q12 6.5 18.5 12M9 16Q12 13 15 16"/><circle cx="12" cy="20" r="1"/></svg>无线诊断'
  item.append(link);li.after(item)
 }
 if(location.pathname!='/'){if(card.isConnected)card.remove();return}
 const grid=document.querySelector('main .MuiStack-root > .MuiGrid-container')
 if(!grid)return
 if(!card.isConnected){grid.before(card);refresh()}
 const rgb=getComputedStyle(document.body).backgroundColor.match(/\d+/g)
 if(rgb&&card.hasAttribute('dark')!=(+rgb[0]<110))card.toggleAttribute('dark',+rgb[0]<110)
}
mount();setInterval(mount,800);setInterval(refresh,5000)
})()
