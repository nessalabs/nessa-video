import assert from 'node:assert/strict'
import {makeGame} from './game-logic.js'

const game=makeGame({Speed:5,Gravity:19,Jump:1.4,Entities:[
 {Role:'player',Low:{X:0,Y:0,Z:5},High:{X:0,Y:2,Z:5}},
 {Role:'solid',ID:'secret-wall',Low:{X:-8,Y:0,Z:0},High:{X:8,Y:2,Z:2}}
]})
const tick=()=>game.tick(1/120)
for(const id of [0,1]){
 game.reset()
 const start=game.feedback(id)
 assert.equal(start.distance,0)
 // One persistent command and repeated key polling have identical results.
 game.input(id,{forward:true})
 for(let i=0;i<180;i++){
  if(id===0)game.input(id,{forward:true})
  tick()
 }
 const f=game.observe().actors[id].feedback
 assert.deepEqual(f,game.feedback(id))
 assert.equal(f.blocked,true)
 assert(f.distance>2.6&&f.distance<2.73)
 assert(Math.abs(start.z-f.z-f.distance)<1e-9)
 assert.equal(f.x,start.x)
 assert.equal(f.y,0)
 assert(!game.observe().events.some(e=>e.type==='jump'))
 game.input(id,{})
 tick()
 assert.equal(game.feedback(id).distance,f.distance)
 game.input(id,{back:true})
 for(let i=0;i<10;i++)tick()
 assert(!game.feedback(id).blocked)
 assert(game.feedback(id).distance<f.distance)
 game.reset()
 game.intent(id,'goTo',{x:start.x,z:1})
 tick()
 const blocked=game.observe().actors[id]
 assert.equal(blocked.goal.status,'blocked')
 assert.equal(blocked.feedback.distance,0)
 assert(blocked.feedback.blocked)
 assert.doesNotMatch(JSON.stringify(blocked),/secret-wall|takeoff|jump|ladder/)
 game.intent(id,'goTo',{x:start.x,z:3})
 for(let i=0;i<120;i++)tick()
 const arrived=game.observe().actors[id]
 assert.equal(arrived.goal.status,'arrived')
 assert(!arrived.feedback.blocked)
 assert(arrived.feedback.distance>1.6)
}
