import * as T from 'three'
import {makeDuel,STEP} from './duel-logic.js'
import {cityAudio} from './city-audio.js'
import {duelFX} from './duel-fx.js'
import {bindLimbs} from './rig.js'

const $=s=>document.querySelector(s),vec=(x,y,z)=>new T.Vector3(x,y,z)
const mat=(c,r=.75)=>new T.MeshStandardMaterial({color:c,roughness:r})
const clamp=(x,a,b)=>Math.max(a,Math.min(b,x))
function fighter(model,side){
 const root=new T.Group(),body=model.clone(),limbs=bindLimbs(body)
 body.traverse(o=>{if(o.material){o.material=o.material.clone();if(side)o.material.color.lerp(new T.Color(0x15d9ed),.42)}})
 body.position.set(0,0,0);root.add(body);return {root,update(a,dt,time){root.visible=a.hp>0;if(!root.visible)return
  body.rotation.y=0
  for(const l of limbs){const wave=Math.sin(a.step*2)*(l.arm?-1:1)*l.sign;const target=a.moving?wave*(l.arm?.35:.55):0;l.joint.rotation.x=T.MathUtils.damp(l.joint.rotation.x,target,18,dt)}
 }}
}
function court(scene){
 scene.background=new T.Color(0x7dd8ff);scene.fog=new T.Fog(0x7dd8ff,28,58)
 const floor=new T.Mesh(new T.PlaneGeometry(18,12),mat(0x148c9c));floor.rotation.x=-Math.PI/2;floor.position.y=-.16;floor.receiveShadow=true;scene.add(floor)
 const deck=new T.Mesh(new T.BoxGeometry(17.3,.2,10.5),mat(0x269f88));deck.receiveShadow=true;deck.position.y=-.08;scene.add(deck)
 const inlay=(w,d,c,y=.03)=>{const m=new T.Mesh(new T.PlaneGeometry(w,d),new T.MeshBasicMaterial({color:c,transparent:true,opacity:.86,side:T.DoubleSide}));m.rotation.x=-Math.PI/2;m.position.y=y;scene.add(m)}
 inlay(16,.035,0xfff1c1);inlay(.035,9.2,0xfff1c1);
 const arc=new T.Mesh(new T.TorusGeometry(2.15,.025,8,64,Math.PI*2),new T.MeshBasicMaterial({color:0xffefbe}));arc.rotation.x=Math.PI/2;arc.position.set(0,.035,0);scene.add(arc)
 const ocean=new T.Mesh(new T.PlaneGeometry(200,200),mat(0x15b8ca,.3));ocean.rotation.x=-Math.PI/2;ocean.position.y=-.7;scene.add(ocean)
 // Bright toy palm clusters and pennants frame a clean play space.
 for(let i=0;i<18;i++){const x=(i%2?1:-1)*(10+Math.random()*8),z=(Math.floor(i/2)-4)*3+Math.random();const trunk=new T.Mesh(new T.CylinderGeometry(.12,.19,2.4,7),mat(0x9f5938));trunk.position.set(x,1.15,z);scene.add(trunk);for(let j=0;j<5;j++){const leaf=new T.Mesh(new T.ConeGeometry(.15,1.7,5),mat([0x31c77c,0x66db67][j%2]));leaf.position.set(x+Math.cos(j*1.25)*.5,2.4,z+Math.sin(j*1.25)*.5);leaf.rotation.z=Math.cos(j*1.25)*.8;leaf.rotation.x=Math.sin(j*1.25)*.7;scene.add(leaf)}}
 const sun=new T.DirectionalLight(0xfff1cb,2.3);sun.position.set(-7,13,8);sun.castShadow=true;sun.shadow.mapSize.set(1024,1024);scene.add(sun,new T.HemisphereLight(0xdffaff,0x5f7347,1.4))
}
export function playDuel(config,shapes,modelGroups){
 const game=makeDuel(config),scene=new T.Scene(),camera=new T.PerspectiveCamera(49,1,.05,100),renderer=new T.WebGLRenderer({antialias:true})
 renderer.shadowMap.enabled=true;renderer.shadowMap.type=T.PCFSoftShadowMap;document.title='Star Court · Reel';$('nav')?.remove();$('output')?.remove();document.body.prepend(renderer.domElement)
 document.body.insertAdjacentHTML('beforeend',`<style>body{margin:0;overflow:hidden;font:700 15px system-ui;background:#73d8fa}#duelHud,#duelHelp,#duelToast,#duelEnd{position:fixed;z-index:2;color:#fff;background:#172044e8;border:1px solid #ffffff42;border-radius:18px;box-shadow:0 5px 24px #1233;padding:11px 17px}#duelHud{top:14px;left:50%;transform:translateX(-50%);display:flex;gap:22px;align-items:center;font-size:19px}#duelHud b:first-child{color:#ffd443}#duelHelp,#duelToast{bottom:16px;left:50%;transform:translateX(-50%);white-space:nowrap}#duelToast{bottom:64px;color:#ffe47a}#duelEnd{top:43%;left:50%;transform:translate(-50%,-50%);text-align:center;padding:24px 32px}#duelEnd h1{margin:0 0 10px}#duelEnd button{border:0;border-radius:10px;background:#ffd444;padding:10px 19px;font-weight:800}@media(max-width:600px){#duelHud{top:8px;font-size:15px;gap:12px;padding:8px 11px}#duelHelp{font-size:12px;bottom:12px}} </style><div id="duelHud"><b id="duelScore">0 : 0</b><span id="duelRound">ROUND 1</span></div><div id="duelToast"></div><div id="duelHelp">WASD · Move &nbsp; Space · Magic star &nbsp; Shift · Burst</div><div id="duelEnd" hidden><h1></h1><button>Play again</button></div>`)
 const models=modelGroups(shapes,game),spawn=game.entities.find(e=>e.role==='player'),team=[fighter(models[spawn.id],0),fighter(models[game.entities.find(e=>e.role==="opponent").id],1)];team.forEach(p=>scene.add(p.root));court(scene);for(const e of game.entities)if(!["player","opponent"].includes(e.role))scene.add(models[e.id])
 const fx=duelFX(scene),input={x:0,z:0,fire:false,dash:false},keys=new Set(),keymap={w:'w',a:'a',s:'s',d:'d',arrowup:'w',arrowleft:'a',arrowdown:'s',arrowright:'d',' ':'fire',shift:'dash'}
 const replayData=new URLSearchParams(location.search).get('replay')==='1'?window.courtReplay:null
 const replay=replayData?.log||replayData
 const audio=cityAudio({music:false,cuesMap:config.Cues})
 if(!replay){
  window.addEventListener('pointerdown',audio.unlock)
  window.addEventListener('keydown',audio.unlock)
 }
 let lastSound=0
 function playEvents(events){
  if(replay)return
  let i=events.length
  while(i>0&&events[i-1].id>lastSound)i--
  for(;i<events.length;i++){
   const {id,type,actor}=events[i]
   lastSound=id
   switch(type){
    case 'fire':audio.cue('cast',actor===0?1:.55);break
    case 'dash':audio.cue('select',.5);break
    case 'block':audio.cue('hit',.45);break
    case 'hit':audio.cue('hit');break
    case 'pickup':audio.cue('pickup');break
    case 'win':audio.cue(actor===0?'finish':'fail',game.winner===null?.65:1);break
   }
  }
 }
 window.reelGame={observe:game.observe}
 let replayEntry=0,replayOffset=0,replayEnded=false,time=0,last=0,acc=0
 function reset(){location.reload()}
 $('#duelEnd button').onclick=reset
 window.onkeydown=e=>{const k=keymap[e.key.toLowerCase()];if(k){e.preventDefault();keys.add(k)}};window.onkeyup=e=>keys.delete(keymap[e.key.toLowerCase()]);window.onblur=()=>keys.clear()
 function keyboard(){return {x:Number(keys.has('d'))-Number(keys.has('a')),z:Number(keys.has('s'))-Number(keys.has('w')),fire:keys.has('fire'),dash:keys.has('dash')}}
 function nextReplay(){replayEntry++;replayOffset=0;if(game.result!==null&&game.winner===null)game.next();if(replayEntry>=replay.length)replayEnded=true}
 function applyReplay(){const e=replay?.[replayEntry];if(!e){replayEnded=true;return [keyboard(),bot(game.observe())]}
  const pair=e.inputs?.map(seq=>seq[Math.floor(replayOffset/90)]||{})||[]
  replayOffset++;return [pair[0]||{},pair[1]||{}]
 }
 function bot(s){const a=s.actors[1],b=s.actors[0],dx=b.x-a.x,dz=b.z-a.z;let x=Math.sign(dx),z=Math.sign(dz);if(Math.hypot(dx,dz)<2.5){x=-x;z=-z}return{x,z,fire:true,dash:Math.hypot(dx,dz)>5&&a.recover<=0}}
 const aim=vec(0,0,0);let frameState=game.observe()
 function resize(){renderer.setPixelRatio(Math.min(1.5,devicePixelRatio));renderer.setSize(innerWidth,innerHeight);camera.aspect=innerWidth/innerHeight;camera.updateProjectionMatrix()}window.onresize=resize;resize()
 function render(t){const dt=Math.min(.06,(t-last)/1000);last=t;acc+=dt;time+=dt
  while(acc>=STEP){if(replay&&!replayEnded){const pair=applyReplay();if(game.result===null&&game.winner===null)game.tick(pair);if(replayOffset>=replay[replayEntry].frames)nextReplay()}else if(!replay&&game.winner===null){if(game.result!==null)game.next();else game.tick([keyboard(),bot(game.observe())])}acc-=STEP}
  playEvents(game.events)
  frameState=game.observe();const actors=frameState.actors
  for(let i=0;i<2;i++){const a=actors[i],p=team[i];p.update(a,dt,time);const g=p.root;if(a.hp>0){g.position.set(a.x,0,a.z);g.rotation.y=a.yaw;const model=g.children[0];if(model){model.position.y=a.flash>0?.08:0;model.traverse(o=>{if(o.material?.emissive)o.material.emissive.setHex(a.flash>0?0xff4455:0)})}}}
  for(const e of game.entities){const o=models[e.id];if(e.role==='solid'){o.visible=true}else if(e.role==='shield'||e.role==='boost'){const live=frameState.pickups.find(p=>p.id===e.id);o.visible=!!live&&!live.wait;o.position.y=e.y+(o.visible ? .35*Math.sin(time*4) : 0);o.rotation.y=time*1.4}}
  fx.update(dt,frameState);const focus=aim.set((actors[0].x+actors[1].x)/2,.2,(actors[0].z+actors[1].z)/2);const zoom=Math.max(1,1.22/camera.aspect);camera.position.set(0,16*zoom,11*zoom);camera.lookAt(0,0,0)
  $('#duelScore').textContent=`${frameState.score[0]} : ${frameState.score[1]}`;$('#duelRound').textContent=`ROUND ${frameState.round}`
  $('#duelToast').textContent=actors[0].blocked?'Blocked by the court obstacle':actors[0].shield?'Shield charged':actors[0].boost>0?'Speed boost active':''
  if(frameState.winner!==null){$('#duelEnd').hidden=false;$('#duelEnd h1').textContent=replay?(frameState.winner===0?'Amber wins':'Cyan wins'):frameState.winner===0?'You win!':'Bot wins!'}
  renderer.render(scene,camera);requestAnimationFrame(render)}requestAnimationFrame(render)
}
