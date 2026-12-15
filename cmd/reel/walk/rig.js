import * as T from 'three'

export function bindLimbs(group){
 // Refresh the parent before measuring the first child at a nonzero spawn.
 group.updateWorldMatrix(true,true)
 const limbs=[]
 for(const label of ['left-arm','right-arm','left-leg','right-leg']){
  const bone=group.getObjectByName(label)
  if(!bone)continue
  const joint=new T.Group()
  group.add(joint)
  const b=new T.Box3().setFromObject(bone)
  joint.position.copy(group.worldToLocal(b.getCenter(new T.Vector3())));joint.position.y+=(b.max.y-b.min.y)*.4
  joint.attach(bone)
  const tip=group.getObjectByName(label.replace('arm','hand').replace('leg','foot'))
  if(tip)joint.attach(tip)
  limbs.push({joint,sign:label.startsWith('left')?1:-1,arm:label.includes('arm')})
 }
 return limbs
}
