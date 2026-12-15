// node test-bots.mjs path/to/prism-race.html
import {readFileSync} from 'node:fs'
import assert from 'node:assert/strict'
import {makeArena} from './abilities.js'
const config=JSON.parse(readFileSync(process.argv[2],'utf8').split('window.view=')[1].split(';window.packed=')[0]).game
const game=makeArena(config),bot=game.bots[0]
assert.equal(bot.team,'enemy')
function run(g,n,action={}){
 for(let i=0;i<n;i++)g.tick(action)
 return g.observe()
}
assert.equal(run(game,500).started,false)
assert.equal(bot.step,0)
assert.throws(()=>game.tuneBot(bot.id,{Aggression:NaN}))
assert.throws(()=>game.tuneBot(bot.id,{Difficulty:'impossible'}))
assert.throws(()=>game.tuneBot('missing',{Accuracy:1}))
assert.equal(game.tuneBot(bot.tag,{Accuracy:0,Reaction:-1}).Reaction,.1)
game.tick({x:1})
assert.equal(run(game,1800).enemyScore,0)
game.tuneBot(bot.id,{Accuracy:1})
assert.equal(run(game,3000).enemyScore,game.targets.length)
function finish(Difficulty){
 game.tuneBot(bot.id,{Difficulty})
 game.reset()
 game.tick({x:1})
 const s=run(game,14400)
 assert(s.finished&&!s.won&&!s.tie)
 assert.equal(s.enemyScore,game.targets.length)
 assert.equal(run(game,1).elapsed,s.elapsed)
 return s
}
const easy=finish('easy'),normal=finish('normal'),hard=finish('hard')
assert.deepEqual(finish('normal'),normal)
assert(easy.elapsed>hard.elapsed)
const allyConfig=structuredClone(config)
allyConfig.Entities[bot.id].Role='bot'
const ally=makeArena(allyConfig)
ally.tick({x:1})
assert(run(ally,14400).won)
assert.equal(ally.observe().enemyScore,0)
// Two crystals remain in the fixture. The player takes one and the rival the other.
const pair=structuredClone(config)
pair.Entities=pair.Entities.filter(e=>e.Role!=='target'||['launch','west'].includes(e.ID))
const tie=makeArena(pair)
tie.tick({cast:true})
const state=run(tie,2400)
assert(state.finished&&state.tie&&!state.won)
assert.equal(state.score+state.enemyScore,2)
console.log('Bot tuning, seed replay, ally, tie, race end passed. Solo rival times (s)',[easy,normal,hard].map(s=>s.elapsed.toFixed(2)))
