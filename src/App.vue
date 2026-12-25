<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  ChevronDown, ChevronUp, CircleAlert, Clock3, Coffee, Ellipsis, Focus, GripVertical,
  ChartNoAxesColumn, Download, ListFilter, Mail, Minus, Pause, Play, Power, Settings2, ShieldCheck, TreePalm, Wallet, X
} from '@lucide/vue'
import IslandArt from './IslandArt.vue'
import Island from './Island.vue'
import Preferences from './Preferences.vue'
import { breakdown, clock, display, remaining, summarize } from './model'
import { strings } from './strings'
import type { Category, Choice, Desktop, Period, Settings, Snapshot } from './model'

declare global {
  interface Window {
    go?: { main: { App: Desktop } }
    runtime?: { EventsOn(name:string, callback:()=>void): () => void }
  }
}

const api = window.go?.main.App
const data = ref<Snapshot>()
const iconsByName = ref(new Map<string,string>())
let iconVersion = 0
const now = ref(new Date())
const compact = ref(false)
const editing = ref(false)
const tabs = [
  {id:'island',zh:'我的岛',en:'Island',icon:TreePalm},
  {id:'stats',zh:'统计',en:'Usage',icon:ChartNoAxesColumn},
  {id:'card',zh:'明信片',en:'Postcard',icon:Mail}
] as const
const view = ref<typeof tabs[number]['id']>('island')
const period = ref<Period>('day')
const requested = computed(()=>compact.value ? 'live' : view.value==='stats' ? period.value : 'island')
const loaded = ref('')
const localDay = computed(()=>now.value.toDateString())
const currentKey = computed(()=>`${localDay.value}:${requested.value}`)
const filter = ref<Category | 'all'>('all')
const busy = ref(false)
const failure = ref('')
const operationError = ref('')
const language = computed(() => data.value?.settings.language ?? 'zh')
const text = computed(() => strings[language.value])
watch(language, value => { document.documentElement.lang = value === 'en' ? 'en' : 'zh-CN' })
const appName = (name:string) => display(name, language.value)
const exported = ref(false)
const hidden = ref(false)
const icons = { focus: Focus, break: Coffee, other: Ellipsis }
const dateFormatter = computed(() => new Intl.DateTimeFormat(language.value, {month:'short',day:'numeric',weekday:'short'}))
const stats = computed(() => data.value?.today ? breakdown(data.value.today) : summarize(data.value?.rows ?? []))
const ranked = computed(() => (data.value?.rows ?? [])
  .filter(row => filter.value === 'all' || row.category === filter.value)
  .sort((a,b) => b.seconds - a.seconds || a.name.localeCompare(b.name)))
const left = computed(() => remaining(now.value, data.value?.settings.leave ?? '18:00'))
const active = computed(() => data.value?.state === 'active')
const status = computed(() => {
  const d = data.value
  if (!d) return text.value.connecting
  if (d.warning || failure.value) return text.value.storage
  return active.value ? appName(d.current.name) : text.value.states[d.state]
})
const money = (n: number) => '¥' + ((data.value?.settings.hourly ?? 0)*n/3600).toFixed(2)
let request = 0
let fetching = false
let timer = 0
let notice = 0
let resizeTimer = 0
const subscriptions: (()=>void)[] = []

