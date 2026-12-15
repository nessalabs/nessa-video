import assert from 'node:assert/strict'
import {cueNames,playCue} from './cue-bank.js'

const expected='jump land pickup finish fail checkpoint enter exit swing climb glide cast hit select error splash footstep rustle chime click boost drop talk blast bow alert'.split(' ')
assert.deepEqual([...cueNames].sort(),expected.sort())

function record(name,level,at=12.5){
 const layers=[]
 const tone=(hz,duration,options)=>layers.push({hz,duration,...options})
 const noise=(duration,options)=>layers.push({duration,...options})
 assert.equal(playCue(name,tone,noise,at,level),layers.length>0)
 return layers
}

const scores=new Set()
for(const name of cueNames){
 const layers=record(name)
 assert.ok(layers.length>0&&layers.length<=6,name)
 assert.equal(Math.min(...layers.map(x=>x.at)),12.5)
 for(const x of layers){
  assert.ok(x.at>=12.5&&x.duration>0&&x.at+x.duration<=13.5)
  assert.ok(x.level>0&&x.level<=.09)
  assert.ok((x.hz??x.filter)>0)
  if(x.hz)assert.ok(['sine','triangle'].includes(x.wave))
  else assert.ok(['bandpass','lowpass'].includes(x.type))
  for(const end of [x.to,x.sweep])assert.ok(end===undefined||end>0)
 }
 assert.deepEqual(record(name.toUpperCase(),.5),layers.map(x=>({...x,level:x.level*.5})))
 scores.add(JSON.stringify(layers))
}
assert.equal(scores.size,cueNames.length)
for(const name of ['missing','constructor','__proto__',null])assert.deepEqual(record(name),[])
for(const level of [0,-1,NaN,Infinity])assert.deepEqual(record('jump',level),[])
assert.deepEqual(record('jump',1,NaN),[])
assert.deepEqual(record('jump',100),record('jump',2))
console.log('Verified',scores.size,'distinct cue schedules')
