import * as T from 'three'
import {nearby} from './nearby.js'

// Distances and heights in metres. Rooms use authored bounds, independent of their art.
export const cameras={
 walk:{range:5.8,height:2.9,focus:1.22,fov:60},
 room:{range:2.45,height:1.92,focus:1.36,fov:74},
 bike:{range:6.4,height:3.4,focus:1.2,fov:63},
 drive:{range:8.8,height:4.45,focus:1.05,fov:65}
}
export function cameraRig(camera,rooms,clear,presets=cameras){
 const aim=new T.Vector3(),eye=new T.Vector3(),candidate=new T.Vector3()
 let initialized=false,mode,range,previousMode
 const roomAt=p=>rooms.find(r=>p.x>r.Low.X&&p.x<r.High.X&&p.z>r.Low.Z&&p.z<r.High.Z&&p.y>=r.Low.Y-.1&&p.y<r.High.Y)
 function update(p,angle,tilt,dt,driving=false){
  const room=roomAt(p)
  mode=driving==='bike'?'bike':driving?'drive':room?'room':'walk'
  const k=presets[mode],f=initialized?1-Math.exp(-13*dt):1
  const desired=k.fov+(camera.aspect<.9?9:0)
  if(Math.abs(camera.fov-desired)>.01){camera.fov+=f*(desired-camera.fov);camera.updateProjectionMatrix()}
  // Carry the previous eye with the vehicle before smoothing its orbit.
  // World-space lag otherwise changes zoom and pitch with speed and frame time.
  eye.copy(camera.position)
  const mounted=initialized&&driving&&mode===previousMode
  if(mounted)eye.sub(aim)
  aim.set(p.x,p.y+k.focus,p.z)
  if(mounted)eye.add(aim)
  previousMode=mode
  range=initialized?range+(k.range-range)*f:k.range
  candidate.set(Math.sin(angle)*range,p.y+k.height+range*tilt,Math.cos(angle)*range)
  candidate.x+=p.x;candidate.z+=p.z
  if(room)candidate.y=Math.min(room.High.Y-.3,candidate.y)
  candidate.y=Math.max(.45,candidate.y)
  if(initialized)candidate.lerp(eye,1-f)
  // Shorten on the current sight line even while smoothing a doorway transition.
  const steps=Math.ceil(candidate.distanceTo(aim)/.09)
  eye.copy(aim)
  for(let i=1;i<=steps;i++){
   const t=i/steps
   if(!clear(aim.x+(candidate.x-aim.x)*t,aim.z+(candidate.z-aim.z)*t,.18))break
   eye.lerpVectors(aim,candidate,t)
  }
  camera.position.copy(eye);camera.lookAt(aim);initialized=true
  return {mode,room,fade:eye.distanceTo(aim)<.86}
 }
 return {update,roomAt,reset(){initialized=false}}
}

export const isBike=car=>/motorcycle|bike|bicycle|scooter/.test(car?.name||'')

// Orbit belongs to the local viewer, never to a networked actor.
export function vehicleView(){
 let mounted=null,walk,delay=0
 return {
  look(){delay=.7},
  reset(){mounted=null;walk=null;delay=0},
  update(car,yaw,tilt,dt,dragging,base=0){
   car=car||null
   const switched=mounted!==car
   if(switched){
    if(!mounted)walk={yaw,tilt}
    if(car){yaw=0;tilt=base}
    else ({yaw,tilt}=walk)
    mounted=car;delay=0
   }
   if(car&&!dragging&&(delay-=dt)<=0&&Math.abs(car.speed)>1){
    const decay=Math.exp(-5*dt)
    yaw=Math.atan2(Math.sin(yaw),Math.cos(yaw))*decay
    tilt=base+(tilt-base)*decay
   }
   return {yaw,tilt,switched,bike:isBike(car)}
  }
 }
}

// Smooth the orbit around the current vehicle centre. Lagging its world position
// instead moves the car sideways in the frame as the driver turns.
export function chaseCamera(obstacles){
 const reach=9,margin=.24
 // One midpoint query covers both ends of the longest boom, including clearance.
 const query=nearby(obstacles,reach/2+margin)
 const ray=new T.Ray(),box=new T.Box3(),hit=new T.Vector3()
 let yaw,length
 return (camera,aim,angle,tilt,bike,dt,reset)=>{
  const f=reset||yaw===undefined?1:1-Math.exp(-12*dt)
  if(f===1)yaw=angle
  else yaw+=Math.atan2(Math.sin(angle-yaw),Math.cos(angle-yaw))*f
  const radius=bike?6.4:reach,s=Math.sin(yaw),c=Math.cos(yaw),span=radius*Math.cos(tilt)
  ray.origin.copy(aim)
  ray.direction.set(s*span,radius*Math.sin(tilt)+.85,c*span)
  let limit=ray.direction.length()
  ray.direction.normalize()
  for(const b of query(aim.x+s*span/2,aim.z+c*span/2)){
   box.min.set(b.x-b.w/2,b.y,b.z-b.d/2)
   box.max.set(b.x+b.w/2,b.y+b.h,b.z+b.d/2)
   box.expandByScalar(margin)
   if(ray.intersectBox(box,hit))limit=Math.min(limit,aim.distanceTo(hit))
  }
  // Pull in immediately, then ease back once the sight line clears.
  length=f===1?limit:Math.min(limit,length+(limit-length)*f)
  ray.at(length,camera.position)
  camera.lookAt(aim.x-s*1.75,aim.y-.12,aim.z-c*1.75)
 }
}
