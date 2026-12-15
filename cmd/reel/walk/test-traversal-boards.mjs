import assert from 'node:assert/strict'
import test from 'node:test'
import {makeGame} from './game-logic.js'

const player={Role:'player',Low:{X:-.5,Y:0,Z:-.5},High:{X:.5,Y:2,Z:.5}}
const room={type:'board',name:'room',kind:'grid',map:'PC/..'}
const coins={type:'counter',name:'coins'}
const earn={type:'when',name:'room.pickup',add:'coins:1'}
function world(parts,options={}){
 return makeGame({Speed:6,Jump:1.8,Gravity:16,Entities:[player],Parts:[room,coins,earn,...parts],...options})
}

test('world and board share rewards, with movement suspended and timers running on the board',()=>{
 const game=world([{type:'timer',name:'pay',every:'1',add:'coins:1'},
  {type:'action',name:'finish',spend:'coins:2',win:'true'}])
 const initial=game.observe().rules
 assert.equal(initial.active,'world')
 assert.equal(game.actBoard('open:unknown'),false)
 game.tick(1)
 assert.equal(game.rules.counters.coins,0)
 assert(game.actBoard('open:room'))
 assert(game.paused)
 const actors=game.observe().actors
 game.input(0,{jump:true})
 game.input(1,{forward:true})
 game.buddy('off')
 assert.equal(game.intent(0,'goTo','unknown'),false)
 game.tick(1)
 assert.deepEqual(game.observe().actors,actors)
 assert.equal(game.companion,'follow')
 assert.equal(game.rules.counters.coins,1)
 assert(game.ruleControls.act('right'))
 assert.equal(game.rules.counters.coins,2)
 assert(game.actBoard('open:world'))
 assert(!game.paused)
 game.tick(.01)
 assert.equal(game.actors[0].y,0)
 game.input(0,{forward:true})
 game.tick(.01)
 assert(game.actors[0].z<0)
 assert(game.action('finish'))
 assert(game.won)
 assert(!game.actBoard('open:room'))
 game.reset()
 assert.deepEqual(game.observe().rules,initial)
})

test('an event opens a board mid-step, and board victory ends the run exactly once',()=>{
 const game=world([{type:'when',name:'world.jump',open:'room'},
  {type:'when',name:'room.pickup',win:'true'}])
 const cues=[]
 game.onCue=name=>cues.push(name)
 game.input(0,{jump:true,forward:true})
 game.tick(.01)
 assert.equal(game.observe().rules.active,'room')
 assert.equal(game.actors[0].z,0)
 assert(game.actBoard(1))
 game.tick(1)
 assert(game.won)
 assert.equal(cues.filter(n=>n==='finish').length,1)
 assert.equal(game.observe().events.filter(e=>e.type==='complete').length,1)
})

test('deadline and rule failure close board input until reset',()=>{
 for(const deadline of [0,1]){
  const game=world(deadline?[]:[{type:'timer',name:'end',every:'1',fail:'true'}],{Deadline:deadline})
  assert(game.actBoard('open:room'))
  game.tick(1)
  assert(game.failed)
  assert(game.ruleControls.view().failed)
  assert(!game.actBoard('right'))
  game.reset()
  assert(!game.paused)
  assert(game.actBoard('open:room'))
  assert(game.actBoard('right'))
 }
})
