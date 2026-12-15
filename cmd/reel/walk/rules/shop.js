import { wallet } from './economy.js'

const stalls = [
  { text:'🐝', color:'#ffdf86', cost:2, yield:1, period:1 },
  { text:'🍎', color:'#ffac93', cost:4, yield:3, period:2 },
  { text:'🥧', color:'#f5cb95', cost:6, yield:8, period:3 },
  { text:'🌿', color:'#a2e1ad', cost:3, yield:2, period:2 },
  { text:'🥛', color:'#afe3fa', cost:5, yield:4, period:2 },
  { text:'🍰', color:'#efc7ed', cost:9, yield:9, period:2 },
]

export function create({target, cue}) {
  const goal = target || 10, till = wallet(6)
  const timers = stalls.map(() => null)
  let cursor = 0
  const won = () => till.earned >= goal

  function act(action) {
    if (won()) return false
    const offset = {left:-1, right:1, up:-3, down:3}[action]
    if (typeof offset === 'number') {
      cursor = (cursor + offset + stalls.length) % stalls.length
      cue('select')
      return true
    }
    const i = action === 'use' ? cursor : action
    if (!Number.isInteger(i) || !stalls[i] || timers[i] !== null || !till.spend(stalls[i].cost)) return false
    timers[i] = 0
    cursor = i
    cue('pickup')
    return true
  }

  function tick(dt) {
    if (won() || !Number.isFinite(dt) || dt <= 0) return
    let payout = 0
    stalls.forEach((stall, i) => {
      if (timers[i] === null) return
      timers[i] += dt
      const cycles = Math.floor((timers[i] + 1e-9) / stall.period)
      timers[i] -= cycles * stall.period
      payout += cycles * stall.yield
    })
    if (payout && till.receive(payout)) cue('chime')
  }

  function view() {
    const cells = stalls.map(({text,color,cost,yield:amount,period}, i) => {
      const active = timers[i] !== null
      const sub = active ? '+' + amount + ' in ' + Math.ceil(period - Math.max(0,timers[i])) + 's'
        : '$' + cost + ' · +' + amount + '/' + period + 's'
      return { text, color, sub, selected:cursor === i, disabled:active || cost > till.balance }
    })
    return {
      cols:3, cells, won:won(), use:'Buy stall',
      status:'$' + till.balance + ' on hand · ' + timers.filter(t => t !== null).length + ' open',
      hint:'Buy stalls to earn automatically. Reinvest to grow faster.',
      points: till.earned, progress:'$' + till.earned + ' / ' + goal, balance:till.balance, earned:till.earned,
      stalls:stalls.map((stall,i) => ({...stall, active:timers[i] !== null})),
    }
  }
  return { act, tick, view }
}
