// node test-wheels.mjs /path/to/reel-asset-library/dist/models
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {join} from 'node:path'
import {GLTFLoader} from 'three/addons/loaders/GLTFLoader.js'
import * as T from 'three'
import {wheelRig} from './wheels.js'

const loader=new GLTFLoader()
const expected={
 'city-car':4,'city-bus':4,'delivery-van':4,'pickup-truck':4,
 'rally-car':4,'sports-car':4,'race-car':4,tractor:4,atv:4,'go-kart':4,
 motorcycle:2,'motocross-bike':2,'dump-truck':6,'crane-truck':6,
 forklift:4,'road-roller':3,'wheel-loader':2
}
const close=(a,b,msg)=>assert(Math.abs(a-b)<1e-5,msg+' '+a+' != '+b)
for(const [name,count] of Object.entries(expected)){
 const d=readFileSync(join(process.argv[2],name+'.glb'))
 const {scene}=await loader.parseAsync(d.buffer.slice(d.byteOffset,d.byteOffset+d.byteLength),'')
 scene.rotation.y=.67;scene.position.set(2,3,-1);scene.scale.setScalar(1.5)
 scene.updateMatrixWorld(true)
 const original=new Map(scene.children.map(m=>[m,m.matrixWorld.clone()]))
 const rig=wheelRig(scene)
 assert.equal(rig.wheels.length,count,name)
 scene.updateMatrixWorld(true)
 for(const [m,mat] of original)mat.elements.forEach((v,i)=>close(v,m.matrixWorld.elements[i],name+' moved on bind'))
 for(const w of rig.wheels){
  close(w.r,w.p.y,name+' radius')
  if(w.label==='wheel-drum')close(w.r,.77,name)
  if(count>2&&w.label!=='wheel-drum'){
   for(const mesh of w.hub.children){
    const center=new T.Box3().setFromBufferAttribute(mesh.geometry.attributes.position).getCenter(new T.Vector3())
    center.applyMatrix4(mesh.matrix).add(w.p)
    assert(center.x*w.p.x>0,name+' crossed sides')
    assert(Math.abs(center.z-w.p.z)<1.1*w.r,name+' wrong axle')
   }
  }
 }
 for(const dist of [1,-.62,0,20]){
  rig.pose(dist,.45)
  for(const w of rig.wheels){
   close(w.hub.rotation.x*w.r,dist,name+' rolled')
   close(w.hub.rotation.y,w.label==='wheel-front'?.45:0,name+' steering')
   const center=w.hub.children[0]
   const tire=new T.Box3().setFromBufferAttribute(center.geometry.attributes.position).getCenter(new T.Vector3())
   w.hub.updateMatrix()
   tire.applyMatrix4(center.matrix).applyMatrix4(w.hub.matrix)
   close(tire.distanceTo(w.p),0,name+' wobble')
  }
 }
 rig.follow({x:0,z:0,yaw:Math.PI-.15})
 rig.follow({x:0,z:-1,yaw:-Math.PI+.15})
 for(const w of rig.wheels)close(w.hub.rotation.x*w.r,1,name+' forward')
 rig.follow({x:0,z:0,yaw:Math.PI-.15})
 for(const w of rig.wheels)close(w.hub.rotation.x*w.r,0,name+' reverse')
 console.log(name,count,'OK')
}
