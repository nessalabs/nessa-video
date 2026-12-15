import test from 'node:test'
import assert from 'node:assert/strict'
import {cityWorld} from './city-logic.js'
import {makeGame} from './game-logic.js'

function entity(Role,Name,z,Material){
 return {Role,Name,Material,Low:{X:-.5,Y:0,Z:z-.5},High:{X:.5,Y:2,Z:z+.5}}
}
for(const [mode,make] of [['city',cityWorld],['island',makeGame]]){
 test(mode+' infers fixed object materials and honors overrides on contact',()=>{
  for(const [name,expected,surface] of [
   ['scout-bot','metal'],['forest-archer','soft'],['trail-adventurer','soft'],['cedar-tree','wood'],
   ['trail-sign','wood'],['street-light','metal'],['stone-bridge','stone'],
   ['racing-tire','rubber'],['crystal-cluster','glass'],['traffic-cone','plastic'],
   ['cedar-tree','plastic','plastic']
  ]){
   const g=make({Environment:mode,Speed:6,Gravity:18,Jump:1.6,Entities:[
    entity('player','hero',5),entity('parcel','parcel',12),entity('solid',name,2,surface)
   ]})
   const hits=[]
   g.onImpact=e=>hits.push(e)
   if(mode==='island')g.input(0,{forward:true})
   for(let i=0;i<90;i++)g.tick(1/120,{z:-1})
   assert.equal(hits[0]?.a,'soft',name)
   assert.equal(hits[0]?.b,expected,name)
   assert.equal(hits[0].assetB,name)
  }
 })
}
