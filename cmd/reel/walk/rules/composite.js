import {create as pieces} from './pieces.js'

const directional = new Set(['grid', 'boxes', 'stealth', 'carry', 'waves', 'delivery', 'rhythm'])

function enough(counters, amount) {
  if (!amount) return true
  return amount.split(',').every(item => {
    const [key, value] = item.split(':')
    return counters[key] >= Number(value)
  })
}

function change(counters, amount, sign) {
  if (!amount) return true
  const [key, value] = amount.split(':')
  counters[key] += sign * Number(value)
  return Number.isSafeInteger(counters[key]) && counters[key] >= 0
}

export function compose(parts, presets) {
  const ofType = type => parts.filter(part => part.type === type)
  const rules = ofType('when')
  const guards = new Map(ofType('guard').map(g => [g.name, g.need]))
  const actions = new Map(ofType('action').map(rule => [rule.name, rule]))

  return function create({seed, random, cue, beat}) {
    const boards = new Map(ofType('board').map(spec => [spec.name, {spec}]))
    let counters = Object.fromEntries(ofType('counter').map(c => [c.name, Number(c.start || 0)]))
    const events = []
    const timers = ofType('timer').map(rule => ({rule, period:Number(rule.every), count:1}))
    let elapsed = 0
    let active, reason = '', won = false, failed = false

    function open(board) {
      if (!board.game) {
        const {kind, name, target, map, lives, moves} = board.spec
        board.game = kind === 'grid'
          ? pieces({map, lives:Number(lives || 1), moves:Number(moves || 0), cue,
              emit:event => emit(name + '.' + event)})
          : presets[kind]({seed, random, cue, beat, target:Number(target || 0)})
        board.state = board.game.view()
        board.best = board.state.points || 0
      }
      active = board
    }
    open(boards.values().next().value)

    function cost(board) {
      return board.game ? '' : board.spec.cost || ''
    }

    // Stage the whole effect, including first entry, before committing anything.
    function apply(rule) {
      const next = {...counters}
      const destination = boards.get(rule.open)
      if (!enough(next, rule.need)) return 'Requires ' + rule.need
      if (!change(next, rule.spend, -1)) return 'Requires ' + rule.spend
      if (!change(next, rule.add, 1)) return 'Counter limit reached'
      if (destination && !change(next, cost(destination), -1)) return 'Requires ' + cost(destination)
      counters = next
      if (destination) open(destination)
      if (rule.cue) cue(rule.cue)
      won = rule.win === 'true'
      failed = rule.fail === 'true'
      return ''
    }

    function emit(event) {
      if (won || failed) return
      events.push(event)
      if (events.length > 12) events.shift()
      for (const rule of rules) {
        if (rule.name === event) apply(rule)
        if (won || failed) break
      }
    }

    function refresh(board, moved) {
      // Effects can switch boards mid-action. Attribute all events to their source.
      const {name, kind} = board.spec
      const state = board.state = board.game.view()
      if (moved) emit(name + '.move')
      if (kind !== 'grid') {
        while (board.best < state.points && !won && !failed) {
          board.best++
          emit(name + '.point')
        }
      }
      if (state.won) emit(name + '.win')
      else if (state.failed) emit(name + '.fail')
    }

    function act(action) {
      reason = ''
      if (won || failed || action === 'undo') return false
      if (typeof action === 'string' && action.startsWith('do:')) {
        const rule = actions.get(action.slice(3))
        reason = rule ? apply(rule) : 'Unknown action'
        return !reason
      }
      if (typeof action === 'string' && action.startsWith('open:')) {
        const name = action.slice(5)
        if (!boards.has(name)) reason = 'Unknown board'
        else if (active.spec.name === name) reason = 'Already here'
        else reason = apply({open:name})
        return !reason
      }
      const board = active
      if (board.state.won || board.state.failed) return false
      const accepted = board.game.act(action) !== false
      refresh(board, accepted)
      return accepted
    }

    function advanceBoards(dt) {
      // A board opened by this tick did not participate in the elapsed interval.
      const running = [...boards.values()].filter(b => b.game?.tick && !b.state.won && !b.state.failed)
      for (const board of running) {
        if (won || failed) break
        board.game.tick(dt)
        refresh(board, false)
      }
    }

    function tick(dt) {
      if (!Number.isFinite(dt) || dt <= 0) return
      const end = elapsed + dt
      // Tick boards up to each timer boundary. Ties resolve in declaration order.
      while (elapsed < end && !won && !failed) {
        const due = Math.min(...timers.map(t => t.period * t.count))
        const next = Math.min(end, due)
        if (next > elapsed) advanceBoards(next - elapsed)
        elapsed = next
        for (const timer of timers) {
          if (won || failed) break
          if (timer.period * timer.count <= elapsed + 1e-9) {
            timer.count++
            apply(timer.rule)
          }
        }
      }
    }

    function view() {
      return {...active.state, active:active.spec.name, directions:directional.has(active.spec.kind),
        hint:active.spec.hint || active.state.hint, actions:[...actions.keys()],
        won, failed, undo:false, reason, counters:{...counters}, events:[...events],
        boards:[...boards.values()].map(board => ({
          name:board.spec.name, active:board === active, cost:cost(board),
          locked:!enough(counters, cost(board)), won:!!board.state?.won, failed:!!board.state?.failed
        }))}
    }
    return {act, tick, view, emit, allows:event => enough(counters, guards.get(event))}
  }
}
