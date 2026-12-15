import assert from 'node:assert/strict'
import * as T from 'three'
import {makeArena,STEP} from './abilities.js'
import {arenaView} from './arena.js'

const entity=(Role,X)=>({Role,Low:{X,Y:0,Z:0},High:{X,Y:2,Z:0}})
const game=makeArena({Speed:6,Gravity:18,Entities:[entity('player',0),entity('target',-5)],
 Abilities:{flight:{speed:[8],climb:[7],bank:[.45],ceiling:[12]},pulse:{speed:[10],cooldown:[1]}}})
const camera=new T.PerspectiveCamera(57,1,.05,320),view=arenaView(game,camera),p=game.player
function advance(n,input={},manual=true){
 for(let i=0;i<n;i++){
  view.tick({x:0,z:0,...input},manual)
  view.update(STEP)
  camera.updateMatrixWorld()
  const center=new T.Vector3(p.x,p.y+1.25,p.z).project(camera)
  assert(Math.abs(center.x)<.25&&Math.abs(center.y)<.35)
 }
}
advance(1,{toggle:true})
advance(80,{x:1})
assert.equal(p.x,0)
advance(40,{z:-1})
assert(p.x>2&&Math.abs(p.z)<.03)
advance(180)
const before=camera.quaternion.clone()
advance(1,{cast:true})
assert(game.effects.length&&p.yaw<0)
assert(camera.quaternion.angleTo(before)<.001)
advance(120,{x:-1},false)
assert(p.x<0&&camera.position.x>p.x)
advance(1,{toggle:true})
advance(180)
assert(Math.abs(camera.position.z-p.z-7)<.01)
advance(10,{x:1})
assert(Math.abs(p.z)<.03)
game.reset()
view.reset()
advance(1)
assert.deepEqual(camera.position.toArray(),[0,4,7])

// Hold a bank through full circles, then land facing almost backwards.
for(const aspect of [390/844,9/16,16/9]){
 for(const ticks of [2,4]){
  camera.aspect=aspect
  camera.updateProjectionMatrix()
  game.reset()
  view.reset()
  const model=new T.Group()
  advance(1,{toggle:true})
  advance(120)
  for(let frame=0;frame<480/ticks;frame++){
   for(let i=0;i<ticks;i++)view.tick({x:1,z:-1},true)
   view.pose(model)
   view.update(ticks*STEP)
   camera.updateMatrixWorld()
   const harness=model.localToWorld(new T.Vector3(0,1.25,0)).project(camera)
   assert(Math.abs(harness.x)<.025)
   for(const side of [-1,1]){
    const tip=model.localToWorld(new T.Vector3(side*2.15,2,-.77)).project(camera)
    assert(Math.abs(tip.x)<.94&&Math.abs(tip.y)<.8)
   }
   const ground=new T.Vector3(p.x,0,p.z).project(camera)
   assert(ground.y>-.85)
  }
  const start=camera.quaternion.clone(),oldZ=p.z
  advance(1,{toggle:true,z:-1})
  assert(camera.quaternion.angleTo(start)<.02)
  assert(p.z>oldZ)
  advance(190)
  assert(Math.abs(camera.position.x-p.x)<.01)
 }
}
