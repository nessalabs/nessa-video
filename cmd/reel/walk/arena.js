import {cityAudio} from './city-audio.js'
import * as T from 'three'
import {makeArena,STEP} from './abilities.js'
import {island} from './island.js'
import {bindLimbs} from './rig.js'
import {canopy} from './canopy.js'
import {worldRules} from './rules/world.js'
import {worldUI} from './rules/world-ui.js'

const $=s=>document.querySelector(s)
const colors={enemy:0xff4867,ally:0x4ffff1,pulse:0x58ffff,arc:0xfd83ff,fan:0x9d75ff,star:0xffd140,swipe:0xff7767,burst:0xfff79b}
const titles={pulse:'Pulse',arc:'Arc',fan:'Prism',star:'Star',swipe:'Swipe',flight:'Flight'}
function botControls(game,config){
 const fields=['Aggression','Accuracy','Reaction']
 const refresh=[]
 for(const bot of game.bots){
  const block=document.createElement('details')
  block.open=true
  const title=document.createElement('summary')
  title.textContent=(bot.team==='enemy'?'Rival':'Teammate')+' · '+(bot.tag||bot.id)
  block.append(title)
  const presets=config.Entities[bot.id].Bot.Presets
  for(const level of ['easy','normal','hard']){
   const button=document.createElement('button')
   button.textContent=level[0].toUpperCase()+level.slice(1)
   button.onclick=()=>tuneBot(bot.id,{Difficulty:level})
   block.append(button)
   refresh.push(()=>button.setAttribute('aria-pressed',fields.every(k=>bot.profile[k]===presets[level][k])))
  }
  for(const key of fields){
   const label=document.createElement('label'),delay=key==='Reaction'
   label.innerHTML=key+'<span></span><input type="range" min="'+(delay?.1:0)+'" max="'+(delay?3:1)+'" step=".01">'
   const slider=label.lastChild
   slider.setAttribute('aria-label',key)
   slider.oninput=()=>tuneBot(bot.id,{[key]:slider.valueAsNumber})
   refresh.push(()=>{
    slider.value=bot.profile[key]
    label.firstElementChild.textContent=delay?bot.profile[key].toFixed(2)+' s':Math.round(100*bot.profile[key])+'%'
   })
   block.append(label)
  }
  $('#tuning').append(block)
 }
 function tuneBot(id,patch){
  const profile=game.tuneBot(id,patch)
  refresh.forEach(f=>f())
  return profile
 }
 refresh.forEach(f=>f())
 return tuneBot
}

