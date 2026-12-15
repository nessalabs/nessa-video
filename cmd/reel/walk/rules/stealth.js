import { directions, grid } from './grid.js'
import { ray } from './sight.js'

const board = grid(7, 7)
const arrows = ['↑', '→', '↓', '←']
const towers = [10, 22, 26, 38]
const blocked = new Set([...towers, 8, 12, 36, 40, 24])
const exit = 6

export function create({target, random, cue}) {
  const goal = Math.min(3, target || 2)
  const keys = new Set([0, 48, 17].slice(0, goal))
  const facing = towers.map(() => Math.floor(random() * 4))
  let player = 42, turn = 0, won = false, failed = false
  function watched() {
    return new Set(towers.flatMap((origin, i) => ray(board, origin, directions[facing[i]], blocked)))
  }
  let beams = watched()

  // Crossing an active beam trips the alarm. When a tower turns onto you,
  // you have one move to escape before it registers your presence.
  function act(action) {
    if (won || failed) return false
    const direction = Number.isInteger(action) ? board.directionTo(player, action) : action
    const next = action === 'use' ? player : board.step(player, direction)
    if (next < 0 || blocked.has(next) || (next === exit && keys.size)) return false
    player = next
    turn++
    if (beams.has(player)) {
      failed = true
      return true
    }
    won = player === exit
    if (!won) {
      const pickup = keys.delete(player)
      for (let i = 0; i < towers.length; i++) facing[i] = (facing[i] + 1) % 4
      beams = watched()
      cue(beams.has(player) ? 'error' : pickup ? 'pickup' : 'click')
    }
    return true
  }

  function view() {
    const alert = failed ? 'caught' : beams.has(player) ? 'exposed' : 'clear'
    const cells = Array.from({length: 49}, (_, i) => {
      const tower = towers.indexOf(i)
      if (tower >= 0) return {text: arrows[facing[tower]], color: '#ffab71', disabled: true}
      if (blocked.has(i)) return {text: '▦', color: '#9baebe', disabled: true}
      const lit = beams.has(i)
      if (i === player) return {text: '◆', selected: true, color: lit ? '#ffa48e' : '#79e1e5'}
      const color = lit ? '#ffbaba' : i === exit ? '#97e5ae' : keys.has(i) ? '#ffde78' : undefined
      if (i === exit) return {text: keys.size ? '🔒' : '⚑', color, disabled: !!keys.size}
      return {text: keys.has(i) ? '🔑' : lit ? '×' : '', color}
    })
    const status = failed ? 'Alarm triggered!' : won ? 'Escaped unseen!' : alert === 'exposed'
      ? 'Spotted! Step off red now.' : keys.size ? 'Collect the gold keys.' : 'Reach the green flag.'
    return {cols: 7, cells, status, alert, turn, player, won, failed, use: 'Wait',
      points: goal - keys.size, progress: `${goal - keys.size} / ${goal} keys`,
      hint: 'Move one square or wait. Avoid red. Towers turn clockwise each turn.'}
  }
  return {act, view}
}
