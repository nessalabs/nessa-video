import * as T from 'three'

// All blocks share one tile and a few instanced pane designs. Mipmaps keep
// brick joints and thin frames from sparkling as the camera moves.
function texture(paint){
 const canvas=document.createElement('canvas')
 canvas.width=canvas.height=256
 const ctx=canvas.getContext('2d')
 paint((color,x,y,w,h)=>{ctx.fillStyle=color;ctx.fillRect(x,y,w,h)})
 const map=new T.CanvasTexture(canvas)
 map.colorSpace=T.SRGBColorSpace
 map.anisotropy=8
 return map
}

function masonry(){
 const map=texture(rect=>{
  rect('#dbd8d4',0,0,256,256)
  const tones=['#fffaf6','#f8f4f0','#f1ece8','#fdfaf9','#f7f2ef']
  for(let row=0;row<16;row++)for(let col=-1;col<8;col++){
   const shade=((col+8)%8*17+row*13+row*row)%tones.length
   rect(tones[shade],col*32+(row%2)*16+1,row*16+1,30,14)
  }
 })
 map.wrapS=map.wrapT=T.RepeatWrapping
 return map
}

function glass(lit,door){
 return texture(rect=>{
  rect('#202633',0,0,256,256)
  rect('#917764',4,4,248,248)
  rect('#22303b',7,8,242,246)
  const colors=lit?['#dc8954','#ffbf72','#ffdb97','#ffd48b']:['#354b63','#546e88','#728da0','#405467']
  for(let i=0;i<4;i++)rect(colors[i],13,14+57*i,230,57)
  // Broad reflected streaks and a shaded transom.
  for(let y=15;y<241;y++){
   const x=165-Math.floor(y*.65)
   rect('#ffffff24',x,y,31,1)
   rect('#ffffff16',x+39,y,9,1)
  }
  rect('#16263444',13,14,230,14)
  rect('#28323a',12,66,232,7)
  rect('#28323a',125,10,6,235)
  if(door){
   rect('#28323a',12,213,232,34)
   for(const x of [108,142])rect('#ffd992',x,131,6,39)
  }else rect('#c4ae92',0,244,256,12)
 })
}

export function facades(scene){
 const walls=[],panes=[[],[],[]]
 const matrix=new T.Matrix4(),rotation=new T.Quaternion(),up=new T.Vector3(0,1,0)
 const transform=(x,y,z,w,h,d,yaw=0)=>matrix.compose(new T.Vector3(x,y,z),rotation.setFromAxisAngle(up,yaw),new T.Vector3(w,h,d)).clone()
 function wall(x,z,width,base,top,color){
  walls.push({matrix:transform(x,(base+top)/2,z,width,top-base,width),color})
 }
 function pane(x,y,z,yaw,w,h,lit,door=false){
  panes[door?2:lit?1:0].push({matrix:transform(x,y,z,w,h,1,yaw)})
 }
 function batch(name,geo,material,rows){
  if(!rows.length)return
  const mesh=new T.InstancedMesh(geo,material,rows.length)
  mesh.name=name
  rows.forEach(({matrix,color},i)=>{
   mesh.setMatrixAt(i,matrix)
   if(color!==undefined)mesh.setColorAt(i,new T.Color(color))
  })
  mesh.castShadow=rows===walls
  mesh.receiveShadow=true
  scene.add(mesh)
 }
 function finish(){
  // Use world-space metres per brick, independent of the height of each tower.
  const mat=new T.MeshStandardMaterial({map:masonry(),roughness:.96})
  mat.onBeforeCompile=shader=>{
   shader.vertexShader=shader.vertexShader.replace('#include <uv_vertex>',`
    #include <uv_vertex>
    vec3 p=(instanceMatrix*vec4(position,1.)).xyz;
    vMapUv=vec2(abs(normal.x)>.5?p.z:p.x,p.y)/3.2;
   `)
  }
  batch('City walls',new T.BoxGeometry(),mat,walls)
  const plane=new T.PlaneGeometry()
  panes.forEach((rows,i)=>{
   const map=glass(i===1,i===2)
   batch('City glazing',plane,new T.MeshStandardMaterial({map,roughness:.38,
    emissiveMap:map,emissive:0xffffff,emissiveIntensity:i===1?.82:.22}),rows)
  })
 }
 return {wall,pane,finish}
}
