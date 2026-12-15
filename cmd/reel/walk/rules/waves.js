import {directions, grid} from './grid.js'
import {ray} from './sight.js'
import {schedule} from './schedule.js'

const board = grid(7, 7)
const walls = new Set([16, 18, 30, 32])
const arrows = ['↑', '→', '↓', '←']

export function create({target, random, cue}) {
  const goal = target || 3
  let sparks = [], player = 24, lives = 3, cooldown = 0, time = 0
  function spawn(n) {
    const dir = Math.floor(random() * 4)
    const lane = n ? Math.floor(random() * 7) : dir % 2 ? Math.floor(player / 7) : player % 7
    const pos = [42 + lane, lane * 7, lane, lane * 7 + 6][dir]
    if (pos === player || sparks.some(s => s.pos === pos)) return false
    sparks.push({pos, dir})
    return true
  }
  // Leave seven beats for the last sparks to leave the board.
  const waves = schedule({rounds: goal, beats: 12, cap: 6, spawn,
    count: (round, beat) => beat >= 5 ? 0 : 1 + Number(beat <= round) + Number(round >= 2)})
  function collide() {
    const remaining = sparks.filter(s => s.pos !== player)
    if (remaining.length < sparks.length) {
      sparks = remaining
      lives--
      cue('hit')
    }
  }
  function tick(dt) {
    if (!Number.isFinite(dt) || dt <= 0) return
    time += dt
    while (time >= 0.9 - 1e-9 && lives && !waves.state().done) {
      time -= 0.9
      cooldown = Math.max(0, cooldown - 1)
      for (const s of sparks) s.pos = board.step(s.pos, directions[s.dir])
      sparks = sparks.filter(s => s.pos >= 0 && !walls.has(s.pos))
      collide()
      if (!lives) break
      waves.advance(sparks.length)
      if (!waves.state().beat && !waves.state().done) cue('chime')
    }
  }
  function act(action) {
    if (!lives || waves.state().done) return false
    if (action === 'use') {
      if (cooldown) return false
      const pulse = new Set(directions.flatMap(d => ray(board, player, d, walls)))
      sparks = sparks.filter(s => !pulse.has(s.pos))
      cooldown = 5
      cue('boost')
      return true
    }
    const direction = Number.isInteger(action) ? board.directionTo(player, action) : action
    const next = board.step(player, direction)
    if (next < 0 || walls.has(next)) return false
    player = next
    collide()
    return true
  }
  function view() {
    const {cleared, beat, cap, done} = waves.state()
    const cells = Array.from({length: 49}, (_, i) => {
      if (i === player) return {text: '◆', selected: true, color: '#79e1e5'}
      if (walls.has(i)) return {text: '▦', color: '#9baebe', disabled: true}
      const here = sparks.filter(s => s.pos === i)
      if (here.length) return {text: here.map(s => arrows[s.dir]).join(''), color: '#ff9b81'}
      return {text: ''}
    })
    return {cols: 7, cells, player, lives, cooldown, cap, beat, cleared,
      sparks: sparks.map(({pos, dir}) => ({pos, direction: directions[dir]})),
      status: done ? 'All clear!' : !lives ? 'Out of hearts!' : `Wave ${cleared + 1} · ${'♥'.repeat(lives)} · ${12 - beat} beats left`,
      points: cleared, progress: `${cleared} / ${goal} waves`, won: done, failed: !lives,
      use: cooldown ? `Pulse (${cooldown})` : 'Pulse',
      hint: 'Dodge arrows. Pulse clears your row and column up to walls.'}
  }
  return {act, tick, view}
}
