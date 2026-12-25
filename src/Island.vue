<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { Award, Check, CloudRain, Heart, LockKeyhole, MapPin, Sparkles, Sun, X, Download } from '@lucide/vue'
import { breakdown, clock, type Snapshot, type Desktop } from './model'
import { growth, persona, skyAt } from './island'
import { drawScene, type Mood, type Scene } from './scene'
import { strings } from './strings'

const props = defineProps<{ data:Snapshot; now:Date; api:Desktop; hidden:boolean; postcard:boolean }>()
const lang = computed(()=>props.data.settings.language)
const en = computed(()=>lang.value==='en')
const labels = computed(()=>strings[lang.value].labels)
const totals = computed(()=>breakdown(props.data.today ?? {focus:0,other:0,break:0}))
const progress = computed(()=>growth(props.data.lifetime ?? {focus:0,other:0,break:0}))
const count = computed(()=>progress.value.badges.filter(b=>b.unlocked).length)
const next = computed(()=>progress.value.next)
const title = computed(()=>persona(totals.value.amounts)[lang.value])
const mood = computed<Mood>(() => {
  if (props.data.state==='active' && props.data.current.category!=='other') return props.data.current.category
  return props.data.state==='idle' ? 'idle' : 'rest'
})
const quiet = computed(()=>props.data.settings.quiet || reduced.value)
const sky = computed(()=>skyAt(props.now.getHours(),props.data.settings.sky))
const rain = ref(false)
const showBadges = ref(false)
const pet = ref(false)
const reply = ref(0)
const stage = ref<HTMLCanvasElement>()
const card = ref<HTMLCanvasElement>()
const saving = ref(false)
const feedback = ref('')
const media = window.matchMedia('(prefers-reduced-motion: reduce)')
const reduced = ref(media.matches)
const scene = computed<Scene>(()=>({sky:sky.value, island:progress.value, mood:mood.value, rain:rain.value}))
const captions = {
  focus:['键盘归你，回车键归我。','You type. I get the Enter key.'],
  break:['我负责看海，你负责发呆。','I watch the waves. You daydream.'],
  idle:['给你留了半张吊床。','I saved you half the hammock.'],
  rest:['今天的第一朵云，像一块吐司。','The first cloud looks like toast.']
}
const replies = [
  ['摸摸收到，回赠一颗小贝壳。','One seashell for that head pat.'],
  ['刚才那阵风，把烦恼吹跑了。','The breeze carried our worries away.'],
  ['今天也不用成为全岛最忙的人。','No need to be the busiest one here.'],
  ['我的待办只有一条：陪你。','My only task today? Keeping you company.']
]
const line = computed(()=> {
  const idx=en.value?1:0
  if (pet.value) return replies[(reply.value-1)%replies.length][idx]
  if (rain.value) return en.value?'The rain sounds like tiny footsteps.':'雨点落在屋顶，像小小的脚步。'
  if (sky.value==='night' && mood.value==='rest') return en.value?'I left the moon on for you.':'月亮没关，给你留着呢。'
  return captions[mood.value][idx]
})
let tick = 1
let timer = 0
let petTimer = 0
function greet() {
  reply.value++
  pet.value = true
  clearTimeout(petTimer)
  petTimer = window.setTimeout(()=>{pet.value=false},3200)
}
function paint() {
  if (!stage.value || props.hidden || showBadges.value) return
  const ctx = stage.value.getContext('2d')!
  drawScene(ctx,scene.value,tick,pet.value)
  if (!card.value) return
  const c=card.value.getContext('2d')!
  c.imageSmoothingEnabled=false
  c.fillStyle='#faf7ea'
  c.fillRect(0,0,864,864)
  c.drawImage(stage.value,0,0,864,432)
  function text(str:string,x:number,y:number,size:number,color:string,bold=false) {
    c.fillStyle=color
    c.font=`${bold?'bold ':''}${size}px "Segoe UI","Microsoft YaHei UI",sans-serif`
    c.fillText(str,x,y)
  }
  const d=props.now
  const date=[d.getFullYear(),d.getMonth()+1,d.getDate()].map(n=>String(n).padStart(2,'0')).join('.')
  text('FocusIsland',46,501,33,'#246c62',true)
  text(date,640,501,30,'#54615b')
  text(title.value,44,589,60,'#15372f',true)
  text(`Lv.${progress.value.level}`,668,586,38,'#246c62',true)
  c.fillStyle='#a2b8b1'
  for(let i=46;i<816;i+=18) c.fillRect(i,633,10,2)
  totals.value.segments.forEach((s,i)=>{
    text(labels.value[s.id],46+i*268,704,32,['#177059','#a6492b','#604991'][i],true)
    text(clock(s.seconds),46+i*268,767,45,'#19322f',true)
  })
  text(en.value?'Your time. Your island.':'上班养岛，下班看海。',46,830,26,'#526d62')
}
function schedule() {
  clearInterval(timer)
  paint()
  if (!quiet.value && !showBadges.value && !props.hidden && !props.postcard)
    timer=window.setInterval(()=>{ tick=(tick+1)%1480; paint() },180)
}
function motion() { reduced.value=media.matches }
watch([quiet,showBadges,()=>props.hidden,()=>props.postcard],schedule,{flush:'post'})
// Live snapshots arrive every second. Repaint a still island only when visible details change.
watch([sky,mood,rain,pet,()=>progress.value.level,()=>!!progress.value.sun,()=>!!progress.value.joy,
  ()=>props.postcard ? totals.value : null,lang],paint,{flush:'post'})
