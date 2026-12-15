export function act(state) {
  const player=state.actors[0]
  const {z,y,mode,ground,near}=player
  if(mode==='swing')return {forward:true,jump:z < -3.55}
  if(z < -5.6)return {}
  if(near==='swing'&&z<1.85&&z>0)return {use:true}
  const jump=ground&&(y<.6&&z<15.35||y<1.6&&z<11.34||y<2.6&&z<7.3)
  return {forward:true,jump}
}
