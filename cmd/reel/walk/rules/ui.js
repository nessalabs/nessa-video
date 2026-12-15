const directional = ['boxes', 'stealth', 'carry', 'waves', 'delivery', 'rhythm']

const style = `
body,dialog.arcade {
  --mint:#68f2ce; --coral:#ff997e;
  background:radial-gradient(ellipse at 75% 15%,#303668 0,transparent 65%),#12142b;
  color:#f9f8ff; overflow:auto; font:16px system-ui,sans-serif; font-variant-numeric:tabular-nums
}
main {
  margin:auto; width:min(1100px,100%); height:100dvh; min-height:320px;
  display:grid; align-content:center; gap:clamp(12px,3vw,40px);
  grid-template-columns:minmax(265px,32%) 1fr; grid-template-rows:1fr;
  padding:clamp(12px,3vmin,36px)
}
aside { display:flex; flex-direction:column; justify-content:center; gap:clamp(8px,2dvh,24px) }
header,.actions,.directions,.scores { display:flex; align-items:center; gap:8px }
header { justify-content:space-between; font-size:12px; letter-spacing:.15em; color:var(--mint) }
header strong:before { content:"◆"; color:var(--coral); margin-right:9px }
h1,p { margin:0 }
h1 { font-size:clamp(30px,4vw,52px); line-height:1.03; letter-spacing:-.04em; text-wrap:balance; overflow-wrap:anywhere; display:-webkit-box; -webkit-line-clamp:2; -webkit-box-orient:vertical; overflow:hidden }
.scores { justify-content:space-between; color:var(--mint); font-size:20px; font-weight:800;
  border-block:1px solid #ffffff24; padding:12px 0 }
#clock { color:#dadbf8; white-space:nowrap; font-size:16px }
#clock.urgent,.lost { color:var(--coral) }
.won { color:var(--mint) }
#status { font-size:18px; font-weight:700; line-height:1.3; min-height:2.6em }
#hint { color:#c1c6e4; line-height:1.45; font-size:15px }
button {
  color:inherit; background:#353962; padding:0 12px; border-radius:12px; border:0;
  min-width:0; height:44px; margin:0; font:700 14px system-ui; cursor:pointer;
  touch-action:manipulation; box-shadow:inset 0 -3px #10102944,inset 0 1px #ffffff24
}
button:disabled { cursor:default }
button:enabled:active { transform:translateY(2px); background:#4c537f }
button:focus-visible { outline:3px solid white; outline-offset:2px; z-index:1 }
#sound { background:none; box-shadow:none; color:#d9dcf8; padding:0 4px; font-size:13px }
.actions button,.directions button { flex:auto }
.directions button { font-size:24px }
#use,#retry.primary { background:var(--mint); color:#151938 }
.directions { display:none }
main.compose { align-content:start; grid-template-rows:minmax(0,1fr) }
.compose aside { overflow:auto; justify-content:safe center; padding:5px; gap:8px }
.compose aside > * { flex-shrink:0 }
.compose h1 { font-size:clamp(22px,3vw,36px) }
#counters,#boards,#commands { display:flex; flex-wrap:wrap; gap:6px; overflow-wrap:anywhere }
#counters { color:var(--mint); font-size:14px; column-gap:14px; font-weight:700 }
#counters:empty { display:none }
#commands:not(:empty) { margin-bottom:8px }
#boards button,#commands button { flex:1 1 80px; padding:5px 8px; height:auto; min-height:44px }
#boards button[aria-pressed=true] { color:#151938; background:var(--mint) }
#boards button[aria-pressed=false]:disabled { color:#c1c6e4; background:#292d51 }
#boards small { font-size:12px; color:inherit; margin:0 }
#boards button:disabled[aria-pressed=false] small { color:var(--coral) }
@media(any-pointer:coarse),(max-width:760px) {
  .directions:not([hidden]) { display:flex }
}
.stage { container-type:size; display:grid; place-items:center }
#board {
  --unit:min(calc((100cqw - 16px)/var(--cols)),calc((100cqh - 16px)/var(--rows)),170px);
  --gap:clamp(2px,calc(var(--unit)*.07),9px);
  display:grid; grid-template-columns:repeat(var(--cols),calc(var(--unit) - var(--gap)));
  grid-auto-rows:calc(var(--unit) - var(--gap)); gap:var(--gap);
  background:#0e1026; border-radius:calc(10px + var(--unit)*.12);
  box-shadow:0 18px 48px #05051b55,0 0 0 1px #ffffff26; padding:8px
}
#board button {
  height:auto; padding:0; background:var(--tile,#ffefd2); color:#171a36;
  display:flex; flex-direction:column; align-items:center; justify-content:center;
  font-size:min(60px,calc(var(--unit)*.45)); line-height:1.08;
  border-radius:calc(var(--unit)*.14)
}
#board button:disabled { box-shadow:inset 0 0 0 100px #19183514 }
#board button.selected { box-shadow:inset 0 0 0 3px #181735,0 0 0 2px white; z-index:1 }
#board button:focus-visible { outline:3px dashed var(--coral) }
#board button.stack { font-size:calc(var(--unit)*.2) }
#board span { font-size:clamp(8px,calc(var(--unit)*.19),15px); white-space:nowrap }
@media(hover:hover) { button:enabled:hover { filter:brightness(1.09) } }
@media(max-height:580px) {
  aside { gap:6px }
  h1 { font-size:24px }
  .scores { padding:4px 0; font-size:16px }
  #hint { font-size:13px }
  #status { font-size:15px }
}
@media(max-height:360px) {
  aside { gap:4px }
  #sound { height:26px }
  #hint { font-size:12px }
  .scores { padding:2px 0 }
}
@media(max-width:760px) and (orientation:portrait),(max-width:520px) {
  main { grid-template-columns:1fr; grid-template-rows:auto auto auto minmax(215px,1fr) auto auto auto;
    min-height:550px; gap:8px; padding:10px 12px max(12px,env(safe-area-inset-bottom)) }
  main.compose { grid-template-rows:auto auto auto minmax(215px,1fr) auto auto auto }
  .compose .resources { grid-row:3; display:grid; gap:6px }
  .compose .scores { grid-row:auto }
  aside { display:contents }
  header { grid-row:1 }
  h1 { grid-row:2; font-size:clamp(22px,6vw,34px) }
  .scores { grid-row:3; font-size:16px; padding:5px 0 }
  .stage { grid-row:4 }
  #status { grid-row:5; font-size:16px; text-align:center }
  #hint { grid-row:6; font-size:13px; text-align:center }
  .controls { grid-row:7 }
}
.directions:not([hidden]) { margin-bottom:8px }
`

