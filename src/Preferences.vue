<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Check, RotateCcw, ShieldCheck, Trash2 } from '@lucide/vue'
import { display, type Desktop, type Settings } from './model'
import { strings } from './strings'

const props = defineProps<{ initial: Settings; api: Desktop; busy: boolean }>()
const emit = defineEmits<{ save: [value: Settings, startup?:boolean]; clear: [] }>()
const draft = ref({ ...props.initial, categories: { ...props.initial.categories } })
const ignored = computed(() => Object.keys(draft.value.categories).filter(k => draft.value.categories[k] === 'ignore'))
const confirm = ref(false)
const text = computed(() => strings[draft.value.language])
const startup = ref(false)
const unavailable = ref(false)
const original = ref<boolean>()
onMounted(async () => {
  try { startup.value = original.value = await props.api.Startup() }
  catch { unavailable.value = true }
})
function submit() {
  const changed = original.value !== undefined && startup.value !== original.value
  emit('save',draft.value,changed ? startup.value : undefined)
}
</script>

<template>
  <form @submit.prevent="submit" :inert="confirm || busy">
    <div class="preferences">
      <h2>{{ text.settings }}</h2>
      <label>{{ text.language }}
        <select v-model="draft.language"><option value="zh">简体中文</option><option value="en">English</option></select>
      </label>
      <label>{{ text.rate }}<input required v-model.number="draft.hourly" type="number" min="0" max="100000" step="0.01" /></label>
      <label>{{ text.leave }}<input required v-model="draft.leave" type="time" /></label>
      <label>{{ text.idle }}<input required v-model.number="draft.idleMinutes" type="number" min="1" max="60" step="1" /></label>
      <label>{{ text.startup }}
        <small v-if="unavailable">{{ text.unavailable }}</small>
        <input v-else type="checkbox" role="switch" v-model="startup" :disabled="original===undefined" />
      </label>
      <label>{{ draft.language==='zh'?'岛屿光照':'Island light' }}
        <select v-model="draft.sky">
          <option v-for="(name,id) in (draft.language==='zh' ? {auto:'跟随时间',dawn:'清晨',day:'晴昼',dusk:'落日',night:'星夜'} : {auto:'Local time',dawn:'Dawn',day:'Day',dusk:'Dusk',night:'Night'})" :key="id" :value="id">{{ name }}</option>
        </select>
      </label>
      <label>{{ draft.language==='zh'?'安静模式':'Reduce motion' }}
        <input type="checkbox" role="switch" v-model="draft.quiet"/>
      </label>
      <label>{{ draft.language==='zh'?'记住应用图标':'Remember app icons' }}
        <input type="checkbox" role="switch" v-model="draft.rememberIcons"/>
      </label>
      <h2>{{ text.ignored }}</h2>
      <small v-if="!ignored.length">{{ text.none }}</small>
      <div v-for="name in ignored" :key="name" class="restore">
        <span class="truncate">{{ display(name,draft.language) }}</span>
        <button type="button" class="icon" :title="text.restore" @click="delete draft.categories[name]"><RotateCcw /></button>
      </div>
      <p><ShieldCheck :size="16" />{{ text.privacy }}</p>
      <button type="button" class="danger" @click="confirm=true"><Trash2 :size="15" />{{ text.clear }}</button>
    </div>
    <button class="command" :disabled="busy" type="submit"><Check :size="16" />{{ text.save }}</button>
  </form>
  <div v-if="confirm" class="shade">
    <div role="alertdialog" aria-modal="true" aria-labelledby="confirm">
      <h2 id="confirm">{{ text.question }}</h2>
      <p>{{ text.warning }}</p>
      <div class="actions">
        <button class="command subtle" @click="confirm=false">{{ text.cancel }}</button>
        <button class="command destructive" :disabled="busy" @click="confirm=false; emit('clear')">{{ text.confirm }}</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
form { flex:1; min-height:0; display:flex; flex-direction:column; gap:14px; padding-block:6px 20px }
.preferences { flex:1; overflow:auto; padding-right:5px }
h2 { margin:10px 0 }
label,.restore { display:flex; align-items:center; justify-content:space-between; gap:8px; min-height:47px; border-bottom:1px solid var(--edge) }
input,select { width:128px; background:#24282a; border:1px solid #454c4f; padding:6px 9px; color:white; font:inherit; border-radius:7px }
input[type=checkbox] { appearance:none; margin:0; cursor:pointer; background:#454c4f; border:0; width:38px; height:22px; padding:3px; border-radius:11px }
input[type=checkbox]::before { content:""; display:block; width:16px; height:16px; background:white; border-radius:50% }
input:checked { background:var(--mint) }
input:checked::before { transform:translateX(16px); background:#103026 }
input:disabled { opacity:.5; cursor:default }
input:focus-visible { outline-offset:2px }
.preferences h2:not(:first-child) { margin-top:20px }
p { color:var(--muted); line-height:1.7; font-size:13px; margin:14px 0 6px }
p svg { vertical-align:middle; margin-right:5px }
.danger { color:var(--coral); padding:7px 0 }
.shade { position:absolute; inset:0; background:#000a; display:grid; place-items:center; padding:36px }
[role=alertdialog] { background:#232629; border:1px solid #484b4f; padding:20px; border-radius:8px }
.actions { display:flex; justify-content:flex-end; gap:10px; margin-top:20px }
.destructive { background:var(--coral) }
</style>
