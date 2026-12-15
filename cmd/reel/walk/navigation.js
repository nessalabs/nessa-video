// Waypoints supply ordinary directional inputs. Only control()/move() change poses.
const distance=(a,b)=>Math.hypot(a.x-b.x,a.z-b.z)
const cell=.4
const adjacent=[[0,1],[0,-1],[1,0],[-1,0],[1,1],[1,-1],[-1,1],[-1,-1]]

// A bounded flood on the game's walkable footprint. Only run on a new goal,
// a moving target or a stall. Test both edges to prevent cutting corners.
function path(actor,clear,arrived,radii,target){
 // Try the straight path before allocating a search grid for distant goals.
 const countSteps=Math.ceil(distance(actor,target)/cell)
 let prev=actor
 for(let i=1;i<=countSteps;i++){
  const q={x:actor.x+(target.x-actor.x)*i/countSteps,z:actor.z+(target.z-actor.z)*i/countSteps}
  if(!clear(prev,q))break
  if(arrived(q))return [q]
  prev=q
 }
 const ox=Math.ceil(radii[0]/cell)+1,oz=Math.ceil(radii[1]/cell)+1
 const xs=2*ox+1,zs=2*oz+1,total=xs*zs
 const parent=new Int32Array(total).fill(-1),queue=new Int32Array(total)
 const index=(x,z)=>x+ox+(z+oz)*xs
 const point=i=>({x:start.x+(i%xs-ox)*cell,z:start.z+(Math.floor(i/xs)-oz)*cell})
 // Snap the grid to the actor's sub-cell offset, not its absolute position.
 const origin=index(Math.round(actor.x/cell),Math.round(actor.z/cell))
 const start={x:actor.x-(origin%xs-ox)*cell,z:actor.z-(Math.floor(origin/xs)-oz)*cell}
 parent[origin]=origin;queue[0]=origin
 let count=1
 for(let i=0;i<count;i++){
  const at=queue[i],p=point(at)
  if(arrived(p)){
   const route=[]
   for(let n=at;n!==origin;n=parent[n])route.push(point(n))
   return route.reverse()
  }
  for(const [x,z] of adjacent){
   const n=at+x+z*xs
   if(parent[n]!==-1||Math.abs(n%xs-at%xs)>1)continue
   const q=point(n)
   if(!clear(p,q)||x&&z&&(!clear(p,{x:q.x,z:p.z})||!clear(p,{x:p.x,z:q.z})))continue
   parent[n]=at;queue[count++]=n
  }
 }
 return null
}

