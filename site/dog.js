// The dog on the window: how it looks and moves. The page tells it what to do.

const art = [
  '▄                               ▄██▀█▄',
  '█▄                             ▄▒▒█████▀',
  ' ███████████████████████████████▒▒██',
  ' ██▀██▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀██▀██▀',
]
const height = 8, width = 40, middle = 15, neck = 31
const shortest = -12 // how much longer than the art it is
const filled = { '█': [0, 1], '▒': [0, 1], '▀': [0], '▄': [1] }
const pixels = art.flatMap((row, y) => [...row].flatMap((c, x) => (filled[c] ?? []).map(half => ({ x, y: 2 * y + half, ear: c === '▒' }))))

const legs = 7, back = 6 // rows
const wait = ms => new Promise(done => setTimeout(done, ms))

export class Dog {
  #extra = shortest; #at = 4; #left = false; #step = 0; #wagging = false
  #busy = 0 // goes up with each thing it does, so that the one before stops
  asleep = false
  away = false

  constructor(button, bubble, still) {
    this.button = button; this.bubble = bubble; this.still = still
    this.canvas = button.querySelector('canvas')
    this.draw()
  }

  get #size() { return parseFloat(getComputedStyle(this.button).getPropertyValue('--pixel')) }
  get #room() { return Math.floor(this.button.parentElement.clientWidth / this.#size) }
  get length() { return width + this.#extra }

  draw() {
    const size = this.#size, sharp = Math.ceil(devicePixelRatio), { canvas } = this, c = canvas.getContext('2d')
    this.#at = Math.max(0, Math.min(this.#at, this.#room - this.length))
    canvas.width = this.length * size * sharp; canvas.height = height * size * sharp
    canvas.style.width = `${this.length * size}px`
    this.button.style.transform = `translateX(${this.#at * size}px)`
    c.scale(size * sharp, size * sharp)
    if (this.#left) { c.translate(this.length, 0); c.scale(-1, 1) }
    const colours = c.createLinearGradient(0, 0, this.length, 0)
    colours.addColorStop(0, '#b4befe'); colours.addColorStop(.6, '#cba6f7'); colours.addColorStop(1, '#f5c2e7')
    for (const { x, y, ear } of this.#shape()) { c.fillStyle = ear ? '#8f6fc4' : colours; c.fillRect(x, y, 1, 1) }
  }

  // #shape is the art, made longer or shorter, in the pose of now.
  #shape() {
    const shape = []
    for (const p of pixels) {
      if (p.x > middle && p.x <= middle - this.#extra) continue // too short for this part
      const x = p.x > middle ? p.x + this.#extra : p.x
      let { y } = p, shift = 0
      if (this.asleep) {
        if (y === legs) continue
        y += p.x >= neck && y < 6 ? 2 : 1
      } else if (y === legs && this.#step % 2) shift = [1, 32].includes(p.x) ? 1 : [5, 36].includes(p.x) ? -1 : 0
      if (p.x < 2 && y < 4 && this.#wagging && this.#step % 2) shift = 1 - p.x
      shape.push({ ...p, x: x + shift, y })
    }
    for (let x = middle + 1; x <= middle + this.#extra; x++) for (let y = 4; y <= back; y++) shape.push({ x, y: this.asleep ? y + 1 : y })
    return shape
  }

  do(act) { return { walk: () => this.walk(), wag: () => this.wag(), dig: () => this.wag(14), bark: () => this.say('Wroof!'), sleep: () => this.sleep(), wake: () => this.wake() }[act]?.() }

  async walk() {
    const mine = ++this.#busy, room = this.#room - this.length
    let to = Math.round(Math.random() * room)
    if (Math.abs(to - this.#at) < 12) to = this.#at < room / 2 ? room : 0
    this.#left = to < this.#at
    if (this.still) this.#at = to
    while (this.#at !== to && mine === this.#busy && !this.away) {
      this.#at += Math.sign(to - this.#at); this.#step++
      this.draw(); await wait(90)
    }
    this.#rest(mine)
  }

  async wag(times = 8) {
    const mine = ++this.#busy
    this.#wagging = true
    for (let i = 0; i < times && !this.still && mine === this.#busy; i++) { this.#step++; this.draw(); await wait(110) }
    this.#rest(mine)
  }

  #rest(mine) {
    if (mine !== this.#busy) return
    this.#wagging = false; this.#step = 0; this.draw()
  }

  sleep() { this.asleep = true; this.#busy++; this.#step = 0; this.draw(); this.say('zzz', 0) }
  wake() { this.asleep = false; this.#busy++; this.draw(); this.say('') }

  say(text, ms = 1300) {
    clearTimeout(this.quiet)
    this.bubble.textContent = text; this.bubble.hidden = !text
    this.bubble.classList.toggle('on-left', this.#left)
    if (text && ms) this.quiet = setTimeout(() => this.say(''), ms)
  }

  // grow gives false if it no longer fits on the window.
  grow(by) {
    if (this.length + by > this.#room) return false
    this.#extra += by; this.draw()
    return true
  }

  async fall() {
    this.away = true; this.#busy++; this.say('')
    this.button.classList.add('fallen')
    await wait(3000)
    this.#extra = shortest; this.#at = 4; this.#left = false; this.#step = 0; this.#wagging = false
    this.draw(); this.button.classList.remove('fallen'); this.away = false
  }
}
