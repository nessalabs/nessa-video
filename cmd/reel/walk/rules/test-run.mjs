import test from 'node:test'
import assert from 'node:assert/strict'
import {runRules} from './run.js'
import {create as boxes} from './boxes.js'
import {create as shop} from './shop.js'
test('invalid input leaves clock idle, deadline freezes once and reset restores seed',()=>{
 const cues=[],g=runRules({Seed:29,Deadline:2},boxes,k=>cues.push(k))
 const start=g.observe()
 assert.equal(g.act(-1,50),false)
 assert.deepEqual(g.update(90),start)
 assert(g.act('up',91))
 assert.equal(g.update(92).remaining,1)
 assert(g.update(93).failed)
 assert(!g.act('undo',94))
 assert.equal(cues.filter(x=>x==='fail').length,1)
 g.reset()
 assert.deepEqual(g.observe(),start)
})
test('scheduled production can win on the deadline, observation is isolated',()=>{
 const g=runRules({Deadline:10},shop,()=>{})
 const v=g.observe()
 v.cells[0].text='hidden'
 assert.notEqual(g.observe().cells[0].text,'hidden')
 g.act(0,1)
 assert(g.update(11).won)
})
