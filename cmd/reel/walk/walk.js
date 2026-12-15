import {playGame} from './game'
import {sky,distantPine} from './landscape'
import * as T from 'three'
import {navigation} from './navigation'
import {water} from './water'
import {connect} from './peers'

const $=s=>document.querySelector(s),status=$('output'),slider=$('input')
const vec=({X,Y,Z})=>new T.Vector3(X,Y,Z)
const scene=new T.Scene(),camera=new T.PerspectiveCamera(62,1,.05,1000)
const lod=[]
function addBatch(shape,nav){
 const {P,N,I,T:rows,Labels}=shape
 const g=new T.BufferGeometry()
 g.setAttribute('position',new T.Float32BufferAttribute(P,3))
 g.setAttribute('normal',new T.Float32BufferAttribute(N,3))
 g.setIndex(I.flat())
 const mat=new T.MeshStandardMaterial({side:T.DoubleSide,roughness:.87})
 const create=geo=>{
  const obj=new T.InstancedMesh(geo,mat,rows.length)
  obj.castShadow=obj.receiveShadow=true
  scene.add(obj)
  return obj
 }
 const near=create(g),instances=[]
 rows.forEach((a,i)=>{
  const m=new T.Matrix4().fromArray([...a.slice(0,3),0,...a.slice(3,6),0,...a.slice(6,9),0,...a.slice(9,12),1])
  const label=Labels[i],wet=label==='lake'||label==='water'
  nav.add(g,m,wet)
  if(wet){water(scene,g,m,label==='lake');return}
  const tint=new T.Color().setRGB(a[12]/255,a[13]/255,a[14]/255,T.SRGBColorSpace)
  near.setMatrixAt(instances.length,m);near.setColorAt(instances.length,tint)
  instances.push({m,tint,p:new T.Vector3().setFromMatrixPosition(m)})
 })
 near.count=instances.length
 if(!near.count){scene.remove(near);return}
 if(Labels[0]!=='pine'&&Labels[0]!=='trunk')return
 const geo=Labels[0]==='pine'?distantPine():new T.CylinderGeometry(.012,.026,.55,5).translate(0,.275,0)
 const far=create(geo)
 const prev=new T.Vector3(Infinity,0,0)
 lod.push(()=>{
   if(camera.position.distanceToSquared(prev)<4)return
   prev.copy(camera.position);near.count=far.count=0
   for(const {m,tint,p} of instances){
    const obj=p.distanceToSquared(prev)<55*55?near:far
    obj.setMatrixAt(obj.count,m);obj.setColorAt(obj.count++,tint)
   }
   for(const obj of [near,far]){
    obj.instanceMatrix.needsUpdate=true
    if(obj.instanceColor)obj.instanceColor.needsUpdate=true
    obj.computeBoundingSphere()
   }
 })
}
async function boot(){
 const stream=new Blob([Uint8Array.from(atob(window.packed),c=>c.charCodeAt(0))]).stream().pipeThrough(new DecompressionStream('gzip'))
 const shapes=await new Response(stream).json()
 window.packed=null
 if(window.view.game)return playGame(window.view.game,shapes)
 const nav=navigation(shapes.reduce((n,s)=>n+s.I.length*s.T.length,0))
 for(const s of shapes)addBatch(s,nav)
 const renderer=new T.WebGLRenderer({antialias:true})
 const canvas=renderer.domElement
 document.body.prepend(canvas)
 camera.layers.enable(1)
 if(window.view.terrain?.length)lod.push(sky(scene,camera))
 scene.background=new T.Color(0x93c9f2)
 scene.fog=new T.FogExp2(0xd3e6f6,.006)
 const sun=new T.DirectionalLight(0xffedc9,2.05)
 const land=window.view.terrain?.find(a=>a.Route.length)||window.view.terrain?.[0]
 const route=(land?.Route||[]).map(vec)
 const trail=new T.CurvePath()
 for(let i=1;i<route.length;i++)trail.add(new T.LineCurve3(route[i-1],route[i]))
 const length=route.length?trail.getLength():0
 const origin=vec(window.view.eye),focus=vec(window.view.target)
 sun.target.position.copy(length?trail.getPoint(.5):focus)
 sun.position.copy(sun.target.position).add(new T.Vector3(42,60,32))
 scene.add(new T.HemisphereLight(0xe7f3ff,0xe8cfb7,1.7),sun,sun.target)
 sun.castShadow=true
 Object.assign(sun.shadow.camera,{left:-52,right:52,top:52,bottom:-52,near:1,far:160})
 sun.shadow.mapSize.set(2048,2048);sun.shadow.normalBias=.07;sun.shadow.bias=-.00032
 renderer.shadowMap.type=T.PCFShadowMap;renderer.shadowMap.enabled=true;renderer.shadowMap.autoUpdate=false;renderer.shadowMap.needsUpdate=true
 let pos=0,yaw=0,pitch=0,dirty=true,auto=false,last=0,people=null,place='Start'
 const keys=new Set()
 const eye=1.65
 function aim(d){
  yaw=Math.atan2(-d.x,-d.z);pitch=Math.atan2(d.y,Math.hypot(d.x,d.z))
 }
 function guide(on){
  auto=on;$('#guide').textContent=auto?'Pause':'Follow trail'
 }
 function go(t){
  pos=Math.min(1,Math.max(0,t))
  const next=trail.getPoint(pos)
  camera.position.copy(next);camera.position.y+=eye
  aim(trail.getPoint(Math.min(1,pos+.035)).sub(trail.getPoint(Math.max(0,pos-.01))))
  pitch-=.065;dirty=true;place=Math.round(pos*length)+' m'
  if(pos===1)guide(false)
 }
 function start(){
  guide(false);pos=0
  camera.position.copy(origin);aim(focus.clone().sub(origin));dirty=true;place='Start'
 }
 $('#start').onclick=start
 $('#guide').hidden=slider.hidden=!length||!!land?.RouteBlocker
 $('#guide').onclick=()=>{guide(!auto);if(auto)go(pos>=1?0:pos)}
 slider.oninput=()=>{guide(false);go(+slider.value)}
 $('#vista').hidden=!land?.Vista.length
 $('#vista').onclick=()=>{
  guide(false);camera.position.copy(vec(land.Vista[0]));aim(vec(land.Vista[1]).sub(camera.position))
  pitch*=.46;dirty=true;place='Viewpoint'
 }
 const keymap={ArrowUp:'w',ArrowDown:'s',ArrowLeft:'a',ArrowRight:'d'}
 window.onkeydown=e=>{
  const key=keymap[e.key]||e.key.toLowerCase()
  if(['a','d','w','s'].includes(key)){e.preventDefault();guide(false);keys.add(key)}
 }
 window.onkeyup=e=>keys.delete(keymap[e.key]||e.key.toLowerCase())
 window.onblur=()=>keys.clear()
 for(const btn of document.querySelectorAll('[data-key]')){
  btn.onpointerdown=e=>{guide(false);btn.setPointerCapture(e.pointerId);keys.add(btn.dataset.key)}
  btn.onlostpointercapture=()=>keys.delete(btn.dataset.key)
 }
 let x,y
 canvas.onpointerdown=e=>{canvas.setPointerCapture(e.pointerId);x=e.clientX;y=e.clientY}
 canvas.onpointermove=e=>{
  if(!canvas.hasPointerCapture(e.pointerId))return
  guide(false)
  yaw-=(e.clientX-x)*.005;pitch=T.MathUtils.clamp(pitch-(e.clientY-y)*.005,-1.55,1.55)
  x=e.clientX;y=e.clientY;dirty=true
 }
 function resize(){
  renderer.setPixelRatio(Math.min(devicePixelRatio,1.5));renderer.setSize(innerWidth,innerHeight)
  camera.aspect=innerWidth/innerHeight;camera.fov=camera.aspect<.8?82:62;camera.updateProjectionMatrix();dirty=true
 }
 function tryStep(dx,dz){
  const p=camera.position
  const floor=nav.ground(p.x+dx,p.y-eye,p.z+dz)
  if(floor===null)return false
  p.set(p.x+dx,floor+eye,p.z+dz)
  return true
 }
 function walk(dt){
  const f=Number(keys.has('w'))-Number(keys.has('s')),r=Number(keys.has('d'))-Number(keys.has('a'))
  const count=Math.ceil(dt*3/.075)
  const step=dt*3/count/Math.max(1,Math.hypot(f,r))
  const dx=step*(Math.cos(yaw)*r-Math.sin(yaw)*f),dz=step*(-Math.sin(yaw)*r-Math.cos(yaw)*f)
  for(let i=0;i<count;i++){
    if(tryStep(dx,dz)||(dx&&tryStep(dx,0))||(dz&&tryStep(0,dz)))place='Free walk'
    else{place='Path blocked';break}
  }
  dirty=true
 }
 function tick(t){
  const dt=Math.min(.09,(t-last)/1000);last=t
  if(auto)go(pos+dt*3.7/length)
  else if(keys.size)walk(dt)
  if(dirty){
    camera.rotation.set(pitch,yaw,0,'YXZ')
    slider.value=pos
    status.value=place+(people===null?'':people?' · '+people+' online':' · Reconnecting')
    for(const update of lod)update()
    renderer.render(scene,camera);dirty=false
  }
  requestAnimationFrame(tick)
 }
 window.onresize=resize;resize();start();$('nav').hidden=false;tick(0)
 connect(scene,camera,n=>{people=n;dirty=true})
}
boot().catch(e=>{status.value=e.message;console.error(e)})