// Flight heading follows steering, never the transient auto-aim yaw of a cast.
export function arenaView(game,camera){
 const p=game.player,follow=new T.Vector3()
 let heading=0,orbit=0,blend=0,initialized=false,bank=0,local=false
 let landingAngle=0,landingTime=0
 function reset(){
  heading=orbit=blend=bank=landingAngle=landingTime=0
  initialized=local=false
 }
 function tick(input,manual){
  const flying=input.toggle&&!p.moveState?.toggle&&game.settings.flight?!p.flying:p.flying
  local=manual&&flying
  if(local){
   if(!p.flying)heading=orbit
   const steer=input.x??0,forward=-(input.z??0)
   heading+=steer*2.35*STEP
   bank=T.MathUtils.damp(bank,-steer*game.settings.flight.bank[0],7,STEP)
   input.x=forward*Math.sin(heading)
   input.z=-forward*Math.cos(heading)
  }else if(!flying){
   if(p.flying){
    landingAngle=Math.atan2(Math.sin(orbit),Math.cos(orbit))
    landingTime=0
   }
   bank=0
   // Keep the arrows screen-relative as the overhead view settles.
   if(manual&&orbit){
    const {x=0,z=0}=input,c=Math.cos(orbit),s=Math.sin(orbit)
    input.x=x*c-z*s
    input.z=x*s+z*c
   }
  }else if(Number.isFinite(input.x??0)&&Number.isFinite(input.z??0)&&(input.x||input.z)){
   heading=Math.atan2(input.x||0,-(input.z||0))
  }
  game.tick(input)
  if(flying){
   const delta=heading-orbit
   const turn=Math.atan2(Math.sin(delta),Math.cos(delta))
   orbit+=T.MathUtils.clamp(turn*(1-Math.exp(-17*STEP)),-4*STEP,4*STEP)
  }else{
   landingTime+=STEP
   orbit=landingAngle*(1-T.MathUtils.smoothstep(landingTime,0,.32+.37*Math.abs(landingAngle)))
  }
 }
 function update(dt){
  const portrait=camera.aspect<.9
  blend=T.MathUtils.damp(blend,p.flying?1:0,7,dt)
  // Lag the pilot's translation only. Filtering the whole boom cuts corners.
  follow.lerp(p,initialized?1-Math.exp(-(15+12*blend)*dt):1)
  initialized=true
  const x=Math.sin(orbit),z=-Math.cos(orbit)
  // Allow for the banked canopy plus margin on narrow phones.
  const airRange=Math.max(5.9,6.3/camera.aspect)
  const range=T.MathUtils.lerp(portrait?10:7,airRange,blend)
  const height=T.MathUtils.lerp(portrait?5:4,1.35+airRange*.46,blend)
  camera.position.set(follow.x-x*range,follow.y+height,follow.z-z*range)
  const ahead=3-1.5*blend
  camera.lookAt(p.x+x*ahead,p.y+1+.38*blend,p.z+z*ahead)
 }
 function pose(model){
  if(!local)return
  model.rotation.set(0,Math.PI-heading,-bank,'YXZ')
  // Roll about the harness instead of swinging the whole pilot around the feet.
  const pivot=1.25,offset=pivot*Math.sin(bank)
  model.position.set(p.x+offset*Math.cos(heading),p.y+pivot*(1-Math.cos(bank)),p.z+offset*Math.sin(heading))
 }
 function guidance(hint){
  if(!p.flying||!hint.startsWith('Move '))return hint
  const t=game.lock(),angle=Math.atan2(t.x-p.x,p.z-t.z)-heading
  const direction=Math.cos(angle)>.93?'Fly forward':Math.sin(angle)<0?'Turn left':'Turn right'
  return direction+hint.slice(hint.indexOf(' ·'))
 }
 return {tick,update,pose,guidance,reset}
}

// One simulation step can light several crystals, including the final one.
// Count the resulting team scores independently of the chosen sound cues.
export function arenaSession(config,camera,cue=()=>{},beat){
 const rules=worldRules(config,cue,beat)
 const game=makeArena(config,(name,...args)=>{
  if(rules){
   if(name==='cast')rules.emit('cast')
   if(name==='finish'||name==='fail')name='pickup'
  }
  cue(name,...args)
 },rules?.emit)
 const view=arenaView(game,camera)
 let score=0,complete=false
 function tick(input={},manual=false){
  if(!rules)return view.tick(input,manual)
  if(!rules.paused){
   if(input.toggle||input.cast&&game.targets.length||input.x||input.z||input.rise)rules.start()
   const p=game.player,{moving,flying,y}=p
   view.tick(input,manual)
   if(!config.Moves?.length){
    if(!flying&&p.flying)rules.emit('takeoff')
    if(y>0&&p.y===0)rules.emit('land')
    if(!moving&&p.moving)rules.emit('move')
   }
   // Opening a board releases held keys. A fresh press on return is a new edge.
   if(rules.paused&&p.moveState)p.moveState.toggle=p.moveState.jump=p.moveState.dash=false
   if(!complete&&game.targets.length){
    let lit=0,friendly=0
    for(const t of game.targets)if(t.lit){
     lit++
     if(t.team==='ally')friendly++
    }
    while(score<friendly){score++;rules.emit('target')}
    if(lit===game.targets.length){complete=true;rules.emit('complete')}
   }
  }
  rules.tick(STEP)
 }
 function observe(){
  const s=game.observe()
  if(!rules)return s
  const state=rules.view()
  return {...s,rules:state,elapsed:state.elapsed,started:state.started,finished:state.won||state.failed,won:state.won,failed:state.failed,tie:false}
 }
 function reset(){
  game.reset();view.reset();rules?.reset()
  score=0;complete=false
 }
 return {game,view,rules,tick,observe,reset,
  actBoard:command=>rules?.act(command)??false,
  action:name=>rules?.act('do:'+name)??false}
}

