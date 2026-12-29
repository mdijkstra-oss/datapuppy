// The life of the dog, one thing at a time. It knows nothing about the page or the clock.

const between = (from, to) => Math.round(from + Math.random() * (to - from))
const oneOf = (...all) => all[between(0, all.length - 1)]

// Each habit is a few things that happen in this order. `after` is in seconds, and `act`
// is what you see the dog do.
const habits = [
  () => [{ level: 'debug', message: 'sniffed a log', smell: oneOf('json', 'pine', 'other dog'), energy: -2 }],
  () => [{ level: 'info', message: 'went for a walk', steps: between(20, 90), act: 'walk', energy: -8 }],
  () => [{ level: 'info', message: 'chased its tail', laps: between(3, 12), caught: false, act: 'wag', energy: -12 }],
  () => [
    { level: 'info', message: 'buried a bone', path: '/tmp/bone', act: 'dig', energy: -8 },
    { after: 9, level: 'info', message: 'went to get the bone', path: '/tmp/bone', act: 'walk', energy: -4 },
    { after: 3, level: 'error', message: 'bone not found', path: '/tmp/bone', status: 404, act: 'bark', energy: -2 },
  ],
  () => [
    { level: 'warn', message: 'saw a squirrel', distance_m: between(4, 40), act: 'bark', energy: -4 },
    { after: 3, level: 'info', message: 'it was a leaf', energy: -1 },
  ],
  () => [
    { level: 'warn', message: 'heard the postman', act: 'bark', energy: -3 },
    { after: 2, level: 'warn', message: 'barked at the postman', barks: between(8, 40), act: 'bark', energy: -9 },
    { after: 3, level: 'info', message: 'postman left', duration_ms: between(2000, 9000), act: 'wag', energy: 0 },
  ],
  () => [{ level: 'info', message: 'dug a hole', depth_cm: between(5, 60), act: 'dig', energy: -14 }],
  () => [{ level: 'debug', message: 'stared at the cursor', duration_ms: between(900, 8000), energy: -1 }],
  () => [{ level: 'info', message: 'drank some water', ml: between(40, 300), energy: 6 }],
  () => [{ level: 'error', message: 'treat request timed out', duration_ms: 30000, retries: 3, act: 'bark', energy: -3 }],
]

const nap = () => [
  { level: 'info', message: 'fell asleep', act: 'sleep', energy: 0 },
  { after: 9, level: 'debug', message: 'dreamt about sausages', sausages: between(3, 200), energy: 30 },
  { after: 9, level: 'info', message: 'woke up', act: 'wake', energy: 45 },
]

export class Life {
  energy = 75
  #plan = []
  #bag = []

  // next is what the dog does now, and how many seconds after the last thing.
  next() {
    if (!this.#plan.length) this.#plan = this.energy < 20 ? nap() : this.#habit()
    const { after = between(4, 8), act, energy, ...line } = this.#plan.shift()
    this.energy = Math.max(0, Math.min(100, this.energy + energy))
    return { after, act, line: { ...line, energy: this.energy } }
  }

  // wake ends a nap early.
  wake() { this.#plan = []; this.energy = Math.max(this.energy, 40) }

  // #habit goes through all of them before one comes back.
  #habit() {
    if (!this.#bag.length) this.#bag = habits.map(habit => [Math.random(), habit]).sort((a, b) => a[0] - b[0])
    return this.#bag.pop()[1]()
  }
}
