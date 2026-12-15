import {test} from 'node:test'
import assert from 'node:assert/strict'
import {create} from './pieces.js'

function play(map, options) {
  const events = []
  const game = create({map, ...options, emit: e => events.push(e), cue() {}})
  return {...game, events}
}

test('single rows and columns preserve layout and only allow movement along the lane', () => {
  for (const [map, cols, forward, blocked] of [['PCG', 3, 'right', 'down'], ['P/C/G', 1, 'down', 'right']]) {
    const g = play(map)
    assert.equal(g.view().cols, cols)
    assert.equal(g.view().cells.length, 3)
    assert.equal(g.act(blocked), false)
    assert.equal(g.act(2), false)
    assert.ok(g.act(1))
    assert.ok(g.act(forward))
    assert.equal(g.act(forward), false)
    assert.deepEqual(g.events, ['pickup', 'goal'])
  }
})

test('adjacent taps and arrows spend keys once, coins stay collected', () => {
  const g = play('PDCD/KXXX')
  for (const action of ['left', 'undo', 'use', 2, 1, 5]) assert.equal(g.act(action), false)
  assert.equal(g.view().turn, 0)
  assert.ok(g.act(4))
  assert.equal(g.view().keys, 1)
  for (const action of ['up', 1, 'right', 1, 0, 1, 2]) assert.ok(g.act(action))
  assert.equal(g.view().keys, 0)
  assert.equal(g.act(3), false)
  assert.deepEqual(g.events, ['key', 'unlock', 'pickup'])
})

test('pushes respect edges, walls, crates and objects, leaving pads intact', () => {
  for (const map of ['PB/..', 'PBB/...', 'PBX/...', 'PBC/...']) {
    const g = play(map)
    assert.equal(g.act('right'), false)
    assert.equal(g.view().turn, 0)
    assert.deepEqual(g.events, [])
  }
  const g = play('PBO./....')
  assert.ok(g.act(1))
  assert.equal(g.view().cells[2].sub, '✓')
  assert.ok(g.act('right'))
  assert.ok(g.act('down'))
  assert.equal(g.view().cells[2].text, '◎')
  assert.deepEqual(g.events, ['push', 'pad', 'push'])
})

test('checkpoint survives hits, and each letter delivers once', () => {
  const g = play('PFFSTH/......', {lives: '2'})
  for (const i of [1, 2, 3, 4, 5]) assert.ok(g.act(i))
  assert.equal(g.view().player, 3)
  assert.equal(g.view().lives, 1)
  assert.equal(g.view().parcels, 1)
  for (const i of [4, 10, 4, 5]) assert.ok(g.act(i))
  assert.deepEqual(g.events, ['take', 'take', 'checkpoint', 'deliver', 'hurt', 'deliver', 'hurt'])
  assert.equal(g.view().failed, true)
  assert.equal(g.act(4), false)
})

test('towers rotate only on accepted turns, waiting never repeats a tile event', () => {
  const g = play('PGB./.>..')
  assert.ok(g.act(1))
  assert.equal(g.view().cells[5].text, '↓')
  assert.equal(g.act(5), false)
  assert.equal(g.view().cells[5].text, '↓')
  for (let i = 0; i < 2; i++) assert.ok(g.act('use'))
  assert.equal(g.view().failed, false)
  assert.ok(g.act('use'))
  assert.equal(g.view().failed, true)
  assert.deepEqual(g.events, ['goal', 'hurt'])
  for (const cover of ['X','D','B']) {
    const guarded = play('>'+cover+'P/...')
    assert.ok(guarded.act('use'))
    assert.equal(guarded.view().failed, false)
  }
})

test('goal is an event even on the final move, with no implicit victory', () => {
  for (const moves of [undefined, '1']) {
    const g = play('PG/..', {moves})
    assert.ok(g.act('right'))
    assert.deepEqual(g.events, ['goal'])
    assert.equal(g.view().won, false)
    assert.equal(g.view().failed, !!moves)
    assert.equal(g.act('left'), !moves)
  }
})
