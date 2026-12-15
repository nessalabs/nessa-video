import {moveStep,resetMoves} from './movement.js'
import {botController} from './bot.js'
// Shared by the browser, a local agent, and fixed-step tests. All positions in metres.
export const STEP=1/120
const clamp=(x,lo,hi)=>Math.max(lo,Math.min(x,hi))
const distance=(a,b)=>Math.hypot(a.x-b.x,a.y-b.y,a.z-b.z)
const axis=n=>Number.isFinite(n)?clamp(n,-1,1):0
export function makeArena(config,cue=()=>{},emit=()=>{}){
 const moves=config.Moves?.length>0
 function movementEvent(type){
  emit(type)
  if(type!=='move')cue(type==='takeoff'?'glide':type==='dash'?'boost':type)
 }
 const entities=config.Entities.map(({ID:tag,Role:role,Low:l,High:h},id)=>({
  id,tag,role,x:(l.X+h.X)/2,y:l.Y,z:(l.Z+h.Z)/2,h:h.Y-l.Y
 }))
 const spawn=entities.find(e=>e.role==='player')
 const targets=entities.filter(e=>e.role==='target').map(e=>({...e,y:e.y+e.h/2}))
 const player={},effects=[],settings=structuredClone(config.Abilities)
 const actions=['pulse','arc','fan','star','swipe'].filter(k=>settings[k])
 const bots=entities.filter(e=>e.role==='enemy'||e.role==='bot').map(e=>({
  ...e,team:e.role==='enemy'?'enemy':'ally'
 }))
 const controllers=bots.map(b=>{
  const ctrl=botController(config.Entities[b.id].Bot,config.Seed^Math.imul(b.id+1,2654435761))
  b.profile=ctrl.profile
  return ctrl
 })
 function tuneBot(id,patch){
  const i=bots.findIndex(b=>b.id===id||b.tag===id)
  if(i<0)throw Error('Unknown bot '+id)
  return controllers[i].tune(patch)
 }
 let action=actions[0],elapsed,started,score,enemyScore
 const finished=()=>score+enemyScore===targets.length
 function place(p,e){
  Object.assign(p,{x:e.x,y:e.y,z:e.z,h:e.h,bank:0,yaw:Math.PI,flying:false,step:0,moving:false,cooldown:0,landSpeed:0})
 }
 function reset(){
  place(player,spawn)
  if(moves){resetMoves(player);player.ground=player.y<=0}
  bots.forEach((b,i)=>{place(b,entities[b.id]);controllers[i].reset()})
  for(const t of targets){t.lit=false;t.team=null}
  effects.length=0;elapsed=score=enemyScore=0;started=false
 }
 reset()
 function tune(key,param,value){
  const p=Object.hasOwn(settings,key)&&Object.hasOwn(settings[key],param)&&settings[key][param]
  if(!p||!Number.isFinite(value))throw Error('Expected a known ability control and finite number')
  return p[0]=clamp(value,p[1],p[2])
 }
 const origin=(p=player)=>({x:p.x,y:p.y+p.h*.62,z:p.z})
 function lock(actor=player,kind=action){
  const from=origin(actor)
  let best=null,d=Infinity
  for(const t of targets)if(!t.lit){
   const cost=distance(t,from)+(guidance(t,actor,kind)?100:0)
   if(cost<d){best=t;d=cost}
  }
  return best
 }
 function light(t,team='ally'){
  if(t.lit)return
  t.lit=true;t.team=team
  if(team==='enemy')enemyScore++;else score++
  if(finished())cue(score>enemyScore?'finish':score===enemyScore?'select':'fail')
  else cue(team==='enemy'?'hit':'pickup',team==='enemy'?.45:1,t)
  effects.push({kind:'burst',team,x:t.x,y:t.y,z:t.z,age:0,duration:.46})
 }
 function guidance(t=lock(),actor=player,kind=action){
  if(!t)return ''
  const o=origin(actor),d=distance(o,t),dx=t.x-o.x,dz=t.z-o.z
  if(settings.flight&&actor.y<Math.min(settings.flight.ceiling[0],t.y-4))return 'Fly higher'
  const reach=settings[kind].reach?.[0]??14
  if(d<=reach)return ''
  if(Math.abs(o.y-t.y)>reach)return o.y>t.y?'Descend':'Fly higher'
  const direction=Math.abs(dx)>Math.abs(dz)?(dx<0?'left':'right'):(dz<0?'forward':'back')
  return 'Move '+direction+' · '+Math.ceil(d)+' m'
 }
 function cast(actor,action,t,miss=false){
  if(actor.cooldown>0||!t||!action||guidance(t,actor,action))return
  const team=actor.team||'ally'
  const p=settings[action],o=origin(actor),dist=Math.max(.001,distance(o,t))
  if(actor===player)cue('cast')
  actor.cooldown=p.cooldown[0]
  actor.yaw=Math.atan2(t.x-o.x,t.z-o.z)
  if(action==='swipe'){
   effects.push({...o,kind:action,age:0,duration:.23,r:p.reach[0]})
   for(const b of targets)if(distance(b,o)<=p.reach[0])light(b)
   return
  }
  const length=action==='star'?p.reach[0]:dist
  for(const offset of action==='fan'?[-1,0,1]:[0]){
   const a=offset*(p.spread?.[0]||0),dx=t.x-o.x,dz=t.z-o.z
   effects.push({...o,o,kind:action,team,miss,age:0,duration:length/p.speed[0],speed:p.speed[0],
    dx:(dx*Math.cos(a)+dz*Math.sin(a))*length/dist,
    dz:(dz*Math.cos(a)-dx*Math.sin(a))*length/dist,dy:(t.y-o.y)*length/dist+(miss?1.7:0),
    height:p.height?.[0]||0})
  }
 }
 function advance(e){
  e.age+=STEP
  if(!e.o)return e.age>=e.duration
  if(e.returning){
   const pos=origin(),len=distance(pos,e)
   if(len<.24||e.age>e.duration+4)return true
   const k=Math.min(1,e.speed*STEP/len)
   e.x+=(pos.x-e.x)*k;e.y+=(pos.y-e.y)*k;e.z+=(pos.z-e.z)*k
  }else{
   const t=Math.min(1,e.age/e.duration)
   e.x=e.o.x+t*e.dx;e.z=e.o.z+t*e.dz;e.y=e.o.y+t*e.dy+4*e.height*t*(1-t)
  }
  if(!e.miss)for(const b of targets)if(!b.lit&&distance(b,e)<.64){
   light(b,e.team)
   if(e.kind!=='star')return true
  }
  if(e.age>=e.duration&&e.kind==='star')e.returning=true
  return !e.returning&&e.age>=e.duration
 }
 function legacyMovement(p,input,f){
  const wasHigh=p.y>0
  if(input.toggle&&f){p.flying=!p.flying;p.landSpeed=0}
  if(p.flying)p.y=clamp(p.y+(p.y<.85?1:axis(input.rise))*f.climb[0]*STEP,Math.min(p.y,.85),f.ceiling[0])
  else {p.landSpeed+=config.Gravity*STEP;p.y=Math.max(0,p.y-p.landSpeed*STEP)}
  if(p===player){
   if(input.toggle&&p.flying)cue('glide')
   if(wasHigh&&p.y===0)cue('land')
  }
  return p.flying?f.speed[0]:config.Speed
 }
 function move(p,input){
  const f=settings.flight,x=axis(input.x),z=axis(input.z)
  const rate=moves&&p===player?moveStep(config,p,{...input,x,z,rise:axis(input.rise)},STEP,movementEvent,0,f):legacyMovement(p,input,f)
  const speed=rate/Math.max(1,Math.hypot(x,z))
  // The central clearing is bounded before the procedural tree belt.
  p.x=clamp(p.x+x*speed*STEP,-9,9)
  p.z=clamp(p.z+z*speed*STEP,-21,21)
  p.bank+=((p.flying?-x*f.bank[0]:0)-p.bank)*(1-Math.exp(-7*STEP))
  p.moving=!!(x||z)
  if(p.moving){p.step+=STEP*speed*2;p.yaw=Math.atan2(x,z)}
  p.cooldown=Math.max(0,p.cooldown-STEP)
 }
 function tick(input={}){
  if(actions.includes(input.select)&&action!==input.select){action=input.select;cue('select')}
  if(input.cast||input.toggle||axis(input.x)||axis(input.z)||axis(input.rise)||moves&&(input.jump||input.glide||input.dash))started=true
  if(started&&!finished())elapsed+=STEP
  move(player,input)
  if(input.cast)cast(player,action,lock())
  if(started&&!finished())bots.forEach((b,i)=>{
   const t=lock(b,'pulse')
   const k=controllers[i].input(STEP,b,t,!guidance(t,b,'pulse'),settings.flight)
   move(b,k)
   if(k.cast)cast(b,'pulse',t,k.miss)
  })
  else for(const b of bots)b.moving=false
  for(let i=effects.length-1;i>=0;i--)if(advance(effects[i]))effects.splice(i,1)
 }
 function observe(){
  const {moveState,...snapshot}=player
  if(moves)snapshot.dashCooldown=moveState.cooldown
  return {player:snapshot,action,elapsed,score,cooldown:player.cooldown,nearest:lock()?.tag,guidance:guidance(),
   ...(moves?{moves:[...config.Moves]}:{}),
   bots:bots.map(b=>({...b,profile:{...b.profile}})),targets:targets.map(t=>({...t})),
   started,enemyScore,finished:finished(),won:finished()&&score>enemyScore,tie:finished()&&score===enemyScore}
 }
 return {entities,player,bots,tuneBot,targets,effects,settings,actions,tick,reset,observe,tune,lock,get action(){return action}}
}
