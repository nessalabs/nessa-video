import {shuffle, turns} from './turns.js'
import {directions, grid} from './grid.js'

const {step} = grid(5, 5)

export function create({target, random, cue}) {
  const points = [0, ...shuffle(Array.from({length: 23}, (_, i) => i < 9 ? 1 : i < 17 ? 2 : 3), random), 0]
  const owner = Array(25).fill(null)
  owner[0] = 0
  owner[24] = 1
  const moves = player => owner.flatMap((tile, i) =>
    tile === null && directions.some(d => owner[step(i, d)] === player) ? [i] : [])
  const game = turns({
    target: target || 15, moves,
    play(player, i) {
      owner[i] = player
      cue(player ? 'click' : 'pickup')
      return points[i]
    },
    choose(options) {
      // Alternate between scoring and pushing toward the opposing corner.
      if (owner.filter(tile => tile === 1).length % 2 === 0) return options[0]
      return options.reduce((a, b) => points[b] > points[a] ? b : a)
    }
  })
  function view() {
    const state = game.state()
    return {
      ...state, cols: 5,
      cells: owner.map((player, i) => player === null
        ? {text: String(points[i]), disabled: !state.legal.includes(i),
          color: state.legal.includes(i) ? '#ffe389' : '#e6e2d7'}
        : {text: player ? '◆' : '●', disabled: true, color: player ? '#ffab99' : '#73dbeb'}),
      status: `${state.turn === 1 ? 'Coral moves…' : 'Blue ● ' + state.scores[0]} · Coral ◆ ${state.scores[1]}`,
      hint: 'Claim gold tiles beside blue. Reach the target first or lead when the board fills.'
    }
  }
  return {act: game.act, tick: game.tick, view}
}
