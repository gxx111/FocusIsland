import test from 'node:test'
import assert from 'node:assert/strict'
import { clock, remaining, summarize, display } from '../src/model.ts'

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
