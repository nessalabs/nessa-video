import assert from 'node:assert/strict'
import {PerspectiveCamera,Vector3} from 'three'
import {chaseCamera,vehicleView,cameraRig,cameras} from './camera-rig.js'

const camera=new PerspectiveCamera(57,1.6,.05,320),aim=new Vector3(0,1,0)
const follow=chaseCamera([])
for(let i=0;i<120;i++){
 const yaw=i*.06
 aim.set(10*Math.cos(yaw),1,10*Math.sin(yaw))
 follow(camera,aim,yaw%(2*Math.PI),.3,false,1/60)
 camera.updateMatrixWorld()
 assert(Math.abs(aim.clone().project(camera).x)<1e-6)
 assert(Math.abs(camera.position.distanceTo(aim)-9.29)<.02)
}

const forest=Array.from({length:50},(_,x)=>({x,y:0,z:80,w:1,d:1,h:8}))
const tree={x:0,y:0,z:4,w:.4,d:.4,h:7}
const rock={x:0,y:0,z:7,w:2,d:2,h:5}
for(const b of [tree,rock]){
 const chase=chaseCamera([...forest,b])
 aim.set(0,1,0)
 chase(camera,aim,0,.3,false,1/60)
 const blocked=camera.position.z
 assert(Math.abs(blocked-(b.z-b.d/2-.24))<1e-6)
 aim.x=4
 chase(camera,aim,0,.3,false,1/60)
 assert(camera.position.z>blocked&&camera.position.z<8.5)
 chase(camera,aim,0,.3,true,1/60,true)
 assert(Math.abs(camera.position.z-6.4*Math.cos(.3))<1e-6)
 aim.x=0
 chase(camera,aim,0,.3,false,1/60)
 assert(Math.abs(camera.position.z-blocked)<1e-6)
}
chaseCamera([{...rock,h:1}])(camera,aim,0,.3,false,1/60)
assert(camera.position.z>8.5)
const orbit=vehicleView(),bike={name:'motorcycle',speed:8}
assert(orbit.update(bike,1,.5,.016,false,.3).bike)
orbit.look()
assert.equal(orbit.update(bike,2,.6,.016,true,.3).yaw,2)
assert.equal(orbit.update(bike,2,.6,.1,false,.3).yaw,2)
assert(orbit.update(bike,2,.6,.7,false,.3).yaw<2)
assert.deepEqual(orbit.update(null,0,0,.016,false),{yaw:1,tilt:.5,switched:true,bike:false})

// City driving keeps the same framing at uneven render rates, even during
// a hard stop. A blocked sight line still retracts and eases back out.
for(const mode of ['drive','bike']){
 const p={x:0,y:0,z:0}
 let blocked=false
 const rig=cameraRig(camera,[],(x,z)=>!blocked||z<p.z+3)
 const k=cameras[mode]
 for(const dt of [1/60,1/30,1/144,1/24,1/60,1/120]){
  p.z-=15*dt
  rig.update(p,0,0,dt,mode)
  assert(Math.abs(camera.position.z-p.z-k.range)<1e-6)
 }
 rig.update(p,0,0,1/60,mode)
 assert(Math.abs(camera.position.z-p.z-k.range)<1e-6)
 blocked=true
 rig.update(p,0,0,1/60,mode)
 assert(camera.position.z-p.z<3)
 blocked=false
 rig.update(p,0,0,1/60,mode)
 assert(camera.position.z-p.z>3&&camera.position.z-p.z<k.range)
}
