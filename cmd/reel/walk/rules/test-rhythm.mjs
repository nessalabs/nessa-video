import test from 'node:test'
import assert from 'node:assert/strict'
import {create} from './rhythm.js'

function game(target = 0) {
  const clicks = [], cues = []
  let seed = 29
  return {clicks, cues, ...create({
    target, random: () => (seed = seed * 16807 % 2147483647) / 2147483647,
    cue: name => cues.push(name), beat: (delay, accent) => clicks.push({delay, accent}),
  })}
}

test('wait for a gesture, then schedule one click per beat with bar accents', () => {
  const g = game()
  g.tick(10)
  assert.equal(g.view().next, null)
  assert.equal(g.act(23), false)
  assert.equal(g.clicks.length, 0)
  assert.ok(g.act('use'))
  assert.equal(g.act('use'), false)
  for (let i = 0; i < 50; i++) g.tick(.05)
  assert.deepEqual(g.clicks.map(c => c.accent), [true, false, false, false, true])
  assert.ok(g.clicks.every(c => c.delay >= 0 && c.delay <= .121))
  assert.ok(g.view().next.open)
})

test('accept the full window and provide graded feedback', () => {
  for (const [ms, label] of [[-151,'Too soon'], [-150,'Early hit'], [-60,'Perfect!'],
    [0,'Perfect!'], [60,'Perfect!'], [150,'Late hit'], [151,'Miss']]) {
    const g = game()
    g.act('left')
    g.tick(2.5 + ms / 1000)
    const {next, cells} = g.view()
    assert.equal(next.open, Math.abs(ms) <= 150)
    assert.equal(cells.some(c => c.selected), next.open)
    if (ms <= 150) g.act(next.direction)
    assert.ok(g.view().status.startsWith(label))
    assert.equal(g.view().combo, Number(next.open))
  }
})

test('wrong input consumes one note, stalls skip expired beats without replaying clicks', () => {
  const g = game()
  g.act(24)
  g.tick(2.5)
  const {direction} = g.view().next
  g.act(direction === 'up' ? 'down' : 'up')
  assert.equal(g.cues.at(-1), 'error')
  g.act(direction)
  assert.equal(g.view().misses, 1)
  assert.equal(g.view().combo, 0)
  g.tick(3.55)
  assert.equal(g.view().misses, 6)
  assert.equal(g.clicks.length, 3)
  assert.ok(g.view().next.open)
})

test('play from observations with both controls, reset and replay with a shorter target', () => {
  for (const goal of [12, 3]) {
    const g = game(goal === 12 ? 0 : goal)
    assert.deepEqual(g.view(), game(goal === 12 ? 0 : goal).view())
    g.act('use')
    for (let i = 0; i < goal; i++) {
      g.tick(g.view().next.seconds)
      const {cells, next} = g.view()
      const pad = cells.findIndex(c => c.selected)
      assert.ok(pad >= 24)
      assert.ok(g.act(i % 2 ? pad : next.direction))
    }
    const final = g.view()
    assert.ok(final.won)
    assert.equal(final.combo, goal)
    assert.equal(g.act('up'), false)
    g.tick(5)
    assert.deepEqual(g.view(), final)
  }
})
