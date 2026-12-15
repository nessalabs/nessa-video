import {directions, grid} from './grid.js'
import {ray} from './sight.js'

const arrows = '^>v<'
const appearance = {
  '.': {text: ''},
  X: {text: '▧', color: '#9caebc', disabled: true},
  O: {text: '◎', color: '#b1efd3'},
  K: {text: '🔑', color: '#ffde78'},
  D: {text: '🔒', color: '#d2bafd'},
  C: {text: '🪙', color: '#ffde78'},
  G: {text: '⚑', color: '#77deac'},
  H: {text: '☠', color: '#ff9d88'},
  S: {text: '⛺', color: '#b3e4ff'},
  F: {text: '✉', color: '#ffc175'},
  T: {text: '📬', color: '#b1efd3'},
}

export function create({map, lives = 1, moves = 0, emit, cue}) {
  const rows = map.split('/')
  const board = grid(rows[0].length, rows.length)
  const tiles = rows.join('').split('')
  const boxes = new Set(), towers = new Map()
  let player = tiles.indexOf('P'), spawn = player
  let health = Number(lives), keys = 0, parcels = 0, turn = 0
  let message = ''
  tiles.forEach((tile, i) => {
    if (arrows.includes(tile)) towers.set(i, arrows.indexOf(tile))
    if (tile === 'B') boxes.add(i)
    if (tile === 'B' || tile === 'P') tiles[i] = '.'
  })
  const solid = i => tiles[i] === 'X' || towers.has(i)
  const cover = {has: i => solid(i) || tiles[i] === 'D' || boxes.has(i)}
  function watched() {
    const beams = new Set()
    for (const [i, facing] of towers) {
      for (const j of ray(board, i, directions[facing], cover)) beams.add(j)
    }
    return beams
  }
  let beams = watched()
  const failed = () => !health || (moves > 0 && turn >= moves)

  function enter(tile) {
    if ('CKDF'.includes(tile)) tiles[player] = '.'
    switch (tile) {
      case 'C': message = 'Coin collected.'; return 'pickup'
      case 'K': keys++; message = 'Key collected.'; return 'key'
      case 'D': keys--; message = 'Door unlocked.'; return 'unlock'
      case 'F': parcels++; message = 'Take the letter to a mailbox.'; return 'take'
      case 'T':
        if (!parcels) {
          message = 'Bring a letter here.'
          return
        }
        parcels--
        message = 'Letter delivered!'
        return 'deliver'
      case 'S': spawn = player; message = 'Checkpoint saved.'; return 'checkpoint'
      case 'G': message = 'Flag reached!'; return 'goal'
    }
  }

  function act(action) {
    if (failed()) return false
    const wait = action === 'use' && towers.size > 0
    const dir = Number.isInteger(action) ? board.directionTo(player, action) : action
    const next = wait ? player : board.step(player, dir)
    if (next < 0 || solid(next)) return false
    if (tiles[next] === 'D' && !keys) {
      message = 'Find a key to unlock the door.'
      return false
    }
    const push = boxes.has(next)
    const dest = push ? board.step(next, dir) : -1
    // Keep the respawn square available while a spare life remains.
    if (push && (dest < 0 || boxes.has(dest) || !'.O'.includes(tiles[dest]) ||
        (dest === spawn && health > 1))) return false

    message = ''
    player = next
    turn++
    let sound = 'click'
    if (tiles[player] === 'H' || beams.has(player)) {
      if (--health) player = spawn
      message = 'Hit! Try another route.'
      sound = 'hit'
      emit('hurt')
    } else if (push) {
      boxes.delete(next)
      boxes.add(dest)
      emit('push')
      sound = 'hit'
      if (tiles[dest] === 'O') {
        message = 'Crate on pad!'
        emit('pad')
        sound = 'chime'
      }
    } else if (!wait) {
      const event = enter(tiles[player])
      if (event) {
        emit(event)
        sound = 'pickup'
      }
    }
    for (const [i, facing] of towers) towers.set(i, (facing + 1) % 4)
    beams = watched()
    cue(beams.has(player) && health ? 'error' : sound)
    return true
  }

  function view() {
    const cells = tiles.map((tile, i) => {
      const lit = beams.has(i)
      if (i === player) return {text: '🤖', selected: true, color: lit || !health ? '#ffa48e' : '#85d9ff'}
      if (towers.has(i)) return {text: '↑→↓←'[towers.get(i)], color: '#ffab71', disabled: true}
      if (boxes.has(i)) return tile === 'O' ? {text: '📦', color: '#77deac', sub: '✓'} :
        {text: '📦', color: '#ffc175'}
      const cell = {...appearance[tile]}
      if (lit) {
        cell.color = '#ffbaba'
        cell.text ||= '×'
      }
      return cell
    })
    const status = !health ? 'Out of lives.' : failed() ? 'Out of moves.' :
      beams.has(player) ? 'Spotted! Step off red now.' : message || 'Move with arrows or tap a neighboring square.'
    const stats = [moves > 0 ? `${moves - turn} ${moves - turn === 1 ? 'move' : 'moves'} left` : `Turn ${turn}`]
    if (lives > 1 || towers.size || tiles.includes('H')) stats.push(`♥ ${health}`)
    if (keys) stats.push(`🔑 ${keys}`)
    if (parcels) stats.push(`✉ ${parcels}`)
    const hint = towers.size ? 'Avoid red. Towers turn clockwise after each step or wait.' :
      boxes.size ? 'Push one crate at a time onto open floor or a green pad.' :
      tiles.includes('D') ? 'Each key opens one locked door.' :
      tiles.includes('T') ? 'Carry letters to a mailbox, one delivery per visit.' :
      tiles.includes('H') ? 'Avoid skulls. Each hit costs a life.' :
      tiles.includes('C') ? 'Step on coins to collect them.' :
      tiles.includes('G') ? 'Step on a green flag to reach it.' : 'Move one square at a time.'
    return {cols: board.cols, cells, player, turn, keys, parcels, lives: health, won: false,
      failed: failed(), use: towers.size ? 'Wait' : undefined, status, hint, progress: stats.join(' · ')}
  }
  return {act, view}
}
