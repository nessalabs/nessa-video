import test from 'node:test'
import assert from 'node:assert/strict'
import {create} from './shop.js'
import {wallet} from './economy.js'

const play = (target=0) => create({target,cue(){}})

test('production starts on purchase and stops at goal', () => {
  const game = play()
  game.tick(50)
  assert.deepEqual(game.view(),play().view())
  assert.ok(game.act(0))
  game.tick(.99)
  assert.equal(game.view().earned,0)
  game.tick(9.01)
  assert.equal(game.view().earned,10)
  assert.ok(game.view().won)
  game.tick(5)
  assert.equal(game.view().earned,10)
  assert.equal(game.act(1),false)
})

test('reinvestment and separate schedules survive frame subdivision', () => {
  for (const frames of [1,60,240]) {
    const game = play(14)
    assert.ok(game.act('use'))
    assert.equal(game.act(0),false)
    assert.equal(game.act(5),false)
    game.tick(2)
    assert.ok(game.act(2))
    assert.equal(game.view().balance,0)
    for (let i = 0; i < frames; i++) game.tick(3/frames)
    assert.equal(game.view().earned,13)
    assert.equal(game.view().balance,11)
    game.tick(1)
    assert.ok(game.view().won)
  }
})

test('reject invalid payments and exclude refunds from income', () => {
  const w = wallet(3)
  for (const bad of [NaN,Infinity,-1,3.1,4]) assert.equal(w.spend(bad),false)
  assert.ok(w.spend(3))
  assert.ok(w.refund(3))
  assert.equal(w.balance,3)
  assert.equal(w.earned,0)
})
