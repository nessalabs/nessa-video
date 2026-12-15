import * as T from 'three'
import {Reflector} from 'three/addons/objects/Reflector.js'

// Put water on a separate layer so virtual cameras never recurse into other lakes.
export function water(scene,g,m,oval){
 const bounds=new T.Box3().setFromBufferAttribute(g.attributes.position)
 const center=bounds.getCenter(new T.Vector3()),size=bounds.getSize(new T.Vector3())
 center.y=bounds.max.y
 const surface=oval?new T.CircleGeometry(.5,96):new T.PlaneGeometry(1,1)
 const mirror=new Reflector(surface,{textureWidth:512,textureHeight:512,multisample:0,clipBias:.002})
 mirror.rotation.x=-Math.PI/2
 mirror.scale.set(size.x,size.z,1)
 mirror.position.copy(center)
 mirror.applyMatrix4(m)
 mirror.layers.set(1)
 const mat=mirror.material
 mat.transparent=true;mat.depthWrite=false
 mat.vertexShader='varying vec2 shore;\n'+mat.vertexShader.replace('vUv = textureMatrix','shore = uv; vUv = textureMatrix')
 mat.fragmentShader='varying vec2 shore;\n'+mat.fragmentShader.replace('vec4 base = texture2DProj( tDiffuse, vUv );',`
   float ripples=sin(shore.y*413.+sin(shore.x*62.))*0.0019+cos(shore.x*281.+shore.y*92.)*.0009;
   vec3 reflected=texture2D(tDiffuse,vUv.xy/vUv.w+vec2(ripples,ripples*1.8)).rgb;
   float edge=${oval?'length(shore-.5)*2.':'max(abs(shore.x-.5),abs(shore.y-.5))*2.'};
   float depth=1.-smoothstep(.77,1.,edge);
   vec3 tint=mix(vec3(.13,.46,.39),vec3(.012,.18,.23),depth);
 `).replace('vec4( blendOverlay( base.rgb, color ), 1.0 )','vec4(mix(tint,reflected,.34+.22*depth),.35+.58*depth)')
 scene.add(mirror)
}
