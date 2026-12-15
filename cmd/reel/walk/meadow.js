import * as T from 'three'

// Fixed-cost, seeded scenery. The playable ellipse and central course stay flat.
// Bake static geometry into two colour batches. Distant clouds do not cast shadows.
export function meadow(scene,seed,road){
 let state=seed>>>0
 const rand=()=>((state=(Math.imul(state,1664525)+1013904223)>>>0)/4294967296)
 const tau=2*Math.PI
 const material=new T.Color(),matrix=new T.Matrix4(),p=new T.Vector3(),a=new T.Vector3(),b=new T.Vector3(),c=new T.Vector3()
 const orientation=new T.Quaternion(),angles=new T.Euler()
 const rock=new T.DodecahedronGeometry(1),orb=new T.IcosahedronGeometry(1)
 const block=new T.BoxGeometry(),peg=new T.CylinderGeometry(.75,1,1,8)
 const bud=new T.OctahedronGeometry(1),spire=new T.ConeGeometry(1,1,7)
 const puff=new T.IcosahedronGeometry(1,1)
 const obstacles=scene.userData.obstacles=[]
 const positions=[],colours=[]
 function vertex(x,y,z,colour){
  positions.push(x,y,z)
  colours.push(colour.r,colour.g,colour.b)
 }
 function lay(shape,x,y,z,w,h,d,colour,yaw=0,lean=0){
  matrix.compose(a.set(x,y,z),orientation.setFromEuler(angles.set(0,yaw,lean,'YXZ')),b.set(w,h,d))
  material.set(colour)
  const attr=shape.attributes.position,index=shape.index
  for(let i=0,n=index?index.count:attr.count;i<n;i++){
   p.fromBufferAttribute(attr,index?index.getX(i):i).applyMatrix4(matrix)
   vertex(p.x,p.y,p.z,material)
  }
 }
 const levels=new T.DataTexture(new Uint8Array([64,80,100,121,145,177,211,250]),8,1,T.RedFormat)
 levels.magFilter=levels.minFilter=T.NearestFilter
 levels.needsUpdate=true
 function flush(clouds){
  const g=new T.BufferGeometry()
  g.setAttribute('position',new T.Float32BufferAttribute(positions,3))
  g.setAttribute('color',new T.Float32BufferAttribute(colours,3))
  g.computeVertexNormals()
  const mat=clouds?new T.MeshBasicMaterial({vertexColors:true}):new T.MeshToonMaterial({vertexColors:true,gradientMap:levels})
  const mesh=new T.Mesh(g,mat)
  mesh.castShadow=mesh.receiveShadow=!clouds
  scene.add(mesh)
  positions.length=colours.length=0
 }

 const sky=new T.Mesh(new T.SphereGeometry(218,28,17),new T.ShaderMaterial({
  side:T.BackSide,depthWrite:false,
  vertexShader:'varying vec3 direction;void main(){direction=position;gl_Position=projectionMatrix*modelViewMatrix*vec4(position,1.);}',
  fragmentShader:`varying vec3 direction;
  void main(){
   vec3 dir=normalize(direction);
   vec3 sky=mix(vec3(1.,.885,.638),vec3(.21,.666,.913),smoothstep(0.,.36,dir.y));
   sky=mix(sky,vec3(.053,.298,.74),smoothstep(.27,.89,dir.y));
   float sun=max(0.,dot(dir,normalize(vec3(-.42,.435,-1.))));
   gl_FragColor=vec4(sky+vec3(1.,.764,.354)*(.54*pow(sun,18.)+1.58*smoothstep(.997,.9977,sun)),1.);
   #include <colorspace_fragment>
  }`
 }))
 sky.renderOrder=-2
 scene.add(sky)
 scene.fog=new T.Fog(0xd2eaf0,27,116)
 for(let i=0;i<22;i++){
  const angle=(i+rand())*tau/22,r=58+rand()*35
  const x=r*Math.cos(angle),z=r*Math.sin(angle),y=13+rand()*23
  lay(puff,x,y,z,11,1.1,5,0xe8eff4,angle+Math.PI/2)
  for(let j=-2;j<=2;j++){
   const width=2.4+rand()*1.9
   lay(puff,x+j*3.2*Math.sin(angle),y+1.35+rand()*1.1,z-j*3.2*Math.cos(angle),width,1.3+rand()*3.2,width,0xfffcf2)
  }
 }
 flush(true)

 const phase=rand()*tau
 const distance=(x,z)=>Math.hypot(x/20,z/28)
 function height(x,z){
  const r=distance(x,z)
  const u=Math.min(1,Math.max(0,(r-1.09)*1.37))
  return u*u*(3-2*u)*(4.8+2.4*Math.sin(x*.166+phase)+2*Math.cos(.197*z+phase)+1.7*Math.sin(.24*x+.18*z))
    +Math.max(0,r-1.7)*(5.4+3.7*Math.cos(.156*x-.11*z+phase))
 }
 const cool=new T.Color(0x569956),warm=new T.Color(0xb8d768),distant=new T.Color(0x588e81)
 function ground(v){
  const patch=.49+.16*Math.sin(.33*v.x+phase)+.17*Math.cos(v.z*.39)+.13*Math.cos(.65*v.z-.44*v.x)
  material.copy(cool).lerp(warm,patch).lerp(distant,Math.min(.86,v.y*.064))
  vertex(v.x,v.y,v.z,material)
 }
 // Flat center, tessellated apron and staggered ridges all use the same height field.
 function sample(v,i,j){
  const angle=(i+.43*(j%2))*tau/96,r=j*.054
  const x=r*20*Math.cos(angle),z=r*28*Math.sin(angle)
  v.set(x,height(x,z),z)
 }
 for(let j=0;j<100;j++){
  for(let i=0;i<96;i++){
   sample(a,i,j);sample(b,i+1,j);sample(c,i,j+1);sample(p,i+1,j+1)
   if(j){ground(a);ground(b);ground(c)}
   ground(c);ground(b);ground(p)
  }
 }
 for(let i=0;i<42;i++){
  const t=(i+rand())*tau/42,r=65+rand()*27
  const x=Math.cos(t)*r,z=Math.sin(t)*r,h=14+rand()*23
  lay(spire,x,h*.46,z,9+rand()*9,h,13,0x526482,t)
  if(h>25)lay(spire,x,h*.833,z,3.7,h*.271,3.59,0xe3f5f7,t)
 }
 const clear=(x,z,r)=>distance(x,z)>1.06+r/20 && (Math.abs(x)>9+r||Math.abs(z)>24+r)
 const ruins=[[-15,-15],[15,15],[-16,16],[16,-18],[-17,4],[18,-2],[0,-31],[6,32]]
 const away=(x,z,r)=>ruins.every(([u,v])=>Math.hypot(x-u,z-v)>r+3.1)
 // Ignore distant scenery beyond the playable ellipse.
 function collider(x,z,w,h,d,material){
  if(distance(x,z)<=1+Math.max(w,d)/40)obstacles.push({x,y:0,z,w,d,h,role:'solid',material})
 }
 function oak(x,z,h,gold){
  collider(x,z,h*.1,h*.64,h*.1,'wood')
  const y=height(x,z)
  lay(peg,x,y+h*.28,z,h*.05,h*.72,h*.051,0x6e5348,0,.072)
  for(let side=-1;side<=1;side+=2){
   lay(peg,x+side*h*.133,y+h*.54,z,h*.026,h*.456,h*.026,0x87604c,0,-side*.78)
  }
  const crown=distance(x,z)>1.9?orb:rock
  const palette=gold?[0xb97e36,0xe6a744,0xf2c45e,0xffdd7c]:[0x23645a,0x357f53,0x639e43,0xa3c85c]
  for(let j=0;j<8;j++){
   const t=j*2.4,w=h*(.22+rand()*.126)
   lay(crown,x+Math.cos(t)*h*.196,y+h*(.664+.039*j),z+Math.sin(t)*h*.196,w,w*.87,w,palette[j>>1],t)
  }
 }
 for(let i=0;i<173;i++){
  const t=i*2.4,r=1.15+rand()*1.67
  const x=20*r*Math.cos(t),z=28*r*Math.sin(t),h=2.4+rand()*5.78
  if(!clear(x,z,h*.38)||!away(x,z,h*.4))continue
  oak(x,z,h,i%7===0)
 }
 function column(x,z,h){
  collider(x,z,1.31,h+.78,1.31,'stone')
  const y=height(x,z)
  lay(block,x,y+.16,z,1.31,.38,1.31,0x45586a)
  lay(block,x,y+.406,z,1.127,.16,1.127,0xbbb497)
  lay(block,x,y+.558,z,.918,.135,.918,0x4c6473)
  if(h>1.8){
   lay(block,x,y+h+.32,z,.844,.101,.844,0xcaa760)
   for(const sign of [-1,1]){
    lay(block,x,y+h+.47,z+sign*.575,.226,.226,.043,0xffdc83,0,.785)
    lay(block,x+sign*.575,y+h+.47,z,.043,.226,.226,0xffdc83,0,0)
   }
   for(let j=0;j<7;j++){
    lay(bud,x+.155*Math.sin(j*.77),y+h+.764-j*.153,z+.641-j*.016,.13,.181,.098,j%2?0x649645:0x548439,0,.51-j%2)
   }
  }
  lay(peg,x,y+.45+h/2,z,.518,h,.518,0x909991,Math.PI/8)
  lay(block,x,y+h+.48,z,1.131,.276,1.131,0x667983)
  lay(block,x,y+h+.691,z,1.232,.176,1.232,0xc6c6a9)
  for(let j=0;j<4;j++)lay(rock,x+(rand()-.5)*1.01,y+h+.788,z+(rand()-.5)*.9,.381,.127,.339,0x70a349,j)
 }
 for(const [x,z] of ruins){
  const gate=Math.abs(z)>28
  if(gate){
   for(const s of [-1,1])column(x+s*2.277,z,3.58)
   const y=height(x,z)+4.04
   for(let j=-4;j<=4;j++){
    const angle=j*.3491
    lay(block,x+2.277*Math.sin(angle),y+2.277*Math.cos(angle),z,.819,j?1.015:1.33,1.073,j%2?0x9da499:0xc1c0a4,0,-angle)
   }
   for(const s of [-1,1])lay(block,x,y+2.277,z+s*.54,.48,.48,.141,0xfab94a,0,.7854)
  }else{
   column(x,z,1.37+rand()*3.1)
   column(x,z+2.84,.61+rand()*1.25)
  }
  for(let j=0;j<9;j++){
   const u=x+(rand()-.5)*5.5,v=z+(rand()-.5)*3.5
   const radius=.38+rand()*.6,rise=.261+rand()*.38,yaw=rand()*3
   const w=1.8*Math.hypot(radius*Math.cos(yaw),.451*Math.sin(yaw))
   const d=1.8*Math.hypot(radius*Math.sin(yaw),.451*Math.cos(yaw))
   collider(u,v,w,.15+rise*.93,d,'stone')
   lay(rock,u,height(u,v)+.15,v,radius,rise,.451,j%3?0x737e78:0x639650,yaw)
  }
 }
 const flower=[0xffec9d,0xfff9ea,0xff8d76,0xc2acff]
 for(let i=0;i<212;i++){
  const cx=rand()*48-24,cz=rand()*64-32
  const pigment=flower[i%4]
  for(let j=0;j<6;j++){
   const x=cx+(rand()-.5)*3.86,z=cz+(rand()-.5)*3
   if((Math.abs(x)<9.4&&Math.abs(z)<24.4)||Math.abs(x-road)<3.55||distance(x,z)>1.43)continue
   const y=height(x,z),h=.147+rand()*.249
   material.set(i%2?0x79b14e:0x96c45e)
   for(let k=0;k<7;k++){
    const v=k*tau/7+j,w=v+tau/7
    vertex(x,y+.016,z,material)
    vertex(x+.384*Math.cos(w),y+.006,z+.235*Math.sin(w),material)
    vertex(x+.384*Math.cos(v),y+.006,z+.235*Math.sin(v),material)
   }
   for(let k=-1;k<2;k++){
    const dx=k*.13
    material.set(k===0?0x4a903f:0x66a946)
    // Two-sided tapered blades at alternating headings.
    const u=x+k*.038,w=.037
    vertex(u-w,y,z-w*k,material);vertex(u+w,y,z+w*k,material);vertex(u+dx,y+h,z+.02,material)
    vertex(u+w,y,z+w*k,material);vertex(u-w,y,z-w*k,material);vertex(u+dx,y+h,z+.02,material)
   }
   if(j%3===0)continue
   for(let k=0;k<5;k++){
    const t=k*tau/5+j
    const u=Math.cos(t),v=Math.sin(t)
    material.set(pigment)
    vertex(x,y+h,z,material)
    vertex(x+u*.105-v*.053,y+h+.054,z+v*.105+u*.053,material)
    vertex(x+u*.105+v*.053,y+h+.054,z+v*.105-u*.053,material)
    vertex(x+u*.105-v*.053,y+h+.054,z+v*.105+u*.053,material)
    vertex(x+u*.132,y+h+.069,z+v*.132,material)
    vertex(x+u*.105+v*.053,y+h+.054,z+v*.105-u*.053,material)
   }
   lay(bud,x,y+h+.021,z,.046,.048,.046,0xffae2e)
  }
 }
 if(Number.isFinite(road)){
  lay(block,road,.008,0,6.4,.014,49,0x454669)
  for(const s of [-1,1]){
   lay(block,road+s*2.94,.019,0,.115,.009,49,0xfff6cf)
   for(let i=-24;i<=24;i++)lay(block,road+s*3.16,.043,i,.18,.085,.997,i%2?0xff6342:0xfff6cf)
  }
  for(let i=-23;i<24;i+=3)lay(block,road,.022,i,.095,.01,1.34,0xffcc55)
 }
 flush(false)
 const sun=new T.DirectionalLight(0xffe4bb,1.85)
 sun.position.set(-21,36,18)
 sun.castShadow=true
 sun.shadow.mapSize.set(2048,2048)
 sun.shadow.normalBias=.035;sun.shadow.bias=-.00026
 Object.assign(sun.shadow.camera,{left:-34,right:34,bottom:-36,top:36,near:.1,far:110})
 scene.add(sun,new T.HemisphereLight(0xfff8f1,0xdae8d2,1.82))
}
