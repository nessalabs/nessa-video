import * as T from 'three'
export function connect(scene,camera,update){
 if(!/^https?:$/.test(location.protocol)||!/^\/[A-Z2-7]{26}\/$/.test(location.pathname))return
 const ID=Array.from(crypto.getRandomValues(new Uint8Array(12)),x=>x.toString(16).padStart(2,'0')).join('')
 const actors=new Map(),body=new T.CapsuleGeometry(.24,.66,5,10),head=new T.SphereGeometry(.19,12,8)
 const skin=new T.MeshStandardMaterial({color:0xc88d63})
 function add(id){
  const group=new T.Group(),coat=new T.MeshStandardMaterial({color:parseInt(id.slice(0,6),16)|0x604030})
  for(const [geo,mat,y] of [[body,coat,-.88],[head,skin,-.14]]){
   const mesh=new T.Mesh(geo,mat);mesh.position.y=y;mesh.castShadow=true;group.add(mesh)
  }
  group.userData.coat=coat;actors.set(id,group);scene.add(group)
  return group
 }
 function sync(rows){
  for(const [id,a] of actors)if(!rows.some(r=>r.ID===id)){
   scene.remove(a);a.userData.coat.dispose();actors.delete(id)
  }
  for(const p of rows){
   const a=actors.get(p.ID)||add(p.ID)
   a.position.set(p.X,p.Y,p.Z);a.rotation.y=p.Yaw
   a.visible=a.position.distanceTo(camera.position)>.48
  }
 }
 let previous=null
 async function poll(){
  try{
   const {x:X,y:Y,z:Z}=camera.position
   const res=await fetch('pose',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({ID,X,Y,Z,Yaw:camera.rotation.y}),signal:AbortSignal.timeout(3000)})
   if(!res.ok)throw Error()
   const rows=await res.json()
   const key=JSON.stringify(rows);if(key!==previous){sync(rows);update(rows.length+1);previous=key}
  }catch{previous=null;sync([]);update(0)}
  setTimeout(poll,140)
 }
 poll()
}
