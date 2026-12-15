import assert from 'node:assert/strict'
import {Matrix4,Scene} from 'three'
import {cityFixtures,cityWorld} from './city-logic.js'
import {cityLand} from './city-land.js'

// The storefront canvas is the only browser dependency in the city mesh builder.
globalThis.document={createElement:()=>({getContext:()=>({fillRect(){},fillText(){}})})}
const {trees,lamps}=cityFixtures()
const distance=n=>Math.abs(n-36*Math.round(n/36))
assert(trees.length&&lamps.length)
for(const {x,z,w} of [...trees,...lamps]){
 assert(Math.min(distance(x),distance(z))-w/2>7,'fixture in a traffic lane')
}
for(const {z,w} of trees)assert(distance(z)-w/2>9.4+3.4/2,'tree on a zebra approach')
for(const seed of [1,43,78]){
 const scene=new Scene()
 cityLand(scene,seed)
 const game=cityWorld({Seed:seed,Entities:[{Role:'player',Low:{X:0,Y:0,Z:8},High:{X:0,Y:1,Z:8}}]})
 for(const [color,fixtures] of [[0x725342,trees],[0x3e434c,lamps]]){
  const mesh=scene.children.find(m=>m.isInstancedMesh&&m.material.color.getHex()===color)
  assert.equal(mesh.count,fixtures.length)
  const matrix=new Matrix4()
  fixtures.forEach(({x,z,w},i)=>{
   mesh.getMatrixAt(i,matrix)
   const e=matrix.elements
   assert(Math.hypot(e[12]-x,e[14]-z)<.0001)
   assert(Math.abs(mesh.geometry.parameters.radiusBottom*Math.hypot(e[0],e[2])-w/2)<.0001)
   assert(!game.free(x,z))
  })
 }
 // Previously a tree at x=8.1, z=-4 blocked the crossing.
 assert(game.free(8.1,-4))
}
console.log('City street clearances and rendered collision positions passed for seeds 1, 43 and 78.')

// Check actual instanced wall geometry, including Festival Jump's former gap.
const shop={Name:'record-shop',Low:{X:9,Y:0,Z:9},High:{X:27,Y:5.2,Z:27}}
for(const rooms of [[],[shop]]){
 const scene=new Scene()
 cityLand(scene,43,rooms)
 const walls=scene.getObjectByName('City walls')
 assert.equal(walls.count,36)
 const m=new Matrix4()
 let raised=0
 for(let i=0;i<walls.count;i++){
  walls.getMatrixAt(i,m)
  const e=m.elements,base=e[13]-e[5]/2
  const overShop=rooms.length&&e[12]===18&&e[14]===18
  assert(Math.abs(base-(overShop?shop.High.Y:0))<1e-5,'unsupported city facade')
  if(base>.01)raised++
 }
 assert.equal(raised,rooms.length)
}
