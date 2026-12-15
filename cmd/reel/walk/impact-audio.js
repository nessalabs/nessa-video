// A contact excites the pair as a whole. Compliant surfaces absorb the
// high modes of the other body, even when that body is steel.
const materials={
 soft:    {hz:86, hardness:.06, decay:.10},
 rubber:  {hz:114,hardness:.18, decay:.13},
 wood:    {hz:204,hardness:.48, decay:.19},
 plastic: {hz:348,hardness:.52, decay:.12},
 stone:   {hz:155,hardness:.81, decay:.11},
 metal:   {hz:635,hardness:.94, decay:.56},
 glass:   {hz:1260,hardness:1,  decay:.42}
}
const material=name=>Object.hasOwn(materials,name)?name:'stone'
const key=(a,b)=>a<b?a+'/'+b:b+'/'+a
function override(pairs,a,b,x,y){
 if(!pairs)return
 const exact=x&&y&&pairs[key(x,y)]
 if(exact)return exact
 // Mixed matches have equal specificity. Break ties independently of order.
 const left=x&&pairs[key(x,b)],right=y&&pairs[key(y,a)]
 if(left&&right)return key(x,b)<key(y,a)?left:right
 return left||right||pairs[key(a,b)]
}
export function impactProfile({a,b,assetA,assetB,speed,mass=70},pairs){
 if(!Number.isFinite(speed)||speed<.35||!Number.isFinite(mass)||mass<=0)return null
 a=material(a);b=material(b)
 const choice=override(pairs,a,b,assetA,assetB)
 if(choice==='mute')return null
 const [first,second]=materials[a].hardness<=materials[b].hardness?[a,b]:[b,a]
 const surface=materials[first],other=materials[second]
 const hard=surface.hardness
 const energy=.5*mass*speed*speed
 const strength=Math.min(1,Math.log1p(energy)/11)
 const level=strength*Math.min(1,(speed-.35)/1.4)
 const scale=Math.max(.65,Math.min(1.7,(60/mass)**.12))
 const style=choice||(hard<.2?'thud':first==='wood'&&energy>1200&&speed>5?'crack':
  hard<.9?'knock':'clink')
 // Keep some of the second surface's colour without reintroducing its ring.
 const colour=1+.12*(other.hardness-hard)
 let hz,decay,ratio,brightness,gain
 switch(style){
  case 'thud':
   hz=choice?92:surface.hz;decay=.12;ratio=1.54;brightness=320;gain=.47
   break
  case 'crack':
   hz=186;decay=.17;ratio=2.16;brightness=2400;gain=1
   break
  case 'clink':
   hz=choice?720:surface.hz;decay=choice?.49:surface.decay;ratio=2.67;brightness=3700;gain=.88
   break
  default:
   hz=choice?212:surface.hz;decay=choice?.16:surface.decay;ratio=first==='stone'?2.81:1.72
   brightness=first==='plastic'?1750:first==='stone'?2150:1080;gain=.83
 }
 const base=hz*scale*colour
 const ringing=style==='clink'
 const modes=[
  {hz:base,decay,ratio},
  {hz:ringing&&!choice?other.hz*scale:base*(1.27+.23*other.hardness),
   decay:decay*.66,ratio:ratio*1.14}
 ]
 return {pair:key(a,b),style,hard,level:level*gain,modes,filter:brightness*colour*(.58+.56*strength)}
}

export function impactPlayer(tone,noise,pairs){
 const recent=new Map()
 let last=-Infinity
 return (event,time,{impacts,pitch,decay})=>{
  if(!impacts||time-last<.035)return false
  const hit=impactProfile(event,pairs)
  if(!hit||time-(recent.get(hit.pair)??-Infinity)<.16)return false
  recent.set(hit.pair,time);last=time
  const level=hit.level*impacts
  const soft=hit.style==='thud',crack=hit.style==='crack'
  noise((soft?.115:.068)*decay,{filter:hit.filter*pitch,type:soft?'lowpass':'bandpass',
   sweep:hit.filter*pitch*.4,level:(crack?.34:.16)*level})
  tone((soft?92:118)*pitch,.145*decay,{to:45*pitch,level:.062*level})
  if(crack)noise(.13*decay,{filter:870*pitch,sweep:280*pitch,level:.23*level})
  for(const m of hit.modes){
   tone(m.hz*pitch,m.decay*decay,{level:.048*level})
   if(!soft)tone(m.hz*m.ratio*pitch,m.decay*decay*.64,{level:.024*level*(hit.style==='clink'?1:hit.hard)})
  }
  return true
 }
}
