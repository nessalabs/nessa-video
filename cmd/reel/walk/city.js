import {worldUI} from './rules/world-ui.js'
import {windBindings} from './wind.js'
import {wheelRig} from './wheels.js'
import {handlingPanel} from './handling-panel.js'
import * as T from 'three'
import {cityLand} from './city-land.js'
import {cityAudio} from './city-audio.js'
import {cityWorld,dist} from './city-logic.js'
import {cameraRig,vehicleView} from './camera-rig.js'
import {bindLimbs} from './rig.js'

const $=s=>document.querySelector(s)
const $text=(s,text)=>{const o=$(s);if(o.textContent!==text)o.textContent=text}
const rad=Math.PI
export function playCity(config,shapes,modelGroups){
 const moves=config.Moves?.length?config.Moves:['jump']
 const jump=moves.includes('jump'),flight=moves.includes('flight'),glide=moves.includes('glide'),dash=moves.includes('dash')
 const parcelKey=flight?'p':'f',parcelLabel=parcelKey.toUpperCase()
 const extra=[flight&&'<button data-k="f">Fly</button><button data-k="shift" hidden>Down</button>',
  glide&&'<button data-k="g">Glide</button>',dash&&'<button data-k="x">Dash</button>'].filter(Boolean).join('')
 const scene=new T.Scene(),camera=new T.PerspectiveCamera(60,1,.045,1000)
 const renderer=new T.WebGLRenderer({antialias:true})
 const sound=cityAudio({pairs:config.Impacts,cuesMap:config.Cues})
 renderer.shadowMap.enabled=true;renderer.shadowMap.type=T.PCFShadowMap
 $('nav').remove();$('output').remove();document.title='Night Shift · Port Meridian'
 document.body.append(renderer.domElement)
 document.body.insertAdjacentHTML('beforeend',`<style>
 body{font:600 14px system-ui;color:white;background:#171726}
 #district,#mission,#actions,#hint,#speech,#chat,#phone,#pad,#flash{position:fixed;z-index:3}
 #district,#actions,#hint,#speech,#chat,#phone{background:#121623ed;border:1px solid #ffffff22;border-radius:15px;box-shadow:0 6px 18px #1e153326}
 #district{top:19px;left:20px;padding:13px 17px;min-width:172px}
 #district b{font-size:20px;font-weight:950;letter-spacing:-.9px;font-style:italic}
 #district small,#speech b,#phone h2{letter-spacing:1.8px;font-size:10px;color:#ffca68;text-transform:uppercase}
 #district div{display:flex;justify-content:space-between;gap:16px}
 #zone,#mission{font-variant-numeric:tabular-nums}
 #life{color:#ff727a;letter-spacing:3px}
 #mission{left:23px;top:108px;text-shadow:0 1px 4px black,0 1px 12px #000b;font-size:15px}
 #actions{right:20px;top:19px;display:flex;gap:3px;padding:4px}
 #actions button,#chat button,#pad button{border-radius:10px;margin:0;min-width:0;height:34px;font-size:13px;padding:0 11px;background:#374057;color:#fff}
 #actions button:first-child{background:#fdc753;color:#211b24}
 #hint,#speech,#chat{left:50%;transform:translateX(-50%);width:max-content;max-width:92vw;padding:12px 18px;text-align:center}
 #hint{bottom:19px;font-size:13px}#speech{bottom:80px;max-width:min(90vw,560px);font-size:16px}
 #speech b{display:block;margin-bottom:4px}
 #chat{bottom:148px}#chat input{padding:9px;background:#fff;color:#171726;width:min(350px,55vw);border:0;border-radius:7px}
 #phone{right:20px;top:75px;width:min(335px,88vw);max-height:68vh;overflow:auto;padding:18px;user-select:text}
 #phone p{font-weight:450;line-height:1.45}#phone strong{color:#ffca68}
 #flash{inset:0;pointer-events:none;box-shadow:inset 0 0 90px #ff285b}
 #radar{position:fixed;right:22px;top:77px;width:145px;border-radius:50%;border:2px solid #fff5;pointer-events:none}
 #pad{display:none}
 @media(max-width:680px),(pointer:coarse){
 #district{top:8px;left:7px;padding:8px;min-width:0}#district b{font-size:16px}#district div{font-size:11px;gap:6px}
 #actions{top:8px;right:7px}#actions button{font-size:11px;padding:0 6px}
 #mission{left:10px;top:85px;font-size:13px;max-width:60vw}#radar{width:99px;top:65px;right:9px}
 #hint{bottom:130px;font-size:11px}#speech{bottom:178px;font-size:14px}#chat{bottom:260px}
 #pad>div:first-child{flex:none}#extras button{font-size:12px;padding:0 4px;min-width:40px}
 #pad button[hidden]{display:none}
 body:has(#extras:not([hidden])) #hint{bottom:170px}
 body:has(#extras:not([hidden])) #speech{bottom:234px}
 #pad{display:flex;align-items:end;inset:auto 6px 14px;justify-content:space-between;pointer-events:none;text-align:center}#pad button{pointer-events:auto;margin:2px;min-width:43px;height:44px;padding:0 7px}
 }
 </style>
 <div id="district"><small id="zone">Port Meridian</small><div><b>NIGHT SHIFT</b></div><div><span id="life"></span><span id="tool"></span></div></div>
 <div id="mission"></div><div id="actions"><button id="log">Memory</button><button id="audio">Sound on</button><button id="reset">Reset</button></div>
 <canvas id="radar" width="300" height="300"></canvas>
 <div id="speech" hidden><b></b><span></span></div><div id="hint"></div>
 <form id="chat" hidden><input autocomplete="off" maxlength="160" placeholder="Say something…"> <button>Send</button></form>
 <div id="phone" hidden></div><div id="flash" hidden></div>
 <div id="pad"><div><button data-k="w">▲</button><br><button data-k="a">◀</button><button data-k="s">▼</button><button data-k="d">▶</button></div><div>${extra?'<div id="extras">'+extra+'</div>':''}<button data-k="t">Talk</button><button data-k="e">Use</button><button data-k="${parcelKey}">Take</button><br><button data-k="q">Swap</button><button data-k=" ">Jump</button><button data-k="j">Cast</button></div></div>`)
 const storage='reel.city.'+config.Seed+'.memories'
 let history={}
 try{history=JSON.parse(localStorage.getItem(storage)||'{}')||{}}catch{}
 const save=m=>{try{localStorage.setItem(storage,JSON.stringify(m))}catch{}}
 const live=location.hostname==='127.0.0.1'&&['8397','8398'].includes(location.port)
 const ask=live?async ctx=>{
  const r=await fetch('/npc',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(ctx)})
  if(!r.ok)throw Error('NPC unavailable')
  return r.json()
 }:null
 const game=cityWorld(config,{cue:sound.cue,beat:sound.beat,history,save,ask}),rules=game.rules
 handlingPanel($('#actions'),profile=>config.handling=profile,sound)
 game.onImpact=e=>sound.impact(e)
 const models=modelGroups(shapes,game),p=game.player,rig=cameraRig(camera,game.rooms,game.free)
 const mission=!!game.item
 const controls=['WASD move','Drag look','E use',mission&&parcelLabel+' item',jump&&'Space jump',flight&&'F fly · Space up · Shift down',glide&&'Hold G to glide',dash&&'X dash','Q swap','J cast'].filter(Boolean).join('  ·  ')
 const extras=$('#extras')
 if(!mission){
  $(`[data-k="${parcelKey}"]`).hidden=true
  $text('#district b','CITY')
  document.title='Port Meridian'
 }
 const wind=windBindings(models,config)
 const wheels=models.map((m,i)=>game.entities[i].role==='car'?wheelRig(m):null)
 p.yaw=Math.PI/2
 const land=cityLand(scene,config.Seed,game.rooms)
 scene.add(...models)
 for(const r of game.rooms){
  const lamp=new T.PointLight(0xffcc85,62,14)
  lamp.position.set(r.Low.X+5,4,r.Low.Z+6);scene.add(lamp)
 }
 const cast=[p,...game.people],limbs=cast.map(a=>bindLimbs(models[a.id]))
 const map=$('#radar').getContext('2d'),keys=new Set()
 const marker=new T.Mesh(new T.OctahedronGeometry(.24),new T.MeshBasicMaterial({color:0xffd352}))
 scene.add(marker)
 const pulses=new Map(),orb=new T.IcosahedronGeometry(.16,1),arrow=new T.OctahedronGeometry(.23)
 const materials=[0x57ffff,0xffcb39,0xff5085].map(color=>new T.MeshBasicMaterial({color}))
 const bow=new T.Mesh(new T.TorusGeometry(.51,.035,7,24,Math.PI),materials[1])
 bow.rotation.z=-Math.PI/2;bow.rotation.y=-Math.PI/2;bow.position.set(-.37,1,.45);models[p.id].add(bow)
 function memory(){
  const panel=$('#phone')
  panel.replaceChildren()
  function add(type,text){const el=document.createElement(type);el.textContent=text;panel.append(el)}
  add('h2',live?location.port==='8398'?'Agent link · Manual':'Local AI · Qwen 0.5B':'Offline · Local rules')
  add('p',controls+' · T talk · Shift brake while driving')
  for(const a of game.people){
   const notes=game.memory[a.tag]
   if(!notes.length)continue
   add('strong',a.display+' · '+a.role)
   for(const note of notes.slice(-6))add('p',note)
  }
  add('p','Reset restarts the shift. Memories stay in this browser.')
  const b=document.createElement('button');b.textContent='Clear memories'
  b.onclick=()=>{if(confirm('Clear this city’s NPC memories?')){localStorage.removeItem(storage);location.reload()}}
  panel.append(b)
 }
 $('#log').onclick=()=>{memory();$('#phone').hidden=!$('#phone').hidden}
 $('#audio').onclick=()=>{$text('#audio',sound.toggle()?'Sound on':'Muted')}
 $('#reset').onclick=reset
 const chat=$('#chat')
 chat.onsubmit=e=>{e.preventDefault();game.action('talk',chat.firstChild.value||'Hello');chat.firstChild.value='';chat.hidden=true;chat.firstChild.blur()}
 let yaw=-Math.PI/2,tilt=0,drag
 const orbit=vehicleView()
 const aliases={arrowup:'w',arrowdown:'s',arrowleft:'a',arrowright:'d'}
 const key=e=>e.code==='KeyX'&&dash?'x':aliases[e.key.toLowerCase()]||e.key.toLowerCase()
 function press(k){
  if(rules?.paused||keys.has(k))return
  external=undefined
  keys.add(k)
  if(k==='t'){
   keys.clear()
   if(game.nearby()){chat.hidden=false;chat.firstChild.focus()}else game.action('talk')
  }
  if(k==='e'){
   game.action('use')
   if(game.car&&config.Moves?.length){
    for(const name of ['f','x','g',' '])keys.delete(name)
   }
  }
  if(k===parcelKey)game.action('parcel')
  if(flight&&k==='f')game.action('toggle')
  if(dash&&k==='x')game.action('dash')
  if(k==='q')game.action('tool')
  if(k===' '&&jump)game.action('jump')
  if(k==='j')game.action('fire')
 }
 for(const name of ['pointerdown','keydown'])window.addEventListener(name,()=>sound.unlock(),{once:true,capture:true})
 window.onkeydown=e=>{
  if(rules?.paused)return
  if(!chat.hidden){if(e.key==='Escape'){chat.hidden=true;chat.firstChild.blur()}return}
  if(e.metaKey||e.ctrlKey||e.altKey)return
  if(e.key===' '||e.key.startsWith('Arrow'))e.preventDefault()
  if(!e.repeat)press(key(e))
 }
 window.onkeyup=e=>keys.delete(key(e))
 window.onblur=()=>keys.clear()
 for(const button of document.querySelectorAll('[data-k]')){
  button.onpointerdown=e=>{button.setPointerCapture(e.pointerId);press(button.dataset.k)}
  button.onlostpointercapture=()=>keys.delete(button.dataset.k)
 }
 const canvas=renderer.domElement
 canvas.onpointerdown=e=>{if(rules?.paused)return;canvas.setPointerCapture(e.pointerId);drag=[e.clientX,e.clientY]}
 canvas.onpointermove=e=>{if(!drag||rules?.paused)return;orbit.look();yaw-=(e.clientX-drag[0])*.006;tilt=T.MathUtils.clamp(tilt+(e.clientY-drag[1])*.004,-.21,.62);drag=[e.clientX,e.clientY]}
 canvas.onlostpointercapture=()=>drag=null
 window.onresize=()=>{renderer.setPixelRatio(Math.min(1.5,devicePixelRatio));renderer.setSize(innerWidth,innerHeight);camera.aspect=innerWidth/innerHeight;camera.updateProjectionMatrix()}
 window.onresize()
 let acc=0,last=0,mode='walk',external
 function release(){
  keys.clear();external=undefined;drag=null
  if(!chat.hidden){chat.hidden=true;chat.firstChild.blur()}
 }
 function reset(){
  release();game.reset();rig.reset();orbit.reset()
  p.yaw=Math.PI/2;yaw=-Math.PI/2;tilt=acc=0;mode='walk'
  chat.firstChild.value='';$('#phone').hidden=true
 }
 const draw=rules&&worldUI(rules,reset)
 window.reelGame=Object.freeze({
  observe:()=>({...game.observe(),camera:mode}),
  act:k=>{
   if(typeof k==='string'||Number.isInteger(k))return rules?.act(k)??false
   if(!rules?.paused)external=k},
  action:rules?name=>rules.act('do:'+name):game.action,
  actBoard:command=>rules?.act(command)??false,
  control:game.action,reset
 })
 const held=k=>+keys.has(k)
 function frame(ms){
  const dt=Math.min(.1,(ms-last)/1000);last=ms;acc+=dt
  if(rules?.paused)release()
  const x=held('d')-held('a'),z=held('s')-held('w')
  const c=Math.cos(yaw),s=Math.sin(yaw)
  const input=external||{x:game.car?x:c*x+s*z,z:game.car?z:c*z-s*x,fire:held('j'),
   jump:held(' '),toggle:held('f'),rise:held(' ')-held('shift'),glide:held('g'),dash:held('x'),
   brake:held('shift')||held(' ')||held('w')&&held('s')}
  while(acc>=1/120){game.tick(1/120,input);acc-=1/120}
  if(rules?.paused)release()
  draw?.()
  const view=orbit.update(game.car,yaw,tilt,dt,drag)
  yaw=view.yaw;tilt=view.tilt
  if(view.switched)rig.reset()
  const t=game.time,angle=yaw+(game.car?game.car.yaw-rad:0)
  const cam=rig.update(p,angle,tilt,dt,view.bike?'bike':!!game.car)
  mode=cam.mode
  sound.update(dt,rules?.paused?{}:{speed:game.car?.speed||p.speed,flying:p.flying,gliding:p.gliding,driving:!!game.car,bike:view.bike,walking:!game.car&&p.moving&&(!config.Moves?.length||p.y===0),wanted:game.wanted})
  wind(t);land(t)
  cast.forEach((a,i)=>{
   const model=models[a.id]
   model.visible=i!==0||(!game.car&&!cam.fade)
   model.position.set(a.x,a.y+(rig.roomAt(a)?.24:.09)+(a.flash>0?.15:0),a.z)
   model.rotation.y=a.yaw
   for(const l of limbs[i])l.joint.rotation.x=T.MathUtils.damp(l.joint.rotation.x,a.moving?Math.sin(a.step)*l.sign*(l.arm?-.47:.63):0,22,dt)
  })
  bow.visible=game.tool==='bow'
  for(const a of game.cars){const o=models[a.id];o.position.set(a.x,.06,a.z);o.rotation.y=a.yaw;wheels[a.id].follow(a)}
  const goal=game.owned?game.destination:game.item
  marker.visible=!!goal&&!game.delivered
  if(goal){
   const item=models[game.item.id]
   item.visible=!game.delivered&&!(game.owned&&game.car)
   if(game.owned)item.position.set(p.x-.33*Math.sin(p.yaw),p.y+.77,p.z-.33*Math.cos(p.yaw))
   else item.position.set(game.item.x,.32,game.item.z)
   item.scale.setScalar(game.owned?.68:1)
   item.rotation.y=game.owned?p.yaw:t*.6
   marker.position.set(goal.x,2.2+.14*Math.sin(t*3),goal.z);marker.rotation.y=t*2
  }
  for(const shot of game.shots){
   let m=pulses.get(shot)
   if(!m){
    m=new T.Mesh(shot.kind==='bow'?arrow:orb,materials[shot.from===p?+(shot.kind==='bow'):2])
    m.scale.z=shot.kind==='bow'?2.8:1.4;m.rotation.y=Math.atan2(shot.dx,shot.dz);scene.add(m);pulses.set(shot,m)
   }
   m.position.set(shot.x,1+(shot.kind==='bow'?.5*Math.sin((1.6-shot.life)*3):0),shot.z)
  }
  for(const [shot,m] of pulses)if(!game.shots.includes(shot)){scene.remove(m);pulses.delete(shot)}
  $text('#zone',game.wanted?'● Police dispatched':cam.room?'Nova Records':game.car?(game.car.speed<0?'R · ':'')+Math.round(Math.abs(game.car.speed)*3.6)+' km/h':'Port Meridian')
  $text('#tool',game.tool==='bow'?'Arc bow':'Pulse')
  $text('#life','♥'.repeat(game.hp))
  if(goal)$text('#mission',game.delivered?'Master delivered ✓':(game.owned?'Studio':'Master tape')+'  ·  '+Math.round(dist(p,goal))+' m')
  $('#flash').hidden=!game.stun
  const n=game.nearby(),nearCar=game.nearest(game.cars,3.2)
  if(extras)extras.hidden=!!game.car
  if(flight){
   $text('[data-k="f"]',p.flying?'Land':'Fly')
   $('[data-k="shift"]').hidden=!p.flying
  }
  $('[data-k=" "]').hidden=!game.car&&!jump&&!p.flying
  $text('[data-k=" "]',game.car?'Brake':p.flying?'Up':'Jump')
  $text('[data-k="e"]',game.car?'Exit':'Use')
  const hint=game.car?'W gas  ·  A/D steer  ·  S brake / reverse  ·  Space brake  ·  E exit':goal&&!game.delivered&&dist(p,goal)<(game.owned?4:2.4)?parcelLabel+(game.owned?'   Deliver the master':'   Take the master tape'):nearCar?'E   Drive '+(nearCar.tag||nearCar.name):n?'T   Talk to '+n.display:controls
  $text('#hint',hint)
  const speech=game.dialog.find(l=>l.until>t&&l.from<=t)
  const pending=game.people.find(a=>a.pending)
  $('#speech').hidden=!speech&&!pending
  if(speech||pending){
   $text('#speech b',speech?speech.who+' · '+speech.source:pending.display)
   $text('#speech span',speech?speech.text:'Thinking…')
  }
  map.fillStyle='#172331';map.fillRect(0,0,300,300);map.save();map.translate(150,150);map.rotate(angle)
  map.fillStyle='#425166'
  for(let i=-3;i<=3;i++){map.fillRect((i*36-p.x-7)*1.75,-300,24,600);map.fillRect(-300,(i*36-p.z-7)*1.75,600,24)}
  function dot(a,color,r){map.fillStyle=color;map.beginPath();map.arc((a.x-p.x)*1.75,(a.z-p.z)*1.75,r,0,7);map.fill()}
  for(const a of game.cars)dot(a,'#67d7ce',6)
  for(const a of game.people)dot(a,a.role==='officer'?'#629bff':'#faa790',4)
  if(goal&&!game.delivered)dot(goal,'#ffdc50',11)
  dot(p,'white',8);map.restore()
  renderer.render(scene,camera);requestAnimationFrame(frame)
 }
 requestAnimationFrame(frame)
}
