import {runRules} from './run.js'
import assert from 'node:assert/strict'
import test from 'node:test'
import {create} from './tactics.js'

function start(target) {
  let seed = 29
  return create({target, random: () => (seed = seed * 16807 % 2147483647) / 2147483647, cue() {}})
}

test('only orthogonal claims spend a turn and the bot owns its response', () => {
  const game = start()
  const initial = game.view()
  assert.deepEqual(initial.legal, [1, 5])
  for (const index of [0, 6, 24, -1, 'use', 1.5]) assert.equal(game.act(index), false)
  assert.deepEqual(game.view(), initial)
  assert.ok(game.act(5))
  assert.equal(game.act(6), false)
  game.tick(0.2)
  assert.equal(game.view().turn, 1)
  game.tick(1)
  assert.deepEqual(game.view().legal, [1, 6, 10])
  assert.equal(game.view().scores[0], +initial.cells[5].text)
  assert.equal(game.view().scores[1], Math.max(+initial.cells[19].text, +initial.cells[23].text))
})

test('race and full board terminate, passing trapped players', () => {
  for (const target of [1, 15, 50]) {
    const game = start(target)
    for (let n = 0; n < 25 && game.view().turn !== null; n++) {
      const {legal, cells, turn} = game.view()
      if (!turn) assert.ok(game.act(legal.reduce((a,b) => cells[a].text > cells[b].text ? a : b)))
      game.tick(0.5)
    }
    const {won, failed, scores} = game.view()
    assert.notEqual(won, failed)
    assert.equal(won, scores[0] > scores[1])
    if (target === 50) assert.equal(scores[0] + scores[1], 43)
    assert.equal(game.act(1), false)
  }
})

test('tactics example replays after reset and a target change', () => {
  for (const [Target, actions] of [[15, [5,6,11,1,12,17,18,22]], [10, [5,6,11,12,17]]]) {
    const game = runRules({Seed: 29, Target}, create, () => {})
    const start = game.observe()
    for (const [time, action] of actions.entries()) assert.ok(game.act(action, time))
    assert.ok(game.observe().won)
    game.reset()
    assert.deepEqual(game.observe(), start)
  }
})