export function navigation({radii=[19.8,27.6],actors,entities,road,canMove,interaction,event,speed}){
 const goals=[null,null]
 function resolve(a,key){
  if(key&&typeof key==='object'&&Number.isFinite(key.x)&&Number.isFinite(key.z))return {x:key.x,z:key.z}
  if(typeof key==='number')return entities[key]
  if(typeof key!=='string'||!key)return
  const exact=entities.find(e=>e.tag===key)
  if(exact)return exact
  if(key==='road'&&Number.isFinite(road))return {role:'road',x:road,z:0}
  return entities.filter(e=>(e.role===key||e.name===key)&&!e.done&&e.driver==null)
   .sort((x,y)=>distance(a,x)-distance(a,y))[0]
 }
 function begin(id,verb,key,toward){
  const a=actors[id]
  if(!a||![0,1].includes(id))throw Error('Expected actor 0 or 1')
  if(!['goTo','jumpAt','climb','enter'].includes(verb))throw Error('Unknown movement goal')
  const target=resolve(a,key)
  if(!target)throw Error('Unknown or unavailable target')
  if(a.mode!=='foot')throw Error('Actor is not on foot')
  if(verb==='climb'&&target.role!=='ladder'||verb==='enter'&&target.role!=='car')throw Error('Incompatible interaction')
  if(target.role==='player')throw Error('Player is not a destination')
  const aim=toward==null?null:resolve(a,toward)
  if(toward!=null&&(!aim||verb!=='jumpAt'))throw Error('Use a valid direction target with jumpAt')
  const label=target.tag??target.id??(target.role||{x:target.x,z:target.z})
  goals[id]={verb,target,aim,label,status:'walking',age:0,stall:0,retries:0}
  return describe(id)
 }
 function describe(id){
  const g=goals[id]
  if(g)return {verb:g.verb,target:typeof g.label==='object'?{...g.label}:g.label,status:g.status,reason:g.reason}
 }
 function cancel(id){goals[id]=null}
 function update(a,dt){
  const g=goals[a.id]
  if(!g)return null
  const b=g.target
  function stop(reason){
   g.status=reason?'blocked':'arrived';g.reason=reason
   event(a,g.status,b.id);return {}
  }
  if(g.status==='blocked'||g.status==='arrived')return {}
  if((g.age+=dt)>90)return stop('timeout')
  if(g.status==='jumping'){
   if(a.ground)return stop()
   return g.aim?steer(a,g.aim,speed*.15):{}
  }
  if(g.status==='using'){
   if(g.verb==='enter')return a.car===b?stop():stop('car unavailable')
   if(a.mode==='ladder')return {forward:true}
   return a.y>=b.y+b.h-.25?stop():stop('ladder unavailable')
  }
  if(b.driver!=null)return stop('occupied')
  if(b.done&&b.role==='pickup')return stop()
  const anchor=['car','ladder','swing'].includes(b.role)
  function close(p){
   if(b.role==='road')return Math.abs(p.x-b.x)<2.6&&Math.abs(p.z)<24
   if(anchor)return distance(p,b)<(b.role==='car'?2.25:b.role==='ladder'?1.4:2.4)&&interaction({...a,x:p.x,z:p.z})===b
   if(b.name!=='takeoff-marker'&&['solid','platform','decor'].includes(b.role))return Math.abs(p.x-b.x)<=b.w/2+.75&&Math.abs(p.z-b.z)<=b.d/2+.75
   return distance(p,b)<.3
  }
  if(a.ground&&close(a)){
   if(g.verb==='jumpAt'){
    if(a.keys.jump)return {}
    g.status='jumping';return {...(g.aim?steer(a,g.aim,0):{}),jump:true}
   }
   if(g.verb==='climb'||g.verb==='enter'){
    if(a.keys.use)return {}
    g.status='using';return {use:true,forward:g.verb==='climb'}
   }
   if(b.role==='pickup'&&!b.done)return stop('pickup above or below reach')
   return stop()
  }
  if(!g.route||distance(g.lastTarget,b)>.5||g.stall>.65){
   if(g.retries++>=4)return stop('route obstructed')
   const probe={...a}
   g.route=path(a,(p,q)=>{probe.x=p.x;probe.z=p.z;return canMove(probe,q.x,q.z,.28)},close,radii,b)
   if(!g.route)return stop('no walking route')
   g.lastTarget={x:b.x,z:b.z};g.stall=0;g.best=Infinity
  }
  while(g.route.length>1&&distance(a,g.route[0])<.18){g.route.shift();g.best=Infinity}
  const p=g.route[0]||b,d=distance(a,p)
  if(d<g.best-.015){g.best=d;g.stall=0}else g.stall+=dt
  return steer(a,p,speed*.04)
 }
 function steer(a,p,slow){
  const scale=1/Math.max(.0001,distance(a,p),slow)
  const x=(p.x-a.x)*scale,z=(p.z-a.z)*scale
  return {right:Math.max(x,0),left:Math.max(-x,0),back:Math.max(z,0),forward:Math.max(-z,0)}
 }
 function finish(){
  for(const g of goals)if(g&&g.status!=='blocked')g.status=g.target.done?'arrived':'stopped'
 }
 return {begin,describe,cancel,update,finish}
}
