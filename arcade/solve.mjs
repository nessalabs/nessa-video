// Reel grid boards, default one life. A lower-case b represents a box on O.
const arrows = '^>v<'
const actions = ['up', 'right', 'down', 'left', 'use']
const limit = 16384

// A box or door still shields its square on the turn it moves or unlocks.
function watched(cells, at, steps, phase) {
  if ('DBb'.includes(cells[at])) return false
  for (let d = 0; d < 4; d++) {
    let i = at + steps[d]
    while ('.OCKFGHST'.includes(cells[i])) i += steps[d]
    if (cells[i] === arrows[(d + 6 - phase) % 4]) return true
  }
  return false
}

function replace(cells, i, tile) {
  return cells.slice(0, i) + tile + cells.slice(i + 1)
}

// Shortest damage-free route. [] means invalid, unreachable or over budget.
export function solve(map, goal = 'goal') {
  if (typeof map !== 'string' || map.length > 89 || !['goal','pad','deliver'].includes(goal)) return []
  const rows = map.split('/')
  const width = rows[0].length
  if (rows.length > 9 || width > 9 || rows.some(r => r.length !== width || !/^[.PXOBKDCGHSFT^>v<]+$/.test(r))) return []
  if (map.split('P').length !== 2) return []

  const stride = width + 2
  const border = 'X'.repeat(stride)
  const board = border + rows.map(r => 'X' + r + 'X').join('') + border
  const towers = /[<>^v]/.test(board)
  const steps = [-stride, 1, stride, -1]
  if (towers) steps.push(0)
  const start = {at: board.indexOf('P'), cells: board.replace('P','.'), keys: 0, mail: 0, phase: 0}
  const id = s => [s.at, s.cells, s.keys, s.mail, s.phase].join(',')
  const seen = new Set([id(start)])
  const queue = [start]
  for (let i = 0; i < queue.length; i++) {
    const prev = queue[i]
    for (const [d, step] of steps.entries()) {
      const at = prev.at + step
      let {cells, keys, mail, phase} = prev
      const tile = cells[at]
      if ('XH^>v<'.includes(tile) || (tile === 'D' && !keys)) continue
      if (towers && watched(cells, at, steps, phase)) continue
      let event
      if (tile === 'B' || tile === 'b') {
        const dest = at + step
        if (!'.O'.includes(cells[dest])) continue
        if (cells[dest] === 'O') event = 'pad'
        cells = replace(cells, at, tile === 'b' ? 'O' : '.')
        cells = replace(cells, dest, event === 'pad' ? 'b' : 'B')
      } else if (step) {
        if ('CKDF'.includes(tile)) cells = replace(cells, at, '.')
        if (tile === 'K') keys++
        if (tile === 'D') keys--
        if (tile === 'F') mail++
        if (tile === 'T' && mail) {
          mail--
          event = 'deliver'
        }
        if (tile === 'G' && !/[CKD]/.test(cells)) event = 'goal'
      }
      if (event === goal) {
        const path = [actions[d]]
        for (let node = prev; node.prev; node = node.prev) path.push(node.action)
        return path.reverse()
      }
      const next = {at, cells, keys, mail, phase: towers ? (phase + 1) % 4 : 0, prev, action: actions[d]}
      const key = id(next)
      if (seen.has(key)) continue
      if (queue.length >= limit) return []
      seen.add(key)
      queue.push(next)
    }
  }
  return []
}
