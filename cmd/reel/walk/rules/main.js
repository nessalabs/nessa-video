import {presets} from './presets.js'
import {compose} from './composite.js'
import {boardUI} from './ui.js'
import {runRules} from './run.js'
import {cityAudio} from '../city-audio.js'

const {game:config,title}=window.view
document.title=title+' · Reel'
const sound=cityAudio({music:false,cuesMap:config.Cues})
const create=config.Rules==='compose'?compose(config.Parts,presets):presets[config.Rules]
const session=runRules(config,create,sound.cue,sound.beat)
let base,offset=0,paused=null
// Rebase once when audio unlocks so an agent can start a silent game.
function clock(){
 const t=sound.clock()
 if(t==null)return performance.now()/1000
 if(base==null)base=performance.now()/1000-t
 return t+base
}
function time(){return (paused??clock())-offset}
function reset(){session.reset();draw(session.observe())}
function act(action){
 const ok=session.act(action,time())
 draw(session.observe())
 return ok
}
const draw=boardUI(config.Rules,act,reset,sound.toggle)
for(const name of ['pointerdown','keydown'])window.addEventListener(name,sound.unlock,{capture:true,once:true})
const keys={w:'up',s:'down',a:'left',d:'right',arrowup:'up',arrowdown:'down',arrowleft:'left',arrowright:'right',' ':'use',z:'undo'}
window.addEventListener('keydown',e=>{
 if(e.altKey||e.ctrlKey||e.metaKey)return
 const k=e.key.toLowerCase()
 if(k==='r')return reset()
 if(!Object.hasOwn(keys,k))return
 e.preventDefault()
 if(!e.repeat)act(keys[k])
})
document.addEventListener('visibilitychange',()=>{
 if(document.hidden)paused=clock()
 else if(paused!=null){offset+=clock()-paused;paused=null}
})
window.reelGame=Object.freeze({act,reset,observe:session.observe})
let previous
function frame(){
 const view=session.update(time())
 if(view!==previous){draw(view);previous=view}
 requestAnimationFrame(frame)
}
frame()
