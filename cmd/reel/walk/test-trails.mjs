import {readFileSync} from 'node:fs'
import assert from 'node:assert/strict'
import {makeGame} from './game-logic.js'
const config=JSON.parse(readFileSync(process.argv[2],'utf8').split('window.view=')[1].split(';window.packed=')[0]).game
const g=makeGame(config)
function run(id,...args){
 g.intent(id,...args)
 for(let i=0;i<2400&&!g.won;i++){
  g.tick(1/120)
  if(['arrived','blocked'].includes(g.observe().actors[id].goal.status))break
 }
 console.log(args,g.observe().actors[id],g.stars.map(e=>e.done))
}
run(0,'jumpAt',{x:-4,z:13.5},'west-star')
run(1,'jumpAt',{x:4,z:13.5},'east-star')
run(0,'climb','steps')
run(0,'goTo','peak')
run(1,'jumpAt',{x:4,z:-.7},'gem')
run(1,'goTo','gate')
assert(g.won)
