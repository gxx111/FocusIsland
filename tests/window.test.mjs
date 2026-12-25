import { test } from 'node:test'
import assert from 'node:assert/strict'
import { mkdir } from 'node:fs/promises'
import { chromium } from 'playwright-core'
import { preview } from 'vite'

test('desktop window: first run, recording, filters, settings, clearing', async t => {
  const server = await preview({ preview: { host: '127.0.0.1', port: 0, open: false } })
  t.after(() => server.httpServer.close())
  const browser = await chromium.launch({ channel: 'msedge', headless: true })
  t.after(() => browser.close())
  const page = await browser.newPage({ viewport: { width: 430, height: 584 }, reducedMotion:'no-preference' })
  page.setDefaultTimeout(4000)
  const errors = []
  page.on('pageerror', err => errors.push(err.message))
  await mkdir('build/screens', { recursive: true })
  await page.addInitScript(() => {
    window.cardText = []
    const drawText = CanvasRenderingContext2D.prototype.fillText
    CanvasRenderingContext2D.prototype.fillText = function (...args) {
      if (this.canvas.width === 864) window.cardText.push(args[0])
      return drawText.apply(this,args)
    }
    let rows = []
    let settings = { language:'zh', sky:'day', quiet:false, rememberIcons:false, idleMinutes: 5, hourly: 0, leave: '18:00', categories: {} }
    let running = false
    window.handlers = {}
    window.runtime = { EventsOn(name, fn) {
      window.handlers[name] = fn
      return () => delete window.handlers[name]
    } }
    window.startup = false
    window.snapshots = 0
    const set = window.setInterval.bind(window)
    const clear = window.clearInterval.bind(window)
    window.intervals = new Map()
    window.setInterval = (fn,ms,...args) => {
      const id = set(fn,ms,...args)
      window.intervals.set(id,ms)
      return id
    }
    window.clearInterval = id => {
      window.intervals.delete(id)
      clear(id)
    }
    window.writes = 0
    window.iconCalls = 0
    window.iconVersion = 0
    const icon = document.createElement('canvas')
    icon.width = icon.height = 32
    icon.getContext('2d').fillRect(0,0,32,32)
    window.go = { main: { App: {
      async SavePostcard(image) { window.postcard = image; return true },
      async Startup() { return window.startup },
      async SetStartup(on) {
        window.writes++
        if (window.denied) throw new Error('denied')
        window.startup = on
      },
      async HideToTray() { window.handlers.hidden(); window.hiddenToTray = true },
      async Export(period) { window.exported = period; return !window.cancelExport },
      async Icons() {
        window.iconCalls++
        return window.iconVersion ? { chrome:icon.toDataURL(), codex:icon.toDataURL() } : {}
      },
      async Snapshot(period) {
        window.snapshots++
        window.lastPeriod = period
        const visible = rows.map(r => ({
          ...r, category: settings.categories[r.name] ?? r.category,
          seconds: r.seconds * (period === 'month' ? 22 : period === 'week' ? 5 : 1)
        })).filter(r => r.category !== 'ignore')
        const lifetime = {focus:0,break:0,other:0}
        visible.forEach(row => { lifetime[row.category]+=row.seconds })
        return { settings: structuredClone(settings), iconVersion:window.iconVersion, tray:true, running, rows: ['live','island'].includes(period) ? [] : visible,
          today: period==='island' ? lifetime : undefined,
          lifetime: period==='island' ? lifetime : undefined,
          state: running ? 'active' : 'paused', warning: false,
          current: running ? rows[0] : { name:'', category:'other', seconds:0 } }
      },
      async Layout(small) { window.small = small },
      async Save(s) { settings = JSON.parse(JSON.stringify(s)) },
      async Clear() { running = false; rows = [] },
      async SetRunning(on) {
        running = on
        rows = [
          { name:'antigravity', category:'focus', seconds:7560 },
          { name:'chrome', category:'other', seconds:3600 },
          { name:'bilibili', category:'break', seconds:1800 },
          { name:'codex', category:'focus', seconds:620 },
          { name:'very-long-process-name-to-check-clipping-of-labels', category:'other', seconds:15 }
        ]
      }
    } } }
  })
  const button = name => page.getByRole('button', { name, exact:true })
  const capture = async name => {
    await page.screenshot({ path:`build/screens/${name}.png`, animations:'disabled' })
    const overflow = await page.evaluate(() => {
      const main = document.querySelector('main')
      return [main.scrollWidth-main.clientWidth,main.scrollHeight-main.clientHeight]
    })
    assert.deepEqual(overflow,[0,0],name)
  }
  await page.goto(server.resolvedUrls.local[0])
  await button('开始记录').waitFor()
  await page.getByText('还需活跃 15 分钟').waitFor()
  await capture('initial')
  const island = page.locator('.land canvas')
  const intervals = () => page.evaluate(()=>Array.from(window.intervals.values()).sort((a,b)=>a-b))
  const beforeHide = await page.evaluate(()=>window.snapshots)
  await button('隐藏到托盘').click()
  await page.evaluate(()=>window.handlers.refresh())
  await page.evaluate(()=>window.handlers.resume())
  assert.deepEqual(await intervals(),[])
  assert.equal(await page.evaluate(()=>window.snapshots),beforeHide)
  await page.evaluate(()=>window.handlers.restore())
  await page.waitForFunction(n=>window.snapshots>n,beforeHide)
  assert.deepEqual(await intervals(),[180,1000])
  const frame = await island.evaluate(c=>c.toDataURL())
  await page.waitForFunction(f=>document.querySelector('.land canvas').toDataURL()!==f,frame)
  assert.ok(await island.evaluate(c => new Set(new Uint32Array(c.getContext('2d').getImageData(0,0,216,108).data.buffer)).size>90))
  await button('摸摸小满').click()
  await page.getByText(/回赠一颗小贝壳/).waitFor()
  await button('小雨').click()
  assert.equal(await button('小雨').getAttribute('aria-pressed'),'true')
  await button('明信片').click()
  assert.ok(await button('保存明信片').isDisabled())
  await button('统计').click()
  assert.ok(await button('导出本周期全部分类 CSV').isDisabled())
  await button('我的岛').click()
  await button('开始记录').click()
  await page.waitForFunction(() => window.small)
  await page.waitForFunction(() => window.lastPeriod === 'live')
  await page.setViewportSize({width:364,height:56})
  await capture('compact')
  await button('暂停记录').click()
  await button('开始记录').waitFor()
  const pausedCount = await page.evaluate(()=>window.snapshots)
  await page.evaluate(()=>window.handlers.resume())
  assert.deepEqual(await page.evaluate(()=>[window.snapshots,window.lastPeriod,window.small]),[pausedCount+1,'live',true])
  await button('开始记录').waitFor()
  assert.deepEqual(await intervals(),[])
  await page.evaluate(async ()=>{
    await window.go.main.App.SetRunning(true)
    await window.handlers.refresh()
  })
  await button('暂停记录').waitFor()
  assert.deepEqual(await intervals(),[1000])
  await button('暂停记录').click()
  await button('开始记录').waitFor()
  // Simulate opening the island from the tray with IPC slower than the clock.
  await page.evaluate(() => {
    window.handlers.hidden()
    window.iconVersion++
    const api = window.go.main.App
    const snapshot = api.Snapshot
    window.slowCalls = 0
    api.Snapshot = async period => {
      window.slowCalls++
      await new Promise(resolve=>{ window.finishSnapshot = resolve })
      return snapshot(period)
    }
    window.resumeSnapshots = () => {
      api.Snapshot = snapshot
      window.finishSnapshot()
    }
    window.handlers.restore()
  })
  await page.setViewportSize({width:430,height:584})
  await page.waitForFunction(()=>window.slowCalls >= 1)
  await page.waitForTimeout(1250)
  assert.equal(await page.evaluate(()=>window.slowCalls),1)
  await page.evaluate(()=>window.resumeSnapshots())
  await island.waitFor()
  await button('收起到桌面顶部').click()
  await button('展开专注岛').click()
  await button('岛屿徽章').click()
  await page.getByText('小屋落成').waitFor()
  await capture('badges')
  await button('返回小岛').click()
  await capture('grown')
  await button('明信片').click()
  await button('保存明信片').click()
  await page.getByText('已保存',{exact:true}).waitFor()
  assert.ok(await page.evaluate(()=>window.postcard.startsWith('iVBORw0KGgo')))
  assert.deepEqual(await page.locator('.print').evaluate(c=>[c.width,c.height]),[864,864])
  await capture('postcard')
  await button('统计').click()
  // No current app while paused. Both icons came from the hidden session.
  await page.waitForFunction(()=>document.querySelectorAll('.ranking li img').length===2 &&
    [...document.querySelectorAll('.ranking li img')].every(img=>img.naturalWidth===32))
  assert.equal(await page.locator('.ranking li .avatar').count(),3)
  assert.equal(await page.locator('.ranking li').filter({hasText:'Chrome'}).locator('img').count(),1)
  await button('本月').click()
  await page.getByText('83:04:50', {exact:true}).waitFor()
  assert.equal(await page.evaluate(()=>window.iconCalls),1)
  await button('导出本周期全部分类 CSV').click()
  await page.getByText('CSV 已保存').waitFor()
  assert.equal(await page.evaluate(() => window.exported),'month')
  await page.evaluate(() => { window.cancelExport = true })
  await button('导出本周期全部分类 CSV').click()
  await page.getByText('CSV 已保存').waitFor({state:'hidden'})
  await button('隐藏到托盘').click()
  await page.waitForFunction(() => window.hiddenToTray)
  assert.deepEqual(await intervals(),[])
  await page.evaluate(() => window.handlers.restore())
  await button('今日').click()
  await page.getByLabel('Chrome 分类').selectOption('focus')
  await page.getByText('03:16:20', {exact:true}).waitFor()
  await page.getByLabel('筛选分类').selectOption('focus')
  assert.equal(await page.locator('li').count(),3)
  await page.getByLabel('筛选分类').selectOption('all')
  await button('偏好设置').click()
  const remember = page.getByRole('switch',{name:'记住应用图标'})
  assert.equal(await remember.isChecked(),false)
  await remember.check()
  await page.getByLabel('时薪', {exact:false}).fill('50')
  await capture('settings')
  await button('保存设置').click()
  await page.getByText('摸鱼 ¥25.00').waitFor()
  await capture('daily')
  await button('明信片').click()
  await page.waitForFunction(()=>window.cardText.includes('03:16:20'))
  assert.doesNotMatch(await page.evaluate(()=>window.cardText.join(' ')),/antigravity|chrome|bilibili|codex|very-long|¥|25\.00|50\.00/i)
  await button('统计').click()
  await page.getByText('5 个应用').waitFor()
  await page.setViewportSize({width:375,height:584})
  await capture('narrow')
  await page.getByLabel('Chrome 分类').selectOption('ignore')
  await page.getByText('4 个应用').waitFor()
  assert.equal(await page.locator('.ranking li img').count(),1)
  await button('偏好设置').click()
  assert.equal(await remember.isChecked(),true)
  await button('恢复默认分类').click()
  await button('保存设置').click()
  await page.getByText('5 个应用').waitFor()
  assert.equal(await page.evaluate(() => window.writes),0)
  await button('偏好设置').click()
  await page.getByRole('switch',{name:'登录 Windows 时启动'}).check()
  await page.getByLabel('岛屿光照').selectOption('night')
  await page.getByRole('switch',{name:'安静模式'}).check()
  await page.getByLabel('界面语言').selectOption('en')
  await capture('preferences-en')
  await button('Save settings').click()
  await button('Preferences').waitFor()
  assert.equal(await page.evaluate(() => window.startup),true)
  await page.setViewportSize({width:375,height:490})
  await capture('english')
  await button('Island').click()
  await island.waitFor()
  await capture('night')
  const still = await island.evaluate(c=>c.toDataURL())
  await page.waitForTimeout(550)
  assert.equal(await island.evaluate(c=>c.toDataURL()),still)
  await button('Rain').click()
  assert.notEqual(await island.evaluate(c=>c.toDataURL()),still)
  await button('Rain').click()
  assert.equal(await island.evaluate(c=>c.toDataURL()),still)
  const skies = new Set([still])
  for (const phase of ['day','dawn','dusk']) {
    await button('Preferences').click()
    await page.getByLabel('Island light').selectOption(phase)
    await button('Save settings').click()
    await island.waitFor()
    await capture(phase)
    skies.add(await island.evaluate(c=>c.toDataURL()))
  }
  assert.equal(skies.size,4)
  await button('Usage').click()
  await button('Preferences').click()
  await page.getByRole('switch',{name:'Launch at Windows sign-in'}).uncheck()
  await page.evaluate(() => { window.denied = true })
  await button('Save settings').click()
  await page.getByRole('alert').getByText(/Could not update/).waitFor()
  assert.equal(await page.evaluate(() => window.startup),true)
  await page.evaluate(() => { window.denied = false })
  await page.getByLabel('Language').selectOption('zh')
  await button('保存设置').click()
  await button('偏好设置').waitFor()
  assert.equal(await page.evaluate(() => window.startup),false)
  await button('偏好设置').click()
  await button('清空使用记录').click()
  await button('取消').click()
  await button('清空使用记录').click()
  await button('确认清空').click()
  await page.getByText('还没有应用记录').waitFor()
  await button('我的岛').click()
  await page.getByText('Lv.1',{exact:false}).waitFor()
  assert.equal(await button('岛屿徽章').innerText(),'0/9')
  assert.deepEqual(errors,[])
})
