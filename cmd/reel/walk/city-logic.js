import {worldRules} from './rules/world.js'
import {impactMaterial} from './impact-material.js'
import {moveStep,resetMoves} from './movement.js'
import {drive} from './drive.js'
import {nearby as spatialIndex} from './nearby.js'
export const dist=(a,b)=>Math.hypot(a.x-b.x,a.z-b.z)
const clamp=(n,r)=>Math.min(r,Math.max(-r,n))
// Shortest paths between sidewalks and doorways on a one-metre grid.
function route(a,b,free){
 const width=241,origin=120
 const index=(x,z)=>Math.round(x)+origin+width*(Math.round(z)+origin)
 const pos=i=>({x:i%width-origin,z:Math.floor(i/width)-origin})
 const first=index(a.x,a.z),parent=new Int32Array(width*width).fill(-1),queue=[first]
 parent[first]=first
 for(let i=0;i<queue.length;i++){
  const n=queue[i],p=pos(n)
  if(dist(p,b)<1.45){
   const result=[]
   for(let j=n;j!==first;j=parent[j])result.push(pos(j))
   return result
  }
  for(const delta of [1,-1,width,-width]){
   const k=n+delta
   if(parent[k]!==-1)continue
   const q=pos(k)
   if(free(q.x,q.z)){parent[k]=n;queue.push(k)}
  }
 }
 return []
}
const title=s=>s[0].toUpperCase()+s.slice(1)
const block=x=>Math.abs(x-36*Math.round(x/36))
const contains=(r,x,z,pad)=>x>=r.Low.X-pad&&x<=r.High.X+pad&&z>=r.Low.Z-pad&&z<=r.High.Z+pad
// The renderer and fixed-step simulation consume the same street furniture.
export function cityFixtures(){
 const trees=[],lamps=[]
 const streets=Array.from({length:7},(_,i)=>(i-3)*36)
 // Plant on each sidewalk segment, beyond both 11.1 m zebra approaches.
 for(const x of streets)for(const start of streets.slice(0,-1)){
  for(const side of [-1,1])for(const offset of [12,24]){
   trees.push({x:x+side*8.1,z:start+offset,w:.29,d:.29,material:'wood'})
  }
 }
 for(const x of streets)for(const z of streets)for(const k of [-8,8])lamps.push({x:x+k,z:z+k,w:.24,d:.24,material:'metal'})
 return {trees,lamps}
}
const personRadius=.28
function touchesVehicle(x,z,r,v){
 const dx=x-v.x,dz=z-v.z,s=Math.sin(v.yaw),c=Math.cos(v.yaw)
 const offset=clamp(dx*s+dz*c,Math.max(0,(v.length-v.width)/2))
 return Math.hypot(dx-offset*s,dz-offset*c)<r+v.width/2
}
export function cityWorld(config,{ask,save=()=>{},history={},cue=()=>{},beat=()=>{}}={}){
 const rules=worldRules(config,cue,beat)
 const entities=config.Entities.map(({Low:l,High:h,Role:role,ID:tag,Name:name,Mass,Material},id)=>({
  mass:Mass>0?Mass:role==='car'?1300:75,material:impactMaterial(role,name,Material,'metal'),
  id,tag,role,name,width:h.X-l.X,length:h.Z-l.Z,x:(l.X+h.X)/2,z:(l.Z+h.Z)/2,y:l.Y,yaw:Math.PI,step:0,speed:0,steer:0,moving:false
 }))
 const all=role=>entities.filter(e=>e.role===role)
 const player=all('player')[0],cars=all('car'),item=all('parcel')[0],destination=all('delivery')[0]
 const portable=!!config.Moves?.length
 let taps=null
 function clearMoves(){
  taps=null
  if(portable){resetMoves(player);player.ground=player.y<=0}
 }
 clearMoves()
 const rooms=config.Entities.filter(e=>e.Role==='room')
 const {trees,lamps}=cityFixtures()
 const fixtures=spatialIndex([...trees,...lamps],Math.max(1,...cars.map(c=>c.width/2)))
 let onImpact,lastImpact=-Infinity,lastContact=-Infinity
 const people=entities.filter(e=>['clerk','resident','rival','courier','officer'].includes(e.role))
 const memory={},events=[],shots=[],dialog=[]
 let t=0,generation=0,incident=0,serial=0,car=null,hp=5,cool=0,owned=false,delivered=false,authorized=false,wanted=false,tool='pulse',stun=0
 for(const a of people){
  a.home={x:a.x,z:a.z};a.display=title(a.tag);a.mode='patrol';a.cool=0;a.flash=0;a.seq=0
  memory[a.tag]=Array.isArray(history[a.tag])?history[a.tag].slice(-64):[]
 }
 const initial=entities.map(a=>({...a})),deferred=[]
 // Keep object identities used by the renderer and retain browser memories.
 function reset(){
  generation++
  for(const a of entities){
   for(const key of Object.keys(a))if(!(key in initial[a.id]))delete a[key]
   Object.assign(a,initial[a.id])
  }
  clearMoves()
  t=serial=cool=stun=0;lastImpact=lastContact=-Infinity
  car=null;hp=5;owned=delivered=authorized=wanted=false;tool='pulse'
  deferred.length=events.length=shots.length=dialog.length=0
  rules?.reset()
 }
 const emit=(type,detail={})=>{
  events.push({time:+t.toFixed(2),type,...detail});if(events.length>120)events.shift()
  if(!rules||type==='decision'||type==='cast'&&detail.id!==player.tag)return
  rules.emit(type==='hit'&&detail.id===player.tag?'hurt':type)
 }
 const line=(who,text,source='City')=>{
  const start=Math.max(t,dialog.at(-1)?.until||0)
  dialog.push({who,text,source,from:start,until:start+(source==='City'?1.5:3.4)});if(dialog.length>5)dialog.shift()
 }
 function remember(a,note){
  const list=memory[a.tag]
  list.push(note);if(list.length>64)list.shift()
  save(memory)
 }
 function decide(a,event,message='',fallback='talk',reply='What brings you here?'){
  const seq=++a.seq,epoch=incident,run=generation
  const ctx={id:a.tag,name:a.display,role:a.role,event,message,location:{x:a.x,z:a.z},memory:memory[a.tag].slice(-8)}
  remember(a,event+(message?' · '+message:''))
  a.pending=true
  const apply=result=>{
   if(run!==generation||seq!==a.seq)return
   if(rules?.paused){deferred.push(()=>apply(result));return}
   a.pending=false
   if(epoch!==incident)return
   let {action,line:text,source}=result||{action:fallback,line:reply,source:'Local rules'}
   if(!['talk','help','report','flee','pursue','patrol'].includes(action)||!text)return
   if(action==='pursue'&&a.role!=='officer')action='talk'
   if(a.role==='officer'&&action==='report'&&wanted)action='pursue'
   if(action==='report'&&(!owned||authorized)&&!event.includes('pulse')&&!event.includes('bow'))action='talk'
   if(item&&action==='help'&&a.role==='clerk'&&!owned&&!delivered&&event==='Rook spoke to you.')authorized=true
   if(action==='report'&&!wanted){
    wanted=true;cue('alert');emit('dispatch',{caller:a.tag})
    const officer=all('officer').sort((x,y)=>dist(x,player)-dist(y,player))[0]
    if(officer)decide(officer,a.display+' called about Rook. You are the responding officer. Choose pursue to approach Rook or patrol to decline.','','pursue','On my way to Nova Records.')
   }
   a.mode=action;a.since=t
   remember(a,action+': '+text)
   line(a.display,text,source);emit('decision',{id:a.tag,action,text,source})
  }
  if(!ask)return apply(null)
  Promise.resolve().then(()=>ask(ctx)).then(apply,()=>apply(null))
 }
 const wall={material:'stone',mass:Infinity}
 for(const f of [...trees,...lamps])f.mass=Infinity
 const props=entities.filter(e=>e.role==='solid'||e.role==='delivery').map(({id,name,material})=>{
  const bounds=config.Entities[id]
  return {bounds,name,material,mass:bounds.Mass>0?bounds.Mass:Infinity}
 })
 function staticContact(x,z,r){
  if(!Number.isFinite(x+z)||Math.max(Math.abs(x),Math.abs(z))>117-r)return wall
  for(const o of fixtures(x,z))if((x-o.x)**2+(z-o.z)**2<(r+o.w/2)**2)return o
  for(const o of props)if(contains(o.bounds,x,z,r))return o
  if(block(x)<9-r||block(z)<9-r)return
  for(const o of rooms){
   if(contains(o,x,z,-r-.22))return
   if(Math.abs(x-o.Low.X)<r+.3&&Math.abs(z-(o.Low.Z+6))<1.73-r)return
  }
  return wall
 }
 function free(x,z,r=.33){return !staticContact(x,z,r)}
 const pedestrians=[player,...people]
 function contact(x,z,r,self){
  const fixed=staticContact(x,z,r)
  if(fixed)return fixed
  for(const v of cars)if(v!==self&&touchesVehicle(x,z,r,v))return v
  for(const p of pedestrians){
   if(p===self||p===player&&car)continue
   if(Math.hypot(p.x-x,p.z-z)<r+personRadius)return p
  }
 }
 function impact(hit,speed){
  const sustained=t-lastContact<.07
  lastContact=t
  if((!onImpact&&!rules)||sustained||speed<.5||t-lastImpact<.18)return
  lastImpact=t
  const mover=car||player
  if(rules)emit('impact')
  onImpact?.({a:mover.material,b:hit.material,assetA:mover.name,assetB:hit.name??hit.bounds?.Name,speed,mass:1/(1/mover.mass+1/hit.mass)})
 }
 function move(a,dx,dz,dt){
  const x=a.x,z=a.z
  const hitX=dx&&contact(a.x+dx,a.z,personRadius,a)
  if(!hitX)a.x+=dx
  const hitZ=dz&&contact(a.x,a.z+dz,personRadius,a)
  if(!hitZ)a.z+=dz
  if(a===player&&(hitX||hitZ))impact(hitX||hitZ,Math.hypot(hitX?dx:0,hitZ?dz:0)/dt)
  const d=Math.hypot(a.x-x,a.z-z)
  a.moving=d>.00001;a.step+=d*2.35
  return d
 }
 function visible(a,b){
  const steps=Math.ceil(dist(a,b)/.25)
  for(let i=1;i<steps;i++){
   const u=i/steps
   if(!free(a.x+(b.x-a.x)*u,a.z+(b.z-a.z)*u,0))return false
  }
  return true
 }
 function nearest(list,range){return list.filter(a=>dist(a,player)<range).sort((a,b)=>dist(a,player)-dist(b,player))[0]}
 function nearby(){return nearest(people.filter(a=>visible(a,player)),4.2)}
 function converse(message='Hello'){
  const a=nearby()
  if(!a)return line('Street','Move closer to someone to talk.')
  cue('talk');if(rules)emit('talk',{id:a.tag})
  if(!item)return decide(a,'Rook spoke to you.',message,'talk','Welcome to Port Meridian.')
  const remembered=memory[a.tag].some(s=>s.includes('take your master')||s.includes('take the master'))
  decide(a,'Rook spoke to you.',message,a.role==='clerk'&&!remembered?'help':'talk',remembered?'I remember you taking that tape.':a.role==='clerk'?'Please deliver the tape to Sol at the studio.':'Try the record shop on this block.')
 }
 // Overlapping discs include both bumpers, even on long vehicles.
 function vehicleContact(v){
  const r=v.width/2,span=Math.max(0,v.length/2-r)
  const n=Math.max(1,Math.ceil(span/Math.max(r,.1)))
  for(let i=-n;i<=n;i++){
   const hit=contact(v.x+i/n*span*Math.sin(v.yaw),v.z+i/n*span*Math.cos(v.yaw),r,v)
   if(hit)return hit
  }
 }
 function interact(){
  if(car){
   for(const sign of [-1,1]){
    const x=car.x+sign*Math.cos(car.yaw)*1.9,z=car.z-sign*Math.sin(car.yaw)*1.9
    if(contact(x,z,personRadius,player))continue
    Object.assign(player,{x,z});car.speed=car.steer=car.reverseDelay=0;car=null;cue('exit');emit('exit');return
   }
   return line('Street','Move the car to an open spot.')
  }
  car=nearest(cars,3.2)||null
  if(car){
   if(portable)player.y=player.speed=0
   clearMoves()
   cue('enter');emit('drive');return
  }
  converse()
 }
 function parcel(){
  if(!item||car||delivered)return
  if(owned){
   if(dist(player,destination)<4){
    if(rules&&!rules.allows('delivered'))return line('Studio','Complete the objective before delivery')
    delivered=true;owned=false;cue(rules?'checkpoint':'win');emit('delivered')
    line('Studio',rules?'Master delivered':'Master delivered · Night shift complete')
    const receiver=all('courier')[0]
    if(receiver)decide(receiver,'Rook delivered the master tape to your studio.','','talk','You saved our show!')
   }else{
    Object.assign(item,{x:player.x,z:player.z});owned=false;cue('drop');emit('drop')
    line('Inventory','Master tape set down')
   }
  }else if(dist(player,item)<2.4){
   if(rules&&!rules.allows('pickup'))return line('Inventory','Complete the objective before pickup')
   owned=true;cue('pickup');emit('pickup',{authorized})
   line('Inventory','Master tape · Deliver to the studio')
   for(const a of people)if(dist(a,player)<12&&a.role!=='officer'&&visible(a,player)){
    const report=!authorized&&a.role==='clerk'
    decide(a,authorized?'Rook picked up a delivery with permission.':a.role==='clerk'?'You saw Rook take your master tape without permission.':'You saw Rook take the master tape. You did not hear whether permission was given.','',report?'report':'talk',report?'Someone took my master tape. I need help!':'Is that going to the studio?')
   }
  }else line('Inventory','Move closer to the master tape.')
 }
 function fire(from,target,kind){
  const dx=target.x-from.x,dz=target.z-from.z,d=Math.max(.01,Math.hypot(dx,dz))
  const speed=kind==='bow'?14:20
  shots.push({id:++serial,x:from.x,z:from.z,dx:dx/d*speed,dz:dz/d*speed,from,kind,life:1.6})
  cue(kind==='bow'?'bow':'blast');emit('cast',{id:from.tag,kind})
 }
 function cast(){
  if(cool>0||car||stun>0)return
  cool=tool==='bow'?.75:.43
  const d={x:Math.sin(player.yaw),z:Math.cos(player.yaw)}
  const target=nearest(people.filter(a=>((a.x-player.x)*d.x+(a.z-player.z)*d.z)>.7*dist(player,a)),15)
  fire(player,target||{x:player.x+d.x,z:player.z+d.z},tool)
 }
 function movementEvent(type){
  if(type!=='move')cue(type==='takeoff'?'glide':type==='dash'?'boost':type)
  emit(type)
 }
 function tick(dt,k={}){
  const pressed=taps
  taps=null
  if(rules){
   const paused=rules.paused
   if(!paused&&((Number.isFinite(k.x)&&k.x)||(Number.isFinite(k.z)&&k.z)))rules.start()
   rules.tick(dt)
   if(paused||rules.paused)return
   while(deferred.length){
    deferred.shift()()
    if(rules.paused)return
   }
  }
  t+=dt;cool-=dt;stun=Math.max(0,stun-dt)
  const x=clamp(Number.isFinite(k.x)?k.x:0,1),z=clamp(Number.isFinite(k.z)?k.z:0,1),norm=Math.max(1,Math.hypot(x,z))
  if(car){
   const before={x:car.x,z:car.z,yaw:car.yaw}
   drive(car,-z,-x,k.brake,dt,config.Drive,car.length*.62,config.handling)
   const hit=vehicleContact(car)
   if(hit){impact(hit,Math.abs(car.speed));Object.assign(car,before);car.speed=0}
   Object.assign(player,{x:car.x,z:car.z,yaw:car.yaw,y:0})
  }else{
   if(norm&&x*x+z*z>.001)player.yaw=Math.atan2(x,z)
   let speed=config.Speed
   if(portable){
    const rise=Number.isFinite(k.rise)?clamp(k.rise,1):0
    speed=moveStep(config,player,{...k,...pressed,x,z,rise},dt,movementEvent)
    if(rules?.paused)return
   }
   const distance=move(player,x*speed*dt/norm,z*speed*dt/norm,dt)
   if(portable)player.speed=dt>0?distance/dt:0
   else{
    player.vy=(player.vy||0)-config.Gravity*dt;player.y=Math.max(0,player.y+player.vy*dt)
    if(player.y===0)player.vy=0
   }
  }
  if(k.fire)cast()
  for(const a of people){
   a.cool-=dt;a.flash=Math.max(0,a.flash-dt);a.moving=false
   const d=dist(a,player),chasing=wanted&&a.role==='officer'&&a.mode==='pursue'
   if(chasing||a.mode==='flee'){
    const dir=chasing?1:-1
    if(chasing&&(!a.route||a.repath<t)){
     a.route=route(a,player,(x,z)=>!contact(x,z,personRadius,a));a.repath=t+1
    }
    while(chasing&&a.route.length&&dist(a,a.route.at(-1))<.23)a.route.pop()
    const aim=chasing&&a.route.length?a.route.at(-1):player
    a.yaw=Math.atan2(aim.x-a.x,aim.z-a.z)+(dir===1?0:Math.PI)
    if((chasing&&d>2)||dir<0)move(a,Math.sin(a.yaw)*dt*5,Math.cos(a.yaw)*dt*5,dt)
    if(!chasing&&t-a.since>3)a.mode='patrol'
    if(chasing&&d<2){wanted=false;hp=5;incident++;a.mode='patrol';line('Dispatch',item&&!delivered?'Stopped · Tape returned to Nova':'Stopped');owned=false;if(item&&!delivered)Object.assign(item,origin);cue('drop');emit('stopped')}
   }else if(d<9)a.yaw=Math.atan2(player.x-a.x,player.z-a.z)
   else if(a.role==='resident'&&a.mode==='patrol'){
    const dz=Math.sin(t*.8+a.id)*.8*dt
    a.yaw=dz>0?0:Math.PI;move(a,0,dz,dt)
   }
   if(a.retaliate>t&&a.cool<=0&&d<18){fire(a,player,'pulse');a.cool=1.4}
  }
  for(let i=shots.length-1;i>=0;i--){
   const s=shots[i]
   s.x+=s.dx*dt;s.z+=s.dz*dt;s.life-=dt
   if(s.life<=0||!free(s.x,s.z,.06)){shots.splice(i,1);continue}
   const hit=s.from===player?people.find(a=>dist(a,s)<.66):dist(player,s)<.72?player:null
   if(!hit)continue
   shots.splice(i,1);cue('hit');emit('hit',{id:hit.tag})
   if(hit===player){
    stun=.23
    if(--hp<=0){hp=5;car=null;Object.assign(player,start);clearMoves();line('Rook','Back on your feet');if(owned){owned=false;Object.assign(item,origin)}}
   }else{
    hit.flash=.25
    if(['rival','officer'].includes(hit.role))hit.retaliate=t+4
    if(!hit.pending&&t>(hit.nextAsk||0)){
     hit.nextAsk=t+6
     decide(hit,'Rook tagged you with an arcade '+s.kind+'.','','report','Hey, stop that!')
    }
   }
  }
 }
 const start={x:player.x,z:player.z,y:0},origin=item&&{x:item.x,z:item.z}
 function action(key,value){
  if(rules?.paused)return false
  if(key==='use')interact()
  if(key==='parcel')parcel()
  if(key==='talk')converse(value)
  // Keep taps shorter than a simulation frame until the next fixed step.
  if(portable&&!car&&['jump','toggle','dash'].includes(key)){
   taps={...taps,[key]:true}
   return
  }
  if(key==='jump'&&!car&&player.y===0&&!player.vy){
   player.vy=Math.sqrt(2*config.Gravity*config.Jump)
   if(rules)emit('jump')
  }
  if(key==='tool')tool=tool==='pulse'?'bow':'pulse'
  if(key==='fire')cast()
 }
 function observe(){return {...(rules&&{rules:rules.view()}),time:t,player:portable?{...player,moveState:{...player.moveState}}:{...player},car:car?.tag,speed:car?.speed||0,steer:car?.steer||0,hp,tool,wanted,owned,delivered,authorized,people:people.map(({tag,x,z,mode,pending})=>({tag,x,z,mode,pending,memory:[...memory[tag]]})),events:events.map(e=>({...e}))}}
 return {rules,reset,set onImpact(fn){onImpact=fn},entities,people,player,cars,rooms,item,destination,shots,dialog,memory,free,action,tick,observe,nearby,nearest,get hp(){return hp},get stun(){return stun},get time(){return t},get car(){return car},get tool(){return tool},get wanted(){return wanted},get delivered(){return delivered},get owned(){return owned}}
}
