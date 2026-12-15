// A legal move spends one turn. Both players use the same move validator.
export function turns({moves, play, choose, target}) {
  const scores = [0, 0]
  let turn = 0, delay = 0, winner = null
  function advance(action) {
    if (winner !== null || !moves(turn).includes(action)) return false
    scores[turn] += play(turn, action)
    if (scores[turn] >= target) winner = turn
    else if (moves(1 - turn).length) turn = 1 - turn
    else if (!moves(turn).length) winner = scores[0] > scores[1] ? 0 : 1
    delay = 0.4
    return true
  }
  return {
    act: action => turn === 0 && advance(action),
    tick(dt) {
      if (turn === 1 && winner === null && (delay -= dt) <= 0) advance(choose(moves(turn)))
    },
    state() {
      return {
        won: winner === 0, failed: winner === 1,
        scores: [...scores], points: scores[0], progress: `${scores[0]} / ${target}`,
        turn: winner === null ? turn : null,
        legal: winner === null && turn === 0 ? moves(0) : []
      }
    }
  }
}

export function shuffle(items, random) {
  for (let i = items.length - 1; i > 0; --i) {
    const j = Math.floor(random() * (i + 1))
    ;[items[i], items[j]] = [items[j], items[i]]
  }
  return items
}
