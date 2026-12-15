import {readFileSync} from 'node:fs'
import assert from 'node:assert/strict'
import {act as player} from './parkour.mjs'
import {act as agent} from './driver.mjs'
import {makeGame} from './game-logic.js'

const config=JSON.parse(readFileSync(process.argv[2],'utf8').split('window.view=')[1].split(';window.packed=')[0]).game
const game=makeGame(config)
for(let i=0;i<1200&&!game.won;i++){
 const s=game.controlsView()
 game.input(0,player(s));game.input(1,agent(s));game.tick(1/120)
}
const s=game.observe()
console.log(s.events,s.actors)
assert(s.won)
for(const key of ['drive','swing','jump','release','finish','complete'])assert(s.events.some(e=>e.type===key))
assert.equal(s.events.filter(e=>e.type==='pickup').length,5)
game.reset()
assert(!game.won&&game.stars.every(e=>!e.done))

// Run straight into the first block. Neither blocked feet nor hands should cycle.
game.buddy('off')
game.input(0,{forward:true})
for(let i=0;i<240;i++)game.tick(1/120)
const walker=game.actors[0],step=walker.step
assert(step>0 && step<10)
assert.equal(walker.gait,0)
for(let i=0;i<60;i++)game.tick(1/120)
assert.equal(walker.step,step)

const ladder=game.entities.find(e=>e.role==='ladder')
game.reset()
Object.assign(game.actors[0],{x:ladder.x,z:ladder.z+.5})
assert.match(game.observe().actors[0].action,/use to climb/)
game.input(0,{use:true,forward:true})
game.tick(1/120)
assert.equal(game.observe().actors[0].mode,'ladder')
