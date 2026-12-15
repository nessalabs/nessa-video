import assert from 'node:assert/strict'
import test from 'node:test'
import {cityWorld} from './city-logic.js'

const actor=(Role,x=0,z=0)=>({Role,ID:Role,Name:Role,
 Low:{X:x-.5,Y:0,Z:z-.5},High:{X:x+.5,Y:1,Z:z+.5}})
const when=(name,effect)=>({type:'when',name:'world.'+name,...effect})
const board={type:'board',name:'lock',kind:'grid',map:'PG/..'}
function city(Parts,entities=[],options={},Deadline=10){
 return cityWorld({Speed:6,Jump:1,Gravity:16,Drive:24,Seed:1,Deadline,
  Entities:[actor('player'),...entities],Parts},options)
}
test('boarding a car opens a puzzle, then driving and exiting finish the run',()=>{
 for(const Deadline of [5,10]){
  const cues=[]
  const g=city([board,when('drive',{open:'lock'}),{type:'when',name:'lock.goal',open:'world'},
   when('exit',{win:'true'})],[actor('car',2)],{cue:key=>cues.push(key)},Deadline)
  g.tick(1)
  assert.equal(g.observe().rules.started,false)
  g.action('use')
  assert.equal(g.observe().rules.active,'lock')
  const before=g.observe()
  g.tick(1,{z:-1})
  assert.equal(g.observe().rules.remaining,Deadline-1)
  assert.equal(g.action('use'),false)
  assert.equal(g.time,before.time)
  assert.deepEqual(g.player,before.player)
  assert(g.rules.act('right'))
  assert.equal(g.observe().rules.active,'world')
  g.tick(.05,{z:-1})
  assert(g.car.speed>0)
  g.action('use')
  assert(g.observe().rules.won)
  const final=g.observe()
  g.tick(1,{x:1})
  assert.deepEqual(g.observe(),final)
  assert.equal(cues.filter(key=>key==='finish').length,1)
  g.reset()
  assert(!g.car)
  assert(!g.rules.paused)
  assert.equal(g.player.x,0)
  assert.equal(g.cars[0].speed,0)
  assert.equal(g.observe().rules.remaining,Deadline)
 }
})
test('a deadline expires on a board and reset discards unresolved NPC replies',async()=>{
 let reply
 const g=city([board,when('talk',{open:'lock'})],[actor('resident',2)],{ask:()=>new Promise(r=>reply=r)},1)
 g.action('talk')
 await Promise.resolve()
 assert(g.rules.paused)
 g.tick(1)
 assert(g.observe().rules.failed)
 assert(!g.rules.act('right'))
 g.reset()
 reply({action:'talk',line:'Old shift'})
 await new Promise(resolve=>setImmediate(resolve))
 assert.equal(g.dialog.length,0)
 assert(!g.people[0].pending)
 assert(g.memory.resident.length)
})
test('pickup and delivery grant resources, a separate action wins',()=>{
 const g=city([{type:'counter',name:'credit'},when('pickup',{add:'credit:1'}),
  when('delivered',{add:'credit:1'}),{type:'action',name:'buy',spend:'credit:2',win:'true'}],
  [actor('parcel',1),actor('delivery',3)])
 g.action('parcel')
 assert(!g.rules.act('do:buy'))
 g.action('parcel')
 assert(g.delivered&&!g.rules.paused)
 assert(g.rules.act('do:buy'))
 assert(g.observe().rules.won)
 g.reset()
 assert(!g.delivered&&!g.owned)
 assert.equal(g.observe().rules.counters.credit,0)
})
test('only fresh jumps and contact onsets count, without an audio sink',()=>{
 const g=city([{type:'counter',name:'count'},when('jump',{add:'count:1'}),when('impact',{add:'count:1'})],[actor('solid',2)])
 g.action('jump')
 g.action('jump')
 for(let i=0;i<100;i++)g.tick(1/120,{x:1})
 assert.deepEqual(g.observe().rules.events,['world.jump','world.impact'])
 assert.equal(g.observe().rules.counters.count,2)
})

test('delivery guard keeps the parcel until the requirement is met',()=>{
 const g=city([{type:'counter',name:'stamp'},
  {type:'guard',name:'world.delivered',need:'stamp:1'},
  {type:'action',name:'sort',add:'stamp:1'},when('delivered',{win:'true'})],
  [actor('parcel',1),actor('delivery',2)])
 g.action('parcel')
 g.action('parcel')
 assert(g.owned&&!g.delivered)
 assert(g.rules.act('do:sort'))
 g.action('parcel')
 assert(g.delivered&&g.rules.won)
})
