import assert from 'node:assert/strict'
import test from 'node:test'
import {makeGame} from './game-logic.js'

const entity=(Role,ID,z,w=3,d=.2,h=2,x=0)=>({Role,ID,Low:{X:x-w/2,Y:0,Z:z-d/2},High:{X:x+w/2,Y:h,Z:z+d/2}})
const world=(options,...items)=>makeGame({Speed:6,Jump:1.8,Gravity:16,Drive:14,Entities:[entity('player','me',0),...items],...options})
const dt=1/120
function run(g,actions,until){
 g.input(0,actions)
 for(let n=0;n<1200;n++){
  g.tick(dt)
  if(until())return
 }
 assert.fail(JSON.stringify(g.observe()))
}

test('directional gate crossings, two complete driving laps, and restart',()=>{
 const g=world({Route:['blue','gold'],Laps:2,Deadline:35},
  entity('car','ride',0,1.5,3,1.4,1.4),entity('finish','blue',-10,6),entity('finish','gold',10,6))
 const cues=[]
 g.onCue=c=>cues.push(c)
 g.buddy('off')
 g.input(0,{use:true})
 g.tick(dt)
 const car=g.actors[0].car
 assert(car)
 run(g,{back:true},()=>car.z>11)
 assert.equal(g.progress.index,0)
 for(let lap=1;lap<=2;lap++){
  assert.equal(g.progress.lap,lap)
  run(g,{forward:true},()=>g.progress.next==='gold')
  run(g,{back:true},()=>g.progress.lap>lap||g.won)
 }
 assert.equal(cues.filter(c=>c==='finish').length,1)
 assert.equal(g.progress.index,2)
 assert.equal(g.observe().events.filter(e=>e.type==='finish').length,4)
 const end=g.observe()
 g.tick(10)
 assert.deepEqual(g.observe(),end)
 g.reset()
 assert.equal(g.progress.index,0)
 assert.equal(g.progress.lap,1)
 assert.equal(g.progress.remaining,35)
 assert.equal(car.z,0)
 assert(!g.won)
})
test('crossing from the wrong side or standing inside the gate earns nothing',()=>{
 const g=world({Route:['end']},entity('finish','end',-1))
 Object.assign(g.actors[0],{z:-1.01,vz:5})
 g.tick(dt)
 assert(!g.won)
 Object.assign(g.actors[0],{z:-1,vz:0})
 g.tick(dt)
 assert(!g.won)
})
test('landing saves the pose, recovery keeps pickups and clears intent, exhaustion freezes once',()=>{
 const g=world({Route:['coin','ledge','goal'],Lives:3,Deadline:20},
  entity('pickup','coin',-1),entity('platform','ledge',-4,3,2,1),
  entity('hazard','lava',-7,6,1,1),entity('finish','goal',-11))
 const a=g.actors[0],cues=[]
 g.onCue=c=>cues.push(c)
 g.buddy('off')
 run(g,{forward:true},()=>g.stars[0].done)
 run(g,{jump:true,forward:true},()=>g.progress.next==='goal')
 const saved=[a.x,a.y,a.z]
 g.intent(0,'goTo','goal')
 for(let i=0;i<150&&g.progress.lives===3;i++)g.tick(dt)
 assert.equal(g.progress.lives,2)
 assert.deepEqual([a.x,a.y,a.z],saved)
 assert(g.stars[0].done)
 assert(g.progress.remaining<20)
 assert.equal(g.observe().actors[0].goal,undefined)
 assert.deepEqual([a.vx,a.vy,a.vz,a.buffer],[0,0,0,0])
 a.y=NaN;g.tick(dt)
 assert.equal(g.progress.lives,2)
 g.setTerrain([{role:'solid',x:a.x,y:1,z:a.z,w:1,d:1,h:2}])
 a.y=-6;g.tick(dt)
 assert.equal(a.z,0)
 assert.equal(g.progress.lives,1)
 a.y=-6;g.tick(dt);g.tick(dt)
 assert(g.failed&&!g.won)
 assert.deepEqual(cues.filter(c=>['checkpoint','fail'].includes(c)),['checkpoint','fail'])
 g.reset()
 assert(!g.failed&&!g.stars[0].done)
 assert.equal(g.progress.lives,3)
 assert.equal(g.observe().events.length,0)
})
test('passive companion cannot save, collect, or spend a life',()=>{
 const g=world({Route:['ledge','coin'],Lives:1},entity('platform','ledge',-3,4,2,1),entity('pickup','coin',-6),entity('hazard','lava',-9))
 const b=g.actors[1]
 for(const z of [-3,-6,-9]){
  Object.assign(b,{x:0,y:z===-3?1:0,z})
  g.tick(dt)
 }
 assert.equal(g.progress.index,0)
 assert.equal(g.progress.lives,1)
 assert(!g.stars[0].done)
})
test('deadline ignores idle ticks, includes the last tick, rejects a late finish',()=>{
 for(const ticks of [1,2,3]){
  const g=world({Route:['gate'],Deadline:2*dt},entity('finish','gate',-1))
  for(let i=0;i<120;i++)g.tick(dt)
  assert.equal(g.progress.remaining,2*dt)
  Object.assign(g.actors[0],{z:-1+(ticks-.5)*dt*6,vz:-6})
  g.input(0,{forward:true})
  for(let i=0;i<4;i++)g.tick(dt)
  assert.equal(g.won,ticks<=2)
  assert.equal(g.failed,ticks>2)
  assert.deepEqual(g.progress,g.observe().progress)
 }
})
test('held movement must be released before it can cause another mistake',()=>{
 const g=world({Lives:2},entity('hazard','lava',-1))
 for(let i=0;i<120;i++){g.input(0,{forward:true});g.tick(dt)}
 assert.equal(g.progress.lives,1)
 assert.equal(g.actors[0].z,0)
 g.input(0,{})
 run(g,{forward:true},()=>g.failed)
})
test('a one-stop lap needs a new entry',()=>{
 const g=world({Route:['coin'],Laps:2},entity('pickup','coin',-1))
 run(g,{forward:true},()=>g.progress.lap===2)
 g.input(0,{})
 for(let i=0;i<60;i++)g.tick(dt)
 assert(!g.won)
 run(g,{back:true},()=>g.actors[0].z>1)
 run(g,{forward:true},()=>g.won)
})
test('no safe recovery freezes the run with a reason',()=>{
 const g=world({Lives:3},entity('hazard','lava',-10))
 Object.assign(g.entities[1],{w:100,d:100})
 g.tick(dt)
 assert(g.failed)
 assert.equal(g.observe().events.at(-1).target,'no safe spawn')
})