watch(()=>props.postcard,()=>{showBadges.value=false;pet.value=false;feedback.value=''})
onMounted(()=>{ media.addEventListener('change',motion); schedule() })
onUnmounted(()=>{ clearInterval(timer); clearTimeout(petTimer); media.removeEventListener('change',motion) })
async function saveCard() {
  if(!card.value || saving.value) return
  saving.value=true
  feedback.value=''
  try {
    if(await props.api.SavePostcard(card.value.toDataURL('image/png').split(',')[1]))
      feedback.value=en.value?'Saved':'已保存'
  } catch { feedback.value=en.value?'Save failed':'保存失败' }
  finally { saving.value=false }
}
</script>

<template>
  <section class="world" :class="{post:postcard}">
    <button class="land" v-show="!postcard && !showBadges" :aria-label="en?'Pet Miso':'摸摸小满'" @click="greet">
      <canvas ref="stage" width="216" height="108" />
    </button>
    <template v-if="postcard">
      <canvas class="print" ref="card" width="864" height="864" :aria-label="title"/>
      <div class="save">
        <small role="status">{{ feedback || (en?'App names and income excluded':'不含应用名和收入') }}</small>
        <button class="command subtle" :disabled="saving || !totals.total" @click="saveCard"><Download :size="16"/>{{ en?'Save PNG':'保存明信片' }}</button>
      </div>
    </template>
    <template v-else-if="showBadges">
      <div class="line"><h2>{{ en?'Island badges':'岛屿徽章' }} · {{ count }}/{{ progress.badges.length }}</h2>
        <button class="icon" :title="en?'Back to island':'返回小岛'" @click="showBadges=false"><X/></button>
      </div>
      <div class="badges">
        <div v-for="(b,i) in progress.badges" :key="b.en" :class="{earned:b.unlocked}">
          <component :is="b.unlocked ? Award : LockKeyhole" :size="22"/>
          <div><strong>{{ b[lang] }}</strong>
            <small>{{ [en?'Minutes':'活跃分钟',en?'Sun':'阳光',en?'Joy':'快乐值',en?'Sun & joy':'阳光和快乐值各'][i] ?? 'Lv.' }} {{ Math.min(b.value,b.target) }}/{{ b.target }}</small>
          </div>
          <Check v-if="b.unlocked" :size="16"/>
        </div>
      </div>
    </template>
    <template v-else>
      <div class="line talk">
        <button @click="greet" :title="en?'Miso':'小满'" aria-live="polite"><Heart v-if="pet" :size="15" fill="currentColor"/><Sparkles v-else :size="15"/>{{ line }}</button>
        <button class="icon" :title="en?'Rain':'小雨'" :aria-pressed="rain" @click="rain=!rain"><CloudRain/></button>
      </div>
      <div class="line level">
        <h2>Lv.{{ progress.level }} <small>{{ progress.remaining ? (en?`${progress.remaining} min to next level`:`再活跃 ${progress.remaining} 分钟升级`) : (en?'Max level':'已满级') }}</small></h2>
        <button :aria-label="en?'Island badges':'岛屿徽章'" :title="en?'Island badges':'岛屿徽章'" @click="showBadges=true"><Award :size="17"/>{{ count }}/{{ progress.badges.length }}</button>
      </div>
      <progress :value="progress.fraction" max="1" :aria-label="en?'Growth':'成长进度'"/>
      <div class="line resources">
        <span><Sun :size="16" color="#ffd77d"/>{{ en?'Sun':'阳光' }} <b>{{ progress.sun }}</b></span>
        <span><Heart :size="15" color="#ff9e97"/>{{ en?'Joy':'快乐' }} <b>{{ progress.joy }}</b></span>
        <span>{{ en?'Today':'今日' }} <time>{{ clock(totals.total) }}</time></span>
      </div>
      <small v-if="next" class="line destination">
        <MapPin :size="14"/>Lv.{{ next.target }} · {{ next[lang] }}
        <span>{{ en?`${next.minutes} active min left`:`还需活跃 ${next.minutes} 分钟` }}</span>
      </small>
    </template>
  </section>
