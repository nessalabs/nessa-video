import * as T from 'three'

// Find each axle in model space once. Small hub caps and tread blocks inherit
// the pivot of their tire, including tandem rear axles and motorcycle spokes.
export function wheelRig(model){
 const parts=[]
 for(const mesh of model.children){
  const label=mesh.userData.name||mesh.name
  if(!/^(wheel-(front|rear|drum)|loader-(front|rear))$/.test(label))continue
  mesh.updateMatrix()
  const box=new T.Box3().setFromBufferAttribute(mesh.geometry.attributes.position).applyMatrix4(mesh.matrix)
  const p=box.getCenter(new T.Vector3()),size=box.getSize(new T.Vector3())
  parts.push({label,mesh,p,r:Math.min(size.y,size.z)/2})
 }
 const wheels=[]
 for(const {label,mesh,p,r} of parts.sort((a,b)=>b.r-a.r)){
  // Separate left and right tires even on fixed rear axles. A loader's
  // authored axle spans both sides and intentionally rotates as one piece.
  let wheel=wheels.find(w=>w.label===label&&Math.abs(w.p.z-p.z)<w.r*1.1&&
   (label.startsWith('loader-')||Math.abs(w.p.x-p.x)<w.r))
  if(!wheel){
   const hub=new T.Group()
   hub.position.copy(p);hub.name=label
   model.add(hub)
   wheel={hub,label,p,r:Math.max(.01,r)}
   wheels.push(wheel)
  }
  mesh.position.sub(wheel.p)
  wheel.hub.add(mesh)
 }
 let travel=0,previousX,previousZ,previousYaw
 function pose(distance,steer=0){
  for(const w of wheels){
   w.hub.rotation.set(distance/w.r,w.label==='wheel-front'?steer:0,0,'YXZ')
  }
 }
 function follow(v){
  if(previousYaw!==undefined){
   const dx=v.x-previousX,dz=v.z-previousZ
   // Match the midpoint heading used by drive(), including wrapped network yaw.
   const delta=v.yaw-previousYaw
   const yaw=previousYaw+Math.atan2(Math.sin(delta),Math.cos(delta))/2
   if(Math.hypot(dx,dz)<5)travel+=dx*Math.sin(yaw)+dz*Math.cos(yaw)
   else travel=0
  }
  previousX=v.x;previousZ=v.z;previousYaw=v.yaw
  pose(travel,v.steer||0)
 }
 return {wheels,pose,follow}
}
