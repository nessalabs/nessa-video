import {grid} from './grid.js'

const board = grid(6, 6)
const {cols, rows, step, directionTo, valid} = board
const gems = [
  {text: '◆', color: '#88d7fa'},
  {text: '★', color: '#ffdb72'},
  {text: '♥', color: '#ff97aa'},
  {text: '♣', color: '#8ce0b2'},
  {text: '☾', color: '#c8acfa'},
]

// Overlapping triples in long runs and intersections score each gem once.
export function matches(tiles) {
  const hits = new Set()
  for (let i = 0; i < tiles.length; i++) {
    for (const d of ['right', 'down']) {
      const j = step(i, d), k = step(j, d)
      if (k >= 0 && tiles[i] === tiles[j] && tiles[i] === tiles[k]) {
        hits.add(i).add(j).add(k)
      }
    }
  }
  return hits
}

function swap(tiles, a, b) {
  const copy = tiles.slice()
  copy[a] = tiles[b]
  copy[b] = tiles[a]
  return copy
}

function playable(tiles) {
  return tiles.some((gem, i) => ['right', 'down'].some(d => {
    const j = step(i, d)
    return j >= 0 && gem !== tiles[j] && matches(swap(tiles, i, j)).size > 0
  }))
}

export function create({target, random, cue}) {
  const goal = target || 30
  const pick = items => items[Math.floor(random() * items.length)]
  function deal() {
    // Reserve a guaranteed swap in the first two rows: A B A above x A x.
    const a = pick(gems), b = pick(gems.filter(g => g !== a))
    const tiles = [a, b, a]
    for (let i = tiles.length; i < rows * cols; i++) {
      const choices = gems.filter(g =>
        !(i % cols >= 2 && tiles[i-1] === g && tiles[i-2] === g) &&
        !(tiles[i-cols] === g && tiles[i-2*cols] === g))
      tiles.push(i === cols + 1 ? a : pick(choices))
    }
    return tiles
  }

  let tiles = deal(), score = 0, cursor = 0, selected = -1
  let status = 'Line up three or more gems.'
  function resolve(next, hits) {
    let cleared = 0, chains = 0
    while (hits.size && chains < 16) {
      chains++
      cleared += hits.size
      for (let x = 0; x < cols; x++) {
        let write = x + cols * (rows - 1)
        for (let i = write; i >= 0; i -= cols) {
          if (hits.has(i)) continue
          next[write] = next[i]
          write -= cols
        }
        for (; write >= 0; write -= cols) next[write] = pick(gems)
      }
      hits = matches(next)
    }
    // A pathological random stream or a dead board gets a fresh playable deal.
    const redeal = hits.size > 0 || !playable(next)
    tiles = redeal ? deal() : next
    score += cleared
    status = `+${cleared} gems` + (chains > 1 ? ` · ${chains} cascades` : '') +
      (redeal ? ' · New board' : '')
    cue(chains > 1 ? 'chime' : 'pickup')
  }

  function act(action) {
    if (score >= goal) return false
    const index = action === 'use' ? cursor : action
    if (!valid(index)) {
      const next = step(cursor, action)
      if (next < 0) return false
      cursor = next
      return true
    }
    cursor = index
    if (selected === index) {
      selected = -1
      status = 'Line up three or more gems.'
    } else if (!directionTo(selected, index)) {
      selected = index
      status = 'Pick a neighboring gem to swap.'
    } else {
      const next = swap(tiles, selected, index)
      const hits = matches(next)
      if (!hits.size) {
        status = 'No match. Try a different neighbor.'
        cue('error')
        return false
      }
      selected = -1
      resolve(next, hits)
      return true
    }
    cue('select')
    return true
  }

  function view() {
    return {
      cols, cursor, selected, score, won: score >= goal, status, use: 'Select',
      cells: tiles.map((g, i) => ({...g, selected: i === cursor, sub: i === selected ? 'Swap' : ''})),
      hint: 'Tap two neighbors or use arrows and Select. Match rows or columns.',
      points: score, progress: `${score} / ${goal}`,
    }
  }
  return {act, view}
}
