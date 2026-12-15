// A failed transfer leaves the balance intact. Count new income separately
// from refunds so spending it again doesn't erase progress.
export function wallet(start) {
  let balance = start, earned = 0
  function change(delta) {
    if (!Number.isSafeInteger(delta) || !Number.isSafeInteger(balance + delta) || balance + delta < 0) return false
    balance += delta
    return true
  }
  return {
    get balance() { return balance },
    get earned() { return earned },
    spend: cost => Number.isSafeInteger(cost) && cost >= 0 && change(-cost),
    refund: cost => cost >= 0 && change(cost),
    receive(amount) {
      if (amount < 0 || !Number.isSafeInteger(earned + amount) || !change(amount)) return false
      earned += amount
      return true
    },
  }
}
