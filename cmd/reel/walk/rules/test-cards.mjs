import {runRules} from './run.js'
import assert from 'node:assert/strict'
import test from 'node:test'
import {create} from './cards.js'

function start(target, random = () => 0) {
  return create({target, random, cue() {}})
}

test('a private hand validates costs, pays and draws once per play', () => {
  const game = start(18, () => 0.4)
  const initial = game.view()
  const costly = initial.cells.findIndex(cell => cell.disabled)
  assert.ok(costly >= 0)
  assert.equal(game.act(costly), false)
  assert.deepEqual(game.view(), initial)
  const i = initial.legal[0]
  assert.ok(game.act(i))
  assert.equal(game.act('use'), false)
  game.tick(0.5)
  const next = game.view()
  assert.equal(next.energy, 3 - parseInt(initial.cells[i].sub))
  assert.equal(next.scores[0], Number(initial.cells[i].text))
  assert.deepEqual([next.cells.length, next.deckSize, next.discardSize], [4,5,1])
})

test('changing only the rival deal preserves the public observation', () => {
  let n = 0
  assert.deepEqual(start().view(), start(0, () => ++n <= 9 ? 0 : 0.99).view())
})

test('discard redraws and recycles the deck while a rival can win', () => {
  const game = start(18)
  for (let i = 0; i < 20 && !game.view().failed; i++) {
    assert.ok(game.act('use'))
    const {energy, deckSize, discardSize, cells} = game.view()
    assert.equal(energy, 4 + i * 2)
    assert.equal(deckSize + discardSize + cells.length, 10)
    game.tick(0.5)
  }
  assert.ok(game.view().failed)
  assert.equal(game.act('use'), false)
})

test('hitting the target ends play before the rival can respond', () => {
  const game = start(1)
  assert.ok(game.act(0))
  game.tick(1)
  assert.ok(game.view().won)
  assert.equal(game.view().scores[1], 0)
})

test('cards example replays after reset and a target change', () => {
  for (const [Target, actions] of [[18, [3,3,2,3,'use',0,1]], [10, [3,3,2,3]]]) {
    const game = runRules({Seed: 29, Target}, create, () => {})
    const start = game.observe()
    for (const [time, action] of actions.entries()) assert.ok(game.act(action, time))
    assert.ok(game.observe().won)
    game.reset()
    assert.deepEqual(game.observe(), start)
  }
})
