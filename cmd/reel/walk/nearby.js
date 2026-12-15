// Static AABBs only. Pad each entry by the largest actor radius, so a
// point lookup preserves author order and never needs to deduplicate.
export function nearby(items,pad=.9){
 if(items.length<24)return ()=>items
 const cells=new Map(),empty=[]
 const cell=x=>Math.floor(x/4)
 const key=(x,z)=>x*64+z
 for(const item of items){
  const {x,z,w,d}=item
  // Bound build cost even for floor slabs larger than the playable map.
  const left=cell(x-w/2-pad),right=cell(x+w/2+pad)
  const back=cell(z-d/2-pad),front=cell(z+d/2+pad)
  if((right-left+1)*(front-back+1)>256)return ()=>items
  for(let i=left;i<=right;i++)for(let j=back;j<=front;j++){
   const k=key(i,j)
   if(!cells.has(k))cells.set(k,[])
   cells.get(k).push(item)
  }
 }
 return (x,z)=>cells.get(key(cell(x),cell(z)))||empty
}
