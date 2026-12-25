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
  const page = await browser.newPage({ viewport: { width: 430, height: 584 } })
  page.setDefaultTimeout(4000)
  const errors = []
  page.on('pageerror', err => errors.push(err.message))
  await mkdir('build/screens', { recursive: true })
  await page.addInitScript(() => {
    let rows = []
    let settings = { language:'zh', idleMinutes: 5, hourly: 0, leave: '18:00', categories: {} }
    let running = false
    window.handlers = {}
    window.runtime = { EventsOn(name, fn) {
      window.handlers[name] = fn
      return () => delete window.handlers[name]
    } }
    window.startup = false
    window.writes = 0
    window.go = { main: { App: {
      async Startup() { return window.startup },
      async SetStartup(on) {
        window.writes++
        if (window.denied) throw new Error('denied')
        window.startup = on
      },
      async HideToTray() { window.handlers.hidden(); window.hiddenToTray = true },
      async Export(period) { window.exported = period; return !window.cancelExport },
      async Icon() { return '' },
      async Snapshot(period) {
        window.lastPeriod = period
        const visible = rows.map(r => ({
          ...r, category: settings.categories[r.name] ?? r.category,
          seconds: r.seconds * (period === 'month' ? 22 : period === 'week' ? 5 : 1)
        })).filter(r => r.category !== 'ignore')
        return { settings: structuredClone(settings), tray:true, running, rows: period==='live' ? [] : visible,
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
  assert.ok(await button('导出本周期全部分类 CSV').isDisabled())
  await capture('initial')
  assert.ok(await page.locator('canvas').evaluate(c =>
    c.getContext('2d').getImageData(0,0,72,32).data.filter((v,i) => i%4===3 && v>0).length > 200))
  await button('开始记录').click()
  await page.waitForFunction(() => window.small)
  await page.waitForFunction(() => window.lastPeriod === 'live')
  await page.setViewportSize({width:364,height:56})
  await capture('compact')
  await button('展开专注岛').click()
  await page.setViewportSize({width:430,height:584})
  await button('暂停记录').click()
  await button('本月').click()
  await page.getByText('83:04:50', {exact:true}).waitFor()
  await button('导出本周期全部分类 CSV').click()
  await page.getByText('CSV 已保存').waitFor()
  assert.equal(await page.evaluate(() => window.exported),'month')
  await page.evaluate(() => { window.cancelExport = true })
  await button('导出本周期全部分类 CSV').click()
  await page.getByText('CSV 已保存').waitFor({state:'hidden'})
  await button('隐藏到托盘').click()
  await page.waitForFunction(() => window.hiddenToTray)
  await page.evaluate(() => window.handlers.restore())
  await button('今日').click()
  await page.getByLabel('Chrome 分类').selectOption('focus')
  await page.getByText('03:16:20', {exact:true}).waitFor()
  await page.getByLabel('筛选分类').selectOption('focus')
  assert.equal(await page.locator('li').count(),3)
  await page.getByLabel('筛选分类').selectOption('all')
  await button('偏好设置').click()
  await page.getByLabel('时薪', {exact:false}).fill('50')
  await capture('settings')
  await button('保存设置').click()
  await page.getByText('摸鱼 ¥25.00').waitFor()
  await capture('daily')
  await page.setViewportSize({width:375,height:584})
  await capture('narrow')
  await page.getByLabel('Chrome 分类').selectOption('ignore')
  await page.getByText('4 个应用').waitFor()
  await button('偏好设置').click()
  await button('恢复默认分类').click()
  await button('保存设置').click()
  await page.getByText('5 个应用').waitFor()
  assert.equal(await page.evaluate(() => window.writes),0)
  await button('偏好设置').click()
  await page.getByRole('switch').check()
  await page.getByLabel('界面语言').selectOption('en')
  await capture('preferences-en')
  await button('Save settings').click()
  await button('Preferences').waitFor()
  assert.equal(await page.evaluate(() => window.startup),true)
  await page.setViewportSize({width:375,height:490})
  await capture('english')
  await button('Preferences').click()
  await page.getByRole('switch').uncheck()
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
  assert.deepEqual(errors,[])
})
