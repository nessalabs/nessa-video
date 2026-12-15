// The ramp, airborne star and checkpoint lie on the parked car's centreline.
export function act(state) {
  const me = state.actors[1]
  if (me.mode === 'foot') {
    if (me.near === 'car') return { use: true, forward: true }
    const car = state.entities.find(e => e.role === 'car')
    if (!car || car.driver != null) return {}
    const dx = car.x - me.x, dz = me.z - car.z
    const len = Math.hypot(dx, dz) || 1
    return { right: Math.max(dx, 0) / len, left: Math.max(-dx, 0) / len,
      forward: Math.max(dz, 0) / len, back: Math.max(-dz, 0) / len }
  }
  if (me.mode !== 'drive') return {}
  const finish = state.entities.find(e => e.role === 'finish')
  // Leave enough braking distance to roll completely through the gate.
  return finish && me.z < finish.z + 2.5 ? { brake: true } : { forward: true }
}
