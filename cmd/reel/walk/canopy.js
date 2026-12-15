import * as T from 'three'

// Folded wing panels and suspension lines in the hero's local frame.
export function canopy(side){
 const wing=new T.Group(),points=[],lines=[]
 const colors=[0xff6538,0xffd046,0xfffaf0,side?0x0798be:0x3153bd]
 for(const sign of [-1,1]){
  const vertex=(u,v)=>[sign*u*2.15,.52-.48*u*u-.12*v,.95-u*.85-v*(1.75-.88*u)]
  for(let i=0;i<5;i++){
   const a=i/5,b=a+.2
   points.push(...vertex(a,0),...vertex(a,1),...vertex(b,0),...vertex(b,0),...vertex(a,1),...vertex(b,1))
  }
  for(const u of [.34,.86])for(const v of [.14,.85])lines.push(sign*.34,-.19,.15,...vertex(u,v))
 }
 const cloth=new T.BufferGeometry()
 cloth.setAttribute('position',new T.Float32BufferAttribute(points,3))
 const rgb=[]
 for(let i=0;i<10;i++){
  const color=new T.Color(colors[[0,1,2,3,0][i%5]])
  for(let j=0;j<6;j++)rgb.push(color.r,color.g,color.b)
 }
 cloth.setAttribute('color',new T.Float32BufferAttribute(rgb,3))
 cloth.computeVertexNormals()
 const mesh=new T.Mesh(cloth,new T.MeshStandardMaterial({side:T.DoubleSide,vertexColors:true}))
 mesh.castShadow=true
 const cords=new T.BufferGeometry()
 cords.setAttribute('position',new T.Float32BufferAttribute(lines,3))
 wing.add(mesh,new T.LineSegments(cords,new T.LineBasicMaterial({color:0x342645})))
 wing.position.y=2.03
 return wing
}
