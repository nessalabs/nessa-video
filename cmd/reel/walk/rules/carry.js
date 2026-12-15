import { grid } from './grid.js'

const {cols, rows, step, directionTo} = grid(7, 5)
const red = 2

// Two blue runners against a single defender. The ball is always with one runner.
export function create({target, random, cue}) {
  target ||= 3
  const score = [0, 0]
  let positions, active, owner, message
  const over = () => score.includes(target)
  function kickoff(side) {
    const north = random() < .5
    positions = north ? [8, 23, 19] : [22, 9, 19]
    active = 0
    owner = side
  }
  kickoff(0)
  message = 'Blue starts. Carry the ball right.'

  function goal() {
    const side = owner === red ? 1 : 0
    if (positions[owner] % cols !== (side ? 0 : cols - 1)) return false
    score[side]++
    message = side ? 'Red scores!' : 'Blue scores!'
    if (!over()) {
      kickoff(side ? 0 : red)
      message += side ? ' Blue starts.' : ' Red starts.'
      cue('chime')
    }
    return true
  }

  function tackle(blue) {
    ;[positions[blue], positions[red]] = [positions[red], positions[blue]]
    owner = owner === red ? blue : red
    active = blue
    message = owner === red ? 'Red stole the ball!' : 'You won it back!'
    cue('hit')
  }

  function defend() {
    const from = positions[red]
    const runner = positions[active]
    let direction = 'left'
    if (owner !== red) {
      if (Math.floor(from / cols) !== Math.floor(runner / cols)) direction = from < runner ? 'down' : 'up'
      else direction = from % cols < runner % cols ? 'right' : 'left'
    }
    const to = step(from, direction)
    const blue = positions.indexOf(to)
    if (blue < 0) positions[red] = to
    else if (owner === red || owner === blue) tackle(blue)
    // An off-ball teammate can screen the defender.
    goal()
  }

  function act(action) {
    if (over()) return false
    const from = positions[active]
    if (action === 'use' || action === positions[1 - active]) {
      active = 1 - active
      if (owner !== red) owner = active
      message = owner === red ? 'Switched runners.' : 'Pass complete.'
      cue('select')
    } else {
      const to = step(from, Number.isInteger(action) ? directionTo(from, action) : action)
      if (to < 0 || to === positions[1 - active]) return false
      if (to === positions[red]) {
        tackle(active)
        goal()
        return true
      }
      positions[active] = to
      message = owner === red ? 'Intercept red before the left edge.' : 'Carry right or pass to your teammate.'
      cue('click')
    }
    if (!goal()) defend()
    return true
  }

  function view() {
    const cells = Array.from({length: cols * rows}, (_, i) => {
      const player = positions.indexOf(i)
      if (player >= 0) return {
        text: owner === player ? '⚽' : player === red ? '◆' : '▲',
        sub: player === red ? 'Red' : player === active ? 'You' : 'Mate',
        selected: player === active, color: player === red ? '#ff9d88' : '#8bd6ff'
      }
      if (i % cols === 0) return {text:'←', color:'#ffd3bf'}
      if (i % cols === cols - 1) return {text:'→', color:'#bae7fc'}
      return {text:'', color:i % 2 ? '#d6edbc' : '#c5e4b0'}
    })
    return {cols, cells, status:message, hint:'Step or tap next door. Meet red to swap possession.',
      points: score[0], progress:`Blue ${score[0]} · Red ${score[1]} / ${target}`,
      use:owner === red ? 'Switch' : 'Pass', won:score[0] === target, failed:score[1] === target,
      positions:[...positions], active, owner, score:[...score]}
  }
  return {act, view}
}
