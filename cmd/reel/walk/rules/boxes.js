import {grid} from './grid.js'

const room = [
  '########',
  '#  #.  #',
  '#. $   #',
  '# # $  #',
  '#   @# #',
  '#   $ .#',
  '# #    #',
  '########',
]
const {cols, step, directionTo} = grid(room[0].length, room.length)

export function create({seed, target, cue}) {
  const tiles = room.flatMap(line => seed % 2 ? [...line] : [...line].reverse())
  const boxes = new Set(tiles.flatMap((t, i) => t === '$' ? [i] : []))
  const goal = Math.min(target || boxes.size, boxes.size)
  let player = tiles.indexOf('@')
  const history = []
  const parked = () => [...boxes].filter(i => tiles[i] === '.').length

  function act(action) {
    if (parked() >= goal) return false
    if (action === 'undo') {
      if (!history.length) return false
      const {from, push} = history.pop()
      if (push !== undefined) {
        boxes.delete(push)
        boxes.add(player)
      }
      player = from
      cue('rustle')
      return true
    }
    const dir = Number.isInteger(action) ? directionTo(player, action) : action
    const next = step(player, dir)
    if (next < 0 || tiles[next] === '#') return false
    const push = boxes.has(next) ? step(next, dir) : undefined
    if (push !== undefined && (push < 0 || tiles[push] === '#' || boxes.has(push))) return false

    history.push({from: player, push})
    if (history.length > 256) history.shift()
    if (push !== undefined) {
      boxes.delete(next)
      boxes.add(push)
    }
    player = next
    cue(push === undefined ? 'click' : tiles[push] === '.' ? 'chime' : 'hit')
    return true
  }

  function view() {
    const count = parked()
    const cells = tiles.map((tile, i) => {
      if (tile === '#') return {text: '▧', color: '#9caebc', disabled: true}
      const dock = tile === '.'
      if (i === player) return {text: '🤖', color: '#85d9ff', sub: dock ? 'Dock' : 'You'}
      if (boxes.has(i)) return dock ? {text: '📦', color: '#77deac', sub: '✓'} :
        {text: '📦', color: '#ffc175'}
      return dock ? {text: '◎', color: '#b1efd3'} : {text: ''}
    })
    return {
      cols, cells, player, won: count >= goal, undo: history.length > 0,
      status: count >= goal ? 'Shipment ready!' : `Push ${goal - count} more to the green docks.`,
      hint: 'Use arrows or tap a neighboring square. Push one crate at a time.',
      points: count, progress: `${count} / ${goal}`,
    }
  }
  return {act, view}
}