function controls(session,canvas,config){
 const {game,view,rules}=session
 const race=game.bots.some(b=>b.team==='enemy')
 const team=game.bots.some(b=>b.team==='ally')?'Team':'You'
 const noTargets=!game.targets.length
 const moves=new Set(config.Moves)
 const jump=moves.has('jump'),glide=moves.has('glide'),dash=moves.has('dash'),flight=!!game.settings.flight
 const hints=[jump&&'Space jump',glide&&'Hold G to glide',dash&&'X dash'].filter(Boolean)
 const title=noTargets?(flight?'Free Flight':'Free Run'):race?'Prism Race':'Prism Run'
 document.title=title+' · Reel'
 const keys=new Set(),input={}
 const actions=noTargets?'':game.actions.map((k,i)=>`<button data-action="${k}"><small>${i+1}</small>${titles[k]}</button>`).join('')
 document.body.insertAdjacentHTML('beforeend',`<style>
 #arena{font:700 14px system-ui;position:fixed;inset:0;pointer-events:none}
 #arena button,#tuning{pointer-events:auto}
 #arena button,#tuning,#scoreboard,#arenaHelp{background:#132142ec;border:1px solid #ffffff30;border-radius:16px;box-shadow:0 3px 10px #17195424}
 #arena button{cursor:pointer;touch-action:none;user-select:none;min-width:42px;margin:2px}
 #arena button:hover{background:#293c66}
 #arena button[aria-pressed=true]{background:#ffe079;color:#181f42}
 #arena small{color:inherit;font-size:10px;margin:0;opacity:.8}
 #arena header,#arrows{display:flex;justify-content:space-between;padding:12px;align-items:start}
 #scoreboard{padding:10px 16px;font-size:18px;color:#ffe079}
 #scoreboard small{display:block;letter-spacing:2px;color:white;margin-bottom:3px}
 #scoreboard strong{color:#ff96ac}
 #arena #tuning button{font-size:13px;height:36px;min-width:26%;padding:0 10px}
 #tuning label{display:block;margin:8px 6px 0}
 #tuning input{display:block;width:100%;margin:6px 0;accent-color:#ffe079}
 #tuning{overscroll-behavior:contain;touch-action:pan-y}
 #arena button small{display:block}
 #arena header>div:last-child{white-space:nowrap}
 #tuning{position:absolute;right:14px;top:68px;width:min(300px,92vw);max-height:65vh;overflow:auto;padding:14px;z-index:3}
 #tuning summary{cursor:pointer;padding:6px;color:#95fff1}#tuning span{float:right}
 #arena footer{position:absolute;bottom:14px;width:100%;text-align:center}
 #arena footer button{min-width:72px;height:54px}
 #arenaHelp{display:inline-block;padding:8px 14px;margin-bottom:7px}
 #arrows{display:none}
 @media(pointer:coarse),(max-width:680px){
 #arrows{display:flex;position:absolute;bottom:105px;width:100%;align-items:end;text-align:center;padding:5px}
 #lift{max-width:46%}
 #arena footer button{font-size:12px;min-width:0;width:15%;padding:0}
 #arena header{padding:5px}#arena header button{padding:0 9px;font-size:13px}#arrows button{padding:0 10px;min-height:44px}#scoreboard{font-size:14px;padding:8px}
 #arenaHelp{font-size:12px}
 }
 </style>
 <div id="arena"><header><div id="scoreboard"><small>${title.toUpperCase()}</small><b></b></div>
 <div><button id="tune">Tune</button><button id="again">Reset</button></div></header>
 <section id="tuning" hidden></section>
 <div id="arrows"><div><button data-key="w">↑</button><br><button data-key="a">←</button><button data-key="s">↓</button><button data-key="d">→</button></div><div id="lift"><button data-key=" ">Rise</button><button data-key="shift">Dive</button><br><button data-key="g">Glide</button><button data-key="x">Dash</button></div></div>
 <footer><div id="arenaHelp"></div><div>${actions}<button id="fly"><small>F</small>Fly</button></div></footer></div>`)
 $('#tune').hidden=noTargets&&!flight&&!game.bots.length
 $('#tune').onclick=()=>{$('#tuning').hidden=!$('#tuning').hidden}
 const tuneBot=botControls(game,config)
 for(const [key,params] of Object.entries(game.settings)){
  if(noTargets&&key!=='flight')continue
  const block=document.createElement('details')
  block.innerHTML='<summary>'+titles[key]+'</summary>'
  block.open=!game.bots.length&&key===game.action
  for(const [param,[v,min,max,step]] of Object.entries(params)){
   const label=document.createElement('label')
   label.innerHTML=`${param}<span>${v}</span><input type="range" min="${min}" max="${max}" step="${step}" value="${v}">`
   label.lastChild.oninput=e=>label.firstElementChild.textContent=game.tune(key,param,+e.target.value)
   block.append(label)
  }
  $('#tuning').append(block)
 }
 let agent=null
 const buttons=[...document.querySelectorAll('[data-action]')]
 function press(key){
  agent=null;keys.add(key)
  if(key==='j')input.cast=true
  if(key===' '&&jump)input.jump=true
  if(key==='x'&&dash)input.dash=true
 }
 function hold(el,key){
  el.onpointerdown=e=>{if(rules?.paused)return;el.setPointerCapture(e.pointerId);press(key)}
  el.onlostpointercapture=()=>keys.delete(key)
 }
 for(const b of document.querySelectorAll('[data-key]'))hold(b,b.dataset.key)
 if(!noTargets)hold(canvas,'j')
 for(const b of buttons)b.onclick=()=>{agent=null;input.select=b.dataset.action;input.cast=true}
 $('#fly').hidden=!flight
 $('#fly').onclick=()=>{if(rules?.paused)return;agent=null;input.toggle=true}
 function clear(){agent=null;keys.clear();Object.assign(input,{cast:false,toggle:false,jump:false,dash:false,select:null})}
 function reset(){clear();session.reset()}
 const drawRules=rules&&worldUI(rules,reset)
 $('#again').onclick=reset
 window.onkeydown=e=>{
  if(rules?.paused||e.defaultPrevented)return
  const k=e.key.toLowerCase()
  if(noTargets&&'j12345'.includes(k))return
  if(!['w','a','s','d','j',' ','shift','f','r','1','2','3','4','5','x','g'].includes(k))return
  if(k==='g'&&!glide||k==='x'&&!dash||(k==='f'||k==='shift')&&!flight||k===' '&&!jump&&!flight)return
  e.preventDefault()
  if(e.repeat)return
  press(k)
  if(k==='f')input.toggle=true
  if(k==='r')reset()
  if(game.actions[+k-1])input.select=game.actions[+k-1]
 }
 window.onkeyup=e=>keys.delete(e.key.toLowerCase())
 window.onblur=clear
 window.reelGame={tuneBot,observe:session.observe,reset,tune:game.tune,
  action:session.action,actBoard:session.actBoard,act(a){
   if(typeof a==='string'||Number.isInteger(a))return session.actBoard(a)
   if(!rules?.paused)agent={...a}}}
 const held=k=>Number(keys.has(k))
 return {
  tick(){
   if(rules?.paused){clear();session.tick();return}
   const state=agent||input
   if(!agent)Object.assign(input,{
    x:held('d')-held('a'),z:held('s')-held('w'),rise:flight?held(' ')-held('shift'):0,
    jump:input.jump||jump&&keys.has(' '),glide:glide&&keys.has('g'),dash:input.dash||dash&&keys.has('x'),
    cast:input.cast||keys.has('j')
   })
   session.tick(state,!agent)
   if(rules?.paused)clear()
   if(!agent||!moves.size)state.toggle=false
   input.jump=input.dash=input.cast=false;input.select=null
  },
  draw(){
   drawRules?.()
   const s=session.observe(),f=s.player.flying
   const score=$('#scoreboard b')
   const label=noTargets?s.player.y.toFixed(1)+' m · '+s.elapsed.toFixed(1)+'s':race?team+' '+s.score+' &nbsp; <strong>Rival '+s.enemyScore+'</strong>':'◆ '+s.score+' / '+s.targets.length+' · '+s.elapsed.toFixed(1)+'s'
   if(label!==score.dataset.label){score.dataset.label=label;score.innerHTML=label}
   for(const b of buttons)b.setAttribute('aria-pressed',b.dataset.action===s.action)
   $('#fly').setAttribute('aria-pressed',f);$('#fly').lastChild.textContent=f?'Land':'Fly'
   const lift=$('#lift [data-key=" "]')
   lift.hidden=!f&&!jump
   lift.textContent=f?'Rise':'Jump'
   $('#lift [data-key="shift"]').hidden=!f
   $('#lift [data-key="g"]').hidden=f||!glide
   $('#lift [data-key="x"]').hidden=!dash
   $('#lift').hidden=!f&&!jump&&!glide&&!dash
   const touch=matchMedia('(pointer:coarse),(max-width:680px)').matches
   let hint
   if(noTargets||rules&&s.targets.every(t=>t.lit)){
    if(f)hint=touch?'← → turn · ↑ ↓ fly · Rise / Dive':'A/D turn · W/S fly · Space rise · Shift dive · F land'
    else hint=touch?'Use the arrows to move'+(flight?' · Tap Fly':''):'WASD move'+(flight?' · F fly':'')
   }else if(s.finished){
    const outcome=race?(s.tie?'Tie!':s.won?'You won!':'Rival won!'):'All crystals lit!'
    hint=outcome+' · '+s.elapsed.toFixed(1)+'s · Reset to play again'
   }else if(!s.started&&race){
    hint='Light more crystals than your rival · '+(touch?'Tap a spell':'Hold J to cast')
   }else if(f){
    const guide=view.guidance(s.guidance)
    hint=(guide?guide+' · ':'')+(touch?'← → turn · ↑ ↓ fly':'A/D turn · W/S fly · Space rise · Shift dive · J cast · F land')
   }else if(s.guidance){
    hint=s.guidance==='Fly higher'&&!touch?'F fly · Space rise':s.guidance
   }else if(touch)hint='Tap a spell to light the nearest crystal'
   else hint='WASD move · J or click to light crystals'+(game.settings.flight?' · F fly':'')
   if(!touch&&(noTargets||!s.finished)){
    if(!f&&hints.length)hint+=' · '+hints.join(' · ')
    if(f&&dash)hint+=' · X dash'
   }
   $('#arenaHelp').textContent=hint
  }
 }
}

