import { Dog } from './dog.js'
import { Life } from './life.js'

const $ = selector => document.querySelector(selector)
const still = matchMedia('(prefers-reduced-motion: reduce)').matches
const touch = matchMedia('(pointer: coarse)').matches
const small = matchMedia('(max-width: 639px), (max-height: 439px)') // index.html has the same sizes

// The terminal, with the real datapuppy in it. It calls these, and adds log, press and resize.
const terminal = new Terminal({
  fontFamily: 'Menlo, "DejaVu Sans Mono", Consolas, monospace', fontSize: 15,
  convertEol: true, scrollback: 0,
  theme: { background: '#1e1e2e', foreground: '#cdd6f4', cursor: '#f5c2e7', selectionBackground: '#45475a' },
})
const fitting = new FitAddon.FitAddon()
terminal.loadAddon(fitting)
// fit makes the letters smaller if the app would not fit otherwise.
function fit() {
  const narrowest = 64, smallest = 10
  terminal.options.fontSize = 15
  while (fitting.proposeDimensions()?.cols < narrowest && terminal.options.fontSize > smallest) terminal.options.fontSize--
  fitting.fit()
}
const app = window.datapuppy = {
  name: 'dog',
  write: bytes => terminal.write(bytes),
  ready: () => { terminal.reset(); setTimeout(start) },
  quit: () => tell('dog', 'warn', 'blocked the exit', { act: 'bark' }),
  fail: reason => terminal.write(`\r\n  datapuppy stopped: ${reason}\r\n`),
}
terminal.onData(keys => app.press?.(keys))
terminal.onBinary(keys => app.press?.(keys))
terminal.onResize(({ cols, rows }) => { app.columns = cols; app.rows = rows; app.resize?.(cols, rows) })
terminal.attachCustomKeyEventHandler(e => !(e.key === 'Tab' && e.shiftKey)) // the way out with the keyboard
terminal.parser.registerOscHandler(52, text => { // y copies a line
  const bytes = Uint8Array.from(atob(text.split(';')[1]), c => c.charCodeAt(0))
  navigator.clipboard?.writeText(new TextDecoder().decode(bytes)).catch(() => {})
  return true
})

// The log.
const life = new Life(), dog = new Dog($('#dog'), $('#bubble'), still)
const write = (at, service, line) => {
  if (!app.log) return // there is only a recording
  const { level, message, ...more } = line
  app.log(JSON.stringify({ time: new Date(at).toISOString(), level, message, service, ...more }) + '\n')
}
const tell = (service, level, message, { act, ...more } = {}) => {
  write(Date.now(), service, { level, message, ...more, ...service === 'dog' && { energy: life.energy } })
  if (!dog.away) dog.do(act)
}

function start() {
  // The dog was up before you came.
  const morning = []
  let ago = 0, act
  for (let i = 0; i < 90; i++) {
    const thing = life.next()
    morning.push({ line: thing.line, after: thing.after }); ago += thing.after * 1000
    if (thing.act === 'sleep' || thing.act === 'wake') act = thing.act
  }
  let at = Date.now() - ago - 2000
  for (const { line, after } of morning) write(at += after * 1000 + Math.random() * 900 - 450, 'dog', line)
  if (act === 'sleep') dog.do(act)
  tell('visitor', 'info', 'arrived')
  live()
}

let coming
function live() {
  clearTimeout(coming)
  const { after, act, line } = life.next()
  const happen = () => {
    if (dog.away || document.hidden) { coming = setTimeout(happen, 1000); return } // it waits for you
    write(Date.now(), 'dog', line)
    dog.do(act)
    live()
  }
  coming = setTimeout(happen, after * 1000)
}

// settled makes one line of many quick events, once they stop.
function settled(report, quiet = 700) {
  let count = 0, timer
  return () => { count++; clearTimeout(timer); timer = setTimeout(() => { report(count); count = 0 }, quiet) }
}

const petted = settled(pets => tell('visitor', 'info', 'petted the dog', { pets }))
$('#dog').onclick = async e => {
  if (e.detail) focus() // with the keyboard it stays on the dog
  if (dog.away) return
  if (dog.asleep) {
    life.wake(); dog.wake()
    tell('dog', 'info', 'woke up', { woken_by: 'visitor', act: 'wag' })
    live()
  }
  petted()
  if (dog.grow(6)) { dog.wag(); dog.say('Wroof!'); return }
  tell('dog', 'error', 'ran out of window', { length: dog.length })
  await dog.fall()
  tell('dog', 'info', 'climbed back up', { act: 'wag' })
}

for (const command of document.querySelectorAll('.command')) {
  const code = command.firstElementChild, copy = document.createElement('button')
  copy.textContent = 'Copy'
  copy.onclick = async () => {
    try { await navigator.clipboard.writeText(code.textContent); copy.textContent = 'Copied' }
    catch { getSelection().selectAllChildren(code); copy.textContent = 'Selected' }
    setTimeout(() => copy.textContent = 'Copy', 1500)
    tell('visitor', 'info', 'copied an install command', { act: 'wag' })
  }
  command.append(copy)
}
for (const link of document.querySelectorAll('a')) link.addEventListener('click', () => tell('visitor', 'info', 'followed a link', { to: link.textContent.trim() || link.ariaLabel }))

let left
document.addEventListener('visibilitychange', () => {
  if (document.hidden) { left = Date.now(); tell('visitor', 'warn', 'left for another tab'); return }
  tell('visitor', 'info', 'came back', { duration_ms: Date.now() - left })
  if (!dog.asleep) dog.do('wag')
})

const resized = settled(() => tell('visitor', 'info', 'resized the window', { columns: terminal.cols, rows: terminal.rows }))
let size = innerWidth
new ResizeObserver(() => { if (opened && !small.matches) fit(); dog.draw() }).observe($('#terminal'))
addEventListener('resize', () => { if (innerWidth !== size) { size = innerWidth; resized() } }) // not for the keyboard of a phone

for (const key of document.querySelectorAll('#keys button')) key.onclick = () => {
  app.press?.(JSON.parse(`"${key.dataset.key}"`))
  if (key.dataset.key === '/') terminal.focus()
}

// What someone types goes to the app from anywhere on the page, and not to the search of the browser.
const focus = () => { if (opened && !small.matches && !touch) terminal.textarea.focus({ preventScroll: true }) }
addEventListener('keydown', e => {
  const types = e.key.length === 1 && e.key !== ' ' && !e.metaKey && !e.ctrlKey && !e.altKey
  if (!types || !opened || small.matches || $('#terminal').contains(e.target)) return
  e.preventDefault()
  focus()
  app.press?.(e.key)
})

// The wheel scrolls the page, until someone clicks in the terminal.
let inTerminal = false
addEventListener('pointerdown', e => { inTerminal = $('#terminal').contains(e.target) })
$('#terminal').addEventListener('wheel', e => { if (!inTerminal) e.stopPropagation() }, { capture: true, passive: true })

let opened = false
function open() {
  if (small.matches) {
    if (!opened) live()
    if (!still) $('#small video').play().catch(() => {})
    return
  }
  if (opened) return
  opened = true
  terminal.open($('#terminal'))
  fit()
  app.columns = terminal.cols; app.rows = terminal.rows
  focus()
  terminal.write('\r\n  $ dog | datapuppy')
  const go = new Go()
  WebAssembly.instantiateStreaming(fetch('datapuppy.wasm'), go.importObject)
    .then(({ instance }) => go.run(instance))
    .catch(() => app.fail('this browser could not load it'))
}
small.addEventListener('change', open)
open()
