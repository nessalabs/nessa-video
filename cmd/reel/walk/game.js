import {worldUI} from './rules/world-ui.js'
import {windBindings} from './wind.js'
import {wheelRig} from './wheels.js'
import {playArena} from './arena.js'
import {vehicleView,isBike,chaseCamera} from './camera-rig.js'
import {cityAudio} from './city-audio.js'
import {handlingPanel} from './handling-panel.js'
import {playCity} from './city.js'
import {expeditionLand} from './expedition-land.js'
import {expedition} from './expedition.js'
import {canopy} from './canopy.js'
import {goalPanel} from './goal-panel.js'
import {bindLimbs} from './rig.js'
import * as T from 'three'
import {island} from './island'
import {meadow} from './meadow'
import {makeGame} from './game-logic'
import {act as parkour} from './parkour.mjs'
import {act as driver} from './driver.mjs'
import {playDuel} from './duel.js'

const vec=(...v)=>new T.Vector3(...v)
const $=s=>document.querySelector(s)
const material=color=>new T.MeshStandardMaterial({color,roughness:.79})
function modelGroups(shapes,game){
 const entries=[]
 for(const {P,N,I,T:rows,Labels,IDs} of shapes){
  const geo=new T.BufferGeometry()
  geo.setAttribute('position',new T.Float32BufferAttribute(P,3))
  geo.setAttribute('normal',new T.Float32BufferAttribute(N,3))
  geo.setIndex(I.flat())
  rows.forEach((a,i)=>{
    const m=new T.Matrix4().fromArray([...a.slice(0,3),0,...a.slice(3,6),0,...a.slice(6,9),0,...a.slice(9,12),1])
    const mesh=new T.Mesh(geo,material(new T.Color().setRGB(a[12]/255,a[13]/255,a[14]/255,T.SRGBColorSpace)))
    mesh.material.side=T.DoubleSide;mesh.castShadow=mesh.receiveShadow=true
    mesh.applyMatrix4(m);mesh.name=Labels[i]
    entries[IDs[i]]=mesh
  })
 }
 return game.entities.map(e=>{
  const meta=window.view.game.Entities[e.id]
  const g=new T.Group()
  g.position.set(e.x,e.y,e.z)
  for(const o of entries.slice(meta.First,meta.First+meta.Count)){
   if(o){o.position.sub(g.position);g.add(o)}
  }
  return g
 })
}
function hero(model,side,glide){
 const group=side?model.clone():model
 const limbs=bindLimbs(group)
 if(side)group.traverse(o=>{if(o.material){o.material=o.material.clone();o.material.color.lerp(new T.Color(0x29c7ef),.46)}})
 const wing=glide?canopy(side):null
 if(wing)group.add(wing)
 const line=new T.Mesh(new T.CylinderGeometry(.035,.035,1,9),material(0x573121))
 const marker=new T.Mesh(new T.OctahedronGeometry(.14),material(side?0x00e0ff:0xffc527))
 const shade=new T.Mesh(new T.CircleGeometry(.4,24),new T.MeshBasicMaterial({color:0x381a48,transparent:true,opacity:.18,depthWrite:false}))
 shade.rotation.x=-Math.PI/2
 const root=new T.Group()
 root.add(group,line,marker,shade)
 return {root,update(a,show,dt){
  root.visible=show
  if(!show)return
  group.position.set(a.x,a.y,a.z);group.rotation.y=a.yaw
  const climb=a.mode==='ladder',swing=a.mode==='swing',drive=a.mode==='drive'
  if(wing)wing.visible=a.gliding
  const riding=isBike(a.car)
  group.visible=!drive||riding
  if(riding){
   group.position.x-=.19*Math.sin(a.yaw);group.position.z-=.19*Math.cos(a.yaw)
   group.position.y+=.09
  }
  marker.visible=!drive&&!!side;marker.position.set(a.x,a.y+2.28,a.z)
  shade.visible=!drive&&a.y<.38;shade.position.set(a.x,.029,a.z)
  for(const l of limbs){
   const wave=Math.sin(a.step)*(l.arm?-1:1)*l.sign
   const angle=riding?(l.arm?-1.02:-.43):a.gliding?(l.arm?-2.86:.43):swing?(l.arm?-2.73:.4):climb?(l.arm?-2+wave*.67:-.46+wave*.41):!a.ground?(l.arm?-.82:.36*l.sign):wave*(l.arm?.36:.61)*a.gait
   l.joint.rotation.x=T.MathUtils.damp(l.joint.rotation.x,angle,swing?28:19,dt)
  }
  line.visible=swing
  if(swing){
   const end=vec(a.x,a.y+1.49,a.z-.15),top=vec(a.hold.x,a.hold.y+a.hold.h-.16,a.hold.z)
   const diff=top.clone().sub(end)
   line.position.copy(end).lerp(top,.5);line.scale.y=diff.length()
   line.quaternion.setFromUnitVectors(vec(0,1,0),diff.normalize())
  }
 }}
}

