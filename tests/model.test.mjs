import test from 'node:test'
import assert from 'node:assert/strict'
import { clock, remaining, summarize, display } from '../src/model.ts'
import { growth, skyAt, persona } from '../src/island.ts'

test('island thresholds, balance and maximum level', () => {
  const at = (focus,rest=0,other=0) => growth({focus,break:rest,other})
  assert.equal(at(299).level,1)
  assert.equal(at(300).level,2)
  assert.equal(at(300).fraction,0)
  assert.equal(at(300).next.minutes,10)
  assert.equal(at(899).next.target,3)
  assert.equal(at(900).next.target,5)
  assert.equal(at(0,0,900).level,3)
  assert.equal(at(900,900).badges.filter(b=>b.unlocked).length,5)
  assert.equal(at(999999).level,50)
  assert.equal(at(999999).fraction,1)
  assert.equal(at(999999).next,undefined)
})

test('day phases and honest daily personas', () => {
  assert.deepEqual([4,5,8,17,20].map(hour=>skyAt(hour,'auto')),['night','dawn','day','dusk','night'])
  assert.equal(skyAt(19,'day'),'day')
  assert.equal(persona({focus:0,break:0,other:0}).en,'Ready to sail')
  assert.equal(persona({focus:300,break:0,other:0}).en,'Deep diver')
  assert.equal(persona({focus:100,break:300,other:0}).en,'Wave rider')
})

test('Duration retains hours beyond a day and a hundred hours', () => {
  assert.equal(clock(360061), '100:01:01')
  assert.equal(clock(0), '00:00:00')
})

test('Countdown ends at the configured time in local time', () => {
  const date = new Date(2026, 11, 25, 17, 59, 59)
  assert.equal(remaining(date, '18:00'), 1)
  assert.equal(remaining(date, '17:30'), 0)
})

test('Segments cover the ring without dividing by zero', () => {
  assert.ok(summarize([]).segments.every(x => x.fraction === 0))
  const { total, segments } = summarize([
    {category:'focus',seconds:90}, {category:'break',seconds:30}
  ])
  assert.equal(total, 120)
  assert.deepEqual(segments.map(s => s.offset), [0, 0.75, 1])
  assert.deepEqual(segments.map(s => s.fraction), [0.75, 0.25, 0])
})

test('Unknown applications display their own name', () => {
  assert.equal(display('chatgpt'), 'ChatGPT')
  assert.equal(display('constructor'), 'Constructor')
})