</template>

<style scoped>
.world { flex:1; min-height:0; display:flex; flex-direction:column; padding:0 0 12px; overflow-y:auto; scrollbar-width:thin }
.line,.save,.resources span,.badges>div { display:flex; align-items:center; justify-content:space-between; gap:6px }
.land { width:100%; flex:none; padding:0; overflow:hidden; border-radius:8px; aspect-ratio:2 }
.land:hover:not(:disabled) { filter:brightness(1.03) }
canvas { width:100%; display:block; image-rendering:pixelated }
.talk { padding:7px 0; min-height:50px; border-bottom:1px solid var(--edge); font-size:13px }
.talk button { text-align:left }
.talk button:first-child svg,.talk [aria-pressed=true],.level button { color:var(--mint) }
.level { padding-top:10px }
.level h2 { font-size:18px }
.level small { margin-left:6px; font-weight:400 }
.level button { font-size:13px; padding:6px }
progress { appearance:none; width:100%; height:6px; flex:none; border:0; margin:10px 0 14px }
progress::-webkit-progress-bar { background:#32393a; border-radius:4px; overflow:hidden }
progress::-webkit-progress-value { background:var(--mint) }
.resources { font-size:12px; color:var(--muted) }
.resources b,.resources time { color:#fff; font-size:14px }
.destination { margin-top:auto; padding-top:12px; justify-content:flex-start }
.destination svg { color:var(--mint) }
.destination span { margin-left:auto }
.badges { overflow:auto; margin-top:6px }
.badges>div { padding:8px; border-top:1px solid var(--edge); gap:14px; color:var(--muted) }
.badges>div>div { flex:1; display:grid; gap:2px }
.badges .earned { color:var(--mint) }
.post { align-items:center; gap:10px }
.print { height:calc(100% - 52px); width:auto; max-width:100%; aspect-ratio:1; object-fit:contain; border-radius:8px; image-rendering:auto }
.save { width:100% }
@media(max-height:550px) {
  .land { aspect-ratio:2.45 }
  .talk { padding:2px 0; min-height:40px }
  .level { padding-top:3px }
  progress { margin:5px 0 9px }
}
</style>
