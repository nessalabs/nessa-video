import {test} from 'node:test'
import assert from 'node:assert/strict'
import {solve} from './solve.mjs'

import {create} from '../cmd/reel/walk/rules/pieces.js'

for (const [map, goal, expected] of [
  ['P..G', 'goal', 'right right right'],
  ['P/./G', 'goal', 'down down'],
  ['PGCKD', 'goal', 'right right right right left left left'],
  ['P.HG/....', 'goal', 'right down right right up'],
  ['PB.O', 'pad', 'right right'],
  ['P.TF', 'deliver', 'right right right left'],
  ['P.G/X^X', 'goal', 'use right right'],
  ['PKDG/X.^^', 'goal', 'right right right'],
]) {
  test(map + ' reaches ' + goal, () => {
    const events = []
    const board = create({map, cue() {}, emit: event => events.push(event)})
    const path = solve(map, goal)
    assert.deepEqual(path, expected.split(' '))
    for (const move of path) assert.ok(board.act(move))
    assert.ok(!events.includes('hurt'))
    assert.equal(events.at(-1), goal)
  })
}

test('unreachable and malformed boards', () => {
  for (const map of ['PXX/XXG', 'XXP/GXX', 'PDG', 'PKDDG', 'PHG', 'PGX/XC X', 'PGX/XXX/XXC', 'P/GG', 'PPG', '', null])
    assert.deepEqual(solve(map), [])
  assert.deepEqual(solve('PBCO', 'pad'), [])
  assert.deepEqual(solve('PT', 'deliver'), [])
})
