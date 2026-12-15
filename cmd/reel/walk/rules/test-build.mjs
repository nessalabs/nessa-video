import test from 'node:test'
import assert from 'node:assert/strict'
import {create, footprint} from './build.js'

const play = (target=0, seed=.1) => create({target,random:()=>seed,cue(){}})

test('build three connected buildings on budget by click or keyboard', () => {
  for (const moves of [[15,16,17], ['right','right','right']]) {
    const game = play()
    for (const move of moves) assert.ok(game.act(move))
    assert.deepEqual(game.view().buildings, [[15],[16,22],[17,23]])
    assert.equal(game.view().balance,0)
    assert.ok(game.view().won)
    assert.equal(game.act('undo'),false)
  }
})

test('reject disconnected, overlapping, off-board and rocky footprints without charge', () => {
  const game = play()
  for (const i of [14,0,1,32,-1,36]) assert.equal(game.act(i),false)
  assert.deepEqual(game.view(),play().view())
  game.act(15)
  const before = game.view()
  assert.equal(game.act(9),false)
  assert.equal(game.act(14),false)
  assert.deepEqual(game.view(),before)
  assert.ok(game.act(16))
  assert.ok(game.act('undo'))
  assert.deepEqual(game.view(),before)
  assert.deepEqual(footprint(5,2,1,6,6),[])
  assert.deepEqual(footprint(30,1,2,6,6),[])
})

test('second square may connect, and only one dollar remains for the hut', () => {
  const game = play(2)
  game.act('use')
  game.act('use')
  assert.ok(game.act(12))
  assert.equal(game.view().balance,1)
  assert.equal(game.view().plan.name,'Hut')
  assert.ok(game.act(15))
  assert.ok(game.view().won)
})

test('maximum board fits twelve on either terrain', () => {
  for (const seed of [.1,.9]) {
    const game = play(12,seed)
    for (const i of [15,16,17,13,12,20,21,25,28,1,2,3]) {
      assert.ok(game.act(i),String(i))
    }
    assert.ok(game.view().won)
  }
})
