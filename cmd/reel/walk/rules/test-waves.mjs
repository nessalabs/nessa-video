import {test} from 'node:test'
import assert from 'node:assert/strict'
import {create} from './waves.js'
import {schedule} from './schedule.js'
import {grid, directions} from './grid.js'

function game(target, seed = 29) {
  return create({target, random: () => ((seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0) / 2 ** 32), cue() {}})
}

test('schedule skips missed slots, caps creation and stops', () => {
  let created = 0
  const s = schedule({rounds: 2, beats: 2, cap: 2, count: () => 4, spawn() { created++; return true }})
  for (const live of [2, 1, 0, 2, 0]) s.advance(live)
  assert.equal(created, 3)
  assert.ok(s.state().done)
})

test('pulse clears incoming lanes and recharges after five beats', () => {
  const g = game(1)
  g.tick(0.9)
  assert.ok(g.view().sparks.length)
  assert.ok(g.act('use'))
  assert.ok(g.view().sparks.every(s => s.pos % 7 !== 3 && Math.floor(s.pos / 7) !== 3))
  assert.equal(g.act('use'), false)
  g.tick(4.5)
  assert.ok(g.act('use'))
})

test('same seed and elapsed time reproduce hazards, idle loss freezes play', () => {
  const g = game(3), h = game(3)
  g.tick(2.7)
  for (let i = 0; i < 81; i++) h.tick(1 / 30)
  assert.deepEqual(g.view(), h.view())
  g.tick(100)
  const lost = g.view()
  assert.ok(lost.failed)
  assert.equal(g.act('up'), false)
  g.tick(100)
  assert.deepEqual(g.view(), lost)
})

test('dodge from observed positions through short, default and longer games', () => {
  const board = grid(7, 7)
  for (const target of [1, 0, 6]) {
    const g = game(target)
    let peak = 0
    for (let n = 0; n < (target || 3) * 12; n++) {
      const {sparks, player, cells, cap} = g.view()
      peak = Math.max(peak, sparks.length)
      assert.ok(sparks.length <= cap)
      const incoming = sparks.map(s => board.step(s.pos, s.direction))
      if (incoming.includes(player)) {
        const safe = directions.map(d => board.step(player, d))
          .find(i => cells[i]?.text === '' && !incoming.includes(i))
        assert.ok(g.act(safe ?? 'use'))
      }
      g.tick(0.9)
    }
    assert.equal(peak, target === 1 ? 5 : 6)
    const end = g.view()
    assert.ok(end.won)
    assert.equal(end.sparks.length, 0)
    g.tick(10)
    assert.deepEqual(g.view(), end)
  }
})
