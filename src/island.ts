import type { Category, Settings } from './model'

export type Totals = Record<Category,number>
export type Sky = Exclude<Settings['sky'],'auto'>

export function skyAt(hour:number, choice:Settings['sky']): Sky {
  if (choice && choice !== 'auto') return choice
  if (hour < 5 || hour >= 20) return 'night'
  if (hour < 8) return 'dawn'
  return hour < 17 ? 'day' : 'dusk'
}

export function growth(t:Totals) {
  const sun = Math.floor(t.focus / 300)
  const joy = Math.floor(t.break / 300)
  const xp = Math.floor((t.focus + t.break + t.other) / 60)
  // Each level takes another five minutes, starting at five.
  const threshold = (level:number) => 5 * level * (level - 1) / 2
  let level = 1
  while (level < 50 && xp >= threshold(level+1)) level++
  const remaining = level === 50 ? 0 : threshold(level+1) - xp
  const fraction = level === 50 ? 1 : 1 - remaining / (5 * level)
  const landmarks = [
    { target:3, zh:'小屋落成', en:'Home sweet home' },
    { target:5, zh:'码头开放', en:'Harbor master' },
    { target:10, zh:'灯塔守望者', en:'Keeper of light' },
    { target:20, zh:'扬帆出海', en:'Sea voyager' },
    { target:50, zh:'群岛之主', en:'Archipelago' }
  ].map(b=>({...b,value:level}))
  const upcoming = landmarks.find(b=>b.target>level)
  const next = upcoming && {...upcoming, minutes:threshold(upcoming.target)-xp}
  const badges = [
    { value:xp, target:1, zh:'初次登岛', en:'Landfall' },
    { value:sun, target:1, zh:'第一缕阳光', en:'First light' },
    { value:joy, target:1, zh:'浪花收藏家', en:'Wave collector' },
    { value:Math.min(sun,joy), target:3, zh:'张弛有度', en:'In balance' },
    ...landmarks
  ].map(b => ({...b, unlocked:b.value>=b.target}))
  return {sun,joy,xp,level,fraction,remaining,badges,next}
}

export function persona(t:Totals) {
  const seconds = t.focus + t.break + t.other
  if (!seconds) return {zh:'等待启航',en:'Ready to sail'}
  if (seconds < 300) return {zh:'浅滩漫步者',en:'Shore explorer'}
  if (t.focus >= seconds*.75) return {zh:'深海专注家',en:'Deep diver'}
  if (t.break >= seconds*.55) return {zh:'带薪冲浪手',en:'Wave rider'}
  if (t.other >= seconds*.5) return {zh:'未知海域探索家',en:'Ocean explorer'}
  if (Math.abs(t.focus-t.break) <= seconds*.15) return {zh:'端水艺术家',en:'Balance artist'}
  return t.focus>t.break ? {zh:'顺风领航员',en:'Navigator'} : {zh:'快乐掌舵人',en:'Joy captain'}
}
