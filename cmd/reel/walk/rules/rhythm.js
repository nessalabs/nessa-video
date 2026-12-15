const lanes = ['left', 'down', 'up', 'right']
const arrows = ['←', '↓', '↑', '→']
const colors = ['#89d9ff', '#ffabbe', '#ffd378', '#bdadff']
const period = .6 // 100 BPM, two rows of travel per beat
const windowSize = .15
const pad = 24

export function create({target, random, cue, beat = () => {}}) {
  const goal = target || 12
  let started = false, elapsed = 0, scheduled = 0
  let hits = 0, combo = 0, misses = 0
  let feedback = '', flashUntil = 0, flashLane, flashColor
  const time = i => .1 + i * period
  // The first four clicks count the player in. Keep four notes in view.
  let index = 4
  const notes = []
  function refill() {
    while (notes.length < 4) notes.push(Math.floor(random() * lanes.length))
  }
  refill()

  function judge(hit, label) {
    combo = hit ? combo + 1 : 0
    if (hit) hits++
    else misses++
    feedback = label
    flashColor = hit ? '#82e8ad' : '#ff937a'
    flashUntil = elapsed + .33
    flashLane = notes.shift()
    index++
    refill()
  }

  function tick(dt) {
    if (!started || hits >= goal) return
    elapsed += dt
    // Compute every deadline from the same origin, even after dropped frames.
    while (elapsed > time(index) + windowSize + 1e-9) {
      judge(false, 'Miss')
      flashUntil = time(index - 1) + windowSize + .33
    }
    while (time(scheduled) <= elapsed + .12) {
      const delay = time(scheduled) - elapsed
      if (delay >= 0) beat(delay, scheduled % 4 === 0)
      scheduled++
    }
  }

  function act(action) {
    if (hits >= goal) return false
    const lane = Number.isInteger(action) && action >= pad && action < pad + 4
      ? action - pad : lanes.indexOf(action)
    if (!started && (action === 'use' || lane >= 0)) {
      started = true
      tick(0)
      return true
    }
    if (lane < 0) return false
    const offset = elapsed - time(index)
    if (offset < -windowSize - 1e-9) {
      feedback = 'Too soon'
      flashUntil = elapsed + .16
      flashLane = lane
      flashColor = '#ffc3a0'
      cue('click')
    } else if (lane !== notes[0]) {
      judge(false, 'Wrong pad')
      cue('error')
    } else {
      const perfect = Math.abs(offset) <= .06 + 1e-9
      judge(true, perfect ? 'Perfect!' : offset < 0 ? 'Early hit' : 'Late hit')
      cue(perfect ? 'chime' : 'pickup')
    }
    return true
  }

  function view() {
    const won = hits >= goal
    const seconds = time(index) - elapsed
    const open = started && !won && seconds <= windowSize + 1e-9
    const cells = Array.from({length: pad}, (_, i) =>
      ({text: '', color: i % 2 ? '#ede7e0' : '#e3dfd9', disabled: true}))
    if (!won) notes.forEach((lane, i) => {
      const row = 6 - Math.round(((started ? seconds : 1.5) + i * period) * 2 / period)
      if (row >= 0 && row < 6) cells[row * 4 + lane] =
        {text: arrows[lane], color: colors[lane], disabled: true}
    })
    lanes.forEach((_, lane) => {
      const now = open && notes[0] === lane
      const flash = elapsed < flashUntil && flashLane === lane
      cells.push({
        text: arrows[lane], selected: now, disabled: won,
        color: now ? '#fff15a' : flash ? flashColor : colors[lane],
        sub: now ? 'TAP' : !started ? 'Start' : '',
      })
    })
    const count = Math.ceil((seconds - windowSize) / period)
    const status = won ? feedback + '  •  ' + misses + ' missed'
      : !started ? '100 BPM · Four clicks to count in'
      : open ? 'Tap ' + arrows[notes[0]] + ' now!'
      : elapsed < flashUntil ? feedback + '  ·  Combo ' + combo
      : index === 4 ? 'Get ready · ' + count
      : 'Next ' + arrows[notes[0]] + '  ·  Combo ' + combo
    return {
      cols: 4, cells, status, won, combo, misses,
      points: hits, progress: hits + ' / ' + goal,
      hint: 'Press the matching arrow or tap the bottom pad when it turns yellow.',
      use: started ? undefined : 'Start',
      next: started && !won ? {direction: lanes[notes[0]], seconds, open} : null,
    }
  }
  return {act, tick, view}
}