export function playArena(config,shapes,modelGroups){
 const scene=new T.Scene(),camera=new T.PerspectiveCamera(57,1,.05,320)
 const sound=cityAudio({music:false,cuesMap:config.Cues})
 for(const name of ['pointerdown','keydown'])window.addEventListener(name,()=>sound.unlock(),{once:true,capture:true})
 const session=arenaSession(config,camera,(name,level=1,source)=>{
  const pan=source?new T.Vector3(source.x,source.y,source.z).project(camera).x:0
  sound.cue(name,level,T.MathUtils.clamp(pan,-.8,.8))
 },sound.beat)
 const {game,view,rules}=session
 const renderer=new T.WebGLRenderer({antialias:true})
 renderer.shadowMap.enabled=true
 $('nav')?.remove();$('output')?.remove();document.body.prepend(renderer.domElement)
 const ui=controls(session,renderer.domElement,config)
 island(scene,config.Seed,Infinity)
 const models=modelGroups(shapes,game),body=models[game.entities.find(e=>e.role==='player').id]
 for(const m of models)scene.add(m)
 const ring=new T.TorusGeometry(1,.036,6,48)
 const gem=new T.OctahedronGeometry(.21)
 const mats=Object.fromEntries(Object.entries(colors).map(([k,color])=>[k,new T.MeshBasicMaterial({color})]))
 // The same rig reads poses from local, external and bot inputs.
 function rig(actor,model){
  const limbs=bindLimbs(model),wing=canopy(actor.team==='ally')
  model.add(wing)
  if(actor.team){
   const marker=new T.Mesh(gem,mats[actor.team])
   marker.position.y=actor.h+.39
   marker.scale.setScalar(.72)
   model.add(marker)
  }
  return dt=>{
   model.position.copy(actor);model.rotation.set(0,actor.yaw,actor.bank,'ZXY')
   wing.visible=actor.flying||!!actor.gliding
   for(const l of limbs){
    const angle=wing.visible?(l.arm?-2.86:.43):actor.moving?Math.sin(actor.step)*l.sign*(l.arm?-.37:.51):0
    l.joint.rotation.x=T.MathUtils.damp(l.joint.rotation.x,angle,21,dt)
   }
  }
 }
 const rigs=[rig(game.player,body),...game.bots.map(b=>rig(b,models[b.id]))]
 const halos=game.targets.map(t=>{
  const halo=new T.Mesh(ring,mats.pulse)
  halo.position.copy(t);scene.add(halo)
  return halo
 })
 const visuals=new Map()
 function effects(){
  for(const [e,m] of visuals)if(!game.effects.includes(e)){scene.remove(m);visuals.delete(e)}
  for(const e of game.effects){
   let m=visuals.get(e)
   if(!m){
    m=new T.Mesh(['burst','swipe'].includes(e.kind)?ring:gem,e.team==='enemy'?mats.enemy:mats[e.kind])
    scene.add(m);visuals.set(e,m)
   }
   m.position.copy(e)
   if(e.kind==='swipe'){m.rotation.x=Math.PI/2;m.scale.setScalar(e.r*Math.sqrt(e.age/e.duration))}
   else if(e.kind==='burst'){m.quaternion.copy(camera.quaternion);m.scale.setScalar(2*e.age/e.duration)}
   else {m.rotation.z=e.age*15;m.scale.set(e.kind==='star'?2.6:1,1,1)}
  }
 }
 function resize(){
  renderer.setPixelRatio(Math.min(1.5,devicePixelRatio));renderer.setSize(innerWidth,innerHeight)
  camera.aspect=innerWidth/innerHeight;camera.updateProjectionMatrix()
 }
 window.onresize=resize;resize()
 let last=performance.now(),acc=0
 function frame(ms){
  const dt=Math.min(.1,(ms-last)/1000);last=ms;acc+=dt
  while(acc>=STEP){ui.tick();acc-=STEP}
  for(const update of rigs)update(dt)
  const p=game.player
  const moving=!rules?.paused&&p.moving
  sound.update(dt,{walking:moving&&!p.flying&&p.y===0,flying:!rules?.paused&&(p.flying||p.gliding),speed:moving?(p.flying?game.settings.flight.speed[0]:config.Speed):0})
  view.pose(body)
  view.update(dt)
  const lock=game.lock()
  game.targets.forEach((t,i)=>{
   const m=models[t.id],halo=halos[i]
   m.visible=halo.visible=!t.lit
   m.rotation.y=ms*.002;m.position.y=t.y-t.h/2+.1*Math.sin(ms*.003+i)
   halo.quaternion.copy(camera.quaternion)
   halo.material=t===lock?mats.star:mats.pulse
   halo.scale.setScalar(t===lock?.76+.06*Math.sin(ms*.005):.58)
  })
  effects();ui.draw();renderer.render(scene,camera);requestAnimationFrame(frame)
 }
 requestAnimationFrame(frame)
}
