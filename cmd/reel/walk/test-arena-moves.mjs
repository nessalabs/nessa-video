import test from 'node:test'
import assert from 'node:assert/strict'
import {PerspectiveCamera} from 'three'
import {arenaSession} from './arena.js'
import {STEP} from './abilities.js'

function play(Moves,Parts=[{type:'counter',name:'points'}],cue){
 const Entities=[{Role:'player',Low:{X:0,Y:0,Z:0},High:{X:0,Y:2,Z:0}}]
 const Abilities=Moves.includes('flight')?{flight:{speed:[8,2,20],climb:[7],bank:[.45],ceiling:[12]}}:{}
 return arenaSession({Entities,Abilities,Moves,Parts,Speed:6,Jump:1.5,Glide:2,Gravity:18},new PerspectiveCamera(),cue)
}

test('jump and glide emit once each, land and reset while keys are held',()=>{
 const cues=[],s=play(['jump','glide'],undefined,type=>cues.push(type))
 const initial=s.observe()
 for(let round=0;round<2;round++){
  const input={jump:true,glide:true}
  s.tick(input)
  assert(s.observe().player.y>0)
  assert(s.observe().started)
  let glided=false
  for(let i=0;i<300;i++){
   s.tick(input)
   glided||=s.game.player.gliding
  }
  assert(glided)
  assert.equal(s.observe().player.y,0)
  assert.deepEqual(s.observe().rules.events,['world.jump','world.glide','world.land'])
  assert.deepEqual(cues.splice(0),['jump','glide','land'])
  s.reset()
  assert.deepEqual(s.observe(),initial)
 }
})

test('dash changes distance, preserves diagonal normalization and emits one move',()=>{
 const sprint=play(['dash']),diagonal=play(['dash']),walk=play(['jump'])
 for(let i=0;i<12;i++){
  sprint.tick({x:1,dash:true})
  diagonal.tick({x:1,z:1,dash:true})
  walk.tick({x:1,dash:true,toggle:true})
 }
 assert(sprint.game.player.x>walk.game.player.x)
 assert(Math.abs(walk.game.player.x-6*STEP*12)<1e-8)
 assert(Math.abs(Math.hypot(diagonal.game.player.x,diagonal.game.player.z)-sprint.game.player.x)<1e-8)
 assert.deepEqual(sprint.observe().rules.events.sort(),['world.dash','world.move'])
 assert.deepEqual(walk.observe().rules.events,['world.move'])
})

test('flight honors tuning, held toggle, board pause, landing and reset',()=>{
 const s=play(['flight','jump'],[{type:'board',kind:'grid',name:'gate',map:'PG/..'},
  {type:'when',name:'world.takeoff',open:'gate'},{type:'when',name:'gate.goal',open:'world'},
  {type:'when',name:'world.land',win:'true'}])
 s.game.tune('flight','speed',10)
 s.tick({toggle:true})
 const snapshot=s.observe()
 assert.equal(snapshot.rules.active,'gate')
 for(let i=0;i<40;i++)s.tick({rise:1,z:1})
 assert.deepEqual(s.observe().player,snapshot.player)
 assert(s.actBoard('right'))
 s.tick({})
 for(let i=0;i<12;i++)s.tick({z:1,rise:1})
 assert(Math.abs(s.game.player.z-1)<1e-8)
 s.tick({toggle:true})
 for(let i=0;i<120;i++)s.tick({toggle:true})
 assert(s.observe().won)
 assert.deepEqual(s.observe().rules.events.filter(e=>e.startsWith('world.')),['world.takeoff','world.move','world.land'])
 s.reset()
 s.tick({toggle:true})
 assert.equal(s.observe().rules.active,'gate')
})

test('a held flight key keeps screen-relative steering until released',()=>{
 const s=play(['flight'])
 for(let i=0;i<40;i++)s.tick({toggle:true,x:1},true)
 assert.equal(s.game.player.x,0)
 assert(s.game.player.flying)
 s.tick({z:-1},true)
 assert(s.game.player.x>0)
 s.tick({toggle:true},true)
 assert(!s.game.player.flying)
})

test('returning from a board accepts an immediate landing command',()=>{
 const s=play(['flight'],[{type:'board',kind:'grid',name:'gate',map:'PG/..'},
  {type:'when',name:'world.takeoff',open:'gate'},{type:'when',name:'gate.goal',open:'world'}])
 s.tick({toggle:true})
 assert(s.actBoard('right'))
 s.tick({toggle:true})
 assert(!s.game.player.flying)
})
