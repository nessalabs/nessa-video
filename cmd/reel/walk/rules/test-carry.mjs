import test from 'node:test'
import assert from 'node:assert/strict'
import { create } from './carry.js'

function play(game, actions) {
  for (const action of actions) {
    assert.ok(game.act(action))
    const {positions, cells, owner} = game.view()
    assert.equal(new Set(positions).size, 3)
    assert.equal(cells.filter(cell => cell.text === '⚽').length, 1)
    assert.equal(cells[positions[owner]].text, '⚽')
  }
}

test('pass, turnover, interception, scoring and opposing kickoff', () => {
  for (const target of [0, 2]) {
    const game = create({target, random:()=>0, cue:()=>{}})
    const initial = game.view()
    assert.equal(game.act(7 + 6), false)
    assert.deepEqual(game.view(), initial)
    play(game, [15, 23])
    assert.equal(game.view().owner, 1)
    play(game, ['up','right'])
    assert.equal(game.view().owner, 2)
    play(game, ['right','right','use'])
    for (let points = 1; points < (target || 3); points++) {
      assert.equal(game.view().owner, 2)
      assert.deepEqual(game.view().score, [points, 0])
      play(game, ['down','right','right','right','right','right'])
    }
    assert.ok(game.view().won)
    assert.equal(game.act('use'), false)
  }
})

test('running straight through the defender loses', () => {
  const game = create({target:1, random:()=>.9, cue:()=>{}})
  play(game, ['right','right','right','right','right','use'])
  assert.ok(game.view().failed)
  assert.equal(game.act('left'), false)
})
