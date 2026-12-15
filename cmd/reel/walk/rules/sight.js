// Cast along a cardinal direction, excluding the origin and first obstruction.
export function ray(board, origin, direction, blocked) {
  const visible = []
  for (let i = board.step(origin, direction); i !== -1 && !blocked.has(i); i = board.step(i, direction)) {
    visible.push(i)
  }
  return visible
}
