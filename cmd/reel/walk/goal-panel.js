// Optional local playground for the same API exposed to controllers.
export function goalPanel(api){
 const panel=document.createElement('details')
 panel.open=true
 panel.innerHTML=`<summary>Movement goals</summary>
 <div><select aria-label="Actor"><option value="0">Player</option><option value="1" selected>Buddy</option></select>
 <select aria-label="Action"><option>goTo</option><option>jumpAt</option><option>climb</option><option>enter</option></select>
 <input aria-label="Destination" placeholder="Tag or x,z" list="targets" size="12" autocomplete="off">
 <input aria-label="Jump toward" placeholder="Toward" list="targets" size="10" hidden>
 <datalist id="targets"></datalist>
 <button>Send</button><button>Recall</button></div><span role="status"></span>`
 const css=document.createElement('style')
 css.textContent=`#orders{position:fixed;top:108px;left:14px;z-index:3;max-width:calc(100% - 28px);padding:10px 13px;border-radius:14px;background:#17213bee;font:600 13px system-ui}
 #orders summary{cursor:pointer;color:#9feee3}#orders div{display:flex;flex-wrap:wrap;gap:6px;margin:10px 0}
 #orders :is(input,select,button){height:32px;padding:5px 8px;font:inherit;border:0;background:#324564;color:white;border-radius:7px}
 #orders input{width:100px;min-width:0}#orders select{width:90px}#orders{max-width:min(365px,92vw)}
 @media(max-width:680px){#orders{top:80px}#orders input{width:87px}}
 #orders input::placeholder{color:#b8c6db}#orders button:first-of-type{color:#162037;background:#ffcf41}
 #orders span{color:#ffedaa}`
 panel.id='orders';document.body.append(css,panel)
 const [target,aim]=panel.querySelectorAll('input'),[send,recall]=panel.querySelectorAll('button')
 const status=panel.querySelector('span'),[actor,verb]=panel.querySelectorAll('select')
 const state=api.observe(),tags=state.entities.flatMap(e=>[e.tag,e.role,e.name])
 if(Number.isFinite(state.road))tags.unshift('car','road')
 for(const tag of new Set(tags.filter(Boolean)))panel.querySelector('datalist').append(new Option(tag,tag))
 verb.onchange=()=>{aim.hidden=verb.value!=='jumpAt'}
 const parse=s=>{const a=s.trim().split(',');return a.length===2?{x:+a[0],z:+a[1]}:s.trim()}
 let error=''
 send.onclick=()=>{
  try{api.intent(+actor.value,verb.value,parse(target.value),!aim.hidden&&aim.value?parse(aim.value):null);error=''}
  catch(e){error=e.message}
 }
 actor.onchange=()=>{error='';recall.textContent=+actor.value?'Recall':'Stop'}
 recall.onclick=()=>{if(+actor.value)api.buddy('follow');else api.act(0,{});error=''}
 panel.onkeydown=e=>{e.stopPropagation();if(e.key==='Enter'&&e.target.tagName==='INPUT')send.click()}
 const poll=setInterval(()=>{
  if(!panel.isConnected)return clearInterval(poll)
  const s=api.observe(),id=+actor.value,{goal,feedback}=s.actors[id]
  const state=goal?goal.verb+' · '+goal.status:id&&s.companion==='follow'?'Following you':'Ready'
  status.textContent=(error||state)+' · '+feedback.text
 },200)
}
