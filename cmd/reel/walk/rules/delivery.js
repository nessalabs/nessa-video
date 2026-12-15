import { grid } from './grid.js'

const {cols, rows, step, directionTo} = grid(7, 5)
const depot = 17
const gardens = [9, 11, 23, 25]
const addresses = [0, 3, 6, 20, 34, 31, 28, 14]

export function create({target, random, cue}) {
  target ||= 4
  let player = depot, carrying = true, delivered = 0
  let address = Math.floor(random() * addresses.length)

  function act(action) {
    if (delivered === target) return false
    const next = step(player, Number.isInteger(action) ? directionTo(player, action) : action)
    if (next < 0 || gardens.includes(next)) return false
    player = next
    if (carrying && player === addresses[address]) {
      carrying = false
      delivered++
      if (delivered < target) cue('chime')
    } else if (!carrying && player === depot) {
      carrying = true
      address = (address + 1 + Math.floor(random() * (addresses.length - 1))) % addresses.length
      cue('pickup')
    } else cue('click')
    return true
  }

  function view() {
    const destination = carrying ? addresses[address] : depot
    const won = delivered === target
    const cells = Array.from({length:cols * rows}, (_, i) => {
      if (i === player) return {text:carrying ? '📦' : '🚲', sub:'You', color:'#95d7ff', selected:true}
      if (gardens.includes(i)) return {text:'🌳', color:'#bcdfa2', disabled:true}
      if (i === depot) return {text:'🏤', sub:'Depot', color:carrying ? '#ffdcb5' : '#ffcd63'}
      if (i === destination) return {text:'🏠', sub:'Drop', color:'#ffcd63'}
      return {text:'', color:i % 2 ? '#f2e5cb' : '#fcf2db'}
    })
    return {cols, cells, won, player, carrying, destination:won ? null : destination,
      points: delivered, progress:`${delivered} / ${target}`,
      status:won ? 'All parcels delivered!' : carrying ? 'Take the parcel to the house.' : 'Return to the depot for the next parcel.',
      hint:'Use arrows or tap a neighboring street. Avoid trees.'}
  }
  return {act, view}
}
