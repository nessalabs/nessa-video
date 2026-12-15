import * as T from 'three'

// Staggered, uneven branch skirts preserve a broken silhouette at 42 triangles.
export function distantPine(){
 const pos=[]
 for(let j=0;j<3;j++){
  const y=.14+j*.21,r=.184-j*.033
  function edge(i){
    const a=i*Math.PI*2/7+j*1.4
    const d=r*(1+.115*Math.cos(3*a))
    return [Math.sin(a)*d,y+Math.cos(5*a)*.029,Math.cos(a)*d]
  }
  for(let k=0;k<7;k++)pos.push(...edge(k),...edge(k+1),0,y+.46,0, ...edge(k+1),...edge(k),0,y+.07,0)
 }
 const g=new T.BufferGeometry()
 g.setAttribute('position',new T.Float32BufferAttribute(pos,3))
 g.computeVertexNormals()
 return g
}

export function sky(scene,camera){
 const dome=new T.Mesh(new T.SphereGeometry(720,24,12),new T.ShaderMaterial({
 side:T.BackSide,depthWrite:false,
 vertexShader:`varying vec3 dir;
 void main(){dir=position;gl_Position=projectionMatrix*modelViewMatrix*vec4(position,1.);}`,
 fragmentShader:`varying vec3 dir;
 float hash(vec2 p){return fract(sin(dot(p,vec2(127.1,311.7)))*43758.54);}
 float noise(vec2 p){
   vec2 i=floor(p),f=fract(p);f=f*f*(3.-2.*f);
   return mix(mix(hash(i),hash(i+vec2(1,0)),f.x),mix(hash(i+vec2(0,1)),hash(i+vec2(1)),f.x),f.y);
 }
 void main(){
   vec3 d=normalize(dir);float y=clamp(d.y,0.,1.);
   vec2 p=d.xz/(.07+y)*vec2(1.7,4.5);
   float cloud=.5*noise(p)+.28*noise(2.3*p)+.14*noise(5.7*p)+.08*noise(11.*p);
   vec3 base=mix(vec3(.9,.91,.94),vec3(.065,.29,.74),smoothstep(0.,.73,y));
   gl_FragColor=vec4(mix(base,vec3(1.),smoothstep(.49,.79,cloud)*.66),1.);
   #include <colorspace_fragment>
 }`
 }))
 dome.renderOrder=-2
 scene.add(dome)
 return ()=>dome.position.copy(camera.position)
}
