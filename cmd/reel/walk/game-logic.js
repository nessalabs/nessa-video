import {impactMaterial} from './impact-material.js'
import {nearby} from './nearby.js'
import {navigation} from './navigation.js'
import {moveStep,resetMoves} from './movement.js'
import {drive} from './drive.js'
import {worldRules} from './rules/world.js'

const worldEvents=new Set(['move','takeoff','land','dash','jump','glide','pickup','checkpoint','drive','ladder','swing','release','impact','recover','lap','finish'])

const clamp=(v,l,h)=>Math.max(l,Math.min(h,v))
const distance=(a,b)=>Math.hypot(a.x-b.x,a.z-b.z)
const near=(a,b,r)=>distance(a,b)<r
const inside=(x,z,b,r=0)=>Math.abs(x-b.x)<b.w/2+r&&Math.abs(z-b.z)<b.d/2+r

// A swing needs room for the rider below its pivot and a positive rope.
const swingClearance=b=>b.y+b.h-1.65
const jumpSpeed=g=>Math.sqrt(2*g.Gravity*g.Jump)

function touchesCar(x,z,r,b){
 const dx=x-b.x,dz=z-b.z,s=Math.sin(b.yaw),c=Math.cos(b.yaw)
 return Math.abs(dx*c-dz*s)<r+b.w/2&&Math.abs(dx*s+dz*c)<r+b.d/2
}
export function makeGame(config) {
 const portable=!!config.Moves?.length
 const handling=[]
 const expedition=config.Environment==='expedition'
 const radii=expedition?[78,88]:[19.8,27.6]
 const bounds=(x,z)=>Math.hypot(x/radii[0],z/radii[1])<1
 const entities=config.Entities.map(({ID:tag,Role:role,Name:name,Material:surface,Mass:mass,Low:l,High:h},id)=>({
  id,tag:tag||undefined,role,name,mass,material:impactMaterial(role,name,surface),x:(l.X+h.X)/2,y:l.Y,z:(l.Z+h.Z)/2,w:h.X-l.X,h:h.Y-l.Y,d:h.Z-l.Z
 }))
 const type=kind=>entities.filter(e=>e.role===kind)
 const start=type('player')[0],cars=type('car'),stars=type('pickup'),gates=type('finish')
 const hazards=type('hazard')
 const route=(config.Route||[]).map(tag=>entities.find(b=>b.tag===tag))
 const laps=config.Laps||1
 let onCue,onBeat,onPause,completed,suspended
 const rules=worldRules(config,name=>onCue?.(name,0),(...args)=>onBeat?.(...args),false)
 const run=rules||route.length||config.Lives||config.Deadline||hazards.length
 const paused=()=>!!rules&&(won||failed||rules.paused)
 const saves=[null,null]
 let index,lap,lives,failed,started,awaitExit
 function progress(){
  if(!run)return null
  const time=started==null?0:elapsed-started
  const remaining=config.Deadline?(time>=config.Deadline-1e-9?0:config.Deadline-time):null
  return {time,next:route[index]?.tag||'',index,total:route.length,lap,laps,lives,remaining,failed}
 }
 const solid=entities.filter(e=>['solid','bounce','platform','ramp'].includes(e.role))
 const loose=solid.filter(b=>b.role==='solid'&&b.mass>0)
 const fixed=solid.filter(b=>!loose.includes(b))
 const padding=loose.reduce((r,b)=>Math.max(r,b.w/2,b.d/2),.9)
 let surfaces=nearby(fixed,padding),onImpact
 function setTerrain(items){
  surfaces=nearby(fixed.concat(items),padding)
  // Procedural scenery is built after the authored entities are loaded.
  if(elapsed===0)placeTeam()
  else for(const a of actors)if(a.mode==='foot'&&obstacle(a,a.x,a.z,.28,true))spawn(a,a.id)
 }
 function drift(dt){
  for(const b of loose){
   if(Math.hypot(b.vx,b.vz)<.02)continue
   const x=b.x+b.vx*dt,z=b.z+b.vz*dt,r=Math.max(b.w,b.d)/2
   if(!bounds(x,z)||surfaces(x,z).some(o=>inside(x,z,o,r))||loose.some(o=>o!==b&&inside(x,z,o,r))||
      cars.some(o=>touchesCar(x,z,r-.02,o)&&distance({x,z},o)<distance(b,o))||
      actors.some(o=>!o.car&&(o.id===0||companion!=='off')&&near({x,z},o,r+.28)&&distance({x,z},o)<distance(b,o))){
    b.vx=b.vz=0;continue
   }
   b.x=x;b.z=z;b.vx*=Math.exp(-4*dt);b.vz*=Math.exp(-4*dt)
  }
 }
 const anchors=entities.filter(e=>['car','ladder','swing'].includes(e.role))
 const actors=[{},{}],inputs=[{},{}],events=[]
 const road=cars[0]?.x
 const nav=navigation({radii,actors,entities,road,canMove,interaction,event,speed:config.Speed})
 function intent(id,verb,target,toward){
  if(paused())return false
  if(won||failed)throw Error('Game finished')
  if(id===1&&companion==='off')buddy('agent')
  const result=nav.begin(id,verb,target,toward)
  inputs[id]={}
  actors[id].untilRelease=null
  resetTravel(actors[id])
  if(id===1)companion='agent'
  return result
 }
 let elapsed,won,companion='follow'
 const cues={takeoff:'glide',dash:'boost',land:'land',drive:'enter',ladder:'climb',swing:'swing',jump:'jump',glide:'glide',pickup:'pickup',complete:'finish',checkpoint:'checkpoint',fail:'fail'}
 function event(actor,type,target){
  if(cues[type]&&(type!=='pickup'||gates.length||stars.some(s=>!s.done)))onCue?.(cues[type],actor.id)
  events.push({t:+elapsed.toFixed(3),actor:actor.id,type,target});if(events.length>96)events.shift()
  if(rules&&!paused()&&worldEvents.has(type)&&!(actor.id===1&&companion==='follow'))emitWorld(type)
 }
 function win(){
  won=true;nav.finish();event(actors[0],'complete')
 }
 function syncRules(){
  if(rules.won)win()
  else if(rules.failed)fail(actors[0],'rules')
  if(!suspended&&rules.paused){
   if(started==null)started=elapsed
   inputs[0]={};inputs[1]={}
   onPause?.()
  }
  suspended=rules.paused
 }
 function emitWorld(type){
  rules.emit(type)
  syncRules()
 }
 function rulesView(){
  if(!rules)return
  const {remaining,time}=progress()
  const view=rules.view()
  if(failed&&remaining===0)view.status='Time’s up!'
  else if(failed&&lives===0)view.status='Out of lives'
  return {...view,started:started!=null,elapsed:time,remaining,won,failed}
 }
 const action=name=>actBoard('do:'+name)
 function actBoard(command){
  if(!rules||won||failed)return false
  if(!rules.act(command))return false
  if(started==null)started=elapsed
  syncRules()
  return true
 }
 function resetTravel(a){
  a.travel=0;a.obstruction=undefined
 }
 // Reserve the requested slot first. Search concentric rings on the host
 // only, using the same full-volume query as a vehicle exit.
 function placeTeam(){
  actors[1].x=NaN // the previous occupant must not displace player one
  actors.forEach((a,id)=>spawn(a,id))
 }
 function safeSlot(a){
  const x0=a.x,z0=a.z
  const free=(x,z)=>bounds(x,z)&&!obstacle(a,x,z,.28,true)&&!danger(a,x,z)
  if(free(x0,z0))return true
  const scale=Math.max(1,Math.hypot(x0/radii[0],z0/radii[1])/.96)
  const cx=x0/scale,cz=z0/scale
  for(let ring=0;ring<=24;ring++){
   const count=Math.max(1,ring*8)
   for(let i=0;i<count;i++){
    const angle=i*2*Math.PI/count
    const x=cx+.5*ring*Math.cos(angle),z=cz+.5*ring*Math.sin(angle)
    if(free(x,z)){a.x=x;a.z=z;return true}
   }
  }
  // A large occupied district may need a more distant start.
  for(let z=-radii[1];z<=radii[1];z++)for(let x=-radii[0];x<=radii[0];x++){
   if(free(x,z)){a.x=x;a.z=z;return true}
  }
  return false
 }
 function danger(a,x=a.x,z=a.z){
  return hazards.some(b=>{
   const car=a.car
   if(a.y>b.y+b.h||a.y+(car?.h||1.55)<=b.y)return false
   if(!car)return inside(x,z,b,.28)
   // Test the projections on both the hazard and chassis axes.
   const s=Math.sin(car.yaw),c=Math.cos(car.yaw),dx=2*(b.x-x),dz=2*(b.z-z)
   return Math.abs(dx)<b.w+Math.abs(c)*car.w+Math.abs(s)*car.d&&
    Math.abs(dz)<b.d+Math.abs(s)*car.w+Math.abs(c)*car.d&&
    Math.abs(dx*c-dz*s)<car.w+Math.abs(c)*b.w+Math.abs(s)*b.d&&
    Math.abs(dx*s+dz*c)<car.d+Math.abs(s)*b.w+Math.abs(c)*b.d
  })
 }
 function spawn(a,id,recovering=false){
  const save=recovering&&saves[id]
  resetTravel(a)
  if(run)a.untilRelease=null
  if(a.car)a.car.driver=null
  Object.assign(a,{spawnId:(a.spawnId||0)+1,contact:null,lastImpact:null,lastTouch:-Infinity,id,x:start.x+id*1.45,y:start.y,z:start.z,yaw:Math.PI,vx:0,vy:0,vz:0,ground:true,gliding:false,mode:'foot',car:null,hold:null,gait:0,step:0,keys:{},coyote:.08,buffer:0})
  if(portable)resetMoves(a)
  if(save){
   const {support:b,dx,dz,yaw}=save
   a.x=b.x+dx;a.z=b.z+dz;a.y=b.y+b.h
   if(inside(a.x,a.z,b)&&bounds(a.x,a.z)&&!danger(a)&&!obstacle(a,a.x,a.z,.28,true)){
    a.yaw=yaw;return true
   }
   a.x=start.x+id*1.45;a.z=start.z;a.y=start.y
  }
  if(safeSlot(a))return true
  if(recovering)return false
  throw Error('No clear spawn for player '+(a.id+1)+'. Leave space around the player asset.')
 }
 function reset(){
  nav.cancel(0);nav.cancel(1)
  elapsed=0;won=failed=false;events.length=0
  completed=suspended=false
  rules?.reset()
  started=null;awaitExit=false;index=0;lap=1;lives=config.Lives||null;saves.fill(null)
  for(const b of route)b.done=false
  for(const b of loose)Object.assign(b,center(b.id),{vx:0,vz:0})
  for(const c of cars)Object.assign(c,{...center(c.id),driver:null,speed:0,reverseDelay:0,steer:0,yaw:Math.PI,vy:0})
  for(const e of [...stars,...gates])e.done=false
  placeTeam();inputs[0]={};inputs[1]={}
 }
 function center(i){
  const {Low:l,High:h}=config.Entities[i]
  return {x:(l.X+h.X)/2,y:l.Y,z:(l.Z+h.Z)/2}
 }
 function interaction(a){
  if(a.mode!=='foot')return a.hold||a.car
  let best=null,dist=Infinity
  for(const b of anchors){
   if(b.driver!=null||actors.some(p=>p.hold===b))continue
   if(b.role==='swing'&&swingClearance(b)<.6)continue
   const r=b.role==='car'?3.6:b.role==='swing'?4.5:1.65
   const d=distance(a,b)
   if(d<r&&d<dist&&Math.abs(a.y-b.y)<4){best=b;dist=d}
  }
  return best
 }
 function release(a,leap){
  if(a.car){
   const c=a.car
   let exit
   for(const side of [-1,1]){
    const x=c.x+side*(c.w*.5+.85)*Math.cos(c.yaw),z=c.z-side*(c.w*.5+.85)*Math.sin(c.yaw)
    if(!bounds(x,z)||obstacle(a,x,z,.3,true))continue
    if(cars.some(other=>other!==c&&near({x,z},other,.3+other.w*.49)))continue
    exit={x,z};break
   }
   // Stay in control of the car until a door opens onto clear ground.
   if(!exit){a.obstruction='car exit blocked';return}
   a.x=exit.x;a.z=exit.z
   onCue?.('exit',a.id)
   c.driver=null;c.speed=c.steer=c.reverseDelay=0;c.vy=0;c.y=0
  }
  if(a.mode==='swing'){
   a.vz=-Math.max(3.9,a.omega*a.radius*Math.cos(a.angle))
   a.vy=leap?jumpSpeed(config)*.77:1
  }else if(leap){a.vy=jumpSpeed(config);a.vz=-2.7}
  a.mode='foot';a.car=null;a.hold=null;a.ground=false;a.coyote=0;a.buffer=0
  event(a,'release')
 }
 function use(a){
  if(a.mode!=='foot'){release(a,false);return}
  const b=interaction(a)
  if(!b)return
  if(portable)resetMoves(a)
  if(b.role==='car'){
   b.driver=a.id;a.car=b;a.mode='drive';a.y=b.y;a.vy=a.vz=a.vx=0
  }else{
   a.hold=b;a.mode=b.role;a.yaw=Math.PI;a.ground=false
   if(b.role==='swing'){
    const dy=Math.max(.6,swingClearance(b)-a.y)
    a.radius=Math.min(swingClearance(b),Math.hypot(a.z-b.z,dy))
    a.angle=clamp(Math.atan2(b.z-a.z,dy),-1.34,1.34);a.omega=-a.vz*Math.cos(a.angle)/a.radius;a.ground=false
   }else{
    a.x=b.x;a.z=b.z+.43;a.y=clamp(a.y,b.y,b.y+b.h)
   }
  }
  event(a,a.mode,b.id)
 }
 function height(b,z){
  return b.y+b.h*(b.role==='ramp'?clamp((b.z+b.d/2-z)/b.d,0,1):1)
 }
 function obstacle(a,x,z,r,exit=false,ignore=null){
  const car=exit?null:a.car,span=car?Math.max(0,car.d/2-r):0
  const n=span?Math.min(48,Math.ceil(span/r)):0
  for(let i=-n;i<=n;i++){
   const offset=n?span*i/n:0
   const px=x+(car?Math.sin(car.yaw)*offset:0),pz=z+(car?Math.cos(car.yaw)*offset:0)
   for(const b of surfaces(px,pz)){
    // Use the centre for terrain height. A leading bumper may be above the slope.
    if(offset&&b.role==='ramp')continue
    const pad=b.role==='ramp'?0:r
    if(!inside(px,pz,b,pad)||height(b,pz)<=a.y+.19||a.y+(car?.h||1.55)<=b.y)continue
    if(!exit&&!car&&inside(a.x,a.z,b,pad))continue
    return b
   }
   for(const b of loose)if(inside(px,pz,b,r)&&a.y<b.y+b.h&&a.y+1.55>b.y)return b
   for(const b of cars)if(b!==ignore&&b!==a.car&&a.y<b.y+b.h&&a.y+1.55>b.y&&touchesCar(px,pz,r,b))return b
   for(const p of actors){
    if(p===ignore||p.id===a.id||p.car||p.id===1&&companion==='off'||Math.abs(a.y-p.y)>1.55)continue
    if(car){
     // Match the pedestrian's test against the full oriented chassis.
     if(!i&&touchesCar(p.x,p.z,.28,{x,z,yaw:car.yaw,w:car.w,d:car.d}))return p
    }else if(Math.hypot(px-p.x,pz-p.z)<r+.28&&(exit||Math.hypot(px-p.x,pz-p.z)<distance(a,p)))return p
   }
  }
 }
 function canMove(a,x,z,r){return bounds(x,z)&&!obstacle(a,x,z,r)}
 function floorAt(a,r){
  let ground=0,contact=null
  for(const b of surfaces(a.x,a.z)){
   const h=height(b,a.z)
   if(inside(a.x,a.z,b,b.role==='ramp'?0:r)&&h<=a.y+.19&&h>ground){ground=h;contact=b}
  }
  return {ground,contact}
 }
 function move(a,dx,dz,dt){
  const r=a.car?clamp(a.car.w*.48,.08,.9):.28
  let hit,speed=0
  const can=(x,z,v)=>{
   if(!bounds(x,z))return false
   const b=obstacle(a,x,z,r)
   if(b&&Math.abs(v)>speed){hit=b;speed=Math.abs(v)}
   // Only the movement solver may transfer displacement. Keep navigation,
   // spawn and exit probes side-effect free. A pinned pedestrian still stops us.
   if(a.car&&b?.mode==='foot'&&v&&!obstacle(a,x,z,r,false,b)){
    const px=b.x+(x-a.x),pz=b.z+(z-a.z)
    if(bounds(px,pz)&&!obstacle(b,px,pz,.28,true,a.car)){
     b.x=px;b.z=pz;b.travel+=Math.abs(v)
     return true
    }
   }
   return !b
  }
  const oldX=a.x,oldZ=a.z
  if(can(a.x+dx,a.z,dx))a.x+=dx
  else if(Math.abs(dx)>1e-6)a.obstruction=bounds(a.x+dx,a.z)?'obstacle':'world boundary'
  if(can(a.x,a.z+dz,dz))a.z+=dz
  else if(Math.abs(dz)>1e-6)a.obstruction=bounds(a.x,a.z+dz)?'obstacle':'world boundary'
  if(hit){
   const body=a.car||start,m=body.mass||(a.car?(a.car.w<1?200:1200):75)
   const other=hit.material?hit:start
   const mass=other.mass||(other.role==='car'?1200:other.material==='soft'?75:Infinity)
   const reduced=1/(1/m+1/mass)
   // Small gaps between solver steps while pushing a loose prop belong to
   // one contact. Re-arm after a break or a change of contact partner.
   if((hit!==a.lastImpact||elapsed-a.lastTouch>.16)&&speed/dt>.35){
    a.lastImpact=hit
    const impact={a:body.material,b:other.material,assetA:body.name,assetB:other.name,speed:speed/dt,mass:reduced}
    onImpact?.(impact,a.id)
    event(a,'impact',hit.tag||other.material)
   }
   if(hit===a.lastImpact)a.lastTouch=elapsed
   if(loose.includes(hit)){
    const gain=reduced/mass/dt
    if(a.obstruction&&oldX===a.x)hit.vx=dx*gain
    if(a.obstruction&&oldZ===a.z)hit.vz=dz*gain
   }
  }
  a.contact=hit
  const {ground,contact}=floorAt(a,r)
  if(portable&&!a.car){
   // moveStep starts on the previous support. Follow the new ramp height
   // immediately, or start falling when we step off an edge.
   if(a.ground){
    a.ground=a.y<=ground+.19
   }
  }else{
   // Exact exponential drag toward terminal descent, with no upward impulse.
   if(a.gliding){
    const sink=config.Glide
    a.vy=-sink+(a.vy+sink)*Math.exp(-config.Gravity*dt/sink)
   }else a.vy-=config.Gravity*dt
   a.y+=a.vy*dt
   if(!a.ground&&a.y<=ground&&a.vy< -1.8)onCue?.('land',a.id,Math.min(1,-a.vy/9))
   a.ground=a.y<=ground&&a.vy<=0
  }
  if(a.ground){
   a.gliding=false;a.y=ground;a.vy=0;a.coyote=.09
   if(contact?.role==='bounce'){a.vy=jumpSpeed(config)*1.5;a.ground=false}
   if(a.car&&contact?.role==='ramp'&&a.y>contact.h-.08&&Math.abs(a.car.speed)>4){a.vy=4;a.ground=false}
  }else a.coyote-=dt
  // Drive the gait from distance actually covered. A wall stops the feet.
  const travel=Math.hypot(a.x-oldX,a.z-oldZ)
  a.gait=a.ground&&!a.car?Math.min(1,travel/(dt*3)):0
  if(a.gait)a.step+=Math.min(travel*2.15,dt*14)
  if(!run&&(a.y< -5||!Number.isFinite(a.y)))spawn(a,a.id)
 }
 function fail(a,reason){
  failed=true;nav.finish();event(a,'fail',reason)
 }
 function recover(a,invalid){
  const id=a.id,held=inputs[id]
  nav.cancel(id);inputs[id]={}
  if(a.car){
   const v=a.car
   Object.assign(v,center(v.id),{driver:null,speed:0,reverseDelay:0,steer:0,yaw:Math.PI,vy:0})
   a.car=null
  }
  if(invalid)event(a,'invalid')
  else if(lives!=null&&--lives===0){fail(a,'lives');return}
  if(!spawn(a,id,true)){fail(a,'no safe spawn');return}
  a.untilRelease=held
  event(a,'recover',saves[id]?.support.tag)
 }
 function crossed(a,b,x,z){
  // Intersect the swept centre with the narrow axis of the gate.
  const prev=route[index-1]||(lap>1?route.at(-1):start)
  const alongZ=b.w>=b.d
  const axis=alongZ?'z':'x',side=alongZ?'x':'z'
  const sign=Math.sign(b[axis]-prev[axis])||Math.sign(b[axis]-start[axis])||-1
  const before=(alongZ?z:x)-b[axis],after=a[axis]-b[axis]
  if(before*sign>=0||after*sign<0||a.y>=b.y+b.h||a.y+(a.car?.h||1.55)<=b.y)return false
  const offset=alongZ?x:z
  return Math.abs(offset+(a[side]-offset)*before/(before-after)-b[side])<(alongZ?b.w:b.d)*.41
 }
 function pickup(a,b){
  return (!rules||rules.allows('pickup'))&&near(a,b,a.car?1.8:.91)&&Math.abs(a.y+.98-b.y-b.h/2)<(a.car?1.94:1.25)
 }
 function advance(a,x,z){
  const b=route[index]
  if(b.role==='platform'){
   if(!a.ground||a.mode!=='foot'||!inside(a.x,a.z,b)||Math.abs(a.y-b.y-b.h)>1e-5){awaitExit=false;return}
   saves[a.id]={support:b,dx:a.x-b.x,dz:a.z-b.z,yaw:a.yaw}
  }else if(b.role==='pickup'){
   if(!pickup(a,b)){awaitExit=false;return}
  }else if((!expedition&&cars.length&&!a.car)||!crossed(a,b,x,z))return
  if(awaitExit||b.role==='finish'&&rules&&!rules.allows('finish'))return
  b.done=true;index++
  event(a,b.role==='platform'?'checkpoint':b.role,b.tag)
  if(won||failed)return
  if(b.role==='finish'&&(index<route.length||lap<laps))onCue?.('checkpoint',a.id)
  if(index===route.length&&lap<laps){
   lap++;index=0;awaitExit=route.length===1&&b.role!=='finish'
   for(const target of route)target.done=false
   event(a,'lap',lap)
  }
 }
 function control(a,k,dt){
  const passive=a.id===1&&companion==='follow'
  if(run&&![a.x,a.y,a.z].every(Number.isFinite)){recover(a,true);return}
  if(run&&!passive&&a.y< -5){recover(a,false);return}
  if(run&&!passive&&started==null&&(k.forward||k.back||k.left||k.right||k.jump||k.use||portable&&(k.toggle||k.rise||k.dash||k.glide||k.brake)||rules&&(k.glide||k.brake))){
   started=elapsed-dt
   if(config.Deadline&&dt>config.Deadline+1e-9){fail(a,'deadline');return}
  }
  const fromX=a.x,fromY=a.y,fromZ=a.z
  a.obstruction=undefined
  const x=clamp(+k.right||0,0,1)-clamp(+k.left||0,0,1)
  const f=clamp(+k.forward||0,0,1)-clamp(+k.back||0,0,1)
  const jump=k.jump&&!a.keys.jump
  if(k.use&&!a.keys.use)use(a)
  if(paused())return
  const gateX=a.car?.x??a.x,gateZ=a.car?.z??a.z
  a.keys={jump:k.jump,use:k.use}
  const open=!!(!portable&&config.Glide&&k.glide&&a.mode==='foot'&&!a.ground&&a.vy<0)
  if(open&&!a.gliding)event(a,'glide')
  if(paused())return
  if(!portable)a.gliding=open
  if(a.mode==='drive'){
   const v=a.car
   const before={x:v.x,z:v.z,yaw:v.yaw}
   drive(v,f,-x,k.brake||k.jump,dt,config.Drive,Math.max(1,v.d*.63),handling[a.id])
   a.x=before.x;a.z=before.z;a.yaw=v.yaw
   move(a,v.x-a.x,v.z-a.z,dt)
   if(a.obstruction){
    v.yaw=a.yaw=before.yaw
    v.speed*=loose.includes(a.contact)?.9:.2
   }
   v.x=a.x;v.z=a.z;v.y=a.y
  }else if(a.mode==='swing'){
   const b=a.hold
   a.omega+=(-config.Gravity/a.radius*Math.sin(a.angle)-.14*a.omega+f*2.2)*dt
   a.angle+=a.omega*dt
   if(Math.abs(a.angle)>1.35){a.angle=Math.sign(a.angle)*1.35;a.omega*=-.28}
   a.x=b.x;a.z=b.z-Math.sin(a.angle)*a.radius
   a.y=swingClearance(b)-Math.cos(a.angle)*a.radius
   if(jump)release(a,true)
  }else if(a.mode==='ladder'){
   const b=a.hold
   a.y=clamp(a.y+f*dt*2.25,b.y,b.y+b.h);a.step+=dt*f*11
   if(jump)release(a,true)
   else if(a.y>=b.y+b.h-.01){a.z=b.z-.6;release(a,false)}
  }else{
   const scale=Math.max(1,Math.hypot(x,f))
   if(portable){
    const input={x:x/scale,z:-f/scale,jump:k.jump,glide:k.glide,toggle:k.toggle,dash:k.dash,
     rise:k.rise??(Number(!!k.jump)-Number(!!k.brake))}
    const speed=moveStep(config,a,input,dt,type=>{
     if(paused())return
     event(a,type)
    },floorAt(a,.28).ground)
    if(paused())return
    a.vx=input.x*speed;a.vz=input.z*speed
   }else{
    if(jump)a.buffer=.13
    if(a.buffer>0&&a.coyote>0){a.vy=jumpSpeed(config);a.ground=false;a.coyote=0;a.buffer=0;event(a,'jump')}
    if(paused())return
    a.buffer-=dt
    const speed=config.Speed/scale,blend=1-Math.exp(-(a.ground?28:6)*dt)
    a.vx+=(x*speed-a.vx)*blend;a.vz+=(-f*speed-a.vz)*blend
   }
   if(x||f){
    const target=Math.atan2(x,-f)
    if(a.id===1&&companion==='follow'){
     const diff=target-a.yaw
     a.yaw+=Math.atan2(Math.sin(diff),Math.cos(diff))*(1-Math.exp(-14*dt))
    }else a.yaw=target
   }
   move(a,a.vx*dt,a.vz*dt,dt)
  }
  a.travel+=Math.hypot(a.x-fromX,a.y-fromY,a.z-fromZ)
  // Following is non-interactive. Only a delegated helper can score.
  if(passive||paused())return
  if(run&&(a.y< -5||danger(a))){recover(a,false);return}
  if(route.length){if(index<route.length)advance(a,gateX,gateZ);return}
  for(const b of stars)if(!b.done&&pickup(a,b)){
   b.done=true;event(a,'pickup',b.id)
   if(paused())return
  }
  for(const b of gates)if(!b.done&&(!rules||rules.allows('finish'))&&(expedition?stars.every(s=>s.done):!cars.length||a.car)&&inside(a.x,a.z,b,.2)&&Math.abs(a.x-b.x)<b.w*.41){
   b.done=true;event(a,'finish',b.id)
   if(paused())return
  }
 }
 function follow(){
  const a=actors[1],p=actors[0],x=p.x-a.x,z=p.z-a.z
  // Wait clear of either bumper while the driver manoeuvres. Pick the
  // closest shoulder in vehicle space, including when backing up.
  if(p.car){
   const s=Math.sin(p.yaw),c=Math.cos(p.yaw)
   const lateral=z*s-x*c,along=x*s+z*c
   const gap=p.car.w/2+1.5-Math.abs(lateral)
   if(Math.abs(along)>p.car.d/2+7||gap<=0)return {}
   const step=(Math.sign(lateral)||1)*Math.min(1,gap*2)
   return {right:Math.max(0,c*step),left:Math.max(0,-c*step),
           forward:Math.max(0,s*step),back:Math.max(0,-s*step)}
  }
  // Approach continuously, without alternating cardinal and diagonal keys.
  const d=Math.hypot(x,z)
  if(d<1.5)return {}
  const gain=Math.min(1,(d-1.5)/1.1)/d
  return {left:Math.max(0,-x)*gain,right:Math.max(0,x)*gain,
          forward:Math.max(0,-z)*gain,back:Math.max(0,z)*gain}
 }
 function traverse(dt){
  drift(dt)
  control(actors[0],nav.update(actors[0],dt)??inputs[0],dt)
  if(!paused()&&(rules||!route.length||index<route.length)&&companion!=='off')control(actors[1],companion==='follow'?follow():(nav.update(actors[1],dt)??inputs[1]),dt)
  if(won||failed)return
  // Finishing traversal can unlock further actions. Only the rules can award victory.
  if(!completed&&(route.length?index===route.length:stars.length+gates.length>0&&stars.every(b=>b.done)&&gates.every(b=>b.done))){
   if(!rules){win();return}
   completed=true
   emitWorld('complete')
  }
 }
 function tick(dt){
  if(won||failed)return
  elapsed+=dt
  if(config.Deadline&&started!=null&&elapsed-started>config.Deadline+1e-9){fail(actors[0],'deadline');return}
  if(!paused())traverse(dt)
  if(rules&&started!=null&&!won&&!failed){
   rules.tick(dt)
   syncRules()
  }
  if(!won&&!failed&&config.Deadline&&started!=null&&elapsed-started>=config.Deadline-1e-9)fail(actors[0],'deadline')
 }
 function input(id,actions){
  if(paused())return
  if(![0,1].includes(id)||!actions||typeof actions!=='object')throw Error('Expected actor 0 or 1 and actions')
  if(id===1&&companion==='off')buddy('agent')
  if(id===1)companion='agent'
  if(actions.x!=null||actions.z!=null){
   const x=Number.isFinite(actions.x)?actions.x:0,z=Number.isFinite(actions.z)?actions.z:0
   const scale=Math.max(1,Math.hypot(x,z))
   actions={...actions,left:Math.max(0,-x/scale),right:Math.max(0,x/scale),
    forward:Math.max(0,-z/scale),back:Math.max(0,z/scale)}
  }
  // Held keys are submitted every tick. Keep the result on release.
  const held=actors[id].untilRelease
  if(held){
   actions={...actions}
   for(const key of Object.keys(held)){
    if(held[key]&&actions[key])delete actions[key]
    else delete held[key]
   }
   if(!Object.keys(held).length)actors[id].untilRelease=null
  }
  const previous=inputs[id]
  if(['left','right','forward','back','jump','use','brake','glide','toggle','rise','dash'].some(k=>actions[k]&&!previous[k]))resetTravel(actors[id])
  nav.cancel(id)
  inputs[id]={...actions}
 }
 function buddy(mode){
  if(paused())return
  if(!['follow','agent','off'].includes(mode))throw Error('Invalid companion mode')
  nav.cancel(1)
  if(mode!==companion){
   if(mode==='off'||companion==='off')spawn(actors[1],1)
   else if(actors[1].mode!=='foot')release(actors[1],false)
   inputs[1]={}
   // Never give a walking follower a vehicle when both doors are blocked.
   if(mode==='follow'&&actors[1].car)return
  }
  companion=mode
 }
 // Only expose the poses and targets needed by the two local policies.
 function controlsView(){
  return {actors:actors.map(a=>({x:a.x,y:a.y,z:a.z,mode:a.mode,ground:a.ground,gliding:a.gliding,flying:!!a.flying,near:interaction(a)?.role})),
   entities:[...cars,...gates].map(({role,x,z,driver})=>({role,x,z,driver}))}
 }
 function feedback(id){
  const {x,y,z,travel,obstruction}=actors[id]
  const reason=nav.describe(id)?.reason??obstruction
  const position=[x,y,z].map(n=>n.toFixed(2)).join(', ')
  const text='XYZ ('+position+') · Moved '+travel.toFixed(2)+' m'+(reason?' · Blocked ('+reason+')':'')
  return {x,y,z,distance:travel,blocked:!!reason,reason,text}
 }
 function describeActor(a){
  const near=interaction(a)?.role
  const action=a.mode==='foot'?({ladder:'use to climb',car:'use to drive',swing:'use to grab'})[near]:
   ({drive:'forward to accelerate, brake to slow, use to exit',ladder:'forward to climb, jump to leap',swing:'jump to release'})[a.mode]
  return {id:a.id,x:a.x,y:a.y,z:a.z,yaw:a.yaw,mode:a.mode,ground:a.ground,gliding:a.gliding,flying:!!a.flying,near,action,feedback:feedback(a.id),goal:nav.describe(a.id)}
 }
 function observe(){
  const state={time:elapsed,won,failed,progress:progress(),road,companion,events:events.map(e=>({...e})),actors:actors.map(describeActor),entities:entities.map(e=>({...e}))}
  if(portable)state.moves=[...config.Moves]
  if(rules)state.rules=rulesView()
  return state
 }
 function syncClock(time,complete){
  if(Number.isFinite(time)&&time>=0)elapsed=time
  won=complete===true
 }
 reset()
 const ruleControls=rules&&{act:actBoard,view:rulesView,get paused(){return paused()}}
 return {action,actBoard,ruleControls,get paused(){return paused()},set onPause(fn){onPause=fn},set onBeat(fn){onBeat=fn},get rules(){return rulesView()},syncClock,setTerrain,loose,set onCue(fn){onCue=fn},set onImpact(fn){onImpact=fn},handling,actors,entities,stars,gates,interaction,reset,tick,input,intent,buddy,observe,feedback,controlsView,get progress(){return progress()},get failed(){return failed},get won(){return won},get elapsed(){return elapsed},get companion(){return companion}}
}
