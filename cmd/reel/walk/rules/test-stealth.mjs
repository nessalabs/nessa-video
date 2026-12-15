import {test} from 'node:test'
import assert from 'node:assert/strict'
import {create} from './stealth.js'
import {grid, directions} from './grid.js'
import {ray} from './sight.js'

const board = grid(7, 7)
function game(code, target) {
  return create({target, random() {
    const digit = code % 4
    code >>= 2
    return digit / 4
  }, cue() {}})
}

test('sight stops at cover and board edges', () => {
  assert.deepEqual(ray(board, 21, 'right', new Set([24])), [22, 23])
  assert.deepEqual(ray(board, 27, 'right', new Set()), [])
})

test('exposure gives a turn to escape, waiting in the beam causes capture', () => {
  const g = game(0, 0)
  assert.equal(g.act(41), false)
  assert.equal(g.act('left'), false)
  assert.equal(g.view().turn, 0)
  assert.ok(g.act(43))
  assert.ok(g.act('use'))
  assert.equal(g.view().alert, 'clear') // wall at 36
  assert.ok(g.act(44))
  assert.ok(g.act(45))
  while (g.view().alert === 'clear' && g.view().turn < 9) g.act('use')
  assert.equal(g.view().alert, 'exposed')
  assert.ok(g.act('use'))
  assert.equal(g.view().failed, true)
  assert.equal(g.act('up'), false)
})

// Observe one full patrol, plan from tile colors, then replay actual inputs.
function solve(code, target) {
  const g = game(code, target)
  const phases = Array.from({length: 4}, () => {
    const cells = g.view().cells
    g.act('use')
    return cells
  })
  const keys = phases[0].flatMap((cell, i) => cell.text === '🔑' ? [i] : [])
  const queue = [{i: g.view().player, mask: 0, path: []}]
  const seen = new Set()
  for (const {i, mask, path} of queue) {
    if (i === 6) {
      for (const action of path) assert.ok(g.act(action))
      assert.ok(g.view().won)
      return
    }
    const phase = path.length % 4
    const state = [i, mask, phase].join()
    if (seen.has(state)) continue
    seen.add(state)
    for (const d of [...directions, 'use']) {
      const j = d === 'use' ? i : board.step(i, d)
      const cell = phases[phase][j]
      if (!cell || cell.color === '#ffbaba') continue
      if (j === 6 ? mask !== (1 << keys.length) - 1 : cell.disabled) continue
      const key = keys.indexOf(j)
      queue.push({i: j, mask: key < 0 ? mask : mask | (1 << key), path: [...path, d]})
    }
  }
  assert.fail(`No route for ${code}, ${target}`)
}

test('all tower orientations are solvable with one, two or three keys', () => {
  for (const target of [1, 2, 3]) {
    for (let code = 0; code < 256; code++) solve(code, target)
  }
})