function label(node, value) {
  if (node.textContent !== value) node.textContent = value
}

function boardPicker(main, act) {
  main.classList.add('compose')
  const resources = document.createElement('div')
  resources.className = 'resources'
  resources.innerHTML = '<div id="counters"></div><div id="boards" role="group" aria-label="Boards"></div>'
  const scores = main.querySelector('.scores')
  scores.before(resources)
  resources.append(scores)
  const [counts, picker] = resources.children
  const commands = document.createElement('div')
  commands.id = 'commands'
  main.querySelector('.actions').before(commands)

  // Board order and counter names are fixed for the lifetime of a game.
  return ({boards, counters, actions = []}, ended) => {
    if (!picker.childElementCount) {
      for (const name of Object.keys(counters)) {
        const count = document.createElement('span')
        count.dataset.counter = name
        counts.append(count)
      }
      for (const {name} of boards) {
        const button = document.createElement('button')
        button.dataset.board = name
        button.append(name, document.createElement('small'))
        button.onclick = () => act('open:' + name)
        picker.append(button)
      }
    }
    Object.entries(counters).forEach(([name, count], i) => label(counts.children[i], name + ' ' + count))
    boards.forEach(({active, locked, cost, won, failed}, i) => {
      const button = picker.children[i]
      const disabled = ended || active || locked
      if (button.disabled !== disabled) button.disabled = disabled
      if (button.ariaPressed !== String(active)) button.ariaPressed = String(active)
      const [currency, price] = (cost || '').split(':')
      label(button.lastChild, price ? 'Pay ' + price + ' ' + currency : won ? 'Won' : failed ? 'Lost' : '')
    })
    while (commands.childElementCount > actions.length) commands.lastChild.remove()
    actions.forEach((name, i) => {
      let button = commands.children[i]
      if (!button) {
        button = document.createElement('button')
        button.onclick = () => act('do:' + button.dataset.action)
        commands.append(button)
      }
      if (button.dataset.action !== name) button.dataset.action = name
      label(button, name)
      if (button.disabled !== ended) button.disabled = ended
    })
  }
}

