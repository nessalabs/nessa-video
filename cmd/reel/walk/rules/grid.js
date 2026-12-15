// Row-major indices. A step never wraps across a row boundary.
export const directions = ['up', 'right', 'down', 'left']

export function grid(cols, rows) {
  const valid = i => Number.isInteger(i) && i >= 0 && i < cols * rows
  function step(i, direction) {
    if (!valid(i)) return -1
    switch (direction) {
      case 'up': return i >= cols ? i - cols : -1
      case 'down': return i + cols < cols * rows ? i + cols : -1
      case 'left': return i % cols ? i - 1 : -1
      case 'right': return i % cols < cols - 1 ? i + 1 : -1
      default: return -1
    }
  }
  function directionTo(i, j) {
    if (valid(j)) return directions.find(d => step(i, d) === j)
  }
  return {cols, rows, valid, step, directionTo}
}
