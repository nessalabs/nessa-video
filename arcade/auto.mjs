import assert from 'node:assert/strict'
import {route} from './route.mjs'
import {solve} from './solve.mjs'

// Read objective declarations only. Quoted hints can contain example inputs.
function declarations(source){
 return source.split(/\r?\n/).map(line=>{
  const [type,name]=line.trim().split(/\s+/)
  const fields=[...line.matchAll(/\s(\w+)=("(?:\\.|[^"\\])*"|\S+)/g)]
  return {type,name,...Object.fromEntries(fields.map(([,k,v])=>[k,v.replace(/^"|"$/g,'')]))}
 })
}
function enough(counters,requirements){
 return !requirements||requirements.split(',').every(pair=>{
  const [name,n]=pair.split(':')
  return counters[name]>=Number(n)
 })
}

function steps(board,rules){
 if(board.kind==='build'){
  assert.equal(+board.target,2,'Expected a two-building puzzle')
  return [15,16]
 }
 assert.equal(board.kind,'grid')
 const goal=rules.find(r=>r.name.startsWith(board.name+'.')&&(r.open||r.win==='true'))?.name.split('.')[1]
 const moves=solve(board.map,goal)
 assert(moves.length,'No route to '+board.name+'.'+goal)
 return moves
}

// City interaction range depends on the entity. Approach it on foot and stop
// before pressing the button, including when the player starts within reach.
async function approach(page,asset,distance){
 const [x,,z]=asset.at.split(',').map(Number)
 const p=await page.evaluate(()=>reelGame.observe().player)
 const length=Math.hypot(x-p.x,z-p.z)
 if(length<=distance)return
 await page.evaluate(input=>reelGame.act(input),{x:(x-p.x)/length,z:(z-p.z)/length})
 try{
  await page.waitForFunction(([x,z,d])=>{
   const p=reelGame.observe().player
   return Math.hypot(x-p.x,z-p.z)<=d
  },[x,z,distance])
 }finally{await page.evaluate(()=>reelGame.act({}))}
}

// Correct steering each animation frame while flying. The traversal navigation
// intent only plans ground routes. Stars are collected near chest height.
async function flyTo(page,asset){
 try{
  await page.waitForFunction(([x,y,z])=>{
   const s=reelGame.observe(),p=s.actors[0]
   if(s.rules.active!=='world'||s.rules.won||s.rules.failed)return true
   const dx=x-p.x,dy=y-.75-p.y,dz=z-p.z
   if(Math.hypot(dx,dz)<.45&&Math.abs(dy)<.55)return true
   reelGame.act({x:dx*.65,z:dz*.65,rise:dy})
   return false
  },asset.at.split(',').map(Number))
 }finally{await page.evaluate(()=>reelGame.act({}))}
}

export function auto(source){
 const rows=declarations(source)
 const of=type=>rows.filter(r=>r.type===type)
 const rules=of('when'),boards=of('board'),assets=of('asset')
 const world=of('world')[0]
 return async(page,see)=>{
  const run=token=>route(token)(page,see)
  const completed=new Set(),visited=new Set()
  const start=await see()
  for(const board of boards){
   if(!enough(start.counters,board.cost))await run('locked:'+board.name)
  }
  for(let turn=0;turn<64;turn++){
   const state=await see()
   assert(!state.failed,'Game failed')
   if(state.won)return run('win')
   if(state.active!=='world'){
    const board=boards.find(b=>b.name===state.active)
    assert(board&&!completed.has(board.name),'Unexpected board '+state.active)
    for(const move of steps(board,rules)){
     if(move==='use')assert(await page.evaluate(()=>reelGame.actBoard('use')))
     else await run(String(move))
    }
    completed.add(board.name)
    const after=await see()
    if(!after.won&&after.active===board.name)await run('open:world')
    continue
   }
   const ready=r=>enough(state.counters,r.need)&&enough(state.counters,r.spend)
   const available=r=>ready(r)&&!completed.has(r.open)&&r.fail!=='true'
   const candidates=rules.filter(r=>r.name.startsWith('world.')&&available(r)
    &&of('guard').every(g=>g.name!==r.name||ready(g)))
   const action=of('action').find(available)
   const board=boards.find(b=>!completed.has(b.name)&&enough(state.counters,b.cost)
    &&!rows.some(r=>r.open===b.name))
   const winner=candidates.find(r=>r.win==='true')
   if(!winner&&action){await run('do:'+action.name);continue}
   if(!winner&&board){await run('open:'+board.name);continue}
   const missing=new Set()
   for(const r of rows){
    for(const req of [r.need,r.spend,r.cost]){
     for(const pair of req?.split(',')||[])if(!enough(state.counters,pair))missing.add(pair.split(':')[0])
    }
   }
   const next=winner||candidates.find(r=>r.open)||candidates.find(r=>r.add&&missing.has(r.add.split(':')[0])&&!state.events.includes(r.name))
    ||candidates.find(r=>r.add&&missing.has(r.add.split(':')[0]))
    ||candidates.find(r=>r.add&&!state.events.includes(r.name))
    ||candidates.find(r=>r.add)
   assert(next,'No available world objective')
   const event=next.name.slice(6)
   const count=state.events.filter(e=>e===next.name).length
   const role=({pickup:world.game==='city'?'parcel':'pickup',delivered:'delivery',drive:'car',finish:'finish'})[event]||event
   const asset=assets.find(a=>!visited.has(a)&&(a.role||({'collectible-star':'pickup','finish-gate':'finish'})[a.name]||a.name)===role)
   const player=await page.evaluate(()=>{const s=reelGame.observe();return s.player||s.actors[0]})
   if(event==='land'&&!player.flying){
    // A jump or glide may still be descending. Wait for contact in that case.
    if(player.y>0&&!player.ground)await page.waitForFunction(([event,n])=>reelGame.observe().rules.events.filter(e=>e===event).length>n,[next.name,count])
    else await run(world.moves?.includes('flight')?'takeoff':'jump')
    continue
   }
   if(['jump','glide'].includes(event)&&player.y>0&&!player.flying){
    await page.waitForFunction(()=>{const s=reelGame.observe(),p=s.player||s.actors[0];return p.ground||p.y<=0||s.rules.won})
    continue
   }
   if(event==='takeoff'&&player.flying){await run('land');continue}
   if(event==='dash'&&count)await page.waitForTimeout(850)
   if(event==='takeoff'&&state.events.includes('world.land')){
    await page.evaluate(()=>reelGame.act({}))
    await page.waitForTimeout(350)
   }
   if(event==='move'){
    await page.evaluate(()=>reelGame.act({z:-1}))
   }else if(['jump','glide','dash','takeoff','land'].includes(event)){
    await run(event)
   }else if(event==='exit')await run('use')
   else{
    assert(asset,'Missing entity for '+next.name)
    if(event==='pickup'&&world.game!=='city'&&!player.flying&&Number(asset.at.split(',')[1])>2&&world.moves?.includes('flight')){
     await run('takeoff')
     continue
    }
    if(event!=='drive')visited.add(asset)
    if(world.game==='city'){
     await approach(page,asset,event==='drive'?2.8:1.5)
     await run(event==='drive'?'use':'parcel')
    }else if(player.flying)await flyTo(page,asset)
    else{
     const [x,,z]=asset.at.split(',')
     await run('go:'+x+':'+z)
    }
   }
   await page.waitForFunction(([event,count])=>reelGame.observe().rules.events.filter(e=>e===event).length>count,[next.name,count])
   if(event==='move')await page.evaluate(()=>reelGame.act({}))
  }
  throw Error('Exceeded playtest turn limit')
 }
}
