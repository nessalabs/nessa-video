import test from 'node:test'
import assert from 'node:assert/strict'
import {worldRules} from './world.js'

const coins = {type:'counter', name:'coins'}
const room = {type:'board', name:'room', kind:'grid', map:'PCG/...', cost:'coins:1'}
const pulse = {type:'timer', name:'pulse', every:'1', add:'coins:1'}

test('world events and board events share inventory, even across same-step transitions', () => {
  assert.equal(worldRules({}), null)
  assert.equal(worldRules({Parts:[]}), null)
  const g = worldRules({Hint:'Earn a coin', Parts:[
    coins, room,
    {type:'when', name:'world.pickup', add:'coins:1'},
    {type:'when', name:'world.pickup', open:'room'},
    {type:'when', name:'world.complete', add:'coins:1'},
    {type:'when', name:'room.pickup', add:'coins:1', open:'world'},
    {type:'action', name:'buy', spend:'coins:2', win:'true'}
  ]})
  const initial = g.view()
  assert.equal(initial.hint, 'Earn a coin')
  assert.deepEqual(initial.boards.map(b => b.name), ['world','room'])
  for (const command of ['right', 1]) {
    assert(!g.paused)
    for (const bad of ['open:room','do:buy','use',1,{}]) assert(!g.act(bad))
    g.tick(30)
    assert(!g.view().started)
    g.emit('pickup')
    g.emit('complete')
    assert(g.paused)
    assert.equal(g.view().active, 'room')
    assert.equal(g.view().counters.coins, 1)
    assert(!g.act(6))
    assert(g.act(command))
    assert(!g.paused)
    assert.deepEqual(g.view().events, ['world.pickup','world.complete','room.pickup','room.move'])
    assert(g.act('open:room'))
    assert.equal(g.view().player, 1)
    assert(g.act('open:world'))
    assert(g.act('do:buy'))
    assert(g.paused && g.view().won)
    g.reset()
    assert.deepEqual(g.view(), initial)
  }
})

test('deadline starts on movement, events or accepted commands and freezes once on a board', () => {
  const cues = []
  const g = worldRules({Deadline:2, Parts:[coins,pulse,{...room,cost:''}]}, c => cues.push(c))
  for (const start of [g.start, () => g.emit('jump'), () => g.act('open:room')]) {
    g.tick(100)
    assert.equal(g.view().remaining, 2)
    start()
    g.tick(1)
    if (!g.paused) assert(g.act('open:room'))
    assert.equal(g.view().remaining, 1)
    g.tick(2)
    const final = g.view()
    assert(final.failed && g.paused)
    assert.equal(final.counters.coins, 2)
    assert(!g.act('open:world'))
    g.emit('jump')
    g.tick(10)
    assert.deepEqual(g.view(), final)
    assert.deepEqual(cues.splice(0), ['fail'])
    g.reset()
  }
})

test('a background win at the deadline takes priority, and traversal can own its clock', () => {
  for (const ownClock of [true,false]) {
    const cues = []
    const g = worldRules({Deadline:ownClock ? 1 : .5, Parts:[
      {type:'board', name:'market', kind:'shop', target:'1'},
      {type:'when', name:'market.win', win:'true'}
    ]}, cue => cues.push(cue), undefined, ownClock)
    assert(g.act('open:market'))
    assert(g.act(0))
    assert(g.act('open:world'))
    g.tick(1)
    assert(g.view().won && g.paused)
    assert.deepEqual(cues, ownClock ? ['pickup','chime','finish'] : ['pickup','chime'])
  }
})

test('reset restores the seeded preset and observations are isolated', () => {
  const g = worldRules({Seed:29, Parts:[{type:'board',name:'match',kind:'match'}]})
  assert(g.act('open:match'))
  const before = g.view()
  g.view().cells[0].text = 'changed'
  assert.deepEqual(g.view(), before)
  assert(g.act(0))
  g.reset()
  assert(g.act('open:match'))
  assert.deepEqual(g.view(), before)
})

test('fixed steps reach the deadline without an extra frame', () => {
  const g = worldRules({Deadline:1, Parts:[coins]})
  g.start()
  for (let i = 0; i < 10; i++) g.tick(.1)
  assert(g.view().failed)
  assert.equal(g.view().elapsed, 1)
})

test('a guard checks current counters before one-shot world interactions and resets',()=>{
 const g=worldRules({Parts:[coins,{type:'guard',name:'world.delivered',need:'coins:1'},
  {type:'when',name:'world.jump',add:'coins:1'}]})
 assert.equal(g.allows('delivered'),false)
 assert.equal(g.allows('pickup'),true)
 g.emit('jump')
 assert.equal(g.allows('delivered'),true)
 g.reset()
 assert.equal(g.allows('delivered'),false)
})
