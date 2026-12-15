import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {makeGame} from './game-logic.js'

const config=JSON.parse(readFileSync(process.argv[2],'utf8').split('window.view=')[1].split(';window.packed=')[0]).game
const game=makeGame(config),dt=1/120
const actor=()=>game.observe().actors[1]
function run(verb,key,expected='arrived'){
 const start=game.elapsed
 game.intent(1,verb,key)
 for(let i=0;i<2400;i++){
  let {x,z,mode}=actor()
  game.tick(dt)
  const a=actor()
  if(mode==='foot'&&a.mode==='foot')assert(Math.hypot(a.x-x,a.z-z)<=config.Speed*dt+1e-7)
  if(['blocked','arrived'].includes(a.goal.status)){
   console.log(verb,key,a.goal.status,a.goal.reason??'',(game.elapsed-start).toFixed(2),a.x.toFixed(2),a.z.toFixed(2))
   assert.equal(a.goal.status,expected);return
  }
 }
 assert.fail(JSON.stringify(actor()))
}
run('goTo','road')
run('goTo','car')
assert.equal(actor().mode,'foot')
assert.equal(actor().near,'car')
run('enter','car')
assert.equal(actor().mode,'drive')
game.reset()
run('jumpAt',{x:1,z:16})
assert.equal(game.observe().events.filter(e=>e.type==='jump').length,1)
assert(actor().ground)
run('goTo',{x:-7,z:0})
run('goTo','ladder')
assert.equal(actor().near,'ladder')
run('climb','ladder')
game.reset()
run('goTo',{x:99,z:99},'blocked')
assert.throws(()=>game.intent(1,'goTo','missing'))
game.intent(1,'goTo','car')
game.input(1,{})
assert.equal(actor().goal,undefined)
game.intent(1,'goTo','car')
game.reset()
assert.equal(actor().goal,undefined)
const car=game.entities.find(e=>e.role==='car')
if(car.tag)run('goTo',car.tag)
