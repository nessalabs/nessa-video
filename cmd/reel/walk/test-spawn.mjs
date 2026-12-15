import assert from 'node:assert/strict'
import test from 'node:test'
import {makeGame} from './game-logic.js'
import {syncPose} from './expedition.js'

const item=(Role,x,z,w=1,d=1)=>({Role,Low:{X:x-w/2,Y:0,Z:z-d/2},High:{X:x+w/2,Y:2,Z:z+d/2}})
const world=(...items)=>makeGame({Environment:'expedition',Speed:8,Jump:2,Gravity:16,Entities:[item('player',0,0),...items]})
const points=g=>g.actors.map(a=>[a.x,a.z])

test('default starts stay stable even when the old partner occupied the host slot',()=>{
 const g=world()
 g.actors[1].x=0
 g.reset()
 assert.deepEqual(points(g),[[0,0],[1.45,0]])
})
test('reserve deterministic open starts around parked cars and generated trees',()=>{
 const g=world(item('car',1.45,0,2,4))
 const b=g.actors[1]
 assert(Math.abs(b.x-1.45)>=1.28||Math.abs(b.z)>=2.28)
 g.setTerrain([{x:0,y:0,z:0,w:.7,d:.7,h:6,role:'solid'}])
 const slots=points(g)
 for(const [x,z] of slots){
  assert(Math.abs(x)>=.63||Math.abs(z)>=.63)
  assert(Math.abs(x-1.45)>=1.28||Math.abs(z)>=2.28)
 }
 g.reset()
 assert.deepEqual(points(g),slots)
})
test('rejoining does not overlap the host standing in the old buddy slot',()=>{
 for(const rejoin of [g=>g.buddy('agent'),g=>g.input(1,{}),g=>g.intent(1,'goTo',{x:5,z:0})]){
  const g=world()
  g.buddy('off')
  g.input(0,{right:1})
  for(let i=0;i<25;i++)g.tick(1/120)
  g.input(0,{})
  for(let i=0;i<120;i++)g.tick(1/120)
  rejoin(g)
  const [a,b]=g.actors
  assert(Math.hypot(a.x-b.x,a.z-b.z)>=.56)
 }
})
test('guest snapshots snap short resets, smooth movement and publish the host clock',()=>{
 const g=world(),a=g.actors[0]
 const old=a.spawnId
 g.reset()
 const next=a.spawnId
 assert(next>old)
 syncPose(a,{x:1},['x'],.25,false)
 assert.equal(a.x,.25)
 syncPose(a,{x:0},['x'],.25,true)
 assert.equal(a.x,0)
 g.syncClock(42.2,true)
 assert.equal(g.observe().time,42.2)
 assert(g.observe().won)
 g.syncClock(0,false)
 assert(!g.observe().won)
 assert.equal(g.observe().time,0)
})
