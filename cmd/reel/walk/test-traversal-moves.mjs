import assert from 'node:assert/strict'
import test from 'node:test'
import {makeGame} from './game-logic.js'

const player={Role:'player',Low:{X:-.5,Y:0,Z:-.5},High:{X:.5,Y:2,Z:.5}}
function world(Moves,options={}){
 const g=makeGame({Speed:6,Jump:1.8,Gravity:16,Glide:2.5,Drive:14,Entities:[player],Moves,...options})
 g.buddy('off')
 return g
}
function play(game,input,n=1){
 game.input(0,input)
 for(let i=0;i<n;i++)game.tick(1/120)
 return game.observe().actors[0]
}
const count=(g,type)=>g.observe().events.filter(e=>e.type===type).length

test('agent axes and keys share speed, collision and enabled moves',()=>{
 const game=world(['dash'])
 const a=play(game,{x:3,z:-4,jump:true,toggle:true},60)
 assert(a.ground&&!a.flying)
 assert(Math.abs(a.x-1.8)<1e-6&&Math.abs(a.z+2.4)<1e-6)
 game.reset()
 const b=play(game,{right:.6,forward:.8},60)
 assert.equal(b.x,a.x)
 assert.equal(b.z,a.z)
 const wall={Role:'solid',Low:{X:-2,Y:0,Z:-3},High:{X:2,Y:3,Z:-2}}
 const blocked=world(['dash'],{Entities:[player,wall]})
 assert(play(blocked,{z:-1,dash:true},120).feedback.blocked)
 assert.equal(count(blocked,'dash'),1)
 assert(blocked.actors[0].z>-2)
})

test('jump and glide land back on a ramp, then reset re-arms jump',()=>{
 const ramp={Role:'ramp',Low:{X:-2,Y:0,Z:-6},High:{X:2,Y:2,Z:-1}}
 const game=world(['jump','glide'],{Entities:[player,ramp]})
 const base=play(game,{forward:true},60)
 assert(base.ground&&Math.abs(base.y-.8)<1e-6)
 assert(play(game,{jump:true,glide:true},80).gliding)
 const end=play(game,{jump:true,glide:true},240)
 assert(end.ground&&Math.abs(end.y-base.y)<1e-6)
 for(const type of ['jump','glide','land'])assert.equal(count(game,type),1)
 game.reset()
 assert(play(game,{jump:true}).y>0)
})

test('a flight event pauses controls on a board and reset clears flight',()=>{
 const game=world(['flight'],{Parts:[
  {type:'board',name:'room',kind:'grid',map:'PC/..'},
  {type:'when',name:'world.takeoff',open:'room'}
 ]})
 const a=play(game,{toggle:true,z:-1})
 assert(game.paused)
 assert.equal(a.z,0)
 assert.deepEqual(play(game,{jump:true},60),a)
 assert(game.actBoard('open:world'))
 const up=play(game,{jump:true},30)
 assert(up.flying&&up.y>a.y)
 assert(play(game,{brake:true},8).y<up.y)
 game.reset()
 assert(!game.actors[0].flying&&game.actors[0].ground)
 assert.equal(count(game,'takeoff'),0)
})

test('entering a car cancels flight and keeps vehicle controls active',()=>{
 const car={Role:'car',Low:{X:1,Y:0,Z:-1.5},High:{X:3,Y:1.5,Z:1.5}}
 const game=world(['flight','dash'],{Entities:[player,car]})
 assert(play(game,{toggle:true,rise:1},20).flying)
 const driver=play(game,{use:true,forward:true,toggle:true,dash:true},60)
 assert.equal(driver.mode,'drive')
 assert(!driver.flying&&driver.z<0)
 assert.equal(count(game,'dash'),0)
 play(game,{})
 assert.equal(play(game,{use:true}).mode,'foot')
})
