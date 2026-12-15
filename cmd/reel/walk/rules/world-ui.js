import {boardUI} from './ui.js'

const style = `
* { box-sizing:border-box }
:host {
  --mint:#68f2ce; --coral:#ff997e;
  --top:114px; --right:12px;
  color:white; font:600 14px system-ui,sans-serif; font-variant-numeric:tabular-nums
}
:host(.arena) { --top:88px }
:host(.city) { --top:145px; --right:188px }
@media(max-width:680px),(pointer:coarse) {
  :host(.city) { --top:120px; --right:120px }
  :host(.arena) { --top:74px }
}
dialog.arcade {
  position:fixed; inset:0; width:100%; height:100dvh; max-width:none; max-height:none;
  padding:0; margin:0; border:0; overscroll-behavior:contain
}
dialog::backdrop { background:#101329aa }
#boards small:not(:empty) { display:block }
#boards [data-board=world] { color:var(--mint) }
main.hud {
  position:fixed; z-index:4; left:12px; top:var(--top);
  width:max-content; max-width:calc(100vw - var(--right) - 12px);
  height:auto; min-height:0; padding:5px; gap:0;
  display:flex; flex-direction:column; align-items:start;
  border-radius:16px; background:#121a35ed; border:1px solid #ffffff30;
  box-shadow:0 4px 16px #11254325
}
.hud aside,.hud .resources,.hud .controls { display:contents }
.hud header,.hud h1,.hud .stage,.hud .actions,.hud .directions,.hud #status,.hud #progress,
.hud #boards [data-board=world],.hud #boards:has(>:only-child),.hud .scores:not(.timed),
.hud #hint:empty,main.hud[hidden] { display:none }
.hud .strip {
  display:flex; align-items:center; gap:6px; max-width:100%; overflow-x:auto;
  overscroll-behavior:contain; scrollbar-width:thin; scrollbar-color:#ffffff55 transparent
}
.hud #commands,.hud #boards,.hud #counters { flex-wrap:nowrap; flex:none; margin:0 }
.hud #commands:empty { display:none }
.hud #counters,.hud .scores { padding:6px 9px; border:none; white-space:nowrap }
.hud #boards button,.hud #commands button {
  flex:none; min-height:40px; padding:5px 12px; touch-action:pan-x; text-transform:capitalize
}
.hud #commands button { background:var(--mint); color:#121a35 }
.hud button:focus-visible { outline-offset:-3px }
.hud #hint { order:1; padding:4px 8px; font-size:13px; max-width:44ch; text-align:left; color:white }
.hud #hint.refused { color:var(--coral) }
dialog.result { background:transparent; display:grid; place-items:center }
.result main { display:block; height:auto; min-height:0; width:min(92vw,400px); padding:24px;
  border-radius:22px; border:1px solid #ffffff30; background:#161b37 }
.result aside { display:flex; gap:16px }
.result .stage,.result #boards,.result #commands,.result .directions,.result #hint { display:none }
.result #status { min-height:0; text-align:left }
`

const keys = {w:'up', s:'down', a:'left', d:'right', arrowup:'up', arrowdown:'down',
  arrowleft:'left', arrowright:'right', ' ':'use', escape:'open:world'}

export function worldUI(rules, reset) {
  // City and traversal already have their own #hint and #progress.
  const host = document.createElement('div')
  host.id = 'worldRules'
  host.className = document.querySelector('#district') ? 'city' : document.querySelector('#arena') ? 'arena' : ''
  document.body.append(host)
  const root = host.attachShadow({mode:'open'})
  function act(command) {
    rules.act(command)
    draw()
  }
  function restart() {
    reset()
    draw()
  }
  const render = boardUI('compose', act, restart, null, root)
  const sheet = document.createElement('style')
  sheet.textContent = style
  const dialog = document.createElement('dialog')
  dialog.className = 'arcade'
  dialog.setAttribute('aria-label', 'Game board')
  root.append(sheet, dialog)
  const main = root.querySelector('main')
  const hint = main.querySelector('#hint')
  const scores = main.querySelector('.scores')
  const resources = main.querySelector('.resources')
  const commands = main.querySelector('#commands')
  const title = main.querySelector('h1')
  const strip = document.createElement('div')
  strip.className = 'strip'

  dialog.oncancel = event => {
    event.preventDefault()
    if (!dialog.classList.contains('result')) act('open:world')
  }
  // A board can close on the same key that moves a player in the world.
  const held = new Set()
  window.addEventListener('keyup', event => held.delete(event.code), true)
  window.addEventListener('blur', () => held.clear())
  window.addEventListener('keydown', event => {
    if (!rules.paused && !(event.repeat && held.has(event.code))) return
    held.add(event.code)
    event.stopImmediatePropagation()
    if (event.altKey || event.ctrlKey || event.metaKey) return
    const key = event.key.toLowerCase()
    if (key !== 'r' && !Object.hasOwn(keys, key)) return
    event.preventDefault()
    if (!event.repeat) {
      if (key === 'r') restart()
      else if (!dialog.classList.contains('result')) act(keys[key])
    }
  }, true)

  let previousMode, worldButton
  function draw() {
    const view = rules.view()
    const mode = view.won || view.failed ? 'result' : view.active === 'world' ? 'hud' : 'board'
    if (mode !== previousMode) {
      previousMode = mode
      main.classList.toggle('hud', mode === 'hud')
      dialog.classList.toggle('result', mode === 'result')
      if (mode === 'hud') {
        dialog.close()
        root.append(main)
        main.prepend(strip)
        strip.append(...resources.children, commands)
      } else {
        resources.append(...strip.children)
        main.querySelector('.actions').before(commands)
        strip.remove()
        dialog.append(main)
      }
    }
    const empty = mode === 'hud' && view.boards.length === 1 && !view.actions.length &&
      !Object.keys(view.counters).length && !view.hint && !view.reason && view.remaining == null
    if (main.hidden !== empty) main.hidden = empty
    const heading = view.active === 'world' ? window.view?.title || document.title : view.active
    if (title.textContent !== heading) title.textContent = heading
    hint.classList.toggle('refused', !!view.reason)
    scores.classList.toggle('timed', view.remaining != null)
    render({cols:1, cells:[], status:'', hint:'', progress:'', ...view})
    if (!worldButton) {
      worldButton = main.querySelector('[data-board=world]')
      worldButton.firstChild.data = 'Return to world'
    }
    if (mode !== 'hud' && !dialog.open) dialog.showModal()
  }
  return draw
}
