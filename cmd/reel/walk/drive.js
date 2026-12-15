// Metres, seconds and radians. Heading zero faces +Z. Positive steer is left.
// The same fixed-step bicycle model handles player, agent and catalog inputs.
export const handling=Object.freeze({
 acceleration:9, reverseAcceleration:5, coast:2.1, brake:17,
 response:9, shiftDelay:.18, maxSteer:.56, turnRate:1.55, lateralGrip:13
})
const axis=n=>Number.isFinite(n)?Math.max(-1,Math.min(1,n)):0
export function drive(v,gas,steer,brake,dt,limit,wheelbase=2.5,h=handling){
 gas=axis(gas);steer=axis(steer)
 const speed=Math.abs(v.speed), direction=Math.sign(v.speed)
 const opposing=gas*v.speed<0
 if(!gas||brake||gas>0)v.reverseDelay=0
 if(brake||opposing||!gas){
  const drag=brake?h.brake:opposing?h.brake*Math.abs(gas):h.coast+.006*speed*speed
  v.speed=direction*Math.max(0,speed-drag*dt)
  if(!brake&&opposing&&gas<0&&!v.speed)v.reverseDelay=h.shiftDelay
 }else if(v.reverseDelay>0){
  v.reverseDelay=Math.max(0,v.reverseDelay-dt)
 }else{
  const cap=gas<0?Math.min(8,limit*.45):limit
  const accel=gas<0?h.reverseAcceleration:h.acceleration
  v.speed=Math.sign(gas)*Math.min(cap,speed+Math.abs(gas)*accel*(1-.45*(speed/cap)**2)*dt)
 }
 // Preserve parking lock, then progressively limit yaw and lateral acceleration.
 // Smooth the input before scaling so accelerating never carries full lock forward.
 const lock=Math.atan(Math.tan(h.maxSteer)*Math.min(1,wheelbase/2.5))
 const target=steer*lock
 const rate=!steer||steer*v.steer<0?h.response*1.8:h.response
 v.steer+=(target-v.steer)*(-Math.expm1(-rate*dt))
 const distance=v.speed*dt
 const curvature=Math.tan(v.steer)/wheelbase
 const turn=curvature*distance
 const fraction=Math.abs(curvature*v.speed)
 const delta=turn/Math.hypot(1,fraction/h.turnRate,fraction*Math.abs(v.speed)/h.lateralGrip)
 v.x+=Math.sin(v.yaw+delta/2)*distance
 v.z+=Math.cos(v.yaw+delta/2)*distance
 v.yaw+=delta
}

// Only these bounded settings are accepted from browser storage or a peer.
export const tuningFields=[
 ['acceleration','Acceleration',5,13,.5,'m/s²'],
 ['brake','Braking',10,24,1,'m/s²'],
 ['coast','Coasting drag',.5,4,.1,'m/s²'],
 ['maxSteer','Steering lock',.34,.74,.02,'rad'],
 ['response','Steering response',4,16,1,'/s'],
 ['lateralGrip','Cornering grip',8,20,1,'m/s²']
]
export function tuneDrive(values){
 const profile={...handling}
 for(const [key,,lo,hi] of tuningFields){
  const v=values?.[key]
  if(Number.isFinite(v))profile[key]=Math.max(lo,Math.min(hi,v))
 }
 return profile
}
