import test from 'node:test'
import assert from 'node:assert/strict'
import {compose} from './composite.js'
import {runRules} from './run.js'
import {create as shop} from './shop.js'
import {create as match} from './match.js'

const coins = {type:'counter', name:'coins'}
const grove = {type:'board', name:'grove', kind:'grid', map:'PCC/...', hint:'Find the coins'}
const market = {type:'board', name:'market', kind:'shop', cost:'coins:2', target:'3'}
function play(parts, cue = () => {}) {
  return runRules({Rules:'compose', Seed:29, Deadline:30}, compose(parts, {shop, match}), cue)
}

test('paid boards preserve state and earn points in the background, then reset', () => {
  const g = play([coins, grove, market,
    {type:'when', name:'grove.pickup', add:'coins:1'},
    {type:'when', name:'market.point', add:'coins:1'},
    {type:'when', name:'market.win', need:'coins:3', win:'true'}])
  const initial = g.observe()
  assert.equal(initial.hint, grove.hint)
  assert(initial.directions && initial.boards[1].locked)
  assert(!g.act('open:market', 0))
  assert.match(g.observe().reason, /coins:2/)
  assert(!g.act('undo', 0))
  assert(!g.observe().started)
  for (let i = 0; i < 2; i++) {
    assert(g.act('right', 1))
    assert(g.act('right', 1))
    assert(!g.observe().boards[1].locked)
    assert(g.act('open:market', 1))
    assert.equal(g.observe().counters.coins, 0)
    assert.equal(g.observe().boards[1].cost, '')
    assert(g.act(1, 1))
    assert(g.act('open:grove', 1))
    assert(g.act('open:market', 1))
    assert(g.act('open:grove', 1))
    assert.equal(g.observe().player, 2)
    const end = g.update(3)
    assert(end.won)
    assert.equal(end.counters.coins, 3)
    assert.deepEqual(end.events.slice(-4), ['market.point','market.point','market.point','market.win'])
    g.reset()
    assert.deepEqual(g.observe(), initial)
  }
})

test('effects are atomic and changing boards preserves the source of move events', () => {
  const cues = []
  const g = play([coins, grove, market,
    {type:'when', name:'grove.pickup', add:'coins:1'},
    {type:'when', name:'grove.pickup', open:'market'},
    {type:'action', name:'trade', spend:'coins:1', add:'coins:1', open:'market', cue:'finish', win:'true'}
  ], key => cues.push(key))
  assert(g.act('right', 0))
  assert(!g.act('do:trade', 0))
  assert(!cues.includes('finish'))
  assert.equal(g.observe().counters.coins, 1)
  assert(g.act('right', 1))
  assert.equal(g.observe().active, 'market')
  assert.equal(g.observe().events.at(-1), 'grove.move')
})

test('timer ordering and action eligibility survive frame subdivision and reset', () => {
  const g = play([coins, {...grove, kind:'match'},
    {type:'timer', name:'pay', every:'0.1', add:'coins:1'},
    {type:'timer', name:'tax', every:'0.3', need:'coins:3', spend:'coins:2'},
    {type:'action', name:'claim', spend:'coins:2', win:'true'}])
  const initial = g.observe()
  assert.deepEqual(initial.actions, ['claim'])
  for (const frames of [1, 60]) {
    assert(!g.act('do:claim', 0))
    assert(!g.update(5).started)
    assert(g.act(0, 5))
    for (let i = 1; i <= frames; i++) g.update(5 + .6 * i / frames)
    assert.equal(g.observe().counters.coins, 2)
    assert(g.act('do:claim', 5.6))
    assert(g.observe().won)
    g.reset()
    assert.deepEqual(g.observe(), initial)
  }
})

test('a failed grid freezes without ending the game unless explicitly requested', () => {
  for (const fail of [false, true]) {
    const g = play([{...grove, map:'PH/..'}, {...market, cost:''},
      {type:'when', name:'market.win', win:'true'},
      ...(fail ? [{type:'when', name:'grove.fail', fail:'true'}] : [])])
    assert(g.act('right', 1))
    assert.equal(g.observe().failed, fail)
    assert(g.observe().boards[0].failed)
    assert(!g.act('left', 1))
    assert.equal(g.act('open:market', 1), !fail)
  }
})

test('external events share the rule engine and history stays bounded', () => {
  const g = compose([coins, {type:'board', name:'world', kind:'world'},
    {type:'when', name:'world.jump', add:'coins:1'},
    {type:'when', name:'world.finish', need:'coins:15', win:'true'}
  ], {world:() => ({view:() => ({})})})({})
  for (let i = 0; i < 15; i++) g.emit('world.jump')
  g.emit('world.finish')
  g.emit('world.jump')
  assert(g.view().won)
  assert.equal(g.view().counters.coins, 15)
  assert.equal(g.view().events.length, 12)
  assert.equal(g.view().events.at(-1), 'world.finish')
})

test('recovering a lost point gives no extra reward and terminal boards pay only once', () => {
  function create() {
    let points = 0
    return {
      act(value) { points = value },
      view() { return {points, won:points >= 2} }
    }
  }
  const g = compose([coins, {type:'board', name:'game', kind:'score'}, grove,
    {type:'when', name:'game.point', add:'coins:1'},
    {type:'when', name:'game.win', add:'coins:5'},
    {type:'when', name:'grove.pickup', win:'true'}
  ], {score:create})({})
  for (const points of [1, 0, 1, 2]) assert(g.act(points))
  assert(!g.view().won)
  assert(g.act('open:grove'))
  assert(g.act('open:game'))
  assert(!g.act(3))
  assert.equal(g.view().counters.coins, 7)
})

test('every prerequisite must hold, and a refusal never spends inventory',()=>{
 const g=play([coins,grove,{type:'counter',name:'passes',start:'1'},
  {type:'when',name:'grove.pickup',add:'coins:1'},
  {type:'action',name:'board',need:'passes:1,coins:2',spend:'passes:1',win:'true'}])
 g.act('right',0)
 assert(!g.act('do:board',0))
 assert.equal(g.observe().counters.passes,1)
 g.act('right',0)
 assert(g.act('do:board',0))
 assert(g.observe().won)
})
