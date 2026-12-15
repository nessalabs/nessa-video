import {playCue} from './cue-bank.js'
import {impactPlayer} from './impact-audio.js'

// Procedural driving, contact sounds and optional city music. Nothing is created
// until a user gesture calls unlock(); all layers share a restrained master.
export function cityAudio({music=true,pairs,cuesMap={},...settings}={}){
 let ctx=null,master=null,ambience=null,musicBus=null,sfxBus=null,engineBus=null
 let unlocked=false,enabled=true,driving=false,walking=false,wanted=false,speed=0
 let nextBeat=0,beat=0,stepClock=0,trafficClock=2.4,noiseBuffer=null
 let engineOsc=null,engineFilter=null,engineGain=null,sirenOscA=null,sirenOscB=null,sirenGain=null,sirenLfo=null
 const clamp=(x,a,b)=>Math.max(a,Math.min(b,x))
 let airFilter=null,airGain=null
 const mix={cues:1,engine:1,impacts:1,pitch:1,decay:1}
 function tune(options){
  for(const key of Object.keys(mix)){
   if(Number.isFinite(options[key]))mix[key]=clamp(options[key],(key==='pitch'||key==='decay') ? .5 : 0,2)
  }
  return {...mix}
 }
 tune(settings)
 const play=impactPlayer(tone,noise,pairs)
 function impact(event){
  return unlocked&&enabled&&ctx.state==='running'&&play(event,now(),mix)
 }
 const now=()=>ctx?.currentTime||0
 const gain=(parent,value=0)=>{const n=ctx.createGain();n.gain.value=value;n.connect(parent);return n}
 function envelope(parent,level,attack=.008,decay=.16,at=now()){
  const g=gain(parent,0);g.gain.setValueAtTime(.0001,at);g.gain.exponentialRampToValueAtTime(Math.max(.0002,level),at+attack);g.gain.exponentialRampToValueAtTime(.0001,at+attack+decay)
  return g
 }
 function tone(freq,duration,{wave='sine',level=.08,detune=0,filter=0,at=now(),to=null,bus=sfxBus}={}){
  if(!unlocked||!bus)return
  const o=ctx.createOscillator();o.type=wave;o.frequency.setValueAtTime(Math.max(20,freq),at);o.detune.value=detune
  if(to)o.frequency.exponentialRampToValueAtTime(Math.max(20,to),at+duration)
  let out=o
  if(filter){const f=ctx.createBiquadFilter();f.type='lowpass';f.frequency.value=filter;o.connect(f);out=f}
  out.connect(envelope(bus,level,.008,duration,at));o.start(at);o.stop(at+duration+.04)
  return at+duration+.04
 }
 function noise(duration,{level=.04,filter=900,type='bandpass',at=now(),bus=sfxBus,sweep=null}={}){
  if(!unlocked||!bus||!noiseBuffer)return
  const src=ctx.createBufferSource();src.buffer=noiseBuffer
  const f=ctx.createBiquadFilter();f.type=type;f.frequency.setValueAtTime(filter,at);if(sweep)f.frequency.exponentialRampToValueAtTime(Math.max(40,sweep),at+duration)
  src.connect(f);f.connect(envelope(bus,level,.012,duration,at));src.start(at);src.stop(at+duration+.03)
  return at+duration+.03
 }
 function chord(notes,level=.018,duration=2,at=now()){
  for(const n of notes)tone(n,duration,{wave:'triangle',level,filter:1250,at,bus:musicBus})
 }
 function kick(at){tone(58,.19,{wave:'sine',level:.12,at,to:35,bus:musicBus});tone(112,.035,{wave:'sine',level:.025,at,bus:musicBus})}
 function snare(at){noise(.13,{level:.042,filter:1900,type:'highpass',at,bus:musicBus});tone(190,.1,{wave:'triangle',level:.018,at,to:110,bus:musicBus})}
 function hat(at,open=false){noise(open?.11:.045,{level:open?.018:.012,filter:7200,type:'highpass',at,bus:musicBus})}
 function musicStep(at){
  const bar=Math.floor(beat/16),s=beat%16
  if(s===0||s===8)kick(at)
  if(s===4||s===12)snare(at)
  if(s%2===0)hat(at,s===14)
  const roots=[55,49,65.41,58.27],root=roots[bar%roots.length]
  if([0,3,6,10,11,14].includes(s)){
   const pattern=[1,1,1.5,2][(s+bar)%4]
   tone(root*pattern,.22,{wave:'triangle',level:.038,filter:340,at,bus:musicBus})
  }
  if(s===0){const scale=[1,1.189,1.414,1.587,1.782],base=root*4;const n=(bar*3)%scale.length;chord([base*scale[n],base*scale[(n+2)%5],base*scale[(n+4)%5]],.014,1.8,at)}
  beat++
 }
 function scheduleMusic(){
  if(ctx.state!=='running'||!enabled)return
  const t=now(),step=60/94/4
  // Resume the pattern from the current clock after a mute or stalled tab.
  if(nextBeat<t)nextBeat=t+.02
  if(nextBeat<t+.12){musicStep(nextBeat);nextBeat+=step}
 }
 function updateAir(speed,t){
  if(!airGain){
   if(!speed)return
   const src=ctx.createBufferSource();src.buffer=noiseBuffer;src.loop=true
   airFilter=ctx.createBiquadFilter();airFilter.type='bandpass';airFilter.Q.value=.6
   airGain=gain(ambience);src.connect(airFilter);airFilter.connect(airGain);src.start()
  }
  const amount=Math.min(1,speed/30)
  airFilter.frequency.setTargetAtTime(340+amount*920,t,.2)
  airGain.gain.setTargetAtTime(.055*amount,t,.14)
 }
 function startTraffic(){
  // Soft city air: filtered noise with slow movement and no sharp high end.
  const src=ctx.createBufferSource();src.buffer=noiseBuffer;src.loop=true
  const filter=ctx.createBiquadFilter();filter.type='lowpass';filter.frequency.value=540;filter.Q.value=.55
  const lfo=ctx.createOscillator(),lfoGain=gain(filter.frequency,.0);lfo.frequency.value=.055;lfoGain.gain.value=175;lfo.connect(lfoGain);lfo.start()
  const level=gain(ambience,.012);src.connect(filter);filter.connect(level);src.start()
 }
 function startEngine(){
  engineOsc=ctx.createOscillator();engineOsc.type='sawtooth';engineOsc.frequency.value=42
  engineFilter=ctx.createBiquadFilter();engineFilter.type='lowpass';engineFilter.frequency.value=190;engineFilter.Q.value=.65
  engineGain=gain(engineBus,.0001);engineOsc.connect(engineFilter);engineFilter.connect(engineGain);engineOsc.start()
 }
 function startSiren(){
  sirenOscA=ctx.createOscillator();sirenOscB=ctx.createOscillator();sirenOscA.type='sine';sirenOscB.type='triangle'
  sirenOscA.frequency.value=620;sirenOscB.frequency.value=627
  sirenGain=gain(sfxBus,.0001);sirenOscA.connect(sirenGain);sirenOscB.connect(sirenGain);sirenOscA.start();sirenOscB.start()
  sirenLfo=ctx.createOscillator();const depth=gain(sirenOscA.frequency,0);sirenLfo.frequency.value=.42;depth.gain.value=205;sirenLfo.connect(depth);sirenLfo.start()
 }
 function setup(){
  const AC=globalThis.AudioContext||globalThis.webkitAudioContext;if(!AC)return false
  ctx=new AC({latencyHint:'interactive'});master=ctx.createGain();master.gain.value=.0001
  const comp=ctx.createDynamicsCompressor();comp.threshold.value=-22;comp.knee.value=18;comp.ratio.value=3.2;comp.attack.value=.012;comp.release.value=.24
  master.connect(comp);comp.connect(ctx.destination)
  ambience=gain(master,.7);musicBus=gain(master,.55);sfxBus=gain(master,.72);engineBus=gain(master,.55)
  noiseBuffer=ctx.createBuffer(1,ctx.sampleRate*2,ctx.sampleRate);const data=noiseBuffer.getChannelData(0);let last=0
  for(let i=0;i<data.length;i++){last=last*.82+(Math.random()*2-1)*.18;data[i]=last}
  startEngine()
  if(music){startTraffic();startSiren()}
  master.gain.setTargetAtTime(enabled?.78:.0001,ctx.currentTime,.22)
  if(music)setInterval(scheduleMusic,35)
  unlocked=true;return true
 }
 function unlock(){if(unlocked){if(ctx.state==='suspended')return ctx.resume();return true}if(!setup())return false;return ctx.resume()}
 function toggle(){enabled=!enabled;if(ctx&&unlocked)master.gain.setTargetAtTime(enabled?.78:.0001,now(),.14);return enabled}
 function update(dt,state={}){
  if(!unlocked)return
  driving=!!state.driving;walking=!!state.walking;wanted=!!state.wanted;speed=clamp(Math.abs(+state.speed||0),0,80)
  const t=now(),engineLevel=driving?clamp(.012+speed*.00065,.012,.055):.0001
  updateAir(state.flying||state.gliding?speed:0,t)
  engineGain.gain.setTargetAtTime(engineLevel*mix.engine,t,.16)
  const rev=state.bike?73+speed*4.6:38+speed*2.15
  engineOsc.frequency.setTargetAtTime(rev*mix.pitch,t,.11)
  engineFilter.frequency.setTargetAtTime(rev*mix.pitch*(state.bike?6:4),t,.18)
  sirenGain?.gain.setTargetAtTime(wanted?.027:.0001,t,.42)
  sirenOscB?.frequency.setTargetAtTime(620+(wanted?18:7),t,.3)
  if(walking&&!state.flying&&!state.gliding){
   stepClock-=Math.max(0,dt||0)
   if(stepClock<=0){cue('footstep',clamp(.65+speed*.04,.65,1.2));stepClock=.42}
  }
  else stepClock=0
  if(!music)return
  trafficClock-=Math.max(0,dt||0)
  if(trafficClock<=0){const d=4+Math.random()*5;trafficClock=d;const at=t+.05;noise(2.6,{level:.012,filter:280,sweep:1150,at,bus:ambience});tone(56,2.7,{wave:'sine',level:.009,at,to:37,bus:ambience})}
 }
 const accents=new Set(['finish','fail','checkpoint','alert'])
 let active=[]
 function cue(name,level=1,pan=0){
  if(!unlocked||!enabled||ctx.state!=='running'||!mix.cues||!Number.isFinite(level)||level<=0)return false
  const key=String(name).toLowerCase(),event=key==='win'?'finish':key
  const sound=cuesMap?.[key]??cuesMap?.[event]??event
  if(sound==='mute')return false
  const at=now()+.012,accent=accents.has(event)
  // Reserve two voices for progress and outcome cues during busy interactions.
  active=active.filter(c=>c.end>at)
  if(active.length>=(accent?8:6)||active.some(c=>c.sound===sound&&at-c.at<.075))return false
  let bus=sfxBus,end=at
  if(Number.isFinite(pan)&&pan&&ctx.createStereoPanner){
   bus=ctx.createStereoPanner();bus.pan.value=clamp(pan,-1,1);bus.connect(sfxBus)
  }
  const note=(hz,duration,options)=>{end=Math.max(end,tone(hz,duration,{...options,bus}))}
  const hiss=(duration,options)=>{end=Math.max(end,noise(duration,{...options,bus}))}
  if(!playCue(sound,note,hiss,at,Math.min(2,level*mix.cues)))return false
  active.push({sound,at,end})
  if(music&&accent){
   const volume=musicBus.gain
   volume.cancelScheduledValues(at)
   volume.setTargetAtTime(.38,at,.025)
   volume.setTargetAtTime(.55,at+.25,.18)
  }
  return true
 }
 function beatClick(delay,accent){
  if(!unlocked||!enabled||!mix.cues)return
  const at=now()+delay
  tone(accent?980:660,.075,{at,level:(accent?.055:.033)*mix.cues})
  tone(accent?150:98,.10,{at,to:56,level:.05*mix.cues})
 }
 return {unlock,toggle,update,cue,impact,tune,beat:beatClick,clock:()=>unlocked?now():null}
}
