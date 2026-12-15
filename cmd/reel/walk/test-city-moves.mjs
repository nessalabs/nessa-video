import test from 'node:test'
import assert from 'node:assert/strict'
import {cityWorld} from './city-logic.js'

const actor=(Role,x=0)=>({Role,ID:Role,Name:Role,
 Low:{X:x-.5,Y:0,Z:-.5},High:{X:x+.5,Y:1,Z:.5}})
const city=(Moves,entities=[],Parts=[])=>cityWorld({
 Speed:6,Gravity:16,Jump:1,Glide:2.4,Drive:24,Moves,Parts,
 Abilities:{flight:{speed:[11],climb:[6],ceiling:[9],bank:[.4]}},
 Entities:[actor('player'),...entities]
})
function step(game,input={},count=1){
 for(let i=0;i<count;i++)game.tick(1/120,input)
}
const events=g=>g.observe().events.map(e=>e.type)

test('city jump remains immediate by default and obeys an explicit move list',()=>{
 const legacy=city()
 legacy.action('jump')
 assert(legacy.player.vy>0)
 const game=city(['dash'],[actor('solid',2)])
 game.action('jump')
 step(game,{jump:true,dash:true,x:1},120)
 assert.equal(game.player.y,0)
 assert(game.player.x>1&&game.player.x<=1.22)
 assert.equal(events(game).filter(t=>t==='dash').length,1)
 assert(!events(game).includes('jump'))
})

test('a short jump tap glides, lands and can be repeated after reset',()=>{
 const game=city(['jump','glide'])
 for(let run=0;run<2;run++){
  game.action('jump')
  step(game,{glide:true},180)
  assert.deepEqual(events(game).filter(t=>t!=='move'),['jump','glide','land'])
  assert.equal(game.player.y,0)
  game.reset()
  assert.deepEqual(events(game),[])
 }
})

test('flight follows agent controls, resets held inputs, and never runs in cars',()=>{
 const game=city(['flight','dash','jump'],[actor('car',2)])
 const climb={toggle:true,rise:1}
 const start=game.observe().player
 step(game,climb,40)
 assert(game.player.flying&&game.player.y>0)
 assert.equal(events(game).filter(t=>t==='takeoff').length,1)
 game.reset()
 assert.deepEqual(game.observe().player,start)
 step(game,climb,40)
 assert(game.player.flying)
 game.action('use')
 assert(game.car)
 assert.equal(game.player.y,0)
 assert(!game.player.flying)
 const before=events(game)
 step(game,{...climb,jump:true,dash:true},60)
 assert.deepEqual(events(game),before)
 game.action('use')
 step(game)
 assert(!game.car&&!game.player.flying&&!game.player.y)
})

test('flight can open a board and pause movement until reset',()=>{
 const game=city(['flight'],[],[
  {type:'board',name:'lock',kind:'grid',map:'PG/..'},
  {type:'when',name:'world.takeoff',open:'lock'}
 ])
 step(game,{toggle:true})
 assert(game.rules.paused)
 const before=game.observe().player
 step(game,{x:1,rise:1},100)
 assert.deepEqual(game.observe().player,before)
 game.reset()
 assert(!game.rules.paused&&!game.player.flying)
})
