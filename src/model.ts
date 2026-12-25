export type Category = 'focus' | 'break' | 'other'
export type Period = 'day' | 'week' | 'month'
export type Choice = Category | 'ignore'
export type Language = 'zh' | 'en'
export type Settings = {
  rememberIcons: boolean
  sky: 'auto'|'dawn'|'day'|'dusk'|'night'
  quiet: boolean
  language: Language
  idleMinutes: number
  hourly: number
  leave: string
  categories: Record<string, Choice>
}
export type Usage = { name: string; category: Category; seconds: number }
export type Snapshot = {
  iconVersion: number
  today?: Record<Category,number>
  lifetime?: Record<Category,number>
  tray: boolean
  settings: Settings
  running: boolean
  warning: boolean
  rows: Usage[]
  current: Usage
  state: 'paused' | 'active' | 'idle' | 'ignored' | 'waiting'
}

export interface Desktop {
  Icons(): Promise<Record<string,string>>
  Snapshot(period: Period | 'live' | 'island'): Promise<Snapshot>
  HideToTray(): Promise<void>
  Startup(): Promise<boolean>
  SetStartup(enable: boolean): Promise<void>
  Export(period: Period): Promise<boolean>
  SavePostcard(png:string): Promise<boolean>
  SetRunning(on: boolean): Promise<void>
  Layout(compact: boolean, top: boolean): Promise<void>
  Save(settings: Settings): Promise<void>
  Clear(): Promise<void>
  Quit(): Promise<void>
}

export const categories: Category[] = ['focus', 'break', 'other']
const names = new Map(Object.entries({
  code: 'VS Code', antigravity: 'Antigravity', chatgpt: 'ChatGPT', codex: 'Codex',
  chrome: 'Chrome', msedge: 'Edge', weixin: '微信', wechat: '微信', explorer: '文件资源管理器',
  pycharm64: 'PyCharm', windowsterminal: 'Windows Terminal', idea64: 'IntelliJ IDEA',
  notepad: '记事本', bilibili: '哔哩哔哩', douyin: '抖音', winword: 'Word', wps: 'WPS'
}))

export function display(name: string, language: Language = 'zh') {
  if (language === 'en' && englishNames.has(name)) return englishNames.get(name)!
  return names.get(name) ?? name.slice(0, 1).toUpperCase() + name.slice(1)
}

const englishNames = new Map(Object.entries({
  weixin:'WeChat', wechat:'WeChat', explorer:'File Explorer', notepad:'Notepad',
  bilibili:'Bilibili', douyin:'Douyin'
}))

export function clock(seconds: number) {
  return [seconds / 3600, seconds / 60 % 60, seconds % 60]
    .map(v => Math.floor(v).toString().padStart(2, '0')).join(':')
}

export function remaining(now: Date, leave: string) {
  const [hour, minute] = leave.split(':').map(Number)
  const end = new Date(now)
  end.setHours(hour, minute, 0, 0)
  return Math.max(0, Math.ceil((end.valueOf() - now.valueOf()) / 1000))
}

export function summarize(rows: Usage[]) {
  const amounts = { focus: 0, break: 0, other: 0 }
  for (const row of rows) amounts[row.category] += row.seconds
  return breakdown(amounts)
}

export function breakdown(amounts: Record<Category,number>) {
  const total = amounts.focus + amounts.break + amounts.other
  let offset = 0
  const segments = categories.map(id => {
    const fraction = total ? amounts[id] / total : 0
    const segment = { id, seconds: amounts[id], fraction, offset }
    offset += fraction
    return segment
  })
  return { total, segments, amounts }
}
