import {compose} from './composite.js'
import {presets} from './presets.js'
import {runRules} from './run.js'

// The host supplies world movement and events. A board takes over input while
// the shared clock keeps running, including timers and background production.
const world = {type:'board', name:'world', kind:'world'}
const registry = {...presets, world:() => ({act:() => false, view:() => ({})})}

export function worldRules(config, cue = () => {}, beat, ownClock = true) {
  if (!config.Parts?.length) return null
  const create = compose([{...world, hint:config.Hint}, ...config.Parts], registry)
  const session = runRules({Rules:'compose', Seed:config.Seed, Deadline:ownClock ? config.Deadline : 0},
    create, cue, beat, ownClock ? cue : null)
  let time = 0
  function start() { session.start(time) }
  function tick(dt) {
    if (!Number.isFinite(dt) || dt <= 0) return
    // Traversal gates ticks on its own start and owns the deadline and result cues.
    if (!ownClock) start()
    if (!session.current.started) return
    time += dt
    session.update(time)
  }
  return {
    start, tick,
    allows:type => session.allows('world.' + type),
    emit(type) { session.emit('world.' + type, time) },
    act(command) { return session.act(command, time) },
    reset() { time = 0; session.reset() },
    view:session.observe,
    get won() { return session.current.won },
    get failed() { return session.current.failed },
    get paused() {
      const {active, won, failed} = session.current
      return active !== 'world' || won || failed
    }
  }
}
