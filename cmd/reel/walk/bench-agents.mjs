// node bench-agents.mjs play.html | python3 -c 'import json,sys,tiktoken; enc=tiktoken.get_encoding("o200k_base"); print({k:sum(len(enc.encode(s)) for s in v) for k,v in json.load(sys.stdin).items()})'
import {readFileSync} from 'node:fs'
import {act as jumper} from './parkour.mjs'
import {act as driver} from './driver.mjs'
import {makeGame} from './game-logic.js'
const html=readFileSync(process.argv[2],'utf8')
const g=makeGame(JSON.parse(html.split('window.view=')[1].split(';window.packed=')[0]).game)
const samples={source:['parkour','driver'].map(name=>readFileSync(new URL(name+'.mjs',import.meta.url),'utf8')),full:[],controls:[],events:[]}
const times=[]
for(let run=0;run<=51;run++){
 g.reset()
 let seen=0
 const start=performance.now()
 for(let tick=0;tick<1200&&!g.won;tick++){
  const view=g.controlsView()
  if(!run){
   const s=g.observe()
   samples.full.push(JSON.stringify(s))
   samples.controls.push(JSON.stringify(view))
  }
  g.input(0,jumper(view))
  g.input(1,driver(view))
  g.tick(1/120)
  if(!run){
   const {events}=g.observe()
   for(const e of events.slice(seen))samples.events.push(JSON.stringify(e))
   seen=events.length
  }
 }
 if(!g.won)throw Error('team missed course')
 if(run)times.push(performance.now()-start)
}
console.error({ticks:samples.full.length,gameSeconds:g.elapsed,medianHeadlessMs:times.sort((a,b)=>a-b)[25]})
console.log(JSON.stringify(samples))
