import assert from 'node:assert/strict'
import test from 'node:test'
import {makeGame} from './game-logic.js'

const entity=(Role,ID,z=0)=>({Role,ID,Low:{X:-1,Y:0,Z:z-.1},High:{X:1,Y:2,Z:z+.1}})
const counter={type:'counter',name:'coins'}
const when=(name,effect)=>({type:'when',name:'world.'+name,...effect})
function world(Parts,options={},...items){
 const game=makeGame({Speed:6,Jump:1.8,Gravity:16,Entities:[entity('player','me'),...items],Parts,...options})
 game.buddy('off')
 return game
}
function frozen(game){
 const before=game.observe()
 game.tick(2)
 game.input(1,{jump:true})
 assert.equal(game.action('buy'),false)
 assert.deepEqual(game.observe(),before)
}

test('route completion grants a one-time reward, leaving actions available',()=>{
 const game=world([counter,when('pickup',{add:'coins:1'}),when('complete',{add:'coins:1',cue:'chime'}),
  {type:'action',name:'buy',spend:'coins:2',win:'true'}],{Route:['coin']},entity('pickup','coin'))
 const initial=game.observe().rules
 assert.equal(initial.active,'world')
 assert.equal(initial.won,false)
 assert.equal(initial.failed,false)
 const cues=[]
 game.onCue=(name,id)=>cues.push([name,id])
 assert.equal(game.action('buy'),false)
 assert.match(game.rules.reason,/coins:2/)
 game.input(0,{forward:true})
 for(let i=0;i<10;i++)game.tick(.01)
 assert.equal(game.won,false)
 assert.deepEqual(game.rules.events,['world.pickup','world.complete'])
 assert.deepEqual(game.rules.counters,{coins:2})
 assert.deepEqual(game.rules,game.observe().rules)
 assert(cues.some(([name,id])=>name==='chime'&&id===0))
 assert(game.action('buy'))
 assert.equal(game.rules.counters.coins,0)
 assert(game.won)
 assert.equal(game.observe().events.filter(e=>e.type==='complete').length,1)
 frozen(game)
 game.reset()
 assert.deepEqual(game.rules,initial)
 assert(!game.won)
})

test('a gate and normal completion are separate events, with no recursive win',()=>{
 const game=world([when('complete',{win:'true'})],{},entity('finish','gate'))
 game.tick(.01)
 assert(game.won)
 assert.deepEqual(game.rules.events,['world.finish','world.complete'])
 frozen(game)
})

test('timers start on movement or an accepted action and stop at failure',()=>{
 const game=world([counter,{type:'timer',name:'pulse',every:'1',add:'coins:1'},
  {type:'action',name:'buy',spend:'coins:1',win:'true'},
  {type:'action',name:'start',add:'coins:1'},when('jump',{fail:'true'})])
 assert(!game.action('buy'))
 game.tick(2)
 assert.equal(game.rules.counters.coins,0)
 game.input(0,{forward:true})
 game.tick(.5)
 game.input(0,{})
 game.tick(.5)
 assert.equal(game.rules.counters.coins,1)
 game.input(0,{jump:true})
 game.tick(.01)
 assert(game.failed&&!game.won)
 frozen(game)
 game.reset()
 assert(game.action('start'))
 game.tick(1)
 assert.equal(game.rules.counters.coins,2)
})

test('lives and deadline still end a composed run',()=>{
 const game=world([{type:'action',name:'buy',win:'true'}],{Lives:1,Deadline:1})
 game.input(0,{forward:true})
 for(let i=0;i<120;i++)game.tick(1/120)
 assert(game.failed)
 const {active,won,failed,remaining}=game.observe().rules
 assert.deepEqual({active,won,failed,remaining},{active:'world',won:false,failed:true,remaining:0})
 frozen(game)
 game.reset()
 game.actors[0].y=-6
 game.tick(.01)
 assert(game.failed)
 frozen(game)
})

test('plain worlds retain automatic victory and their observation shape',()=>{
 const game=world(undefined,{},entity('pickup','coin'))
 game.tick(.01)
 assert(game.won)
 assert(!('rules' in game.observe()))
 assert.equal(game.progress,null)
})

test('an early visit does not consume a guarded pickup',()=>{
 const g=world([counter,{type:'guard',name:'world.pickup',need:'coins:1'},
  {type:'action',name:'unlock',add:'coins:1'},when('pickup',{win:'true'})],{},entity('pickup','star'))
 g.tick(.1)
 assert(!g.won&&!g.stars[0].done)
 assert(g.action('unlock'))
 g.tick(.1)
 assert(g.won&&g.stars[0].done)
})