export function boardUI(mode, act, reset, toggle, mount) {
  if (!mount) document.querySelectorAll('nav,output').forEach(node => node.remove())
  const sheet = document.createElement('style')
  sheet.textContent = style
  const root = mount || document.body
  const styles = mount || document.head
  styles.append(sheet)
  const main = document.createElement('main')
  main.innerHTML = `
    <aside>
      <header><strong>REEL ARCADE</strong><button id="sound" aria-pressed="true">Sound on</button></header>
      <h1></h1>
      <div class="scores"><span id="progress"></span><span id="clock"></span></div>
      <p id="status" role="status"></p>
      <p id="hint"></p>
      <div class="controls">
        <div class="directions">
          <button id="left" aria-label="Left">←</button><button id="down" aria-label="Down">↓</button>
          <button id="up" aria-label="Up">↑</button><button id="right" aria-label="Right">→</button>
        </div>
        <div class="actions">
          <button id="use" hidden></button><button id="undo" hidden>Undo</button><button id="retry">Restart</button>
        </div>
      </div>
    </aside>
    <div class="stage"><div id="board" role="group" aria-label="Game board"></div></div>`
  root.append(main)
  const get = selector => main.querySelector(selector)
  const board = get('#board'), retry = get('#retry'), sound = get('#sound')
  const status = get('#status'), hint = get('#hint'), progress = get('#progress'), clock = get('#clock')
  const undo = get('#undo'), use = get('#use')
  const directions = get('.directions')
  const controls = main.querySelectorAll('.directions button,#undo,#use')
  get('h1').textContent = window.view?.title || mode
  const drawBoards = mode === 'compose' ? boardPicker(main, act) : null
  for (const button of controls) button.onclick = () => act(button.id)
  retry.onclick = () => reset()
  sound.hidden = !toggle
  sound.onclick = () => {
    const on = toggle()
    sound.setAttribute('aria-pressed', String(on))
    label(sound, on ? 'Sound on' : 'Sound off')
  }

  // Keep the same button and focus when the tile under it changes.
  const tiles = []
  function addTile(index) {
    const button = document.createElement('button')
    const glyph = document.createTextNode(''), sub = document.createElement('span')
    button.dataset.cell = index
    button.onclick = () => act(index)
    button.append(glyph, sub)
    board.append(button)
    tiles.push({button, glyph, sub})
  }

  let columns, outcome
  return function draw({cols, cells, remaining, elapsed, won, failed, ...view}) {
    const end = won ? 'won' : failed ? 'lost' : ''
    const timed = remaining != null
    const seconds = timed ? Math.max(0, Math.ceil(remaining)) : Math.floor(elapsed)
    label(clock, (timed ? 'Left ' : '') + Math.floor(seconds / 60) + ':' + String(seconds % 60).padStart(2, '0'))
    clock.classList.toggle('urgent', timed && seconds <= 10 && !won)
    label(progress, view.progress)
    label(status, (won ? 'You won! ' : failed ? 'Game over. ' : '') + view.status)
    label(hint, view.reason || view.hint)
    if (outcome !== end) {
      outcome = end
      status.className = end
      retry.classList.toggle('primary', !!end)
      label(retry, won ? 'Play again' : failed ? 'Retry' : 'Restart')
      for (const button of controls) button.disabled = !!end
    }
    directions.toggleAttribute('hidden', !(view.directions ?? directional.includes(mode)))
    drawBoards?.(view, !!end)
    undo.toggleAttribute('hidden', !view.undo || !!end)
    use.toggleAttribute('hidden', !view.use || !!end)
    label(use, view.use || '')
    if (cols !== columns || tiles.length !== cells.length) {
      columns = cols
      board.style.setProperty('--cols', cols)
      board.style.setProperty('--rows', Math.ceil(cells.length / cols))
      while (tiles.length < cells.length) addTile(tiles.length)
      while (tiles.length > cells.length) tiles.pop().button.remove()
    }
    cells.forEach((cell, i) => {
      const tile = tiles[i], {button, glyph, sub} = tile
      const disabled = !!end || !cell || !!cell.disabled
      if (button.disabled !== disabled) button.disabled = disabled
      const text = cell?.text || '', detail = cell?.sub || ''
      if (tile.color !== cell?.color) {
        tile.color = cell?.color
        button.style.setProperty('--tile', tile.color || '')
      }
      if (glyph.data !== text || sub.textContent !== detail || !button.hasAttribute('aria-label')) {
        button.classList.toggle('stack', [...text].length > 2)
        if (glyph.data !== text) glyph.data = text
        label(sub, detail)
        button.setAttribute('aria-label', `Row ${Math.floor(i / cols) + 1}, column ${i % cols + 1}, ${text || 'empty'} ${detail}`)
      }
      button.classList.toggle('selected', !!cell?.selected)
    })
  }
}