async function refresh() {
  if (hidden.value) return
  const id = ++request
  if (!api) { failure.value = text.value.disconnected; return }
  fetching = true
  try {
    const key = currentKey.value
    const result = await api.Snapshot(requested.value)
    if (id !== request) return
    data.value = result
    loaded.value = key
    failure.value = ''
    if ((compact.value || view.value==='stats') && iconVersion !== result.iconVersion) {
      // A tray session can add several icons without any foreground UI updates.
      const images = await api.Icons().catch(() => null)
      if (id !== request || !images) return
      iconsByName.value = new Map(Object.entries(images))
      iconVersion = result.iconVersion
    }
  } catch (e) {
    if (id === request) failure.value = language.value === 'en' ? text.value.storage : String(e)
  } finally {
    if (id === request) fetching = false
  }
}
async function run(action: () => Promise<void>) {
  if (busy.value) return
  operationError.value = ''
  busy.value = true
  try { await action() }
  catch (e) { operationError.value = language.value === 'en' ? text.value.failed : String(e) }
  finally { await refresh(); busy.value = false }
}
async function layout(small: boolean, top = false) {
  if (!api) return
  await api.Layout(small, top)
  now.value = new Date()
  compact.value = small
  if (!small || !busy.value) await refresh()
}
function exportData() {
  run(async () => {
    exported.value = await api!.Export(period.value)
    clearTimeout(notice)
    notice = window.setTimeout(() => { exported.value = false }, 3000)
  })
}
function fit() {
  clearTimeout(resizeTimer)
  resizeTimer = window.setTimeout(() => {
    if (!hidden.value) api?.Layout(compact.value, false)
  }, 200)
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
function openView(id: typeof view.value) {
  if (view.value===id || busy.value) return
  view.value=id
  operationError.value=''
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
function save(value: Settings, startup?: boolean) {
  run(async () => {
    await api!.Save(value)
    filter.value = 'all'
    if (startup !== undefined) {
      try { await api!.SetStartup(startup) }
      catch { operationError.value = strings[value.language].startupFailed; return }
    }
    editing.value = false
  })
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
const needsClock = computed(() => !hidden.value && (!compact.value || data.value?.running || !data.value?.tray || !!failure.value))
function scheduleClock() {
  clearInterval(timer)
  if (!needsClock.value) return
  timer = window.setInterval(() => {
    now.value = new Date()
    // A slow snapshot must finish before polling again. User actions can still supersede it.
    if (!busy.value && !fetching && (loaded.value!==currentKey.value || data.value?.running || !data.value?.tray || failure.value)) refresh()
  }, 1000)
}
watch(needsClock,scheduleClock)
onMounted(() => {
  if (window.runtime) {
    const on = window.runtime.EventsOn
    subscriptions.push(on('refresh', refresh), on('resume', () => {
      if (hidden.value) return
      now.value = new Date()
      fit()
      return refresh()
    }), on('restore', () => {
      now.value = new Date()
      hidden.value = false
      layout(false)
    }), on('hidden', () => {
      hidden.value = true
      request++
      fetching = false
      clearTimeout(resizeTimer)
    }))
  }
  refresh()
  scheduleClock()
  window.addEventListener('resize', fit)
  window.screen.orientation?.addEventListener('change', fit)
  window.addEventListener('keydown',escape)
})
onUnmounted(() => {
  clearInterval(timer)
  clearTimeout(notice)
  clearTimeout(resizeTimer)
  subscriptions.forEach(stop => stop())
  window.removeEventListener('resize', fit)
  window.screen.orientation?.removeEventListener('change', fit)
  window.removeEventListener('keydown',escape)
})
</script>

<template>
  <main v-if="compact && data" class="pill">
    <div class="drag grip" :title="text.drag"><GripVertical :size="15" /></div>
    <button class="mini" :title="text.stats" @click="layout(false)">
      <img v-if="iconsByName.get(data.current.name)" :src="iconsByName.get(data.current.name)" width="22" height="22" alt="" @error="iconsByName.delete(data.current.name)" />
      <TreePalm v-else :size="21" class="mint" />
      <strong class="truncate">{{ status }}</strong>
      <span v-if="active" :class="data.current.category">{{ text.labels[data.current.category] }}</span>
      <time>{{ clock(data.current.seconds) }}</time>
    </button>
    <button class="icon" :title="data.running ? text.pause : text.start" :disabled="busy" @click="toggle">
      <component :is="data.running ? Pause : Play" :size="16" fill="currentColor"/>
    </button>
    <button class="icon" :title="text.expand" @click="layout(false)"><ChevronDown /></button>
  </main>
  <main v-else class="panel">
    <header>
      <div class="brand drag"><TreePalm class="mint" :size="23" /> FocusIsland</div>
      <button v-if="editing" class="icon" :title="text.close" :disabled="busy" @click="editing=false"><X /></button>
      <template v-else>
        <button class="icon" :title="text.settings" :disabled="!data || busy" @click="editing=true"><Settings2 /></button>
        <button class="icon" :title="text.compact" :disabled="!data || busy" @click="layout(true,true)"><ChevronUp /></button>
        <button v-if="data?.tray" class="icon" :title="text.hide" :disabled="busy" @click="run(() => api!.HideToTray())"><Minus /></button>
        <button class="icon exit" :title="text.quit" @click="api?.Quit()"><Power /></button>
      </template>
    </header>
    <div v-if="failure || operationError || data?.warning" role="alert">
      <CircleAlert :size="16" />{{ failure || operationError || text.unsaved }}
    </div>
    <template v-if="data">
      <Preferences v-if="editing" :initial="data.settings" :api="api!" :busy="busy" @save="save" @clear="clearData" />
      <template v-else>
        <nav class="views" :aria-label="language==='zh'?'主视图':'Views'">
          <button v-for="tab in tabs" :key="tab.id" :aria-pressed="view===tab.id" :disabled="busy" @click="openView(tab.id)">
            <component :is="tab.icon" :size="15"/>{{ tab[language] }}
          </button>
        </nav>
        <div v-if="loaded!==currentKey" class="empty">{{ text.connecting }}</div>
        <Island v-else-if="view!=='stats'" :data="data" :now="now" :api="api!" :hidden="hidden" :postcard="view==='card'"/>
        <template v-else>
        <div class="range">
          <nav :aria-label="text.range">
            <button v-for="(label,id) in text.periods" :key="id" :aria-pressed="period===id" @click="choose(id)">{{ label }}</button>
          </nav>
          <span>{{ dateFormatter.format(now) }}</span>
        </div>
        <section class="summary" :aria-label="text.distribution">
          <div class="ring">
            <svg viewBox="0 0 124 124" aria-hidden="true">
              <circle cx="62" cy="62" r="55" stroke="#303536" />
              <circle v-for="part in stats.segments" :key="part.id" cx="62" cy="62" r="55"
                :class="part.id" pathLength="100" :stroke-dashoffset="-100 * part.offset"
                :stroke-dasharray="`${part.fraction * 100} ${100 - part.fraction * 100}`" />
            </svg>
            <div><time>{{ clock(stats.total) }}</time><span>{{ text.total }}</span></div>
          </div>
          <div class="legend">
            <div v-for="part in stats.segments" :key="part.id">
              <component :is="icons[part.id]" :class="part.id" :size="16" />
              {{ text.labels[part.id] }}<time>{{ clock(part.seconds) }}</time>
              <small>{{ stats.total ? Math.round(part.fraction*100) + '%' : '–' }}</small>
            </div>
          </div>
        </section>
        <div class="earnings">
          <button :title="text.setRate" @click="editing=true"><Wallet :size="15" />
            {{ data.settings.hourly ? `${text.estimated} ${money(stats.total)}` : text.setRate }}</button>
          <span v-if="data.settings.hourly" class="break">{{ text.labels.break }} {{ money(stats.amounts.break) }}</span>
          <span v-else><ShieldCheck :size="15" />{{ text.local }}</span>
        </div>
        <section class="ranking">
          <div class="heading"><h2>{{ text.ranking }}</h2>
            <small aria-live="polite" :class="{mint:exported}">{{ exported ? text.exported : `${ranked.length} ${language==='en' && ranked.length===1 ? 'app' : text.apps}` }}</small>
            <label class="filter"><ListFilter :size="15" />
              <select :aria-label="text.filter" v-model="filter">
                <option value="all">{{ text.all }}</option>
                <option v-for="part in stats.segments" :key="part.id" :value="part.id">{{ text.labels[part.id] }}</option>
              </select>
            </label>
            <button class="icon" :title="text.export" :aria-label="text.export" :disabled="busy || !stats.total" @click="exportData"><Download /></button>
          </div>
          <div v-if="!ranked.length" class="empty">
            <IslandArt />
            <span>{{ filter!=='all' ? text.emptyFilter : data.running ? text.emptyRunning : text.empty }}</span>
          </div>
          <ul v-else>
            <li v-for="row in ranked" :key="row.name">
              <img v-if="iconsByName.get(row.name)" :src="iconsByName.get(row.name)" width="30" height="30" alt="" @error="iconsByName.delete(row.name)" />
              <span v-else :class="['avatar',row.category]">{{ appName(row.name).slice(0,1) }}</span>
              <div class="appname"><b class="truncate" :title="row.name+'.exe'">{{ appName(row.name) }}</b>
                <div class="track"><i :class="row.category" :style="{width: `${100*row.seconds/stats.total}%`}" /></div>
              </div>
              <select :aria-label="appName(row.name)+' '+text.category" :class="row.category" :disabled="busy"
                :value="row.category" @change="classify(row.name,$event)">
                <option v-for="(label,id) in text.labels" :key="id" :value="id">{{ label }}</option>
              </select>
              <time>{{ clock(row.seconds) }}</time>
            </li>
          </ul>
        </section>
        </template>
        <footer>
          <div class="footnote">
            <strong class="truncate"><i :class="{live:data.running}" />{{ status }}</strong>
            <span><Clock3 :size="12" /> {{ left ? `${text.left} ${clock(left)}` : text.finished }}</span>
          </div>
          <button :class="['command',{subtle:data.running}]" :disabled="busy" @click="toggle">
            <component :is="data.running ? Pause : Play" :size="15" fill="currentColor" />
            {{ data.running ? text.pause : text.start }}
          </button>
        </footer>
      </template>
    </template>
  </main>
</template>
