// Commands from keys, taps and local agents all run on the same clock.
export function runRules(config,create,cue,beat,onResult=cue){
 let game,elapsed,started,result,last,view
 const limit=config.Deadline||0
 function reset(){
  let seed=config.Seed
  const random=()=>((seed=(Math.imul(seed,1664525)+1013904223)>>>0)/4294967296)
  elapsed=0;started=false;result=null;last=null
  game=create({seed,target:config.Target||0,random,cue,beat})
  refresh()
 }
 function refresh(){
  view=game.view()
  if(!result){
   if(view.won)result='finish'
   else if(view.failed||(limit&&elapsed>=limit))result='fail'
   if(result)onResult?.(result)
  }
  view={...view,elapsed,started,won:result==='finish',failed:result==='fail',
   remaining:limit?Math.max(0,limit-elapsed):null}
  if(result==='fail'&&limit&&elapsed>=limit)view.status='Time’s up'
 }
 function update(time){
  if(result||!started||!Number.isFinite(time))return view
  const delta=Math.max(0,time-last)
  if(!delta)return view
  last=time
  const next=limit&&elapsed+delta>=limit-1e-9?limit:elapsed+delta
  game.tick?.(next-elapsed)
  elapsed=next
  if(game.tick||limit)refresh()
  else if(Math.floor(elapsed)!==Math.floor(view.elapsed))view={...view,elapsed}
  return view
 }
 function start(time){
  if(result||started||!Number.isFinite(time))return
  started=true
  last=time
  view={...view,started}
 }
 function emit(event,time){
  update(time)
  if(result||!game.emit||!Number.isFinite(time))return
  start(time)
  game.emit(event)
  refresh()
 }
 function act(action,time){
  update(time)
  if(result||!Number.isFinite(time))return false
  if(Number.isInteger(action)){
   if(action<0||action>=(view.cells?.length||0))return false
  }else if(!['up','down','left','right','use','undo'].includes(action)){
   if(config.Rules!=='compose'||typeof action!=='string'||!/^(open|do):[a-z][a-z0-9-]{0,23}$/.test(action))return false
  }
  const accepted=game.act(action)!==false
  if(accepted)start(time)
  refresh()
  return accepted
 }
 reset()
 return {reset,act,update,start,emit,allows:event=>game.allows?.(event)??true,get current(){return view},observe:()=>structuredClone({...view,elapsed})}
}
