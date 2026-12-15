import test from 'node:test'
import assert from 'node:assert/strict'
import { create } from './delivery.js'

test('all addresses reachable, one parcel per trip, final drop ends play', () => {
  const game = create({target:8, random:()=>0, cue:()=>{}})
  const routes = [[16,15,14,7,0], [10,3], [18,19,20,13,6], [18,19,20],
    [18,19,20,27,34], [24,31], [16,15,14,21,28], [16,15,14]]
  for (const route of routes) {
    assert.equal(game.view().destination, route.at(-1))
    assert.equal(game.view().carrying, true)
    for (const cell of route) assert.ok(game.act(cell))
    assert.equal(game.view().carrying, false)
    if (!game.view().won) {
      assert.equal(game.view().destination, 17)
      for (const cell of [17,...route.slice(0,-1)].reverse()) assert.ok(game.act(cell))
    }
  }
  assert.ok(game.view().won)
  assert.equal(game.act('right'), false)
})

test('trees, distant clicks and wrapped steps are blocked', () => {
  const game = create({random:()=>0, cue:()=>{}})
  assert.equal(game.act(0), false)
  assert.ok(game.act('left'))
  assert.equal(game.act('up'), false)
  assert.ok(game.act('left'))
  assert.ok(game.act('left'))
  assert.equal(game.act('left'), false)
  assert.equal(game.view().progress, '0 / 4')
})
