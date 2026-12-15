import test from 'node:test'
import assert from 'node:assert/strict'
import {makeGame} from './game-logic.js'

function item(Role,x,z,w=1,h=1,d=1){
 return {Role,Low:{X:x-w/2,Y:0,Z:z-d/2},High:{X:x+w/2,Y:h,Z:z+d/2}}
}
function world(...objects){
 return makeGame({Environment:'expedition',Speed:20,Drive:15,Jump:1.6,Gravity:18,Glide:2.5,
  Entities:[item('player',0,0),...objects]})
}
function advance(g,n=1){for(let i=0;i<n;i++)g.tick(1/120)}
function events(g,type){return g.observe().events.filter(e=>e.type===type)}

test('high-speed diagonal motion slides across wall seams without penetrating',()=>{
 // Repeat on either side of the threshold for the static spatial index.
 for(const count of [12,32]){
  const g=world(...Array.from({length:count},(_,i)=>item('solid',1.5,2-2*i,.05,3,2)))
  g.input(0,{right:1,forward:1})
  for(let i=0;i<130;i++){
   advance(g)
   assert(g.actors[0].x<=1.5-.025-.28+1e-8)
  }
  assert(g.actors[0].z< -14,'failed to slide along wall')
 }
})

test('held jump fires once, rearms after release and keeps bounded history',()=>{
 const g=world()
 for(let i=0;i<100;i++){
  g.input(0,{jump:true})
  advance(g,150)
  assert(g.actors[0].ground)
  assert.equal(events(g,'jump').length,Math.min(i+1,96))
  g.input(0,{})
  advance(g)
 }
 g.reset()
 assert.deepEqual(g.observe().events,[])
 assert.equal(g.elapsed,0)
})

test('simultaneous pickup is counted once and a completed team cannot score again',()=>{
 const g=world(item('pickup',.725,0),item('finish',.725,0,5,3,1))
 g.input(1,{})
 advance(g)
 assert(g.won)
 for(const type of ['pickup','finish','complete'])assert.equal(events(g,type).length,1)
 const result=g.observe()
 advance(g,500)
 assert.deepEqual(g.observe(),result)
 g.reset()
 assert(!g.won&&g.stars.every(s=>!s.done)&&g.gates.every(b=>!b.done))
})

test('gate activation waits for pickups, then freezes the final navigation status',()=>{
 const g=world(item('finish',0,0,4),item('pickup',0,-6))
 advance(g)
 assert(!g.gates[0].done)
 g.intent(0,'goTo','pickup')
 advance(g,120)
 assert(g.stars[0].done&&!g.won)
 g.intent(0,'goTo','finish')
 advance(g,120)
 assert(g.won)
 assert.equal(g.observe().actors[0].goal.status,'arrived')
})

test('two simultaneous use commands grant exactly one driver and reset frees the seat',()=>{
 const g=world(item('car',.725,-2,2,1.6,4))
 for(const id of [0,1])g.input(id,{use:1})
 advance(g,20)
 const drivers=g.actors.filter(a=>a.mode==='drive')
 assert.equal(drivers.length,1)
 assert.equal(drivers[0].car.driver,drivers[0].id)
 assert.equal(events(g,'drive').length,1)
 g.reset()
 assert(g.actors.every(a=>a.mode==='foot'&&!a.car))
 assert.equal(g.entities[1].driver,null)
})

test('short swing cannot produce non-finite poses or submerge a rider',()=>{
 for(const h of [1,1.65,1.66,4]){
  const g=world(item('swing',0,-1,1,h))
  g.input(0,{use:true,forward:true})
  for(let i=0;i<120;i++){
   advance(g)
   const {x,y,z,distance}=g.feedback(0)
   assert([x,y,z,distance].every(Number.isFinite)&&y>=-1e-8,'invalid pose at height '+h)
  }
  assert.equal(g.actors[0].mode,h===4?'swing':'foot')
 }
})

test('blocked side exits never strand a pedestrian inside the car',()=>{
 const g=world(item('car',0,-2,2,1.6,4),item('solid',-1.85,-2,.4,2,4),item('solid',1.85,-2,.4,2,4))
 g.input(0,{use:true});advance(g)
 assert.equal(g.actors[0].mode,'drive')
 g.input(0,{});advance(g)
 g.input(0,{use:true});advance(g)
 const a=g.actors[0],car=g.entities[1]
 assert.equal(a.mode,'drive')
 assert.equal(car.driver,0)
 assert(g.feedback(0).blocked)
 assert.equal(events(g,'release').length,0)
 g.input(0,{forward:true});advance(g,120)
 g.input(0,{use:true});advance(g)
 assert.equal(a.mode,'foot')
 assert.equal(car.driver,null)
 assert.equal(events(g,'release').length,1)
 assert(Math.hypot(a.x-car.x,a.z-car.z)>car.w*.49+.28,'exited inside the car')
})

