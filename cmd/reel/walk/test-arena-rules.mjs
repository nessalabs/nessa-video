import test from 'node:test'
import assert from 'node:assert/strict'
import {PerspectiveCamera} from 'three'
import {arenaSession} from './arena.js'

const entity=(Role,X)=>({Role,Low:{X,Y:0,Z:0},High:{X,Y:2,Z:0}})
const when=(name,effect)=>({type:'when',name,...effect})
function play(Parts,count=0,Deadline=0){
 const Entities=[entity('player',0),...Array.from({length:count},(_,i)=>entity('target',i+1))]
 const Abilities={flight:{speed:[8],climb:[7],bank:[.45],ceiling:[12]},swipe:{reach:[4],cooldown:[1]}}
 return arenaSession({Entities,Abilities,Parts,Speed:6,Gravity:18,Deadline},new PerspectiveCamera())
}

test('flight without crystals pauses on a board, returns to land and resets',()=>{
 const s=play([{type:'board',kind:'grid',name:'gate',map:'PG/..'},
  when('world.takeoff',{open:'gate'}),when('gate.goal',{open:'world'}),when('world.land',{win:'true'})])
 const initial=s.observe()
 assert.equal(initial.finished,false)
 for(let i=0;i<20;i++)s.tick({z:-1})
 s.tick({toggle:true})
 const airborne=s.observe()
 assert.equal(airborne.rules.active,'gate')
 assert.deepEqual(airborne.rules.events,['world.move','world.takeoff'])
 for(let i=0;i<60;i++)s.tick({toggle:true,x:1})
 assert.deepEqual(s.observe().player,airborne.player)
 assert(s.observe().elapsed>airborne.elapsed)
 assert(s.actBoard('right'))
 assert.equal(s.observe().rules.active,'world')
 s.tick({toggle:true})
 for(let i=0;i<60;i++)s.tick()
 const result=s.observe()
 assert(result.won)
 s.tick({x:1})
 assert.deepEqual(s.observe(),result)
 s.reset()
 assert.deepEqual(s.observe(),initial)
})

test('two crystals in one cast unlock an action, leaving completion to the rules',()=>{
 const s=play([{type:'counter',name:'light'},when('world.target',{add:'light:1'}),
  {type:'action',name:'shine',spend:'light:2',win:'true'}],2)
 for(let round=0;round<2;round++){
  assert(!s.action('shine'))
  s.tick({cast:true})
  s.tick()
  assert.deepEqual(s.observe().rules.events,['world.cast','world.target','world.target','world.complete'])
  assert(!s.observe().finished)
  assert(s.action('shine'))
  assert(s.observe().won)
  s.reset()
 }
})

test('deadline waits for input and runs on an open board',()=>{
 const s=play([{type:'board',kind:'grid',name:'gate',map:'PG/..'},when('world.takeoff',{open:'gate'})],0,1)
 for(let i=0;i<130;i++)s.tick()
 assert.equal(s.observe().elapsed,0)
 s.tick({toggle:true})
 for(let i=0;i<130;i++)s.tick()
 assert(s.observe().failed)
 assert(!s.actBoard('right'))
})

test('unmodified arena keeps the original crystal victory',()=>{
 const s=play(undefined,1)
 s.tick({cast:true})
 assert.deepEqual(s.observe(),s.game.observe())
 assert(s.observe().won)
})
