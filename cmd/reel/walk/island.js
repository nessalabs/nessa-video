import * as T from 'three'
import {mergeGeometries} from 'three/addons/utils/BufferGeometryUtils.js'

// Build the island in local metres, keeping the course clear of scenery.
// Bake vertex colours, then merge the static landscape into one draw.
export function island(scene,seed,road,sunset=false){
 let state=seed>>>0
 const random=()=>((state=(Math.imul(1664525,state)+1013904223)>>>0)/4294967296)
 const obstacles=scene.userData.obstacles=[]
 const parts=[]
 const stone=new T.DodecahedronGeometry(1),block=new T.BoxGeometry(),sphere=new T.IcosahedronGeometry(1,1)
 const cylinder=new T.CylinderGeometry(1,1,1,12)
 const hill=new T.CylinderGeometry(.55,1,1,8)
 const V=new T.Vector3()
 function lay(g,x,y,z,w,h,d,c,rot=0,lean=0){
   const b=g.index?g.toNonIndexed():g.clone()
   b.deleteAttribute('uv')
   b.scale(w,h,d).rotateZ(lean).rotateY(rot).translate(x,y,z)
   const tint=new T.Color(c),colors=new Float32Array(b.attributes.position.count*3)
   for(let i=0;i<colors.length;i+=3)tint.toArray(colors,i)
   b.setAttribute('color',new T.BufferAttribute(colors,3))
   parts.push(b)
 }
 const sky=new T.Mesh(new T.SphereGeometry(240,32,24),new T.ShaderMaterial({
 side:T.BackSide,depthWrite:false,
 vertexShader:'varying vec3 dir;void main(){dir=position;gl_Position=projectionMatrix*modelViewMatrix*vec4(position,1.);}',
 defines:sunset?{DUSK:1}:{},
 fragmentShader:`varying vec3 dir;void main(){
 vec3 d=normalize(dir);
 #ifdef DUSK
 vec3 horizon=mix(vec3(1.,.29,.15),vec3(1.,.68,.26),smoothstep(-.18,.03,d.y));
 vec3 c=mix(horizon,vec3(.46,.13,.39),smoothstep(.02,.36,d.y));
 c=mix(c,vec3(.044,.035,.21),smoothstep(.24,.75,d.y));
 float g=max(0.,dot(d,normalize(vec3(-.31,.19,-1.))));
 gl_FragColor=vec4(c+vec3(1.,.71,.35)*(.32*pow(g,18.)+.62*pow(g,174.)+2.*smoothstep(.9982,.9985,g)),1.);
 #else
 vec3 c=mix(vec3(.78,.93,1.),vec3(.04,.34,1.),smoothstep(-.08,.49,d.y));
 float glow=max(0.,dot(d,normalize(vec3(-.43,.34,-1.))));
 gl_FragColor=vec4(c+vec3(1.,.84,.43)*(pow(glow,64.)*.32+smoothstep(.998,.999,glow)),1.);
 #endif
 #include <colorspace_fragment>
 }`}))
 scene.add(sky)
 scene.fog=new T.FogExp2(sunset?0xfda18d:0x9ddffc,sunset?.018:.012)
 const ocean=new T.Mesh(new T.PlaneGeometry(340,340),new T.MeshStandardMaterial({color:sunset?0x6753ab:0x14cdd4,roughness:.25}))
 ocean.rotation.x=-Math.PI/2;ocean.position.y=-1;scene.add(ocean)
 lay(cylinder,0,-.78,0,23,1.08,32,0xffcd77)
 lay(cylinder,0,-.44,0,21.8,.61,30.6,0x9f582f)
 lay(cylinder,0,-.18,0,21.65,.36,30.44,0x82cc43)
 for(let i=0;i<64;i++){
  const a=random()*6.28,r=46+random()*49,x=Math.cos(a)*r,z=Math.sin(a)*r
  const h=3+random()**2*25,w=3+random()*9
  lay(hill,x,h*.46-1,z,w,h,w,[0x8366ab,0x676db5,0xaa6379,0xc16e52][i%4],a)
  lay(stone,x,h*.93-1,z,w*.68,h*.18,w*.7,h>19?0xf2f3ff:0x63c98b,a)
 }
 for(let i=0;i<31;i++){
  const x=(random()-.5)*180,z=(random()-.5)*190,y=13+random()*20
  for(let j=0;j<6;j++)lay(sphere,x+j*3,y+random()*1.6,z,4+random()*4,1+random()*3,4,0xfff7fe)
 }
 for(let i=0;i<220;i++){
  const a=random()*6.28,r=1.1+random()*3
  lay(block,Math.cos(a)*23*r,-.966,Math.sin(a)*32*r,.45+random()*4,.015,.1,0x90f7e6,random()*.5)
 }
 for(let i=0;i<120;i++){
  const x=(10+random()*9)*(i%2?1:-1),z=(random()-.5)*46
  if(Math.hypot(x/21,z/29)>.95)continue
  const h=1.6+random()*4.4
  if(i%3===0){
    const rise=random()*1.5
    obstacles.push({x,y:0,z,w:1.8,d:1.8,h:.34+rise*.93,role:'solid',material:'stone'})
    lay(stone,x,.34,z,1.1,rise,.88,i%2?0xe0805d:0x9772ae,random()*3)
    continue
  }
  // Lean shifts the trunk toward +X near the ground.
  obstacles.push({x:x+h*.03,y:0,z,w:.44,d:.42,h:h*.81,role:'solid',material:'wood'})
  lay(hill,x,h*.4,z,.24,h*.82,.22,0x935236,0,.12)
  const palette=i%6===1?[0xff8434,0xffad26,0xffdb42]:[0x0a946b,0x26bd64,0x80db3d]
  for(let j=0;j<6;j++)lay(stone,x+Math.sin(j*2.4)*h*.19,h*(.68+j*.065),z+Math.cos(j*2.4)*h*.17,h*.31,h*.31,h*.29,palette[Math.floor(j/2)],random()*5)
 }
 for(let i=0;i<920;i++){
  const x=random()*39-19.5,z=random()*55-27.5
  if(Math.hypot(x/20.8,z/29)>.97||Math.abs(x-road)<3.45)continue
  const grass=Math.abs(x)<8
  const r=grass?.07+random()*.22:.13+random()*.42
  lay(stone,x,.006,z,r,.017,r*.7,i%2?0x91d644:0x71b93d)
  if(grass&&i%12!==0)continue
  for(let j=-1;j<2;j++)lay(block,x+j*.08,.10,z,.04,.23,.036,0x3aab47,0,-j*.41)
  if(i%4===0)lay(stone,x,.24,z,.087,.065,.087,[0xffdb2c,0xff5d85,0xffffff][i%3])
 }
 if(Number.isFinite(road)){
  lay(block,road,.008,0,6.4,.014,49,0x454669)
  for(const s of [-1,1]){
   lay(block,road+s*2.94,.019,0,.115,.009,49,0xfff6cf)
   for(let i=-24;i<=24;i++)lay(block,road+s*3.16,.043,i,.18,.085,.997,i%2?0xff6342:0xfff6cf)
  }
  for(let i=-23;i<24;i+=3)lay(block,road,.022,i,.095,.01,1.34,0xffcc55)
 }
 const geometry=mergeGeometries(parts)
 const model=new T.Mesh(geometry,new T.MeshStandardMaterial({vertexColors:true,flatShading:true}))
 model.receiveShadow=model.castShadow=true;scene.add(model)
 for(const g of parts)g.dispose()
 const sun=new T.DirectionalLight(sunset?0xffb062:0xffe6c8,sunset?2.65:2.13)
 if(sunset)sun.position.set(-15,19,-42)
 else sun.position.set(-19,31,15)
 sun.castShadow=true;sun.shadow.mapSize.set(2048,2048);sun.shadow.normalBias=.035;sun.shadow.bias=-.00025
 Object.assign(sun.shadow.camera,{left:-34,right:34,bottom:-36,top:36,near:.1,far:105})
 scene.add(sun,new T.HemisphereLight(sunset?0xb8baff:0xe6f5ff,sunset?0xff8779:0xffdec4,1.66))
}
