import assert from 'node:assert/strict'
import {impactProfile,impactPlayer} from './impact-audio.js'
import {cityAudio} from './city-audio.js'
const event={a:'wood',b:'metal',speed:3,mass:80}
const profile=impactProfile(event)
assert.deepEqual(profile,impactProfile({...event,a:'metal',b:'wood'}))
assert.ok(profile.level<impactProfile({...event,speed:12}).level)
assert.ok(profile.level>impactProfile({...event,mass:5}).level)
assert.ok(profile.modes[0].decay>impactProfile({...event,a:'soft'}).modes[0].decay)
for(const speed of [0,.3,-1,NaN,Infinity])assert.equal(impactProfile({...event,speed}),null)
const kinds=['metal','glass','wood','plastic','stone','rubber','soft']
const signatures=new Set()
for(const a of kinds)for(const b of kinds)signatures.add(JSON.stringify(impactProfile({...event,a,b}).modes))
assert.equal(signatures.size,28)
const calls=[]
const record=(...args)=>calls.push(args)
const play=impactPlayer(record,record)
const sound=cityAudio({music:false})
assert.equal(sound.impact(event),false)
const mix=sound.tune({})
assert.equal(play(event,0,mix),true)
assert.equal(calls.length,6)
assert.equal(play(event,.04,mix),false)
assert.equal(play({...event,a:'stone'},.05,mix),true)
assert.equal(play(event,.2,sound.tune({impacts:0})),false)
assert.equal(play(event,.2,sound.tune({impacts:1,pitch:2,decay:.5})),true)
assert.equal(calls[14][0],calls[2][0]*2)
assert.equal(calls[14][1],calls[2][1]*.5)
assert.deepEqual(sound.tune({engine:-1,pitch:0,impacts:9,decay:99}),{engine:0,pitch:.5,impacts:2,decay:2,cues:1})
console.log('28 impact signatures, energy response, tuning and voice limits passed')

const person={...event,a:'soft',assetA:'cloud-pilot',assetB:'rally-car'}
for(const speed of [1,6,18]){
 const thump=impactProfile({...person,speed})
 assert.equal(thump.style,'thud')
 assert(thump.modes.every(m=>m.hz<180&&m.decay<.14))
 assert(thump.filter<450)
}
assert.equal(profile.style,'knock')
assert.equal(impactProfile({...event,speed:12}).style,'crack')
assert.equal(impactProfile({...event,a:'metal'}).style,'clink')
const rules={'metal/soft':'crack','rally-car/soft':'knock','cloud-pilot/rally-car':'mute'}
assert.equal(impactProfile(person,rules),null)
assert.equal(impactProfile({...person,assetA:'pilot'},rules).style,'knock')
assert.equal(impactProfile({...person,assetB:'truck'},rules).style,'crack')
assert.equal(impactProfile({...person,a:'metal',b:'soft',assetA:'rally-car',assetB:'cloud-pilot'},rules),null)
const custom=impactPlayer(record,record,rules)
assert.equal(custom(person,0,mix),false)
assert.equal(custom(event,0,mix),true)
console.log('Soft damping, wood impact threshold and symmetric override precedence passed')
