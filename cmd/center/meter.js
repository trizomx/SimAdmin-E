(()=>{
const endpoint='/_410/usage', $=id=>root.querySelector('#'+id)
const card=document.createElement('div'),root=card.attachShadow({mode:'open'})
card.id='flow410'
root.innerHTML=`<style>
*{box-sizing:border-box} :host{display:block;--blue:#0d84c1;--sub:#52647a;--line:#dbe6ef;--bg:#fff;--soft:#edf8ff;--fg:#0f172a;--warn:#b45309;font:14px/1.5 inherit;color:var(--fg)}
:host([dark]){--fg:#e5edf7;--blue:#57c4ff;--bg:#0f1b2e;--line:#30415b;--soft:#18334e;--sub:#abbed5;--warn:#ffc15b}
section,dialog{background:var(--bg);border:1px solid var(--line);border-radius:12px;padding:18px 20px;color:var(--fg);font-size:14px}
header,.row,.metrics,footer{display:flex;align-items:center;gap:10px;flex-wrap:wrap}header strong{font-size:16px}svg{color:#1296db}button,input{font:inherit;color:inherit}button{border:0;background:var(--soft);color:var(--blue);border-radius:8px;padding:7px 13px;cursor:pointer;font-weight:600}button:hover{filter:brightness(.95)}header button,.right{margin-left:auto}
small,span{color:var(--sub);font-size:13px}#pill{color:var(--blue);background:var(--soft);padding:2px 9px;border-radius:20px;font-size:12px;font-weight:600}
.metrics{display:grid;grid-template-columns:2fr 1fr 1fr 1fr;margin:14px 0 10px;gap:12px}
b{display:block;font-size:20px;font-weight:650;font-variant-numeric:tabular-nums;line-height:1.45}
#used{color:var(--blue)}.track{height:7px;border-radius:9px;background:var(--line);overflow:hidden;margin-bottom:10px}#bar{height:100%;background:#1296db;transition:width .3s;width:0}
#note,#error{color:var(--warn);font-size:13px;margin-top:8px}#note:empty,#error:empty{display:none}
dialog{margin:auto;width:min(440px,94vw);padding:22px;box-shadow:0 20px 80px #06193244}dialog::backdrop{background:#07193266}h3{margin:0 0 12px;font-size:19px}label{display:block;margin:12px 0;font-weight:600}input[type=number]{display:block;background:transparent;border:1px solid var(--line);border-radius:8px;padding:9px;width:100%;margin-top:5px;font-size:16px}
input[type=checkbox]{accent-color:#1296db;vertical-align:middle;width:17px;height:17px;margin:0 8px 2px 0}footer{justify-content:flex-end;margin-top:18px}#save{background:#087cb7;color:white}
@media(max-width:620px){section{padding:14px}.metrics{grid-template-columns:1fr 1fr;gap:9px}b{font-size:18px}.right{margin:0}.row{gap:3px 12px}header{gap:6px}header button{padding:6px 9px}}
</style>
<section><header><svg width="22" height="22" viewBox="0 0 24 24" fill="currentColor"><path d="M3 20V9h4v11H3zm7 0V3h4v17h-4zm7 0v-7h4v7h-4z"/></svg><strong>流量管理</strong><span id="pill">读取中</span><button id="edit" disabled>套餐设置</button></header>
<div class="metrics"><div><span>本期已用</span><b id="used">—</b></div><div><span>剩余流量</span><b id="left">—</b></div><div><span>↓ 下载</span><b id="rx">—</b></div><div><span>↑ 上传</span><b id="tx">—</b></div></div>
<div class="track" id="track" hidden><div id="bar"></div></div><div class="row"><small id="period"></small><small class="right" id="info"></small></div><div id="note" role="status"></div></section>
<dialog id="dialog"><form id="form"><h3>套餐设置</h3>
<small>按设备合计所有 4G 上传和下载，换卡后继续累计。1 GB = 1000 MB。</small>
<label>每月额度（GB）<input id="limit" type="number" step="0.001" min="0" max="1000000" required></label>
<label>开始统计前已用（GB）<input id="offset" type="number" step="0.001" min="0" max="1000000" required></label>
<div class="metrics" style="grid-template-columns:1fr 1fr;margin:0"><label>每月重置日（1–28）<input type="number" min="1" max="28" id="day" required></label><label>用量提醒（%）<input type="number" min="1" max="100" id="warn" required></label></div>
<label><input type="checkbox" id="enabled">达到额度时拦截 4G 流量</label>
<small>额度为 0 时仅统计。更改重置日保留本期用量。每 3 秒检查一次，运营商计费可能不同，请预留余量。关闭拦截即可恢复联网。</small>
<div id="error" role="alert"></div><footer><button type="button" id="cancel">取消</button><button id="save">保存设置</button></footer></form></dialog>`
let last,waiting=false
const fmt=n=>{let i=0;while(n>=1000&&i<4){n/=1000;i++}return Number(n.toFixed(2))+' '+['B','KB','MB','GB','TB'][i]}
function render(x){
 last=x
 const total=x.RX+x.TX+x.Offset,p=x.Limit?100*total/x.Limit:0
 $('used').textContent=fmt(total);$('left').textContent=x.Limit?fmt(Math.max(0,x.Limit-total)):'未设额度'
 $('rx').textContent=fmt(x.RX);$('tx').textContent=fmt(x.TX)
 $('pill').textContent=x.Error?'统计异常':x.Blocked?'已拦截':x.Enabled?'保护中':'仅统计'
 $('track').hidden=!x.Limit;$('bar').style.width=Math.min(100,p)+'%';$('bar').style.background=p>=x.Warn?'#f59e0b':'#1296db'
 $('info').textContent=x.Limit?'额度 '+fmt(x.Limit)+' · 已用 '+p.toFixed(1)+'%':'4G · IPv4 + IPv6'
 $('period').textContent=x.Since+' 起统计 · '+x.Next+' 重置'
 $('note').textContent=x.Error?'计数器异常，请检查扩展服务。':x.Blocked?'本期已达上限，4G 流量已拦截。可在套餐设置中解除。':p>=x.Warn?'已达到用量提醒阈值，请核对运营商剩余流量。':''
 $('edit').disabled=false
}
async function refresh(){
 if(waiting||!card.isConnected||document.hidden||$('dialog').open)return
 waiting=true
 try{const r=await fetch(endpoint,{cache:'no-store'});if(!r.ok)throw Error();render(await r.json())}
 catch{$('pill').textContent='暂不可用';$('note').textContent='请确认已登录并启用密码保护，或检查扩展服务。';$('edit').disabled=true}
 finally{waiting=false}
}
$('edit').onclick=()=>{const x=last;$('limit').value=x.Limit/1e9;$('offset').value=x.Offset/1e9;$('day').value=x.Day;$('warn').value=x.Warn;$('enabled').checked=x.Enabled;$('error').textContent='';$('dialog').showModal()}
$('cancel').onclick=()=>$('dialog').close()
$('form').onsubmit=async e=>{
 e.preventDefault()
 const p={Limit:Math.round(1e9*$('limit').value),Offset:Math.round(1e9*$('offset').value),Day:+$('day').value,Warn:+$('warn').value,Enabled:$('enabled').checked}
 if(p.Enabled&&!p.Limit){$('error').textContent='开启拦截前请设置大于 0 的额度。';return}
 if(p.Enabled&&last.RX+last.TX+p.Offset>=p.Limit&&!confirm('当前用量已达上限，保存后会立即拦截 4G，继续吗？'))return
 $('save').disabled=true
 try{const r=await fetch(endpoint,{method:'POST',headers:{'Content-Type':'application/json','X-Flow':'1'},body:JSON.stringify(p)})
 if(!r.ok)throw Error();render(await r.json());$('dialog').close()}
 catch{$('error').textContent='保存失败，请检查登录和流量服务状态。'}finally{$('save').disabled=false}
}
function mount(){
 if(location.pathname!='/'){if(card.isConnected)card.remove();return}
 const grid=document.querySelector('main .MuiStack-root > .MuiGrid-container')
 if(!grid)return
 if(!card.isConnected){grid.before(card);refresh()}
 const rgb=getComputedStyle(document.body).backgroundColor.match(/\d+/g)
 if(rgb&&card.hasAttribute('dark')!=(+rgb[0]<110))card.toggleAttribute('dark',+rgb[0]<110)
}
mount();setInterval(mount,800);setInterval(refresh,5000)
})()
