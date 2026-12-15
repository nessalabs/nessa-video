import test from 'node:test'
import assert from 'node:assert/strict'
import {create, matches} from './match.js'

function make(seed = 29, target = 0) {
  const random = () => ((seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0) / 2**32)
  return create({target, random, cue() {}})
}
const gems = game => game.view().cells.map(c => c.text)

test('crosses and long rows score each gem once', () => {
  const tiles = Array.from({length: 36}, (_, i) => i)
  const cross = [1,6,7,8,9,13]
  for (const i of cross) tiles[i] = 'A'
  assert.deepEqual(matches(tiles), new Set(cross))
})

test('reject nonmatching swaps and allow retry with keyboard', () => {
  const game = make(29, 3)
  const start = gems(game)
  assert.ok(game.act(1))
  assert.equal(game.act(0), false)
  assert.deepEqual(gems(game), start)
  assert.equal(game.view().score, 0)
  assert.ok(game.act('right') && game.act('down') && game.act('use'))
  assert.ok(game.view().won)
  assert.equal(game.act(2), false)
})

test('every turn leaves a stable playable board, reproducible from seed', () => {
  function play(seed) {
    const game = make(seed), turns = []
    for (let turn = 0; turn < 10 && !game.view().won; turn++) {
      const tiles = gems(game)
      assert.equal(matches(tiles).size, 0)
      let pair
      search: for (let i = 0; i < tiles.length; i++) {
        for (const j of [i+1, i+6]) {
          if (j >= tiles.length || (j === i+1 && j%6 === 0)) continue
          const after = tiles.slice()
          after[i] = tiles[j]
          after[j] = tiles[i]
          if (matches(after).size) {
            pair = [i,j]
            break search
          }
        }
      }
      assert.ok(pair && pair.every(game.act))
      turns.push(pair)
    }
    assert.ok(game.view().won)
    return {turns, final: game.view()}
  }
  for (const seed of [29, 30, 71]) assert.deepEqual(play(seed), play(seed))
})

test('even a constant refill stream finishes with a stable board', () => {
  const game = create({target: 999, random: () => 0, cue() {}})
  assert.ok(game.act(1) && game.act(7))
  assert.match(game.view().status, /16 cascades/)
  assert.equal(matches(gems(game)).size, 0)
})
