import assert from 'node:assert/strict'
import * as T from 'three'
import {bindLimbs} from './rig.js'

for(const spawn of [[-2,0,17],[25,4,-80],[0,0,0]]){
 const model=new T.Group()
 model.position.set(...spawn)
 for(const sign of [1,-1]){
  for(const [part,y] of [['arm',.845],['hand',.62]]){
   const mesh=new T.Mesh(new T.BoxGeometry(.2,.385,.3))
   mesh.name=(sign===1?'left-':'right-')+part
   mesh.position.set(sign*.39,y,.002)
   model.add(mesh)
  }
 }
 const limbs=bindLimbs(model)
 assert.equal(limbs.length,2)
 for(const {joint,sign} of limbs){
  const shoulder=new T.Vector3(sign*.39,.999,.002)
  assert(joint.position.distanceTo(shoulder)<1e-6)
  const hand=joint.children[1]
  for(let i=0;i<=180;i++){
   model.rotation.y=i*.04
   joint.rotation.x=Math.sin(i*.1)*2.73
   const pos=model.worldToLocal(hand.getWorldPosition(new T.Vector3()))
   assert(Math.abs(pos.distanceTo(shoulder)-.379)<1e-6)
  }
 }
}