test('editing an observation cannot rewrite authoritative events',()=>{
 const g=world(item('pickup',0,0))
 advance(g)
 const state=g.observe()
 state.events[0].type='changed'
 state.entities[1].done=false
 state.actors[0].x=1000
 assert.equal(events(g,'pickup').length,1)
 assert(g.stars[0].done)
 assert.equal(g.actors[0].x,0)
})

test('trunks stop vehicles, pedestrians yield to bumpers and still block walkers',()=>{
 for(const driving of [false,true])for(const tree of [false,true]){
  const g=world(...(driving?[item('car',0,-2.5,2,1.5,4)]:[]))
  if(tree){
   g.buddy('off')
   g.setTerrain([{x:0,y:0,z:-9,w:.56,d:.56,h:6,role:'solid',material:'wood'}])
  }else{
   g.input(1,{})
   Object.assign(g.actors[1],{x:0,z:-9})
  }
  const impacts=[]
  g.onImpact=e=>impacts.push(e)
  g.input(0,{use:driving,forward:1})
  advance(g,360)
  const a=g.actors[0]
  const stop=-9+.28+(driving?2:.28)
  if(driving&&!tree){
   assert(a.z< -15&&!g.feedback(0).blocked)
   assert(g.actors[1].z<=a.z-2.28+1e-7)
  }else{
   assert(a.z>=stop-1e-8&&a.z<stop+.2)
   assert(g.feedback(0).blocked)
  }
  assert.equal(impacts.length,1)
  assert.equal(impacts[0].a,driving?'metal':'soft')
  assert.equal(impacts[0].b,tree?'wood':'soft')
  assert(impacts[0].speed>0&&impacts[0].mass>0)
 }
})

test('moving a prop scales with mass and sustained pushing produces one impact',()=>{
 for(const driving of [false,true]){
  const push=mass=>{
   const g=world(...(driving?[item('car',0,-2.5,2,1.5,4)]:[]),{...item('solid',0,-8),Mass:mass,Material:'plastic'})
   g.buddy('off')
   g.input(0,{forward:1,use:driving});advance(g,300)
   const b=g.loose[0],travel=-8-b.z
   assert(travel>0)
   assert(g.actors[0].z>b.z+.5)
   assert.equal(events(g,'impact').length,1)
   g.reset();assert.equal(b.z,-8);assert.equal(b.vz,0)
   return travel
  }
  assert(push(10)>push(1000))
 }
})

test('bumper clears the rising face of a ramp and the vehicle leaves the lip',()=>{
 const g=world(item('car',0,-2.5,2,1.5,4),item('ramp',0,-10,4,1.5,6))
 g.buddy('off');g.input(0,{use:true,forward:1})
 let airborne=false
 for(let i=0;i<300;i++){
  advance(g)
  if(g.actors[0].y>1.5&&!g.actors[0].ground)airborne=true
 }
 assert(airborne&&g.actors[0].z< -16&&g.actors[0].ground)
 assert.equal(events(g,'impact').length,0)
})

test('diagonal following never snaps repeatedly between cardinal headings',()=>{
 for(const right of [.1,.25,.5,1]){
  const g=world()
  g.input(0,{forward:.4,right:.4*right})
  const buddy=g.actors[1]
  let turn=0
  for(let i=0;i<600;i++){
   const yaw=buddy.yaw
   advance(g)
   turn=Math.max(turn,Math.acos(Math.cos(buddy.yaw-yaw)))
  }
  assert(buddy.z< -20&&turn<.35)
 }
})

test('buddy clears both bumpers, waits while driving and follows again on exit',()=>{
 for(const sign of [-1,1]){
  const g=world(item('car',0,-2.5,2,1.5,4))
  const [driver,buddy]=g.actors
  Object.assign(buddy,{x:0,z:-2.5+sign*2.31})
  g.input(0,{use:true,forward:sign<0,back:sign>0})
  advance(g,300)
  assert(Math.abs(buddy.x)>2&&Math.abs(buddy.z-driver.z)>8)
  assert(!g.feedback(0).blocked)
  g.input(0,{});advance(g);g.input(0,{use:true});advance(g)
  assert.equal(driver.mode,'foot')
  const gap=Math.abs(driver.z-buddy.z)
  advance(g,30)
  assert(Math.abs(driver.z-buddy.z)<gap)
 }
})

test('vehicle cannot push a pedestrian through a wall',()=>{
 const g=world(item('car',0,-2.5,2,1.5,4),item('solid',0,-10,5,4,1))
 g.input(1,{})
 Object.assign(g.actors[1],{x:0,z:-7})
 g.input(0,{use:true,forward:1})
 advance(g,360)
 assert(g.actors[1].z>=-9.22&&g.actors[1].z< -9)
 assert(g.actors[0].z>=g.actors[1].z+2.28-1e-7&&g.feedback(0).blocked)
})
