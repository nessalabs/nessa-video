// One fixed-step controller. Hosts resolve horizontal contacts and supply floor height.
export function resetMoves(p){
 p.moveState={cooldown:0,burst:0}
 p.vy=0
 p.flying=p.gliding=false
}
export function moveStep(config,p,input,dt,emit,floor=0,f=config.Abilities?.flight){
 const moves=config.Moves
 if(!p.moveState)resetMoves(p)
 const s=p.moveState
 const grounded=p.y<=floor+1e-5&&p.vy<=0&&!p.flying
 const toggle=input.toggle&&!s.toggle&&moves.includes('flight')
 const jump=input.jump&&!s.jump&&moves.includes('jump')
 const dash=input.dash&&!s.dash&&moves.includes('dash')
 const moving=!!(input.x||input.z)
 s.jump=!!input.jump;s.toggle=!!input.toggle;s.dash=!!input.dash
 s.cooldown=Math.max(0,s.cooldown-dt)
 s.burst=Math.max(0,s.burst-dt)
 const gravity=config.Gravity||16
 if(toggle){
  p.flying=!p.flying
  p.vy=0
  if(p.flying)emit('takeoff')
 }
 if(p.flying){
  const rise=Math.max(-1,Math.min(1,Number(input.rise)||0))
  const minimum=floor+.85
  p.y=Math.min(Math.max(minimum,f?.ceiling?.[0]??9),
    Math.max(Math.min(p.y,minimum),p.y+(p.y<minimum?1:rise)*(f?.climb?.[0]??6)*dt))
  p.gliding=false
 }else{
  if(jump&&grounded){
   p.vy=Math.sqrt(2*gravity*(config.Jump||1.56))
   emit('jump')
  }
  const glide=!!input.glide&&p.vy<0&&!grounded&&moves.includes('glide')
  if(glide&&!p.gliding)emit('glide')
  p.gliding=glide
  if(glide){
   const sink=config.Glide||2.4
   p.vy=(p.vy+sink)*Math.exp(-gravity*dt/sink)-sink
  }else p.vy-=gravity*dt
  p.y+=p.vy*dt
 }
 p.ground=!p.flying&&p.y<=floor&&p.vy<=0
 if(p.ground){
  p.y=floor;p.vy=0;p.gliding=false
  if(!grounded)emit('land')
 }
 if(moving&&!s.moving)emit('move')
 s.moving=moving
 if(dash&&moving&&s.cooldown<=0){
  s.burst=.17;s.cooldown=.8
  emit('dash')
 }
 const speed=p.flying?(f?.speed?.[0]??11):config.Speed
 return speed*(s.burst>0?2.5:1)
}
