// Fixed-step arcade simulation shared by keyboard, agents and input replays.
export const STEP=1/120
const clamp=(x,r)=>Math.max(-r,Math.min(x,r))
const dist=(a,b)=>Math.hypot(a.x-b.x,a.z-b.z)
const inside=(p,b,r)=>Math.abs(p.x-b.x)<b.w/2+r&&Math.abs(p.z-b.z)<b.d/2+r
export const tools={
 shield(a){a.shield=1},
 boost(a){a.boost=4}
}
export function makeDuel(config){
 const entities=config.Entities.map(({Low:l,High:h,Role:role,ID:tag},id)=>({
  id,tag,role,x:(l.X+h.X)/2,z:(l.Z+h.Z)/2,y:l.Y,w:h.X-l.X,d:h.Z-l.Z
 }))
 const spawns=['player','opponent'].map(role=>entities.find(e=>e.role===role))
 const walls=entities.filter(e=>e.role==='solid')
 const pickups=entities.filter(e=>Object.hasOwn(tools,e.role))
 const actors=[{},{}],events=[],score=[0,0],shots=[]
 let round=1,frame=0,serial=0,winner=null,result=null
 function emit(type,a,extra={}){
  events.push({id:++serial,type,actor:a.id,x:a.x,z:a.z,round,frame,...extra})
  if(events.length>100)events.shift()
 }
 function start(){
  frame=0;result=null;shots.length=0
  for(const p of pickups)p.wait=0
  for(const [i,a] of actors.entries()){
   const p=spawns[i]
   Object.assign(a,{id:i,x:p.x,z:p.z,yaw:i?-Math.PI/2:Math.PI/2,hp:2,shield:0,boost:0,cool:0,dash:0,recover:0,charge:0,step:0,moving:false,center:0,flash:0,blocked:false})
  }
 }
 function next(){
  if(result===null||winner!==null)return false
  if(result>=0)round++
  start();return true
 }
 function move(a,input){
  const x=clamp(+input.x||0,1),z=clamp(+input.z||0,1)
  const len=Math.hypot(x,z)
  if(input.dash&&len&&a.recover<=0){
   a.dash=.16;a.recover=2.4;emit('dash',a)
  }
  const speed=config.Speed*(a.dash>0?2.6:a.boost>0?1.45:1)*STEP/Math.max(1,len)
  const old={x:a.x,z:a.z}
  const free=(x,z)=>!walls.some(w=>inside({x,z},w,.37))
  const nx=clamp(a.x+x*speed,8),nz=clamp(a.z+z*speed,5.25)
  if(free(nx,a.z))a.x=nx
  if(free(a.x,nz))a.z=nz
  const travel=dist(old,a)
  a.moving=travel>1e-6;a.blocked=!!len&&!a.moving;a.step+=travel*2.2
  if(Math.hypot(a.x,a.z)<2)a.center++
  for(const k of ['dash','recover','cool','boost','flash'])a[k]=Math.max(0,a[k]-STEP)
 }
 function cast(a,input){
  const b=actors[1-a.id]
  const target=Number.isFinite(input.aimX)&&Number.isFinite(input.aimZ)?{x:input.aimX,z:input.aimZ}:b
  if(!a.charge){
   a.yaw=Math.atan2(target.x-a.x,target.z-a.z)
   if(input.fire&&!a.cool){a.charge=20;a.cool=.85}
  }
  if(a.charge&&!--a.charge){
   shots.push({id:++serial,owner:a.id,x:a.x,z:a.z,dx:Math.sin(a.yaw),dz:Math.cos(a.yaw)})
   emit('fire',a)
  }
 }
 function tick(pair){
  if(result!==null)return
  frame++
  actors.forEach((a,i)=>move(a,pair[i]))
  for(const p of pickups){
   if(p.wait){p.wait--;continue}
   const d=actors.map(a=>dist(a,p))
   if(Math.min(...d)>.97||Math.abs(d[0]-d[1])<1e-7)continue
   const a=actors[d[0]<d[1]?0:1]
   tools[p.role](a);p.wait=720;emit('pickup',a,{item:p.role})
  }
  actors.forEach((a,i)=>cast(a,pair[i]))
  for(let i=shots.length-1;i>=0;i--){
   const s=shots[i],a=actors[1-s.owner]
   s.x+=s.dx*15*STEP;s.z+=s.dz*15*STEP
   if(Math.abs(s.x)>8.7||Math.abs(s.z)>6||walls.some(w=>inside(s,w,.1)))shots.splice(i,1)
   else if(dist(s,a)<.75){
    if(a.shield){a.shield=0;emit('block',a)}
    else{a.hp=Math.max(0,a.hp-1);a.flash=.23;emit('hit',a)}
    shots.splice(i,1)
   }
  }
  const [a,b]=actors
  if(!a.hp||!b.hp||frame>=1440){
   const diff=a.hp-b.hp||a.center-b.center
   result=diff===0?-1:diff>0?0:1
   if(result>=0){
    if(++score[result]===3)winner=result
    emit('win',actors[result])
   }
  }
 }
 function observe(){
  return {round,time:frame*STEP,score:[...score],winner,result,actors:actors.map(a=>({...a})),shots:shots.map(s=>({...s})),pickups:pickups.map(p=>({...p})),walls:walls.map(b=>({...b})),events:events.slice(-6).map(e=>({...e}))}
 }
 start()
 return {entities,actors,score,shots,pickups,walls,events,tick,next,observe,get frame(){return frame},get round(){return round},get result(){return result},get winner(){return winner}}
}
