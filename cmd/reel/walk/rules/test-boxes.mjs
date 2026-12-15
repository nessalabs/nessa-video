import test from 'node:test'
import assert from 'node:assert/strict'
import {create} from './boxes.js'
import {grid} from './grid.js'

const make = (seed = 29, target = 0) => create({seed, target, cue() {}})

test('row boundaries and invalid indices never create neighbors', () => {
  const g = grid(5, 3)
  assert.equal(g.step(4, 'right'), -1)
  assert.equal(g.step(5, 'left'), -1)
  assert.equal(g.step(10, 'down'), -1)
  assert.equal(g.directionTo(4, 5), undefined)
  assert.equal(g.directionTo(4, -1), undefined)
})

test('blocked pushes are atomic and undo restores crates and player', () => {
  const game = make(), start = game.view()
  for (const a of ['undo', 'right', 18, -1]) assert.equal(game.act(a), false)
  assert.deepEqual(game.view(), start)
  assert.ok(game.act(28))
  const pushed = game.view()
  assert.ok(game.act('left'))
  const blocked = game.view()
  assert.equal(game.act('up'), false)
  assert.deepEqual(game.view(), blocked)
  assert.ok(game.act('undo'))
  assert.deepEqual(game.view(), pushed)
  assert.ok(game.act('undo'))
  assert.deepEqual(game.view(), start)
})

test('complete default and mirrored layouts, or stop after one delivery', () => {
  for (const seed of [29, 30]) {
    const game = make(seed)
    const left = seed % 2 ? 'left' : 'right', right = seed % 2 ? 'right' : 'left'
    for (const a of ['up','up',left,left,right,right,'down','down',left,'down',right,right])
      assert.ok(game.act(a), a)
    assert.ok(game.view().won)
    assert.equal(game.view().progress, '3 / 3')
    assert.equal(game.act('left'), false)
    const short = make(seed, 1)
    assert.ok(short.act('up') && short.act('up') && short.view().won)
  }
})

test('two touching crates cannot be pushed as a train', () => {
  const game = make()
  for (const a of ['up','down','left','left','left','up','up','right']) assert.ok(game.act(a))
  const before = game.view()
  assert.equal(game.act('right'), false)
  assert.deepEqual(game.view(), before)
})
