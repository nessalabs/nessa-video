// Fixed-length rounds. Count successful creations only, never bank missed spawns.
export function schedule({rounds, beats, cap, count, spawn}) {
  let elapsed = 0
  function advance(live) {
    if (elapsed >= rounds * beats) return
    const requested = count(Math.floor(elapsed / beats), elapsed % beats)
    for (let n = 0; n < requested && live < cap; n++) {
      if (spawn(n)) live++
    }
    elapsed++
  }
  function state() {
    const cleared = Math.floor(elapsed / beats)
    return {cleared, beat: elapsed % beats, cap, done: cleared === rounds}
  }
  return {advance, state}
}
