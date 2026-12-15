import {tuneDrive} from './drive.js'
import {connect} from './room.js'
import * as T from 'three'
const $=s=>document.querySelector(s)
const actorFields='x y z yaw ground mode gait step gliding spawnId'.split(' ')
const carFields='x y z yaw speed driver'.split(' ')
const select=(obj,keys)=>Object.fromEntries(keys.map(k=>[k,obj[k]]))
const distance=(a,b)=>Math.hypot(a.x-b.x,a.z-b.z)
const label=b=>(b.tag||b.name).replaceAll('-',' ')

// A reset or late join is a discontinuity, even across a short distance.
export function syncPose(obj,data,fields,mix,snap){
 if(!data)return
 for(const k of fields){
  if(!snap&&['x','y','z'].includes(k)&&Math.abs(obj[k]-data[k])<6)obj[k]+=mix*(data[k]-obj[k])
  else obj[k]=data[k]
 }
}

export function expedition(game,scene,sound){
 let impact,cue,heardCue=0,serial=0,heard=0,received=false
 document.title='Skyreach · Reel'
 document.body.insertAdjacentHTML('beforeend',`<style>
 #hud{inset:20px 22px auto;align-items:start}
 #score,#toast,.glass,#win,#help,#atlas,#invite{background:#132a38ef;border:1px solid #fff3;box-shadow:0 4px 18px #18153220;border-radius:18px}
 #score{flex-direction:column;align-items:start;gap:3px;padding:14px 18px}
 #score:before{content:"S K Y R E A C H";font-size:11px;letter-spacing:2px;color:#b6fff0}
 #score #gate{display:none}
 #goal{top:100px;left:26px;text-transform:capitalize;font-size:15px}
 #atlas{position:fixed;top:80px;right:22px;width:154px;pointer-events:none;z-index:3;border-radius:50%}
 #help{font-size:13px;background:#122638b8;padding:9px 16px}
 #toast{bottom:68px;font-size:14px}
 #invite{position:fixed;top:84px;left:50%;transform:translateX(-50%);z-index:5;padding:14px;max-width:90vw}
 #invite input{width:250px;max-width:65vw;font:13px system-ui;padding:8px;border:0;border-radius:6px}
 #invite button{height:30px}
 #invite p{margin:0 0 6px}
 #share{color:#abffe4}
 #env,#demo{display:none}
 #win h1{font-size:0}#win h1:after{content:"Skyreach restored";font-size:28px}
 @media(max-width:680px),(pointer:coarse){
 #hud{inset:10px 9px auto}#score{padding:9px 10px;gap:1px;font-size:14px}
 #score:before{font-size:8px;letter-spacing:1px}
 #atlas{width:94px;right:10px;top:75px}#goal{left:12px;top:72px;font-size:12px;max-width:55vw}
 #toast{bottom:132px;font-size:12px;white-space:normal;text-align:center}
 .glass button{padding:0 5px;font-size:12px}
 }
 </style><canvas id="atlas" width="340" height="340"></canvas>
 <div id="invite" hidden><p></p><input readonly aria-label="Invite link" hidden><button id="copyRoom" hidden>Copy</button><button id="dismiss">Close</button></div>`)
 $('.glass').insertAdjacentHTML('afterbegin','<button id="share">Invite</button><button id="scout">Scout</button>')
 const map=$('#atlas').getContext('2d'),panel=$('#invite')
 const cars=game.entities.filter(e=>e.role==='car')
 const actors=game.actors
 let remote=false,lastInput=0,net,latest,scouting=false,mission=null,lastState=0,notify='',until=0
 const guest=/^#join=[plr][0-9a-f]{32}$/.test(location.hash)
 function message(s){notify=s;until=performance.now()+2700}
 function status(text,connected){
  panel.querySelector('p').textContent=text
  if(connected){
   panel.hidden=true
   remote=true
   lastInput=performance.now()
   scouting=false
   game.buddy('agent')
   message('Partner connected')
  }else if(remote){
   remote=false
   if(!guest){game.handling[1]=undefined;game.input(1,{});game.buddy('follow')}
   message(text)
  }else if(guest)panel.hidden=false
 }
 $('#dismiss').onclick=()=>panel.hidden=true
 const field=panel.querySelector('input')
 $('#copyRoom').onclick=async()=>{field.select();try{await navigator.clipboard.writeText(field.value);$('#copyRoom').textContent='Copied'}catch{}}
 const receive=input=>{
  const keys={}
  for(const k of ['left','right','forward','back','jump','glide','brake','use'])keys[k]=T.MathUtils.clamp(Number(input?.[k])||0,0,1)
  lastInput=performance.now()
  game.handling[1]=tuneDrive(input.handling)
  game.input(1,keys)
 }
 if(location.protocol!=='file:'){
  net=connect({onStatus:status,onInput:receive,onState:s=>{latest=s},onInvite:url=>{
   field.value=url;field.hidden=$('#copyRoom').hidden=false;panel.hidden=false
  }})
  $('#share').onclick=()=>{panel.hidden=false;if(!field.value)net.host()}
 }else $('#share').hidden=true
 if(guest)for(const selector of ['#share','#reset','#again','#buddy','#scout'])$(selector).hidden=true
 const beacons=game.stars.map(b=>{
  const g=new T.Group()
  const beam=new T.Mesh(new T.CylinderGeometry(.38,.12,13,8),new T.MeshBasicMaterial({color:0xffe481,transparent:true,opacity:.18,depthWrite:false}))
  beam.position.y=6.5
  const gem=new T.Mesh(new T.OctahedronGeometry(.7),new T.MeshBasicMaterial({color:0xffda43}))
  gem.position.y=13;g.add(beam,gem);g.position.set(b.x,b.y,b.z);scene.add(g)
  return g
 })
 $('#scout').onclick=()=>{
  scouting=!scouting
  mission=null
  game.buddy(scouting?'agent':'follow')
  message(scouting?'Scout is searching for stars':'Buddy will follow you')
 }
 function update(dt,input,angle,vehiclePrompt){
  const now=performance.now()
  if(guest){
   net?.sendInput({...input,handling:game.handling[1]})
   if(!latest||!Array.isArray(latest.actors))return
   if(latest.cue&&latest.cue.serial!==heardCue){
    heardCue=latest.cue.serial
    if(received)sound.cue(latest.cue.name,latest.cue.level)
   }
   if(latest.impact&&latest.impact.serial!==heard){
    heard=latest.impact.serial;sound.impact(latest.impact)
   }
   const mix=1-Math.exp(-dt*26)
   const reset=!received||actors[0].spawnId!==latest.actors[0].spawnId
   received=true
   game.syncClock(latest.time,latest.won)
   const sync=(obj,data,fields)=>syncPose(obj,data,fields,mix,reset||obj.spawnId!==data?.spawnId)
   game.loose.forEach((b,i)=>sync(b,latest.props?.[i],['x','z']))
   cars.forEach((c,i)=>sync(c,latest.cars[i],carFields))
   actors.forEach((a,i)=>{
    const data=latest.actors[i]
    sync(a,data,actorFields)
    a.car=cars.find(c=>c.driver===i)||null
    a.hold=game.entities[data.hold]||null
   })
   game.stars.forEach((b,i)=>b.done=latest.done[i])
   game.gates.forEach(b=>b.done=latest.won)
  }else if(remote){
   if(now-lastInput>450)game.input(1,{})
   if(now-lastState>40){
    lastState=now
    net.sendState({impact,cue,props:game.loose.map(b=>({x:b.x,z:b.z})),actors:actors.map(a=>({...select(a,actorFields),hold:a.hold?.id})),cars:cars.map(c=>select(c,carFields)),done:game.stars.map(b=>b.done),won:game.won,time:game.elapsed})
   }
  }else if(scouting&&!game.won){
   const a=actors[1]
   if(!mission||mission.done){
    mission=game.stars.filter(b=>!b.done).sort((b,c)=>distance(a,b)-distance(a,c))[0]
    if(mission&&a.mode==='foot')game.intent(1,'goTo',mission.id)
    else{scouting=false;game.buddy('follow')}
   }
   if(mission&&game.feedback(1).blocked){message('Scout needs a hand at '+label(mission));scouting=false;game.buddy('follow')}
  }
  for(const [i,g] of beacons.entries()){g.visible=!game.stars[i].done;g.rotation.y+=dt*1.6}
  const a=actors[+guest]
  const next=game.stars.filter(b=>!b.done).sort((b,c)=>distance(a,b)-distance(a,c))[0]||game.gates[0]
  $('#scout').textContent=scouting?'Recall':'Scout'
  $('#scout').disabled=remote||actors[1].mode!=='foot'
  $('#buddy').disabled=remote||scouting
  if(remote)$('#buddy').textContent='Co-op'
  $('#goal').textContent=next?(next.role==='finish'?'Home gate':label(next))+'  ·  '+Math.round(distance(a,next))+' m':''
  $('#toast').textContent=now<until?notify:a.gliding?'Gliding · Release G to land':a.car?vehiclePrompt:game.interaction(a)?$('#toast').textContent:next?.role==='finish'?'Return to the arch at the center':game.stars.length?'Find '+game.stars.length+(game.stars.length===1?' star':' stars')+' together · Follow the gold beams':'Explore together'
  if(guest&&latest){
   $('#win').hidden=!latest.won
   $('#win p').textContent='Team time · '+Number(latest.time).toFixed(1)+' s'
  }
  map.clearRect(0,0,340,340);map.save();map.translate(170,170)
  map.fillStyle='#2d6662';map.beginPath();map.ellipse(0,0,135,149,0,0,7);map.fill()
  map.strokeStyle='#a2efd34a';map.lineWidth=3
  for(const b of game.stars){map.beginPath();map.moveTo(0,0);map.lineTo(b.x*1.58,b.z*1.58);map.stroke()}
  function dot(p,c,r){
   map.beginPath();map.arc(p.x*1.58,p.z*1.58,r,0,7);map.fillStyle=c;map.fill()
  }
  for(const b of game.stars)dot(b,b.done?'#639a84':'#ffda49',b.done?5:10)
  for(const c of cars)dot(c,'#ee8868',5)
  for(const b of game.gates)dot(b,'white',6)
  if(game.companion!=='off')dot(actors[1-Number(guest)],'#26e9ff',9)
  map.fillStyle='white';map.font='bold 20px system-ui';map.fillText('N',-8,-151)
  map.translate(a.x*1.58,a.z*1.58);map.rotate(-angle)
  map.beginPath();map.moveTo(0,-16);map.lineTo(11,12);map.lineTo(0,7);map.lineTo(-11,12);map.closePath();map.fill()
  map.restore()
 }
 return {cue(name,level){if(remote)cue={name,level,serial:++serial}},impact(e){if(remote)impact={...e,serial:++serial}},get time(){return latest?.time||0},guest,update,message,manual(){scouting=false},reset(){scouting=false;mission=null;if(remote)game.buddy('agent')}}
}
