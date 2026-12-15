import {shuffle, turns} from './turns.js'

const points = [1, 2, 4, 6, 9]
const colors = ['#cee8b6', '#83e2db', '#9ccaff', '#cbb1ff', '#ffcd81']

function deal(random) {
  const deck = shuffle([0, 1, 1, 2, 2, 2, 3, 3, 4, 4], random)
  return {hand: deck.splice(0, 4), deck, discard: [], energy: 2}
}

export function create({target, random, cue}) {
  const players = [deal(random), deal(random)]
  const moves = player => {
    const {hand, energy} = players[player]
    return [...hand.flatMap((cost, i) => cost <= energy ? [i] : []), 'use']
  }
  const game = turns({
    target: target || 18, moves,
    play(player, action) {
      const side = players[player]
      const {hand, deck, discard} = side
      let score = 0
      if (action === 'use') {
        discard.push(...hand.splice(0))
        side.energy += 2
      } else {
        const [cost] = hand.splice(action, 1)
        discard.push(cost)
        score = points[cost]
        side.energy += 1 - cost
      }
      while (hand.length < 4) {
        if (!deck.length) deck.push(...shuffle(discard.splice(0), random))
        hand.push(deck.pop())
      }
      cue(player ? 'click' : score ? 'pickup' : 'rustle')
      return score
    },
    choose(options) {
      const {hand} = players[1]
      return options.reduce((best, i) => i !== 'use' && hand[i] > (hand[best] ?? -1) ? i : best, 'use')
    }
  })
  function view() {
    const state = game.state()
    const {hand, energy, deck, discard} = players[0]
    return {
      ...state, cols: 4, energy, deckSize: deck.length, discardSize: discard.length,
      cells: hand.map((cost, i) => ({
        text: String(points[cost]), sub: cost + '⚡', color: cost > energy ? '#c0bfd0' : colors[cost], disabled: !state.legal.includes(i)
      })),
      status: `${energy}⚡ · ${state.turn === 1 ? 'Rival plays…' : 'Rival ' + state.scores[1]}`,
      hint: 'Reach the target first. Pay the ⚡ cost to score and regain 1⚡, or discard all four and redraw.',
      use: state.turn === 0 ? 'Discard +2⚡' : undefined
    }
  }
  return {act: game.act, tick: game.tick, view}
}
