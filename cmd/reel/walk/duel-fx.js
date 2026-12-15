import * as T from 'three'

const tau=Math.PI*2
const teams=[0xffba21,0x23eaff]
const highlights=[0xfff9b8,0xcfffff]
const bursts={
 // lifetime, spread, spark count, vertical lift
 pickup:[.64,1.15,12,1.6],
 hit:[.42,1.65,15,.45],
 block:[.48,1.52,12,.9],
 fire:[.19,.65,6,.15],
 dash:[.33,1.1,9,.65],
 win:[1.55,3.8,48,3.2]
}

function starGeometry(){
 const path=new T.Shape()
 for(let i=0;i<10;i++){
  const a=i*tau/10,r=i%2 ? .44 : 1
  if(i===0)path.moveTo(0,1)
  else path.lineTo(r*Math.sin(a),r*Math.cos(a))
 }
 path.closePath()
 return new T.ShapeGeometry(path).rotateX(-Math.PI/2)
}

export function duelFX(scene){
 const root=new T.Group(),pose=new T.Object3D(),tint=new T.Color()
 root.name='Duel effects'
 scene.add(root)
 // Refill shared batches each frame. Shrinking sparks need no individual materials.
 function batch(geometry,capacity,opacity=1){
  const material=new T.MeshBasicMaterial({transparent:true,opacity,depthWrite:false,
   side:T.DoubleSide,toneMapped:false})
  material.forceSinglePass=true
  const mesh=new T.InstancedMesh(geometry,material,capacity)
  mesh.count=0
  mesh.frustumCulled=false
  mesh.instanceMatrix.setUsage(T.DynamicDrawUsage)
  mesh.renderOrder=root.children.length+1
  root.add(mesh)
  return (color,x,y,z,s,yaw=0,tilt=0,height=s,depth=s)=>{
   if(mesh.count>=capacity)return
   pose.position.set(x,y,z)
   pose.rotation.set(tilt,yaw,0,'YXZ')
   pose.scale.set(s,height,depth)
   pose.updateMatrix()
   mesh.setMatrixAt(mesh.count,pose.matrix)
   mesh.setColorAt(mesh.count++,tint.setHex(color))
  }
 }
 const ring=(inner,arc=tau)=>new T.RingGeometry(inner,1,56,1,0,arc).rotateX(-Math.PI/2)
 const shadow=batch(ring(.72),2,.52)
 const halo=batch(ring(.88),96,.86)
 const bubble=batch(new T.SphereGeometry(1,24,16),2,.16)
 const swirl=batch(ring(.934,tau*.68),8,.92)
 const bead=batch(new T.OctahedronGeometry(1,1),384,.85)
 const star=batch(starGeometry(),512)
 const trails=new Map(),active=[],seen=new Set()
 let time=0,frame=0

 function player(a,i){
  if(a.hp<=0)return
  const {x,z}=a,c=teams[i],angle=time*3+i*Math.PI
  shadow(0x18243c,x,.028,z,.93,0,0,1,.8)
  halo(c,x,.038,z,.87,0,0,1,.75)
  if(!(a.shield>0))return
  const r=1.14+.04*Math.sin(time*6)
  bubble(c,x,.95,z,r)
  for(const sign of [-1,1]){
   const yaw=angle*sign
   swirl(c,x,.95,z,r,yaw,.64*sign)
   bead(highlights[i],x+r*Math.cos(yaw),.95,z-r*Math.sin(yaw),.105)
  }
 }

 function bolt({x,z,id,owner},actors){
  const c=teams[owner],light=highlights[owner]
  let trail=trails.get(id)
  if(!trail){
   const origin=actors[owner]
   trail={x:origin.x,z:origin.z,dx:0,dz:0}
   trails.set(id,trail)
  }
  const dx=x-trail.x,dz=z-trail.z,d=Math.hypot(dx,dz)
  if(d>.001){trail.dx=dx/d;trail.dz=dz/d}
  trail.x=x;trail.z=z;trail.frame=frame
  for(let n=6;n>0;n--){
   const t=n/6
   bead(c,x-trail.dx*t*1.46,1,z-trail.dz*t*1.46,.216-.17*t)
  }
  halo(c,x,1,z,.42+.035*Math.sin(17*time))
  star(c,x,1.01,z,.41,time*8)
  star(light,x,1.02,z,.29,time*8)
  bead(light,x,1,z,.145)
 }

 function burst(b){
  const [duration,spread,count,lift]=bursts[b.type]
  const t=b.age/duration,k=1-(1-t)**3
  const {x,z,actor,type}=b,c=type==='hit'?0xff5567:teams[actor]
  const base=type==='dash'||type==='win' ? .1 : 1
  if(t<.78)halo(c,x,base,z,spread*k+.06)
  for(let n=0;n<count;n++){
   const a=n*2.4+t*.48,r=spread*k*(.65+.35*Math.sin(n*7))
   const h=base+lift*t*(1+.38*Math.cos(n*5))+.55*Math.sin(Math.PI*t+n)*k
   const color=n%3===0?0xffffff:type==='win'&&n%2?0xff75bf:c
   const size=(type==='win' ? .29 : .17)*(1-t)*(.85+.3*Math.cos(n))
   star(color,x+Math.cos(a)*r,Math.max(.06,h),z+Math.sin(a)*r,size,a+t*5)
  }
 }

 function update(dt,{actors,shots,events}){
  time+=dt;frame++
  for(const mesh of root.children)mesh.count=0
  actors.forEach(player)
  for(const shot of shots)bolt(shot,actors)
  for(const [id,trail] of trails)if(trail.frame!==frame)trails.delete(id)
  const present=new Set()
  for(const e of events){
   if(!Object.hasOwn(bursts,e.type))continue
   present.add(e.id)
   if(!seen.has(e.id)){
    seen.add(e.id)
    active.push({...e,age:0})
   }
  }
  for(const id of seen)if(!present.has(id))seen.delete(id)
  for(let i=active.length-1;i>=0;i--){
   const b=active[i]
   if(b.age>=bursts[b.type][0])active.splice(i,1)
   else {burst(b);b.age+=dt}
  }
  for(const mesh of root.children)if(mesh.count){
   mesh.instanceMatrix.needsUpdate=true
   mesh.instanceColor.needsUpdate=true
  }
 }
 function dispose(){
  root.removeFromParent()
  for(const mesh of root.children){
   mesh.dispose()
   mesh.geometry.dispose()
   mesh.material.dispose()
  }
  trails.clear();seen.clear();active.length=0
 }
 return {update,dispose}
}
