<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import {
  ChevronDown, ChevronUp, CircleAlert, Clock3, Coffee, Ellipsis, Focus, GripVertical,
  ListFilter, Pause, Play, Power, Settings2, ShieldCheck, TreePalm, Wallet, X
} from '@lucide/vue'
import IslandArt from './IslandArt.vue'
import Preferences from './Preferences.vue'
import { clock, display, labels, periods, remaining, summarize } from './model'
import type { Category, Choice, Desktop, Period, Settings, Snapshot } from './model'

declare global {
  interface Window { go?: { main: { App: Desktop } } }
}

const api = window.go?.main.App
const data = ref<Snapshot>()
const iconsByName = ref(new Map<string,string>())
const now = ref(new Date())
const compact = ref(false)
const editing = ref(false)
const period = ref<Period>('day')
const filter = ref<Category | 'all'>('all')
const busy = ref(false)
const failure = ref('')
const operationError = ref('')
const states = { paused: '已暂停', waiting: '等待切换应用', idle: '已离开', ignored: '已忽略', active: '记录中' }
const icons = { focus: Focus, break: Coffee, other: Ellipsis }
const dateFormatter = new Intl.DateTimeFormat('zh-CN', {month:'long',day:'numeric',weekday:'short'})
const stats = computed(() => summarize(data.value?.rows ?? []))
const ranked = computed(() => (data.value?.rows ?? [])
  .filter(row => filter.value === 'all' || row.category === filter.value)
  .sort((a,b) => b.seconds - a.seconds || a.name.localeCompare(b.name)))
const left = computed(() => remaining(now.value, data.value?.settings.leave ?? '18:00'))
const active = computed(() => data.value?.state === 'active')
const status = computed(() => {
  const d = data.value
  if (!d) return '连接中'
  if (d.warning || failure.value) return '存储异常'
  return active.value ? display(d.current.name) : states[d.state]
})
const money = (n: number) => '¥' + ((data.value?.settings.hourly ?? 0)*n/3600).toFixed(2)
let request = 0
let timer = 0

async function refresh() {
  const id = ++request
  if (!api) { failure.value = '未连接桌面服务'; return }
  try {
    const result = await api.Snapshot(period.value)
    if (id !== request) return
    data.value = result
    failure.value = ''
    const name = result.current.name
    if (name && !iconsByName.value.has(name)) {
      const icon = await api.Icon(name)
      if (id !== request) return
      if (iconsByName.value.size >= 256) iconsByName.value.clear()
      iconsByName.value.set(name,icon)
    }
  } catch (e) {
    if (id === request) failure.value = String(e)
  }
}
async function run(action: () => Promise<void>) {
  if (busy.value) return
  operationError.value = ''
  busy.value = true
  try { await action() }
  catch (e) { operationError.value = String(e) }
  finally { await refresh(); busy.value = false }
}
async function layout(small: boolean, top = false) {
  if (!api) return
  await api.Layout(small, top)
  compact.value = small
}
function toggle() {
  if (!api || !data.value) return
  const start = !data.value.running
  run(async () => {
    await api.SetRunning(start)
    if (start && !stats.value.total && !compact.value) await layout(true, true)
  })
}
function choose(p: Period) {
  filter.value = 'all'
  period.value = p
  refresh()
}
function classify(name: string, event: Event) {
  const settings = data.value!.settings
  const cat = (event.target as HTMLSelectElement).value as Choice
  run(async () => {
    await api!.Save({ ...settings, categories: { ...settings.categories, [name]: cat } })
    if (cat === 'ignore') iconsByName.value.delete(name)
  })
}
function save(value: Settings) {
  run(async () => { await api!.Save(value); editing.value = false; filter.value = 'all' })
}
function clearData() {
  run(async () => {
    await api!.Clear()
    iconsByName.value.clear()
    editing.value = false
    filter.value = 'all'
    period.value = 'day'
  })
}
function escape(e: KeyboardEvent) {
  if (e.key !== 'Escape' || busy.value) return
  if (editing.value) editing.value = false
  else if (!compact.value) layout(true, true)
}
onMounted(() => {
  refresh()
  timer = window.setInterval(() => {
    now.value = new Date()
    if (!busy.value && (data.value?.running || failure.value || now.value.getSeconds() === 0)) refresh()
  }, 1000)
  window.addEventListener('keydown',escape)
})
onUnmounted(() => { clearInterval(timer); window.removeEventListener('keydown',escape) })
</script>

