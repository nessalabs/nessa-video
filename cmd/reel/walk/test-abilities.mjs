import {readFileSync} from 'node:fs'
import assert from 'node:assert/strict'
import {makeArena} from './abilities.js'
const config=JSON.parse(readFileSync(process.argv[2],'utf8').split('window.view=')[1].split(';window.packed=')[0]).game
const game=makeArena(config)
function advance(n,action={}){
 for(let i=0;i<n;i++)game.tick(action)
}
for(const action of ['pulse','arc','fan','star','swipe']){
 game.reset()
 game.tick({select:action,cast:true})
 assert.equal(game.action,action)
 assert.equal(game.effects.filter(e=>e.kind===action).length,action==='fan'?3:1)
 game.tick({cast:true})
 assert(game.observe().cooldown>0)
 if(action==='star'){
  advance(75)
  assert(game.effects.some(e=>e.returning))
 }
 advance(300)
 assert(game.observe().score>=1,action)
 assert.equal(game.effects.length,0,action)
}
game.reset()
assert.equal(game.tune('flight','bank',9),1)
assert.notEqual(config.Abilities.flight.bank[0],1)
assert.throws(()=>game.tune('flight','bank',NaN))
game.tick({toggle:true})
advance(240,{rise:1,x:.2})
assert.equal(game.player.y,game.settings.flight.ceiling[0])
assert(game.player.bank<0)
game.tick({toggle:true})
advance(600)
assert.equal(game.player.y,0)
game.reset()
advance(450,{cast:true,select:'pulse'})
assert.equal(game.observe().score,3)
advance(120,{z:-1})
advance(450,{cast:true})
assert.equal(game.observe().score,4)
advance(155,{z:-1})
advance(450,{cast:true})
assert.equal(game.observe().score,6)
game.tick({toggle:true})
advance(100,{rise:1})
advance(450,{cast:true})
assert(game.observe().won)
console.log('Five spells, cooldown, return, tuning, flight, landing, full crystal challenge passed')
