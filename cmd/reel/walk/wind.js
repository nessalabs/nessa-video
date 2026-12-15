import * as T from 'three'

// modelGroups bakes the authored placement into each child. Recover pivots
// in model space so recentering, scaling or turning the asset preserves them.
function bounds(parts){
 const box=new T.Box3()
 for(const mesh of parts){
  mesh.updateMatrix()
  if(!mesh.geometry.boundingBox)mesh.geometry.computeBoundingBox()
  box.union(mesh.geometry.boundingBox.clone().applyMatrix4(mesh.matrix))
 }
 return box
}
function joint(model,parts,center){
 const group=new T.Group()
 group.position.copy(center)
 model.add(group)
 for(const mesh of parts){
  mesh.position.sub(center)
  group.add(mesh)
 }
 return group
}

export function windRig(model){
 const strips=Array.from({length:16},()=>[]),sail=[],boom=[]
 for(const mesh of model.children){
  if(!mesh.isMesh)continue
  const match=/^cloth-(\d+)$/.exec(mesh.name)
  if(match)strips[Number(match[1])-1]?.push(mesh)
  if(mesh.name==='sail')sail.push(mesh)
  if(mesh.name==='boom')boom.push(mesh)
 }
 let ribbon,start,width,heading,mast,trim
 if(strips.every(group=>group.length)){
  const centers=strips.map(group=>bounds(group).getCenter(new T.Vector3()))
  const step=centers[15].clone().sub(centers[0]).divideScalar(15)
  width=Math.hypot(step.x,step.z)
  heading=Math.atan2(-step.z,step.x)
  start=centers[0].clone().addScaledVector(step,-.5)
  ribbon=strips.map((parts,i)=>joint(model,parts,centers[i]))
 }
 if(sail.length&&boom.length){
  // The sail tapers toward the mast. Its upper edge identifies which end
  // of the boom is fixed even when the boat was authored at a different yaw.
  const center=bounds(boom).getCenter(new T.Vector3())
  const top=new T.Vector3(),p=new T.Vector3()
  let highest=-Infinity,n=0
  for(const mesh of sail){
   mesh.updateMatrix()
   const attr=mesh.geometry.attributes.position
   for(let i=0;i<attr.count;i++){
    p.fromBufferAttribute(attr,i).applyMatrix4(mesh.matrix)
    if(p.y>highest+1e-5){highest=p.y;top.set(0,0,0);n=0}
    if(p.y>=highest-1e-5){top.add(p);n++}
   }
  }
  const axis=top.divideScalar(n).sub(center).setY(0).normalize()
  let extent=0
  for(const mesh of boom){
   const attr=mesh.geometry.attributes.position
   for(let i=0;i<attr.count;i++)extent=Math.max(extent,p.fromBufferAttribute(attr,i).applyMatrix4(mesh.matrix).sub(center).dot(axis))
  }
  trim=Math.atan2(axis.x,axis.z)
  mast=joint(model,[...sail,...boom],center.addScaledVector(axis,extent))
 }
 if(!mast&&!ribbon)return ()=>{}
 return function update(timeSeconds,windSpeed,gust=.35,directionDegrees=0){
  // Same absolute-time gust field as internal/movement/wind.go.
  const phase=2*Math.PI*timeSeconds*(.65+.135*windSpeed)
  const speed=windSpeed*(1+gust*.55*Math.sin(phase))
  const lift=speed/(speed+2)
  const direction=directionDegrees*Math.PI/180-model.rotation.y
  if(mast) mast.rotation.y=lift*(.67*Math.cos(direction-trim)+.05*Math.sin(phase)+.025*Math.sin(phase*3))
  if(!ribbon)return
  let x=start.x,z=start.z
  for(let i=0;i<ribbon.length;i++){
   const u=(i+.5)/ribbon.length,wave=phase-7.8*u
   const angle=direction+lift*((.22+.54*u)*Math.sin(wave)+.14*Math.sin(2*wave+.5))
   const dx=width*Math.cos(angle),dz=-width*Math.sin(angle)
   // Pivot every stripe with its panel and integrate from the fixed hoist.
   ribbon[i].rotation.y=angle-heading
   ribbon[i].position.set(x+dx*.5,start.y+width*u*u*(-3.5*(1-lift)+.4*lift*Math.sin(wave)),z+dz*.5)
   x+=dx;z+=dz
  }
 }
}

// A response of zero explicitly opts out. Untagged scenery stays rigid unless
// the author asks for sway. Only the visual pivot moves, the root stays planted.
export function windBindings(models,config){
 const updates=[]
 models.forEach((model,i)=>{
  const gain=config.Entities[i].WindResponse
  if(gain===0)return
  if(model.children.some(o=>o.name==='cloth-1'||o.name==='sail')){
   const update=windRig(model)
   updates.push((t,speed)=>update(t,speed*(gain??1)))
  }else if(gain>0){
   const rest=model.rotation.z
   updates.push((t,speed)=>{
    const phase=2*Math.PI*t*(.65+.135*speed)
    model.rotation.z=rest-Math.min(.35,speed*.012*gain)*(1+.19*Math.sin(phase))
   })
  }
 })
 return t=>{for(const update of updates)update(t,config.Wind??5)}
}