<template>
  <main v-if="compact && data" class="pill">
    <div class="drag grip" title="拖动专注岛"><GripVertical :size="15" /></div>
    <button class="mini" title="展开统计" @click="layout(false)">
      <img v-if="iconsByName.get(data.current.name)" :src="iconsByName.get(data.current.name)" width="22" height="22" alt="" />
      <TreePalm v-else :size="21" class="mint" />
      <strong class="truncate">{{ status }}</strong>
      <span v-if="active" :class="data.current.category">{{ labels[data.current.category] }}</span>
      <time>{{ clock(data.current.seconds) }}</time>
    </button>
    <button class="icon" :title="data.running ? '暂停记录' : '开始记录'" @click="toggle">
      <component :is="data.running ? Pause : Play" :size="16" fill="currentColor"/>
    </button>
    <button class="icon" title="展开专注岛" @click="layout(false)"><ChevronDown /></button>
  </main>
  <main v-else class="panel">
    <header>
      <div class="brand drag"><TreePalm class="mint" :size="23" /> FocusIsland</div>
      <button v-if="editing" class="icon" title="关闭设置" @click="editing=false"><X /></button>
      <template v-else>
        <button class="icon" title="偏好设置" :disabled="!data" @click="editing=true"><Settings2 /></button>
        <button class="icon" title="收起到桌面顶部" :disabled="!data" @click="layout(true,true)"><ChevronUp /></button>
        <button class="icon exit" title="退出专注岛" @click="api?.Quit()"><Power /></button>
      </template>
    </header>
    <div v-if="failure || operationError || data?.warning" role="alert">
      <CircleAlert :size="16" />{{ failure || operationError || '记录尚未写入磁盘' }}
    </div>
    <template v-if="data">
      <Preferences v-if="editing" :initial="data.settings" :busy="busy" @save="save" @clear="clearData" />
      <template v-else>
        <div class="range">
          <nav aria-label="统计周期">
            <button v-for="(label,id) in periods" :key="id" :aria-pressed="period===id" @click="choose(id)">{{ label }}</button>
          </nav>
          <span>{{ dateFormatter.format(now) }}</span>
        </div>
        <section class="summary" aria-label="时间分布">
          <div class="ring">
            <svg viewBox="0 0 124 124" aria-hidden="true">
              <circle cx="62" cy="62" r="55" stroke="#303536" />
              <circle v-for="part in stats.segments" :key="part.id" cx="62" cy="62" r="55"
                :class="part.id" pathLength="100" :stroke-dashoffset="-100 * part.offset"
                :stroke-dasharray="`${part.fraction * 100} ${100 - part.fraction * 100}`" />
            </svg>
            <div><time>{{ clock(stats.total) }}</time><span>活跃时长</span></div>
          </div>
          <div class="legend">
            <div v-for="part in stats.segments" :key="part.id">
              <component :is="icons[part.id]" :class="part.id" :size="16" />
              {{ labels[part.id] }}<time>{{ clock(part.seconds) }}</time>
              <small>{{ stats.total ? Math.round(part.fraction*100) + '%' : '–' }}</small>
            </div>
          </div>
        </section>
        <div class="earnings">
          <button title="设置时薪" @click="editing=true"><Wallet :size="15" />
            {{ data.settings.hourly ? `预估 ${money(stats.total)}` : '设置时薪' }}</button>
          <span v-if="data.settings.hourly" class="break">摸鱼 {{ money(stats.amounts.break) }}</span>
          <span v-else><ShieldCheck :size="15" />仅本机存储</span>
        </div>
        <section class="ranking">
          <div class="heading"><h2>应用排行</h2><small>{{ ranked.length }} 个应用</small>
            <label class="filter"><ListFilter :size="15" />
              <select aria-label="筛选分类" v-model="filter">
                <option value="all">全部</option>
                <option v-for="part in stats.segments" :key="part.id" :value="part.id">{{ labels[part.id] }}</option>
              </select>
            </label>
          </div>
          <div v-if="!ranked.length" class="empty">
            <IslandArt />
            <span>{{ filter!=='all' ? '这个分类还没有记录' : data.running ? '等待其他应用进入前台' : '还没有应用记录' }}</span>
          </div>
          <ul v-else>
            <li v-for="row in ranked" :key="row.name">
              <img v-if="iconsByName.get(row.name)" :src="iconsByName.get(row.name)" width="30" height="30" alt="" />
              <span v-else :class="['avatar',row.category]">{{ display(row.name).slice(0,1) }}</span>
              <div class="appname"><b class="truncate" :title="row.name+'.exe'">{{ display(row.name) }}</b>
                <div class="track"><i :class="row.category" :style="{width: `${100*row.seconds/stats.total}%`}" /></div>
              </div>
              <select :aria-label="display(row.name)+' 分类'" :class="row.category" :disabled="busy"
                :value="row.category" @change="classify(row.name,$event)">
                <option v-for="(label,id) in labels" :key="id" :value="id">{{ label }}</option>
              </select>
              <time>{{ clock(row.seconds) }}</time>
            </li>
          </ul>
        </section>
        <footer>
          <div class="footnote">
            <strong class="truncate"><i :class="{live:data.running}" />{{ status }}</strong>
            <span><Clock3 :size="12" /> {{ left ? `下班倒计时 ${clock(left)}` : '今天已到下班时间' }}</span>
          </div>
          <button :class="['command',{subtle:data.running}]" :disabled="busy" @click="toggle">
            <component :is="data.running ? Pause : Play" :size="15" fill="currentColor" />
            {{ data.running ? '暂停记录' : '开始记录' }}
          </button>
        </footer>
      </template>
    </template>
  </main>
</template>
