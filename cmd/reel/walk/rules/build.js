import { wallet } from './economy.js'
import { grid, directions } from './grid.js'

const board = grid(6,6), {cols} = board
const plans = [
  { name:'Hut', text:'🏠', cost:1, width:1, height:1, color:'#ffe29a' },
  { name:'Barn ↓', text:'🏡', cost:2, width:1, height:2, color:'#ffb994' },
  { name:'Barn →', text:'🏡', cost:2, width:2, height:1, color:'#ffb994' },
]

// The anchor is always the top left square. Never wrap across row edges.
export function footprint(anchor, width, height, cols, rows) {
  if (!Number.isInteger(anchor) || anchor < 0 || anchor % cols + width > cols ||
      Math.floor(anchor / cols) + height > rows) return []
  return Array.from({length:width * height}, (_, i) => anchor + i % width + Math.floor(i / width) * cols)
}

export function create({target, random, cue}) {
  const goal = Math.min(12, target || 3), funds = wallet(goal * 2 - 1)
  const rocks = new Set([random() < .5 ? 0 : 5, random() < .5 ? 30 : 35])
  const occupied = new Set([14]), buildings = []
  let plan = 0, cursor = 14
  const won = () => buildings.length >= goal
  const hasHut = () => buildings.some(b => b.plan === 0)
  function site(i) {
    const {width,height,cost} = plans[plan]
    if (cost > funds.balance) return []
    const tiles = footprint(i,width,height,cols,cols)
    if (tiles.some(t => rocks.has(t) || occupied.has(t))) return []
    const connected = tiles.some(t => directions.some(d => occupied.has(board.step(t,d))))
    return connected ? tiles : []
  }

  function act(action) {
    if (won()) return false
    if (action === 'undo') {
      if (!buildings.length) return false
      const last = buildings.pop()
      plan = last.plan
      cursor = buildings.at(-1)?.tiles[0] ?? 14
      last.tiles.forEach(t => occupied.delete(t))
      funds.refund(plans[plan].cost)
      cue('rustle')
      return true
    }
    if (action === 'use') {
      if (funds.balance < 2) return false
      plan = (plan + 1) % plans.length
      if (!plan && hasHut()) plan = 1
      cue('select')
      return true
    }
    const i = Number.isInteger(action) ? action : board.step(cursor,action)
    const tiles = site(i)
    if (!tiles.length || !funds.spend(plans[plan].cost)) return false
    buildings.push({plan,tiles})
    tiles.forEach(t => occupied.add(t))
    cursor = i
    if (!plan && !won()) plan = 1
    if (funds.balance === 1) plan = 0
    cue('pickup')
    return true
  }

  function view() {
    const cells = Array.from({length:cols*cols}, (_,i) => {
      if (rocks.has(i)) return {text:'🪨',color:'#bacac6',disabled:true}
      if (i === 14) return {text:'🏰',color:'#a8ceff',disabled:true}
      const valid = !!site(i).length
      return {text:valid ? '+' : '·',color:valid ? '#9ce5ac' : '#e0ebcf', disabled:!valid}
    })
    buildings.forEach(({plan,tiles}) => {
      const {text,color} = plans[plan]
      tiles.forEach((t,j) => {
        cells[t] = {text:j ? (plan === 1 ? '↑' : '←') : text, color, disabled:true, selected:t === cursor}
      })
    })
    const piece = plans[plan]
    return {
      cols, cells, won:won(), undo:!!buildings.length && !won(), use:funds.balance >= 2 ? 'Switch plan' : undefined,
      status:'$' + funds.balance + ' left · ' + piece.name + ' $' + piece.cost,
      hint:'Tap + to extend town. One hut allowed. Switch plans to turn barns.',
      points: buildings.length, progress:buildings.length + ' / ' + goal, balance:funds.balance,
      plan:{...piece}, buildings:buildings.map(b => [...b.tiles]),
    }
  }
  return { act, view }
}