function checkpointHint(a,next,touch){
 const dx=next.x-a.x,dz=next.z-a.z
 const name=next.tag.replace(/[-_]/g,' ')
 let action=next.role==='platform'?'Land on':next.role==='pickup'?'Collect':'Cross'
 if(a.car&&next.role==='finish'){
  const behind=dx*Math.sin(a.yaw)+dz*Math.cos(a.yaw)<0
  action=behind?(touch?'▼ Reverse to':'S · Reverse to'):(touch?'▲ Drive to':'W · Drive to')
 }
 return action+' '+name+' · '+Math.ceil(Math.hypot(dx,dz))+' m'
}

export function playGame(config,shapes){
 if(config.Environment==='arena')return playArena(config,shapes,modelGroups)
 if(config.Environment==='city')return playCity(config,shapes,modelGroups)
 if(config.Environment==='duel')return playDuel(config,shapes,modelGroups)
 const game=makeGame(config),scene=new T.Scene(),camera=new T.PerspectiveCamera(57,1,.05,320)
 const renderer=new T.WebGLRenderer({antialias:true})
 renderer.shadowMap.enabled=true;renderer.shadowMap.type=T.PCFShadowMap
 const canvas=renderer.domElement
 const course=window.view.title||'Reel'
 document.title=course+' · Reel'
 const total=game.stars.length,gates=game.gates.length
 const vehicles=game.entities.filter(e=>e.role==='car')
 const ridesOnly=vehicles.length>0&&vehicles.every(isBike)
 const canUse=vehicles.length||game.entities.some(e=>e.role==='ladder'||e.role==='swing')
 const moves=config.Moves||[]
 const jumpable=!moves.length||moves.includes('jump')
 const glide=moves.length?moves.includes('glide'):!!config.Glide
 const flight=moves.includes('flight'),dash=moves.includes('dash')
 const pad=matchMedia('(pointer:coarse),(max-width:680px)')
 $('nav').remove();$('output').remove()
 document.body.prepend(canvas)
 document.body.insertAdjacentHTML('beforeend',`<style>
 body{background:#79ccfa;font:600 15px system-ui,sans-serif}
 #hud,#goal,#padGame,#help,#toast,#win{position:fixed;z-index:2}
 #hud{inset:15px 16px auto;display:flex;justify-content:space-between;align-items:start;gap:8px;pointer-events:none}
 #hud button,#hud a{pointer-events:auto}
 #score,#help,#toast,.glass,#win{background:#192141e8;box-shadow:0 4px 16px #11254325;border:1px solid #ffffff30;border-radius:16px;padding:10px 14px}
 #score{display:flex;gap:12px;align-items:center;font-weight:850;white-space:nowrap;font-size:17px}
 #score span:first-child,#progress{color:#ffe356}
 #score:has(#progress:not([hidden])){flex-wrap:wrap;font-variant-numeric:tabular-nums;gap:5px 12px;white-space:normal}
 #progress.urgent{color:#ff9788}
 .glass{padding:3px;display:flex;flex-wrap:wrap;justify-content:end;max-width:75vw}
 .glass button,#help button{font-size:13px;min-width:auto;height:34px;background:none;margin:0}
 .glass button:hover{background:#ffffff24}
 #goal{top:76px;left:18px;font-weight:900;text-shadow:0 1px 6px #0c143890;pointer-events:none}
 #help,#toast,#win{bottom:18px;left:50%;transform:translateX(-50%);white-space:nowrap;text-align:center}
 #score[hidden]{display:none}
 #help,#toast,#win{width:max-content;max-width:94vw;white-space:normal;text-wrap:balance}
 #help{font-size:13px;line-height:1.5;padding:9px 14px}
 #toast{bottom:76px;color:#ffeb7c}
 #win{top:50%;bottom:auto;transform:translate(-50%,-50%);padding:26px}
 #win h1{font-size:27px;margin:0}
 #win button,#padGame button{background:#ffcf41;color:#151b37}
 #padGame{display:none}
 @media(pointer:coarse),(max-width:680px){
 #help{display:none}#hud{inset:8px 8px auto}
 #score{padding:8px;font-size:14px;gap:6px}.glass button{padding:0 6px;font-size:12px;height:27px}
 #padGame{display:flex;align-items:end;justify-content:space-between;inset:auto 8px 12px;pointer-events:none}
 #padGame button{pointer-events:auto;margin:2px;font-size:15px;min-width:47px;min-height:47px}
 #padGame div:first-child button{background:#191e44cb;color:white}
 #padGame div{text-align:center}
 #padGame div:first-child{flex-shrink:0}
 #padGame div:last-child{display:flex;flex-wrap:wrap;justify-content:end;max-width:154px}
 #padGame div:last-child button{padding:0 7px}
 #toast{bottom:130px;max-width:94%;white-space:normal;font-size:13px}
 body:has([data-act=toggle]) #toast{bottom:175px}
 #goal{font-size:13px;top:82px}
 #hud:has(#progress:not([hidden])){flex-direction:column-reverse;gap:4px}
 #hud:has(#progress:not([hidden])) .glass{max-width:100%}
 #hud:has(#progress:not([hidden]))+#goal{display:none}
 }
 </style>
 <div id="hud"><div id="score"><span id="count"></span><span id="gate"></span><span id="progress" hidden></span></div><div class="glass">
 <button id="env">Island</button><button id="buddy">Buddy</button><button id="demo">Watch agents</button><button id="reset">Reset</button></div></div>
 <div id="goal"></div><div id="toast"></div><div id="help">WASD Move${jumpable?' · Space Jump':''}${flight?' · F Fly':''}${glide?' · Hold G to glide':''}${dash?' · X Dash':''}${canUse?' · E Interact':''} · Drag Look · R Reset</div>
 <div id="padGame"><div><button data-act="forward">▲</button><br><button data-act="left">◀</button><button data-act="back">▼</button><button data-act="right">▶</button></div><div>
 ${flight?'<button data-act="toggle">Fly</button><button data-act="brake" hidden>Down</button>':''}
 ${glide?'<button data-act="glide">Glide</button>':''}
 ${dash?'<button data-act="dash">Dash</button>':''}
 <button data-act="use">Use</button><button data-act="jump">Jump</button></div></div>
 <div id="win" hidden><h1>Course complete!</h1><p></p><button id="again">Play again</button></div>`)
 const drawRules=game.ruleControls&&worldUI(game.ruleControls,()=>reset())
 const initial=game.progress,route=initial?.total
 const showProgress=route||initial?.lives!=null||(!drawRules&&initial?.remaining!=null)
 const checkpoints=new Map(game.entities.filter(e=>e.tag).map(e=>[e.tag,e]))
 $('#score').hidden=!total&&!gates&&!showProgress
 $('#count').hidden=!total||!!route
 $('#gate').hidden=!gates||!!route
 $('#progress').hidden=!showProgress
 $('[data-act=use]').hidden=!canUse
 const models=modelGroups(shapes,game)
 const wind=windBindings(models,config)
 const wheels=models.map((m,i)=>game.entities[i].role==='car'?wheelRig(m):null)
 const player=game.entities.find(e=>e.role==='player')
 const team=[hero(models[player.id].clone(),0,glide),hero(models[player.id],1,glide)]
 for(const c of team)scene.add(c.root)
 for(const e of game.entities)if(e!==player)scene.add(models[e.id])
 const road=game.entities.find(e=>e.role==='car')?.x??Infinity
 const exploring=config.Environment==='expedition'
 let scenery,followCar
 const terrain=new T.Group();scene.add(terrain)
 const environments=['island','meadow','sunset']
 const requested=new URLSearchParams(location.search).get('env')||config.Environment
 let environment=environments.includes(requested)?requested:'island'
 function build(){
  terrain.traverse(o=>{o.geometry?.dispose();o.material?.dispose();o.shadow?.dispose()})
  terrain.clear()
  const sky=new T.Scene()
  if(exploring)scenery=expeditionLand(sky,config.Seed)
  else (environment==='meadow'?meadow:island)(sky,config.Seed,road,environment==='sunset')
  const obstacles=sky.userData.obstacles||[]
  game.setTerrain(obstacles)
  followCar=chaseCamera(obstacles)
  scene.fog=sky.fog;scene.background=sky.background||new T.Color(0x8dd4ff)
  terrain.add(...sky.children.slice())
  $('#env').textContent=environment[0].toUpperCase()+environment.slice(1)
 }
 build()
 const sound=cityAudio({music:false,pairs:config.Impacts,cuesMap:config.Cues})
 const trip=exploring?expedition(game,scene,sound):null
 $('#env').onclick=()=>{if(game.paused)return;environment=environments[(environments.indexOf(environment)+1)%environments.length];build()}
 if(Number.isFinite(road)&&!location.search.includes('replay=1')){
  handlingPanel($('.glass'),profile=>game.handling[trip?.guest?1:0]=profile,sound)
 }
 const orbit=vehicleView(),walkHelp=$('#help').textContent
 let looking=false
 for(const name of ['pointerdown','keydown'])window.addEventListener(name,()=>sound.unlock(),{once:true,capture:true})
 game.onBeat=sound.beat
 game.onCue=(name,id,level=1)=>{
  const shared=name==='finish'||name==='pickup'
  if(id===0||shared)sound.cue(name,level)
  if(id===1||shared)trip?.cue(name,level)
 }
 game.onImpact=(e,id)=>{if(id===0)sound.impact(e);else trip?.impact(e)}
 let lastMode
 function controls({car,mode,flying}){
  lastMode=flying?'flight':mode
  const driving=!!car,bike=isBike(car)
  $('#help').textContent=driving?'W/S Gas / reverse · A/D Steer · Space Brake · Drag Look · E '+(bike?'Dismount':'Exit'):flying?'WASD Move · Space Rise · Shift Descend · F Stop flying'+(dash?' · X Dash':'')+' · Drag Look · R Reset':walkHelp
  $('[data-act=jump]').textContent=driving?'Brake':flying?'Up':'Jump'
  $('[data-act=jump]').hidden=mode==='foot'&&!jumpable&&!flying
  $('[data-act=use]').textContent=bike?'Dismount':driving?'Exit':'Use'
  if(glide)$('[data-act=glide]').hidden=mode!=='foot'||!!flying
  if(dash)$('[data-act=dash]').hidden=mode!=='foot'
  if(flight){
   $('[data-act=toggle]').hidden=mode!=='foot'
   $('[data-act=toggle]').textContent=flying?'Stop':'Fly'
   $('[data-act=brake]').hidden=!flying
  }
 }
 let autoDrive=false,input={},pressed={},demo=false,viewAngle=0,tilt=exploring?.19:.38,cameraReset=true,external=false
 game.onPause=()=>{input={};pressed={};looking=false}
 const keys={w:'forward',a:'left',s:'back',d:'right',arrowleft:'left',arrowright:'right',arrowup:'forward',arrowdown:'back',' ':'jump',e:'use',shift:'brake',g:'glide',f:flight?'toggle':null,x:dash?'dash':null}
 function reset(automated=false){
  if(trip?.guest)return
  orbit.reset();game.reset();controls(game.actors[0]);autoDrive=false;demo=automated;viewAngle=0;tilt=exploring?.19:.38;input={};pressed={};cameraReset=true;external=false
  game.buddy(automated?'agent':'follow');trip?.reset()
  $('#demo').textContent=automated?'Take over':'Watch agents'
  spawnId=undefined;recoveredUntil=0
  $('#win').hidden=true
 }
 $('#demo').hidden=!config.Entities.some(e=>e.Name==='swing-frame')||!Number.isFinite(road)
 $('#demo').onclick=()=>reset(!demo)
 $('#reset').onclick=$('#again').onclick=()=>reset()
 $('#buddy').title='Switch between Buddy, Driver and Solo'
 $('#buddy').onclick=()=>{
  if(demo||game.paused)return
  if(trip){game.buddy(game.companion==='follow'?'off':'follow');return}
  autoDrive=Number.isFinite(road)&&game.companion==='follow'
  game.buddy(autoDrive?'agent':game.companion!=='off'?'off':'follow')
 }
 function press(k,v){
  if(!k||game.paused)return
  if(demo&&v)reset()
  if(v){
   external=false
   if(moves.length&&['jump','toggle','dash'].includes(k))pressed[k]=true
  }
  input[k]=v
 }
 window.onkeydown=e=>{
  if(e.defaultPrevented||e.repeat&&moves.length)return
  const key=e.key.toLowerCase()
  if(key==='r'){reset();return}
  if(!game.paused&&keys[key]){e.preventDefault();press(keys[key],true)}
 }
 window.onkeyup=e=>press(keys[e.key.toLowerCase()],false)
 window.onblur=()=>{input={};pressed={}}
 for(const b of document.querySelectorAll('[data-act]')){
  b.onpointerdown=e=>{b.setPointerCapture(e.pointerId);press(b.dataset.act,true)}
  b.onlostpointercapture=()=>press(b.dataset.act,false)
 }
 let x,y
 canvas.onlostpointercapture=()=>looking=false
 canvas.onpointerdown=e=>{if(game.paused)return;looking=true;canvas.setPointerCapture(e.pointerId);x=e.clientX;y=e.clientY}
 canvas.onpointermove=e=>{
  if(game.paused||!canvas.hasPointerCapture(e.pointerId))return
  orbit.look();viewAngle-=(e.clientX-x)*.006;tilt=T.MathUtils.clamp(tilt+(e.clientY-y)*.004,.13,1.1)
  x=e.clientX;y=e.clientY
 }
 function resize(){
  renderer.setPixelRatio(Math.min(1.5,devicePixelRatio));renderer.setSize(innerWidth,innerHeight)
  camera.aspect=innerWidth/innerHeight;camera.fov=camera.aspect<.85?72:57;camera.updateProjectionMatrix()
 }
 window.onresize=resize;resize()
 // IDs are authored, independent of mesh names and the order of instances.
 let tracked=null
 function follow(id){
  const index=id?config.Entities.findIndex(e=>e.ID===id):-1
  if(id&&index<0)throw Error('Unknown camera target '+id)
  tracked=index<0||index===player.id?null:game.entities[index]
  cameraReset=true
 }
 follow(config.Follow)
 // Same input path for a human, a controller in the page or a local browser agent.
 function intent(id,verb,target,toward){
  if(game.paused)return false
  if(demo)reset()
  trip?.manual()
  const result=game.intent(id,verb,target,toward)
  if(id===0){external=true;pressed={}}
  else autoDrive=false
  return result
 }
 window.reelGame=Object.freeze({intent,follow,action:game.action,actBoard:game.actBoard,view:()=>({yaw:viewAngle,tilt,vehicle:game.actors[trip?.guest?1:0].car?.tag}),tuneSound:values=>sound.tune(values),observe:game.observe,reset:()=>reset(),say(text){trip?.message(String(text).slice(0,120))},act(id,action){
   if(id&&typeof id==='object'&&action===undefined){action=id;id=0}
   if(typeof id==='string'||Number.isInteger(id)&&action===undefined)return game.actBoard(id)
   if(typeof action==='string')return game.actBoard(action)
   if(game.paused)return;trip?.manual();if(demo)reset();if(id===0){external=true;pressed={}};if(id===1)autoDrive=false;game.input(id,action)},buddy(mode){if(game.paused)return;autoDrive=false;game.buddy(mode)}})
 if(new URLSearchParams(location.search).has('goals'))goalPanel(window.reelGame)
 function localInput(){
  if(moves.length){
   // Preserve a tap that began and ended between two animation frames.
   const state={...input,...pressed}
   pressed={}
   return state
  }
  if(!trip||game.actors[+trip.guest].car)return input
  const x=Number(!!input.right)-Number(!!input.left),z=Number(!!input.back)-Number(!!input.forward)
  const c=Math.cos(viewAngle),s=Math.sin(viewAngle)
  const dx=c*x+s*z,dz=c*z-s*x
  return {...input,left:Math.max(0,-dx),right:Math.max(0,dx),forward:Math.max(0,-dz),back:Math.max(0,dz)}
 }
 const replay=trip&&!trip.guest&&location.search.includes('replay=1')&&window.expeditionRun
 let packet=0
 if(replay){
  game.buddy('agent')
  for(const id of ['buddy','share','scout','reset','again'])$('#'+id).hidden=true
  $('#help').textContent='Agent replay · Move to take over'
  window.addEventListener('keydown',()=>location.replace(location.pathname),{once:true})
 }
 const dt=1/120
 const focus=vec()
 let previous=0,acc=0,spawnId,recoveredUntil=0
 function render(t){
  const delta=Math.min(.1,(t-previous)/1000);previous=t
  if(!trip?.guest)acc+=delta*(demo?.6:1)
  while(acc>=dt){
   if(game.paused){game.tick(dt);acc-=dt;continue}
   if(replay){
    const row=replay[packet]
    // The original commands are unchanged. Wait for both players to clear
    // each leg if a new obstacle made the recorded route longer.
    const ready=!packet||replay[packet-1].commands.every(tag=>tag==='wait'||game.entities.find(e=>e.tag===tag)?.done)
    if(row&&ready&&game.elapsed+dt*.5>=row.time&&!game.won){
     row.commands.forEach((tag,i)=>{if(tag!=='wait')game.intent(i,'goTo',tag)})
     packet++
    }
   }else if(!demo&&!external)game.input(0,localInput())
   if((demo||autoDrive)&&!game.won){
    const state=game.controlsView()
    if(demo)game.input(0,parkour(state))
    game.input(1,driver(state))
   }
   game.tick(dt);acc-=dt
  }
  const a=game.actors[trip?.guest?1:0],driving=!!a.car
  for(const e of game.entities){
   const obj=models[e.id]
   if(game.loose.includes(e))obj.position.set(e.x,e.y,e.z);if(e.role==='car'){obj.position.set(e.x,e.y,e.z);obj.rotation.y=e.yaw;wheels[e.id].follow(e)}
   if(e.role==='pickup'){obj.visible=!e.done;obj.rotation.y=t*.002;obj.position.y=e.y+Math.sin(t*.004+e.id)*.105}
  }
  team.forEach((g,i)=>g.update(game.actors[i],!i||game.companion!=='off',delta))
  const view=orbit.update(a.car,viewAngle,tilt,delta,looking,.3)
  sound.update(delta,{driving,bike:view.bike,speed:a.car?.speed??Math.hypot(a.vx,a.vz),gliding:a.gliding,walking:!!a.gait})
  if(!tracked){
   viewAngle=view.yaw;tilt=view.tilt
   if(view.switched)cameraReset=true
  }
  if(!replay&&(view.switched||lastMode!==(a.flying?'flight':a.mode)))controls(a)
  const subject=tracked||a
  const chase=tracked?tracked.role==='car':driving
  if(replay&&!chase)viewAngle+=Math.atan2(Math.sin(a.yaw-Math.PI-viewAngle),Math.cos(a.yaw-Math.PI-viewAngle))*(1-Math.exp(-4*delta))
  const angle=viewAngle,distance=demo?11:6.6
  const aim=vec(subject.x,subject.y+(tracked?tracked.h*.5:1.05),subject.z)
  if(tracked?.role==='pickup')aim.y+=models[tracked.id].position.y-tracked.y
  if(chase){
   followCar(camera,aim,subject.yaw+viewAngle-Math.PI,tilt,isBike(tracked||a.car),delta,cameraReset)
  }else{
   if(demo&&!tracked&&!config.Follow)aim.x=1.1
   const eye=vec(Math.sin(angle)*distance*Math.cos(tilt),distance*Math.sin(tilt)+.85,Math.cos(angle)*distance*Math.cos(tilt)).add(aim)
   camera.position.lerp(eye,cameraReset?1:1-Math.exp(-12*delta))
   focus.lerp(aim,cameraReset?1:1-Math.exp(-12*delta))
   camera.lookAt(focus.x-Math.sin(angle)*1.75,focus.y-.12,focus.z-Math.cos(angle)*1.75)
  }
  cameraReset=false
  const count=game.stars.filter(e=>e.done).length,finish=game.gates.every(e=>e.done)
  if(total)$('#count').textContent='★ '+count+' / '+total
  if(gates)$('#gate').textContent=finish?'✓':total?'⚑':gates===1?'⚑ Finish':'⚑ '+game.gates.filter(g=>g.done).length+' / '+gates
  drawRules?.()
  const progress=game.progress
  if(showProgress){
   const {lap,laps,index,total,remaining,lives}=progress
   const stats=[]
   if(laps>1)stats.push('Lap '+lap+'/'+laps)
   if(total)stats.push('⚑ '+index+'/'+total)
   if(lives!=null)stats.push('♥ '+lives)
   if(!drawRules&&remaining!=null)stats.push(Math.ceil(remaining)+' s')
   $('#progress').textContent=stats.join(' · ')
   $('#progress').classList.toggle('urgent',!drawRules&&remaining!=null&&remaining<=5)
  }
  $('#buddy').disabled=demo||game.paused
  $('#buddy').textContent=autoDrive?'Driver':game.companion==='off'?'Solo':game.companion==='agent'?'Agent':'Buddy'
  $('#goal').textContent=demo?'Two agents · Team run':driving?Math.round(Math.abs(a.car.speed)*3.6)+' km/h':game.companion==='follow'?course+'  /  CO-OP':course
  const target=game.interaction(a)
  const use=pad.matches?'Use':'E',jump=pad.matches?'Jump':'Space'
  const through=!vehicles.length?'Cross':(driving?isBike(a.car):ridesOnly)?'Ride through':'Drive through'
  const gateGoal=through+(gates===1?' the finish gate':' the remaining gates')
  const vehiclePrompt=pad.matches?(isBike(a.car)?'Ride · Tap Dismount to get off':'Drive · Tap Exit to get out'):(isBike(a.car)?'Ride · E to dismount':'Drive · E to exit')
  if(progress&&a.spawnId!==spawnId){
   if(spawnId!=null)recoveredUntil=t+950
   spawnId=a.spawnId
  }
  const next=checkpoints.get(progress?.next)
  let hint=''
  if(demo)hint='Watch the jumper and the driver'
  else if(driving&&next)hint=checkpointHint(a,next,pad.matches)
  else if(driving)hint=!finish&&count===total?gateGoal:count<total?'Collect the remaining stars':vehiclePrompt
  else if(a.mode==='ladder')hint='Up · Climb / '+jump+' · Leap'
  else if(a.mode==='swing')hint=jump+' · Release'
  else if(target){
   const action=target.role==='car'?(isBike(target)?'Ride bike':'Drive'):target.role==='ladder'?'Climb':'Grab rope'
   hint=use+' · '+action
  }else if(next)hint=checkpointHint(a,next,pad.matches)
  else if(count<total)hint=count?'Find the remaining stars':total===1?'Collect the star':'Collect the stars'
  else if(!finish)hint=gateGoal
  if(t<recoveredUntil)hint=Object.values(input).some(Boolean)?'Recovered · Release controls':'Recovered'
  $('#toast').textContent=hint
  $('#toast').hidden=game.won||game.failed||(!trip&&!hint&&!a.obstruction)
  if(!drawRules&&(game.won||game.failed)&&$('#win').hidden){
   $('#win').hidden=false
   $('#win h1').textContent=game.failed?(progress?.lives===0?'Out of lives':progress?.remaining===0?'Time’s up!':'Course failed'):'Course complete!'
   $('#again').textContent=game.failed?'Try again':'Play again'
   $('#win p').textContent=(total?count+(count===1?' star · ':' stars · '):'')+(progress?.time??game.elapsed).toFixed(2)+' s'+(demo?' · Team run':'')
  }
  wind(trip?.guest?trip.time:game.elapsed)
  if(typeof scenery==='function')scenery(t/1000)
  trip?.update(delta,localInput(),angle,vehiclePrompt)
  if(a.obstruction&&!demo)$('#toast').textContent=game.feedback(a.id).text
  renderer.render(scene,camera);requestAnimationFrame(render)
 }
 requestAnimationFrame(render)
}
