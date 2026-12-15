import * as T from 'three'
import {mergeGeometries} from 'three/addons/utils/BufferGeometryUtils.js'

// Seeded, lightweight scenery for the expedition course. Ground remains level
// across the playable island. Only trunks and grounded rocks block travel.
export function expeditionLand(scene, seed=1) {
  let state = (seed >>> 0) || 1
  const rand = () => ((state = (Math.imul(1664525, state) + 1013904223) >>> 0) / 4294967296)
  const TAU = Math.PI * 2
  const obstacles = scene.userData.obstacles = []
  const batches = []
  const mat = new T.Matrix4(), quat = new T.Quaternion(), euler = new T.Euler(), scale = new T.Vector3()
  const pos = new T.Vector3()
  const trunk = new T.CylinderGeometry(.62, 1, 1, 7)
  const cone = new T.ConeGeometry(1, 1, 7, 1)
  const rock = new T.DodecahedronGeometry(1, 0)
  const orb = new T.IcosahedronGeometry(1, 1)
  const block = new T.BoxGeometry(1, 1, 1)
  const grassBlade = new T.BufferGeometry()
  grassBlade.setAttribute('position', new T.Float32BufferAttribute([
    -.5,0,0, .5,0,0, -.18,1,0, .5,0,0, .18,1,.06, -.18,1,0,
    -.5,0,0, -.18,1,0, -.5,0,.08, -.5,0,.08, -.18,1,0, .5,0,0
  ],3))
  grassBlade.computeVertexNormals()

  function append(shape,x,y,z,sx,sy,sz,color,yaw=0,tilt=0) {
    let g = shape.clone()
    if(g.index) g=g.toNonIndexed()
    g.deleteAttribute('uv')
    quat.setFromEuler(euler.set(tilt, yaw, 0, 'YXZ'))
    mat.compose(pos.set(x,y,z),quat,scale.set(sx,sy,sz))
    g.applyMatrix4(mat)
    const tint = new T.Color(color), a = g.attributes.position.count, colors = new Float32Array(a*3)
    for(let i=0;i<a;i++) tint.toArray(colors,i*3)
    g.setAttribute('color',new T.BufferAttribute(colors,3))
    batches.push(g)
  }
  const combine = (items, material, cast=true) => {
    if (!items.length) return null
    const geometry = mergeGeometries(items,false)
    for(const g of items) g.dispose()
    const mesh = new T.Mesh(geometry,material)
    mesh.castShadow=cast; mesh.receiveShadow=true
    scene.add(mesh)
    return mesh
  }

  // Sunset sky: the brightest glow sits low on the -Z horizon.
  const sky = new T.Mesh(new T.SphereGeometry(210,32,22),new T.ShaderMaterial({
    side:T.BackSide,depthWrite:false,
    vertexShader:'varying vec3 direction; void main(){direction=position;gl_Position=(projectionMatrix*vec4(mat3(viewMatrix)*position,1.)).xyww;}',
    fragmentShader:`varying vec3 direction;
      void main(){
        vec3 d=normalize(direction);
        float h=smoothstep(-.24,.58,d.y);
        vec3 horizon=mix(vec3(.94,.24,.20),vec3(.98,.55,.34),smoothstep(-.20,.12,d.y));
        vec3 sky=mix(horizon,vec3(.43,.21,.48),smoothstep(.04,.40,d.y));
        sky=mix(sky,vec3(.10,.12,.34),smoothstep(.37,.86,d.y));
        float sun=max(0.,dot(d,normalize(vec3(-.18,.14,-1.))));
        float halo=pow(sun,12.)*.48+pow(sun,48.)*.92+3.2*smoothstep(.9976,.9991,sun);
        sky+=vec3(1.,.56,.28)*halo;
        sky=mix(horizon,sky,h);
        gl_FragColor=vec4(sky,1.);
        #include <colorspace_fragment>
      }`
  }))
  sky.renderOrder=-10;scene.add(sky)
  scene.fog=new T.FogExp2(0xfba282,.006)

  // Broad, saturated water with animated, broken bands of sunset glint.
  const waterMat=new T.ShaderMaterial({
    uniforms:{time:{value:0}},
    vertexShader:'varying vec3 vWorld; void main(){vec4 w=modelMatrix*vec4(position,1.);vWorld=w.xyz;gl_Position=projectionMatrix*viewMatrix*w;}',
    fragmentShader:`uniform float time; varying vec3 vWorld;
      void main(){
        float a=sin(vWorld.x*.105+vWorld.z*.073+time*.23);
        float b=sin(vWorld.x*.047-vWorld.z*.16-time*.18+sin(vWorld.z*.03));
        float glint=pow(max(0.,a*b),13.);
        float bands=.5+.5*sin(vWorld.x*.08+vWorld.z*.055+time*.15);
        vec3 c=mix(vec3(.018,.20,.34),vec3(.035,.43,.55),bands*.52);
        c+=vec3(1.,.47,.24)*glint*.65;
        gl_FragColor=vec4(c,1.);
        #include <colorspace_fragment>
      }`
  })
  const water=new T.Mesh(new T.PlaneGeometry(1200,1200),waterMat)
  water.rotation.x=-Math.PI/2;water.position.y=-.9;water.frustumCulled=false;scene.add(water)

  // Irregular layered shoreline and cliff face around an 80 by 90 metre lawn.
  const ringPos=[],ringCol=[],ringIdx=[]
  const sectors=192
  const rings=[
    {rx:80,rz:90,y:0,sand:false},
    {rx:83,rz:93,y:-.16,sand:true},
    {rx:85,rz:95,y:-1.45,sand:true},
    {rx:88,rz:98,y:-5.3,sand:false},
    {rx:94,rz:104,y:-13.5,sand:false}
  ]
  const cliffColors=[new T.Color(0x76535c),new T.Color(0x9a655f),new T.Color(0x594b62),new T.Color(0xa16d59)]
  for(let r=0;r<rings.length;r++){
    const ring=rings[r]
    for(let i=0;i<sectors;i++){
      const a=i/sectors*TAU, j=(rand()-.5)
      const rough=r===0?1:(r===1?1.3:(r===2?1.8:(r===3?2.8:4.2)))
      const wobble=Math.sin(a*7+seed*.13)*.7+Math.sin(a*19+seed*.071)*.35+j*.65
      const x=(ring.rx+wobble*rough)*Math.cos(a), z=(ring.rz+wobble*rough)*Math.sin(a)
      ringPos.push(x,ring.y+(r===1?j*.08:0),z)
      const c=ring.sand?new T.Color(r===1?0xf3d091:0xd39a68):cliffColors[(i*7+r*3)%cliffColors.length].clone().multiplyScalar(.82+rand()*.35)
      ringCol.push(c.r,c.g,c.b)
    }
  }
  for(let r=0;r<rings.length-1;r++)for(let i=0;i<sectors;i++){
    const a=r*sectors+i,b=r*sectors+(i+1)%sectors,c=(r+1)*sectors+i,d=(r+1)*sectors+(i+1)%sectors
    ringIdx.push(a,c,b,b,c,d)
  }
  const shoreGeo=new T.BufferGeometry()
  shoreGeo.setAttribute('position',new T.Float32BufferAttribute(ringPos,3));shoreGeo.setAttribute('color',new T.Float32BufferAttribute(ringCol,3));shoreGeo.setIndex(ringIdx);shoreGeo.computeVertexNormals()
  const shore=new T.Mesh(shoreGeo,new T.MeshStandardMaterial({vertexColors:true,flatShading:true,roughness:.94,side:T.DoubleSide}))
  shore.receiveShadow=true;scene.add(shore)

  // Flat grass disk with gentle broad colour variation; no gameplay slope.
  const lawnGeo=new T.CircleGeometry(1,160)
  lawnGeo.rotateX(-Math.PI/2);lawnGeo.scale(80,1,90)
  const lawnColors=new Float32Array(lawnGeo.attributes.position.count*3)
  for(let i=0;i<lawnColors.length;i+=3){
    const c=new T.Color(0x79c849).lerp(new T.Color(0x91c45a),rand()*.27)
    lawnColors[i]=c.r;lawnColors[i+1]=c.g;lawnColors[i+2]=c.b
  }
  lawnGeo.setAttribute('color',new T.BufferAttribute(lawnColors,3))
  const lawn=new T.Mesh(lawnGeo,new T.MeshStandardMaterial({vertexColors:true,roughness:1,flatShading:true}))
  lawn.position.y=.012;lawn.receiveShadow=true;scene.add(lawn)

  // Jagged silhouettes form a distant ring of mountainous island chains.

  function peak(x,y,z,w,h,depth,color,rotation=0){
    const g=new T.ConeGeometry(1,1,5,1)
    append(g,x,y+h*.5,z,w,h,depth,color,rotation,0)
    g.dispose()
  }
  for(let i=0;i<56;i++){
    const a=TAU*(i+.18+rand()*.65)/56,r=160+rand()*84
    const x=Math.cos(a)*r,z=Math.sin(a)*r
    const h=18+rand()*52,w=13+rand()*27
    const base=[0x544a73,0x685176,0x75566e,0x4e536e][i%4]
    peak(x,-7,z,w,h,w*.78,base,a)
    peak(x+w*.31,-7+h*.21,z-w*.13,w*.56,h*.69,w*.51,base===0x544a73?0x767391:0x94727e,a+.6)
    if(h>48)peak(x-w*.12,-7+h*.83,z+w*.06,w*.27,h*.16,w*.26,0xe8d4d5,a)
  }
  combine(batches.splice(0),new T.MeshStandardMaterial({vertexColors:true,flatShading:true,roughness:1}),false)

  // Landmark exclusion circles include four cardinal and four diagonal points.
  const landmarks=[[0,-64],[0,64],[-60,0],[60,0],[-43,-43],[43,-43],[-43,43],[43,43]]
  const keepClear=(x,z,margin=0)=>{
    if(Math.hypot(x,z)<14+margin)return false
    if(Math.abs(x)<6+margin||Math.abs(z)<6+margin)return false
    if(Math.abs(x-z)/Math.SQRT2<6+margin||Math.abs(x+z)/Math.SQRT2<6+margin)return false
    if(landmarks.some(([lx,lz])=>Math.hypot(x-lx,z-lz)<11+margin))return false
    return (x*x)/(78*78)+(z*z)/(88*88)<.92
  }

  // Four visually different woodland regions, with a wide open cross-island route.
  const evergreen=[0x174f50,0x207365,0x329179,0x5aa177]
  const amber=[0xb75c3c,0xd77b38,0xe89f45,0xf2c05c]
  const blossom=[0xbf6488,0xd982aa,0xe9a8c3,0xf1c5d0]
  for(let i=0;i<200;i++){
    let x,z,tries=0
    do{x=(rand()*2-1)*74;z=(rand()*2-1)*84;tries++}while(tries<40&&!keepClear(x,z,5.4))
    if(!keepClear(x,z,5.4))continue
    const h=4.5+rand()*7.2,zone=x<0?(z<0?'grove':'blossom'):(z<0?'amber':'alpine')
    const radius=.35+rand()*.2
    const diameter=(radius+.36)*.92
    obstacles.push({x,y:0,z,w:diameter,d:diameter,h:h*.68,role:'solid',material:'wood'})
    append(trunk,x,h*.34,z,radius,h*.68,.36,zone==='alpine'?0x806354:0x75503d,rand()*TAU)
    if(zone==='grove'){
      for(let j=0;j<3;j++)append(cone,x,h*(.48+j*.16),z,h*(.42-j*.075),h*.55,h*(.42-j*.075),evergreen[(i+j)%evergreen.length],rand()*TAU)
    }else if(zone==='amber'){
      const col=amber[i%amber.length]
      for(let j=0;j<6;j++)append(rock,x+Math.cos(j*TAU/6)*h*.19,h*(.61+(j%2)*.11),z+Math.sin(j*TAU/6)*h*.19,h*.29,h*.31,h*.28,amber[(i+j)%amber.length],rand()*TAU)
      append(orb,x,h*.86,z,h*.28,h*.3,h*.28,col)
    }else if(zone==='blossom'){
      for(let j=0;j<7;j++)append(orb,x+Math.cos(j*TAU/7)*h*.2,h*(.7+(j%2)*.08),z+Math.sin(j*TAU/7)*h*.2,h*.27,h*.25,h*.27,blossom[(i+j)%blossom.length],rand()*TAU)
    }else{
      // Alpine quadrant: exposed stone crowns and a sparse fir silhouette.
      append(rock,x,h*.73,z,h*.48,h*.44,h*.42,[0x82929a,0x9aa8a5,0xc3b6a0][i%3],rand()*TAU,.12)
      if(i%3===0)append(cone,x,h*1.04,z,h*.22,h*.38,h*.22,0x375d58,rand()*TAU)
    }
  }

  // Rock ribs, low driftwood and ledge accents stay under the hill skyline.
  for(let i=0;i<240;i++){
    const x=(rand()*2-1)*82,z=(rand()*2-1)*90
    if(!keepClear(x,z,2.5))continue
    const s=.45+rand()*2.3
    const y=.14+rand()*.22,rise=s*(.35+rand()*.45)
    obstacles.push({x,y:0,z,w:s*1.6,d:s*1.6,h:y+rise*.93,role:'solid',material:'stone'})
    append(rock,x,y,z,s,rise,s*.8,[0x8c7770,0xb18b75,0x726875][i%3],rand()*TAU)
  }

  // Meadow tufts and wildflowers fill the spaces between trees and paths.
  const flowerColors=[0xffe08a,0xfff3d5,0xf38ca3,0xb7a0ee,0xff9c5b]
  for(let i=0;i<2100;i++){
    const x=(rand()*2-1)*77,z=(rand()*2-1)*87
    if(!keepClear(x,z,1.3))continue
    const h=.14+rand()*.36,sz=.035+rand()*.045
    append(grassBlade,x,.022,z,sz,h,sz,rand()<.5?0x75b954:0xa2c95e,rand()*TAU)
    if(i%5===0){
      const c=flowerColors[Math.floor(rand()*flowerColors.length)]
      append(orb,x,.10+h,z,.075,.075,.075,c,rand()*TAU)
      for(let j=0;j<5;j++)append(orb,x+Math.cos(j*TAU/5)*.11,.105+h,z+Math.sin(j*TAU/5)*.11,.052,.042,.052,c,rand()*TAU)
    }
  }
  combine(batches.splice(0),new T.MeshStandardMaterial({vertexColors:true,flatShading:true,roughness:.93}),true)

  // Broken warm stone trails radiate from the home arch.
  for(const [x,z] of landmarks){
    const angle=Math.atan2(x,z)
    for(let r=4;r<Math.hypot(x,z)-5;r+=1.34){
      const dx=Math.sin(angle),dz=Math.cos(angle)
      for(let j=-1;j<=1;j++){
        const u=j*1.15+(rand()-.5)*.2
        append(rock,dx*r+dz*u,.015,dz*r-dx*u,.67+rand()*.2,.036+rand()*.016,.91,[0xdeb976,0xe4bc75,0xe8c485][Math.floor(rand()*3)],angle)
      }
      for(const side of [-1,1]){
        const u=side*(2.3+rand()*3)
        const px=dx*r+dz*u,pz=dz*r-dx*u
        append(rock,px,.018,pz,.23,.04,.33,0x96d054,angle)
        for(let j=-1;j<=1;j++)append(block,px+j*.075,.1,pz,.044,.26,.044,0x408944,0,-j*.45)
        if(rand()<.4)append(rock,px,.32,pz,.12,.1,.11,rand()<.5?0xffeb9f:0xff8190)
      }
    }
  }
  combine(batches.splice(0),new T.MeshStandardMaterial({vertexColors:true,flatShading:true}),false)
  // Foamy flecks and suspended cloud banks add scale without cluttering routes.

  for(let i=0;i<300;i++){
    const a=rand()*TAU,rx=85+rand()*4,rz=95+rand()*4
    append(block,Math.cos(a)*rx,-.82,Math.sin(a)*rz,.12+rand()*.48,.018,.05+rand()*.16,rand()<.7?0xffd7a3:0x87d6d1,a)
  }
  combine(batches.splice(0),new T.MeshBasicMaterial({vertexColors:true}),false)

  const cloudGeom=new T.IcosahedronGeometry(1,1)
  const cloudPalette=[0xffd6c6,0xf5c5cc,0xb9a4cf,0xffe5c8]
  const cloudItems=cloudPalette.map(()=>[])
  for(let i=0;i<32;i++){
    const a=TAU*(i+.2*rand())/32,r=125+rand()*155
    const cx=Math.cos(a)*r,cz=Math.sin(a)*r,y=25+rand()*38
    const color=i%4
    for(let j=0;j<5+Math.floor(rand()*5);j++){
      const u=(rand()-.5)*28,v=(rand()-.5)*3
      cloudItems[color].push({x:cx+u,y:y+v,z:cz+(rand()-.5)*7,sx:5+rand()*8,sy:1.3+rand()*2.2,sz:3.5+rand()*6,phase:rand()*TAU})
    }
  }
  const cloudMeshes=[]
  for(let c=0;c<cloudItems.length;c++){
    const rows=cloudItems[c],mesh=new T.InstancedMesh(cloudGeom,new T.MeshStandardMaterial({color:cloudPalette[c],roughness:1,emissive:cloudPalette[c],emissiveIntensity:.045}),rows.length)
    mesh.castShadow=false;mesh.receiveShadow=false;mesh.frustumCulled=false
    for(let i=0;i<rows.length;i++){
      const q=rows[i]
      mat.compose(pos.set(q.x,q.y,q.z),quat.identity(),scale.set(q.sx,q.sy,q.sz));mesh.setMatrixAt(i,mat)
    }
    mesh.instanceMatrix.needsUpdate=true;scene.add(mesh);cloudMeshes.push({mesh,rows})
  }

  const sun=new T.DirectionalLight(0xffbd8b,2.6)
  sun.position.set(-48,58,-98);sun.castShadow=true;sun.shadow.mapSize.set(2048,2048)
  sun.shadow.normalBias=.035;sun.shadow.bias=-.0002
  Object.assign(sun.shadow.camera,{left:-120,right:120,top:120,bottom:-120,near:.1,far:360})
  scene.add(sun,new T.HemisphereLight(0xfff5ff,0xffcf8d,1.84))

  const dummy=new T.Object3D()
  return seconds=>{
    waterMat.uniforms.time.value=seconds||0
    for(const {mesh,rows} of cloudMeshes){
      for(let i=0;i<rows.length;i++){
        const q=rows[i]
        dummy.position.set(q.x+Math.sin((seconds||0)*.018+q.phase)*.7,q.y+Math.sin((seconds||0)*.5+q.phase)*.12,q.z)
        dummy.scale.set(q.sx,q.sy,q.sz);dummy.updateMatrix();mesh.setMatrixAt(i,dummy.matrix)
      }
      mesh.instanceMatrix.needsUpdate=true
    }
  }
}
