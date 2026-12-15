import assert from 'node:assert/strict'
import {makeGame} from './game-logic.js'
import {nearby} from './nearby.js'
const solids=Array.from({length:1600},(_,i)=>({x:(i%40-20)*4,z:(Math.floor(i/40)-20)*4,w:1,d:1}))
const lookup=nearby(solids)
for(let i=0;i<600;i++){
 const x=Math.sin(i*9.3)*82,z=Math.cos(i*.22)*93
 const hit=b=>Math.abs(b.x-x)<1.4&&Math.abs(b.z-z)<1.4
 assert.deepEqual(lookup(x,z).filter(hit),solids.filter(hit))
}
function bench(search){
 let hits=0
 const start=performance.now()
 for(let i=0;i<100000;i++){
  const x=i%159-80,z=i%153-76
  for(const b of search(x,z))if(Math.abs(x-b.x)<1.4&&Math.abs(z-b.z)<1.4)hits++
 }
 return [hits,performance.now()-start]
}
const base=bench(()=>solids),indexed=bench(lookup)
assert.equal(base[0],indexed[0])
console.log('100k static queries, full scan and grid ms',base[1],indexed[1])
const sim=makeGame({Environment:'expedition',Speed:8,Gravity:16,Jump:2,Glide:2.6,Entities:[{Role:'player',Low:{X:0,Y:0,Z:0},High:{X:0,Y:2,Z:0}}]})
sim.input(0,{jump:true,glide:true})
sim.input(1,{jump:true})
for(let i=0;i<125;i++)sim.tick(1/120)
assert(sim.actors[0].gliding&&sim.actors[0].y>0&&sim.actors[1].ground)
for(let i=0;i<120;i++)sim.tick(1/120)
assert(!sim.actors[0].gliding&&sim.actors[0].ground)
