// A seeded local controller. It emits movement and cast inputs. Only the
// arena owns motion, cooldowns, contact tests and scoring.
const bounds={Aggression:[0,1],Accuracy:[0,1],Reaction:[.1,3]}
export function botController(spec,seed){
 const {Presets,Difficulty,Aggression,Accuracy,Reaction}=spec
 const profile={Difficulty,Aggression,Accuracy,Reaction}
 let state,wait,target
 function random(){
  state=(Math.imul(1664525,state)+1013904223)>>>0
  return state/4294967296
 }
 function reset(){
  state=seed>>>0;target=null;wait=profile.Reaction
 }
 function tune(patch){
  const next={...profile}
  if(Object.hasOwn(patch,'Difficulty')){
   const key=patch.Difficulty
   if(!['easy','normal','hard'].includes(key)||!Presets?.[key])throw Error('Unknown bot difficulty')
   Object.assign(next,Presets[key],{Difficulty:key})
  }
  for(const [key,value] of Object.entries(patch)){
   if(key==='Difficulty')continue
   if(!Object.hasOwn(bounds,key)||!Number.isFinite(value))throw Error('Invalid bot setting '+key)
   const [min,max]=bounds[key]
   next[key]=Math.max(min,Math.min(max,value))
  }
  Object.assign(profile,next)
  wait=Math.min(wait,profile.Reaction)
  return {...profile}
 }
 function input(dt,body,nearest,ready,flight){
  wait-=dt
  const k={}
  if(wait<=0){
   target=nearest
   wait=profile.Reaction*(1.3-.6*profile.Aggression)*(.9+.2*random())
   if(target&&ready&&body.cooldown<=0){
    k.cast=true
    k.miss=random()>=profile.Accuracy
   }
  }
  if(!target||target.lit)return k
  const dx=target.x-body.x,dz=target.z-body.z,d=Math.hypot(dx,dz)
  const pace=.48+.52*profile.Aggression
  if(d>2+6*(1-profile.Aggression)){k.x=dx/d*pace;k.z=dz/d*pace}
  if(flight){
   const desired=Math.min(flight.ceiling[0],Math.max(.85,target.y-1))
   if(!body.flying&&(target.y>4||d>10&&profile.Aggression>.65))k.toggle=true
   if(body.flying||k.toggle)k.rise=Math.max(-pace,Math.min(pace,desired-body.y))
  }
  return k
 }
 reset()
 return {profile,input,reset,tune}
}
