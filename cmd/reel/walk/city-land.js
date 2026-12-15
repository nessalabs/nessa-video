import * as T from 'three'
import {facades} from './city-facades.js'
import {cityFixtures} from './city-logic.js'
import {mergeGeometries} from 'three/addons/utils/BufferGeometryUtils.js'

// Compact, seeded city dressing. Street and sidewalk elevations stay level at y=0.
export function cityLand(scene, seed=1, rooms=[]) {
  let state=(seed>>>0)||1
  const rand=()=>((state=(Math.imul(1664525,state)+1013904223)>>>0)/4294967296)
  const tau=Math.PI*2, staticParts=[]
  const box=new T.BoxGeometry(1,1,1)
  const trunk=new T.CylinderGeometry(.19,.29,1,8),crown=new T.IcosahedronGeometry(1,1)
  const scratch=new T.Matrix4(),q=new T.Quaternion(),e=new T.Euler(),v=new T.Vector3(),s=new T.Vector3()
  function part(g,x,y,z,sx,sy,sz,color,yaw=0,tilt=0){
    let geo=g.clone();if(geo.index)geo=geo.toNonIndexed()
    geo.deleteAttribute('uv')
    q.setFromEuler(e.set(tilt,yaw,0,'YXZ'))
    scratch.compose(v.set(x,y,z),q,s.set(sx,sy,sz));geo.applyMatrix4(scratch)
    const c=new T.Color(color),n=geo.attributes.position.count,arr=new Float32Array(n*3)
    for(let i=0;i<n;i++)c.toArray(arr,i*3)
    geo.setAttribute('color',new T.BufferAttribute(arr,3));staticParts.push(geo)
  }
  function flush(){
    if(!staticParts.length)return
    const geometry=mergeGeometries(staticParts,false)
    for(const g of staticParts)g.dispose();staticParts.length=0
    const mesh=new T.Mesh(geometry,new T.MeshStandardMaterial({vertexColors:true,roughness:.9,flatShading:true}))
    mesh.castShadow=true;mesh.receiveShadow=true;scene.add(mesh)
  }

  // Amber sky and water outside the square city island.
  const sky=new T.Mesh(new T.SphereGeometry(650,32,22),new T.ShaderMaterial({
    side:T.BackSide,depthWrite:false,
    vertexShader:'varying vec3 d;void main(){d=position;gl_Position=projectionMatrix*modelViewMatrix*vec4(position,1.);}',
    fragmentShader:`varying vec3 d;void main(){vec3 n=normalize(d);float h=smoothstep(-.22,.72,n.y);
      vec3 c=mix(vec3(.98,.53,.26),vec3(.86,.38,.39),smoothstep(-.19,.18,n.y));
      c=mix(c,vec3(.43,.32,.52),smoothstep(.12,.55,n.y));c=mix(c,vec3(.19,.27,.43),smoothstep(.48,.95,n.y));
      float sun=max(0.,dot(n,normalize(vec3(-.18,.28,-1.))));c+=vec3(1.,.72,.4)*(.48*pow(sun,12.)+.8*pow(sun,48.)+2.4*smoothstep(.998,.999,sun));
      gl_FragColor=vec4(mix(vec3(.98,.53,.26),c,h),1.);
      #include <colorspace_fragment>
    }`
  }))
  sky.renderOrder=-5;scene.add(sky)
  scene.fog=new T.FogExp2(0xe7aa83,.00135)
  const waterMat=new T.ShaderMaterial({uniforms:{time:{value:0}},
    vertexShader:'varying vec3 w;void main(){vec4 p=modelMatrix*vec4(position,1.);w=p.xyz;gl_Position=projectionMatrix*viewMatrix*p;}',
    fragmentShader:`uniform float time;varying vec3 w;void main(){float a=sin(w.x*.13+w.z*.067+time*.15),b=sin(w.z*.18-w.x*.04-time*.12);float gl=pow(max(0.,a*b),12.);vec3 c=mix(vec3(.045,.23,.34),vec3(.13,.44,.52),.5+.25*a);c+=vec3(1.,.56,.29)*gl*.62;gl_FragColor=vec4(c,1.);
      #include <colorspace_fragment>
    }`})
  const water=new T.Mesh(new T.PlaneGeometry(900,900),waterMat)
  water.rotation.x=-Math.PI/2;water.position.y=-5.5;water.frustumCulled=false;scene.add(water)

  // Island slab, seawall, piers and the broad river crossings.
  part(box,0,-2,0,240,4,240,0x555560)
  part(box,0,-2.5,-120,240,5,2.5,0x746b6b);part(box,0,-2.5,120,240,5,2.5,0x746b6b)
  part(box,-120,-2.5,0,2.5,5,240,0x746b6b);part(box,120,-2.5,0,2.5,5,240,0x746b6b)
  for(const axis of ['x','z'])for(let side of [-1,1]){
    const along=axis==='x'
    for(let i=0;i<4;i++){
      const t=side*(132+i*17),x=along?t:0,z=along?0:t
      part(box,x,-.25,z,along?19:14,.75,along?14:19,0x555a64)
      part(box,x,1.05,z,along?19:.35,.18,along?.35:19,0xb4a39a)
      for(let p=-1;p<=1;p+=2)part(box,along?x:x+p*6,1.15,along?z+p*6:z,along?19:.24,.24,along?.24:19,0x77737c)
      for(let p=-1;p<=1;p+=2){
        const px=along?x: p*6,pz=along? p*6:z
        part(box,px,-2,pz,along?1.5:1.5,4,along?1.5:1.5,0x74635f)
      }
      // Simple steel truss sections over the approach spans.
      for(let j=0;j<7;j++){
        const u=-.5+j/6,xx=along?x+u*18:x,zz=along?z:z+u*18
        part(box,xx,2.2,zz,along?3:.19,.15,along?.19:3,0xc48b67)
        part(box,xx,3.15,zz,along?.16: .16,2.1,along?.16:.16,0x665c69)
      }
    }
  }

  // Asphalt field, regular two-way streets, broad sidewalks and crosswalks.
  part(box,0,.01,0,238,.035,238,0x282d39)
  const streets=[];for(let n=-3;n<=3;n++)streets.push(n*36)
  for(const a of streets){
    part(box,a,.035,0,14,.045,238,0x343943)
    part(box,0,.034,a,238,.045,14,0x343943)
    for(const side of [-1,1])for(const center of [-90,-54,-18,18,54,90]){
      part(box,a+side*8,.105,center,2,.16,21.9,0xb9a995)
      part(box,center,.104,a+side*8,21.9,.16,2,0xb9a995)
      part(box,a+side*9,.09,center,.16,.18,17.9,0xddd0b8)
      part(box,center,.09,a+side*9,17.9,.18,.16,0xddd0b8)
      // Joint lines in the sidewalk slab.
      for(let t=center-9;t<center+10;t+=6){
        part(box,a+side*8,.193,t,.018,.015,.04,0x958d82)
        part(box,t,.193,a+side*8,.04,.015,.018,0x958d82)
      }
    }
    // Broken amber center lines.
    for(let t=-116;t<116;t+=9){
      if(streets.some(k=>Math.abs(t-k)<8))continue
      part(box,a,.064,t,.14,.02,4.2,0xf5bd59)
      part(box,t,.064,a,4.2,.02,.14,0xf5bd59)
    }
  }
  // Zebra bars at every intersection, oriented across each approach.
  for(const x of streets)for(const z of streets){
    for(const sign of [-1,1])for(let k=-5;k<=5;k++){
      part(box,x+k*1.05,.07,z+sign*9.4,.63,.025,3.4,0xf1e1c8)
      part(box,x+sign*9.4,.07,z+k*1.05,3.4,.025,.63,0xf1e1c8)
    }
  }
  flush()

  // Parcel infill: one continuous building footprint per 18m block, varied in
  // height and silhouette so the street wall feels dense and unmistakably NYC.
  const brickColors=[0x9a503c,0xb96745,0x845044,0x9f735a,0x786b68,0xc29a70,0x645e68,0xb6a28a]
  const facade=facades(scene)
  const roofTankGeom=new T.CylinderGeometry(.75,.75,1.8,12)
  const rooftop=[]
  let buildingNo=0
  for(let ix=-3;ix<3;ix++)for(let iz=-3;iz<3;iz++){
    const cx=ix*36+18,cz=iz*36+18
    const room=rooms.find(r=>r.Low.X<=cx-8.1&&r.High.X>=cx+8.1&&r.Low.Z<=cz-8.1&&r.High.Z>=cz+8.1)
    const groundCut=room?.High.Y??0
    const h=Math.max(groundCut+3,10+Math.pow(rand(),.72)*36+((Math.abs(ix)+Math.abs(iz)>3)?rand()*20:0))
    const col=brickColors[Math.floor(rand()*brickColors.length)]
    // Low-rise brick corners transition to taller glass/limestone blocks downtown.
    const w=16.2,d=16.2
    facade.wall(cx,cz,w,groundCut,h,col)
    part(box,cx,h+.18,cz,w+.35,.36,d+.35,0x625a5b)
    // Slightly raised roof penthouse and a characteristic rooftop tank.
    if(h>25){
      part(box,cx,h+.9,cz,w*.44,1.45,d*.42,0x756866)
      if(rand()<.76){
        const tx=cx+(rand()-.5)*7,tz=cz+(rand()-.5)*7
        rooftop.push({x:tx,y:h+2.25,z:tz})
      }
      for(let a=0;a<3;a++)part(box,cx+(a-1)*.48,h+2.4,cz,.06,3,.06,0x78675d)
    }
    // Trim projects beyond both wall planes. Bands sit between floors.
    const trim=buildingNo%3?0xd5b997:0x9c806d
    for(let fy=7.45;fy<h-.3;fy+=9.3)part(box,cx,fy,cz,w+.15,.19,d+.15,trim)
    for(const sx of [-1,1])for(const sz of [-1,1])
      part(box,cx+sx*(w/2-.10),(h+groundCut)/2,cz+sz*(d/2-.10),.42,h-groundCut,.42,trim)

    // Keep the historical seed stream stable when a scene omits the shop.
    const shopColors=[0x296263,0xa24735,0x31516b,0x5a6350]
    if(!room)for(const side of [-1,1]){
      for(let n=-3;n<=3;n++){
        const offset=n*2.12,door=n===0
        const lit=()=>ix===0&&iz===0?n%3!==0:rand()<.68
        facade.pane(cx+side*8.15,door?1.65:1.9,cz+offset,side*Math.PI/2,1.96,door?2.96:2.46,lit(),door)
        facade.pane(cx+offset,door?1.65:1.9,cz+side*8.15,side>0?0:Math.PI,1.96,door?2.96:2.46,lit(),door)
      }
      const shade=shopColors[buildingNo%4]
      part(box,cx+side*8.46,3.36,cz,.94,.28,15.44,shade)
      part(box,cx,3.36,cz+side*8.46,15.44,.28,.94,shade)
      part(box,cx+side*8.94,3.27,cz,.04,.055,15.46,0xffda9f)
      part(box,cx,3.27,cz+side*8.94,15.46,.055,.04,0xffda9f)
    }
    for(let y=5.9;y<h-1.2;y+=3.1){
      for(let n=-3;n<=3;n++){
        const offset=n*2.12
        for(const side of [-1,1]){
          const lit=rand()<.16
          if(y-1>groundCut)facade.pane(cx+side*8.15,y,cz+offset,side*Math.PI/2,1.29,1.88,lit)
        }
        for(const side of [-1,1]){
          const lit=rand()<.16
          if(y-1>groundCut)facade.pane(cx+offset,y,cz+side*8.15,side>0?0:Math.PI,1.29,1.88,lit)
        }
      }
    }
    buildingNo++
  }
  // Roof tanks, condensers and antennae, grouped into the architecture batch.
  for(const t of rooftop){
    part(roofTankGeom,t.x,t.y,t.z,1.8,1.8,1.8,0x9c8872)
    part(box,t.x,t.y-.9,t.z,2,.16,2,0x655a5a)
    part(box,t.x,t.y+1.15,t.z,.08,2.1,.08,0x6d6061)
  }
  flush()

  facade.finish()

  // Trees and vintage lamps use a handful of instanced batches.
  const treeMats=[0x47775a,0x64875b,0x867c58,0x9b7356]
  const treeRows=treeMats.map(()=>[]),trunkRows=[]
  const {trees,lamps}=cityFixtures()
  for(const {x,z} of trees){
    const h=4.2+rand()*2.7,k=Math.floor(rand()*treeRows.length)
    trunkRows.push({x,y:h*.42,z,sx:.5,sy:h*.84,sz:.5})
    treeRows[k].push({x,y:h*.95,z,sx:1.9+rand()*.8,sy:2.2+rand()*.8,sz:1.9+rand()*.8})
  }
  const temp=new T.Object3D()
  function addInstanced(geom,material,rows){
    if(!rows.length)return
    const m=new T.InstancedMesh(geom,material,rows.length)
    for(let i=0;i<rows.length;i++){
      const r=rows[i];temp.position.set(r.x,r.y,r.z);temp.scale.set(r.sx,r.sy,r.sz);temp.rotation.set(0,rand()*tau,0);temp.updateMatrix();m.setMatrixAt(i,temp.matrix)
    }
    m.instanceMatrix.needsUpdate=true;m.castShadow=true;m.receiveShadow=true;scene.add(m)
  }
  addInstanced(trunk,new T.MeshStandardMaterial({color:0x725342,roughness:1}),trunkRows)
  for(let i=0;i<treeRows.length;i++)addInstanced(crown,new T.MeshStandardMaterial({color:treeMats[i],roughness:.9}),treeRows[i])
  const lampGeom=new T.CylinderGeometry(.07,.12,1,8),lampRows=[]
  for(const {x,z} of lamps)lampRows.push({x,y:3.1,z,sx:1,sy:6.2,sz:1})
  addInstanced(lampGeom,new T.MeshStandardMaterial({color:0x3e434c,metalness:.38,roughness:.5}),lampRows)
  const lampBulb=new T.SphereGeometry(.23,8,8),bulbRows=[]
  for(const l of lampRows)bulbRows.push({...l,y:6.25,sx:1.6,sy:.5,sz:1.6})
  addInstanced(lampBulb,new T.MeshStandardMaterial({color:0xffd392,emissive:0xffa844,emissiveIntensity:1.7}),bulbRows)

  for(const room of rooms.filter(r=>r.Name==='record-shop')){
    // Keep the sign on the west wall of the authored shop.
    const canvas=document.createElement('canvas');canvas.width=1024;canvas.height=256
    const ctx=canvas.getContext('2d')
    ctx.fillStyle='#172b3b';ctx.fillRect(0,0,1024,256)
    ctx.fillStyle='#efb865';ctx.fillRect(15,15,994,226)
    ctx.fillStyle='#1e3544';ctx.fillRect(27,27,970,202)
    ctx.textAlign='center';ctx.textBaseline='middle';ctx.fillStyle='#ffe1a8'
    ctx.font='bold 108px Georgia,serif';ctx.fillText('NOVA RECORDS',512,128)
    const tex=new T.CanvasTexture(canvas);tex.colorSpace=T.SRGBColorSpace;tex.anisotropy=8
    const sign=new T.Mesh(new T.PlaneGeometry(5.2,1.3),new T.MeshBasicMaterial({map:tex,side:T.DoubleSide}))
    sign.rotation.y=-Math.PI/2;sign.position.set(room.Low.X-.19,4.1,room.Low.Z+6);sign.castShadow=false;scene.add(sign)
    const light=new T.PointLight(0xffca84,18,36,2)
    light.position.set(room.Low.X-5,8,room.Low.Z+9);scene.add(light)
  }


  const sun=new T.DirectionalLight(0xffc18d,2.25);sun.position.set(-30,55,-70);sun.castShadow=true
  sun.shadow.mapSize.set(2048,2048);sun.shadow.normalBias=.035;sun.shadow.bias=-.00025
  Object.assign(sun.shadow.camera,{left:-140,right:140,top:140,bottom:-140,near:.1,far:330})
  scene.add(sun,new T.HemisphereLight(0xdce7ff,0x98745d,1.3))
  flush()

  return seconds=>{waterMat.uniforms.time.value=seconds||0}
}
