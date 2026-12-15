import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {PerspectiveCamera} from 'three'
import {cityWorld} from './city-logic.js'
import {cameraRig} from './camera-rig.js'
const config=JSON.parse(readFileSync(process.argv[2],'utf8').split('window.view=')[1].split(';window.packed=')[0]).game
const game=cityWorld(config),camera=new PerspectiveCamera(),rig=cameraRig(camera,game.rooms,game.free)
const step=(frames,input={})=>{for(let i=0;i<frames;i++)game.tick(1/120,input)}
const pose=angle=>rig.update(game.player,angle,0,1/60,!!game.car)
assert.equal(pose(-Math.PI/2).mode,'walk')
step(220,{x:1})
for(let i=0;i<360;i++){
 assert.equal(pose(i*Math.PI/180).mode,'room')
 assert(game.free(camera.position.x,camera.position.z,.17))
}
game.action('parcel')
assert(game.wanted&&game.owned)
step(1600)
console.log(game.observe().events,game.people.filter(a=>a.role==='officer').map(a=>[a.x,a.z,a.mode]))
assert(!game.wanted&&!game.owned)
step(290,{x:-1})
step(50,{z:-1})
game.action('use');assert.equal(pose(0).mode,'drive')
step(150,{z:-1})
assert(game.car.speed>0)
game.action('use');assert.equal(pose(0).mode,'walk')
const duel=cityWorld(config)
duel.action('tool')
duel.action('fire')
for(let i=0;i<240;i++)duel.tick(1/120)
assert(duel.hp<5)
assert(duel.observe().events.some(e=>e.kind==='bow'))
const delayed=[]
const asyncGame=cityWorld(config,{ask:()=>new Promise(r=>delayed.push(r))})
for(let i=0;i<210;i++)asyncGame.tick(1/120,{x:1})
asyncGame.action('talk','one')
asyncGame.action('talk','two')
await Promise.resolve()
delayed[1]({action:'talk',line:'latest'})
delayed[0]({action:'talk',line:'stale'})
await new Promise(r=>setImmediate(r))
assert.equal(asyncGame.dialog.at(-1).text,'latest')
console.log('City camera, item, dispatch, withdrawal, driving, arcade and stale response tests passed.')
const courier=cityWorld(config)
const walk=(n,x,z)=>{for(let i=0;i<n;i++)courier.tick(1/120,{x,z})}
walk(220,1,0)
walk(38,0,-1)
courier.action("talk","May I deliver the tape?")
assert(courier.observe().authorized)
walk(38,0,1)
courier.action('parcel')
// Stay in the open lane, clear of the parked cab at x=4.
walk(220,-1,0)
walk(1450,0,-1)
walk(110,1,0)
courier.action('parcel')
assert(courier.delivered)
courier.tick(1/120,{x:'oops',z:Infinity})
assert(Number.isFinite(courier.player.x+courier.player.z))


// Cover contact onset and persistent input without sound loops.
for(const driving of [false,true]){
 for(const material of ['soft','metal','wood','stone']){
  const g=cityWorld(config),hits=[]
  g.onImpact=hit=>hits.push(hit)
  const x=material==='wood'?7.8:material==='stone'?12:0
  const z=material==='wood'?19:material==='stone'?34:30
  Object.assign(g.player,{x,z})
  if(driving){
   Object.assign(g.cars[0],{x,z})
   g.action('use')
  }
  if(material==='soft')Object.assign(g.people[0],{x,z:z-6})
  if(material==='metal')Object.assign(g.cars[1],{x,z:z-6})
  for(let i=0;i<240;i++)g.tick(1/120,{z:-1})
  assert.equal(hits.length,1,JSON.stringify(hits))
  assert.equal(hits[0].a,driving?'metal':'soft')
  assert.equal(hits[0].b,material)
  assert(hits[0].speed>1&&hits[0].mass>0&&Number.isFinite(hits[0].mass))
  assert(g.player.z>z-(material==='wood'?7:material==='stone'?7:6))
  if(driving)assert.equal(g.car.speed,0)
  const stopped=g.player.z
  for(let i=0;i<60;i++)g.tick(1/120,{z:1})
  assert(g.player.z>stopped)
 }
}
console.log('Pedestrian and vehicle contact, material and separation tests passed.')

const custom=structuredClone(config)
Object.assign(custom.Entities.find(o=>o.Role==='player'),{Mass:60,Material:'rubber'})
Object.assign(custom.Entities.find(o=>o.Role==='clerk'),{Mass:30,Material:'plastic'})
const tuned=cityWorld(custom)
Object.assign(tuned.people[0],{x:0,z:13})
let impact
tuned.onImpact=hit=>impact=hit
for(let i=0;i<60;i++)tuned.tick(1/120,{z:-1})
assert.equal(impact.a,'rubber')
assert.equal(impact.b,'plastic')
assert.equal(impact.mass,20)
