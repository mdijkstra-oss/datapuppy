// Prints a morning of the dog on the website, for the recording in site.tape.
import { Life } from '../site/life.js'

const life = new Life(), things = Array.from({ length: 160 }, () => life.next())
let at = Date.now() - things.reduce((all, { after }) => all + after * 1000, 0)
for (const { after, line: { level, message, ...more } } of things) {
  at += after * 1000
  console.log(JSON.stringify({ time: new Date(at).toISOString(), level, message, service: 'dog', ...more }))
}
