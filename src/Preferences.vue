<script setup lang="ts">
import { computed, ref } from 'vue'
import { Check, RotateCcw, ShieldCheck, Trash2 } from '@lucide/vue'
import { display, type Settings } from './model'

const props = defineProps<{ initial: Settings; busy: boolean }>()
const emit = defineEmits<{ save: [value: Settings]; clear: [] }>()
const draft = ref({ ...props.initial, categories: { ...props.initial.categories } })
const ignored = computed(() => Object.keys(draft.value.categories).filter(k => draft.value.categories[k] === 'ignore'))
const confirm = ref(false)
</script>

<template>
  <form @submit.prevent="emit('save',draft)">
    <div class="preferences">
      <h2>偏好设置</h2>
      <label>时薪（元 / 小时）<input required v-model.number="draft.hourly" type="number" min="0" max="100000" step="0.01" /></label>
      <label>下班时间<input required v-model="draft.leave" type="time" /></label>
      <label>空闲暂停（分钟）<input required v-model.number="draft.idleMinutes" type="number" min="1" max="60" step="1" /></label>
      <h2>忽略的应用</h2>
      <small v-if="!ignored.length">暂无</small>
      <div v-for="name in ignored" :key="name" class="restore">
        <span class="truncate">{{ display(name) }}</span>
        <button type="button" class="icon" title="恢复默认分类" @click="delete draft.categories[name]"><RotateCcw /></button>
      </div>
      <p><ShieldCheck :size="16" />应用用时与时薪仅保存在这台电脑上。</p>
      <button type="button" class="danger" @click="confirm=true"><Trash2 :size="15" />清空使用记录</button>
    </div>
    <button class="command" :disabled="busy" type="submit"><Check :size="16" />保存设置</button>
  </form>
  <div v-if="confirm" class="shade">
    <div role="alertdialog" aria-modal="true" aria-labelledby="confirm">
      <h2 id="confirm">清空全部使用记录？</h2>
      <p>计时将暂停，所有日期的记录都会被删除且无法恢复。已保存的设置将保留。</p>
      <div class="actions">
        <button class="command subtle" @click="confirm=false">取消</button>
        <button class="command destructive" :disabled="busy" @click="confirm=false; emit('clear')">确认清空</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
form { flex:1; min-height:0; display:flex; flex-direction:column; gap:14px; padding-block:6px 20px }
.preferences { flex:1; overflow:auto; padding-right:5px }
h2 { margin:10px 0 }
label,.restore { display:flex; align-items:center; justify-content:space-between; min-height:54px; border-bottom:1px solid var(--edge) }
input { width:122px; background:#24282a; border:1px solid #3c4245; padding:7px 10px; color:white; font:inherit; border-radius:7px }
.preferences h2:not(:first-child) { margin-top:20px }
p { color:var(--muted); line-height:1.7; font-size:13px; margin:20px 0 10px }
p svg { vertical-align:middle; margin-right:5px }
.danger { color:var(--coral); padding:7px 0 }
.shade { position:absolute; inset:0; background:#000a; display:grid; place-items:center; padding:36px }
[role=alertdialog] { background:#232629; border:1px solid #484b4f; padding:20px; border-radius:8px }
.actions { display:flex; justify-content:flex-end; gap:10px; margin-top:20px }
.destructive { background:var(--coral) }
</style>
