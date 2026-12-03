import assert from 'node:assert/strict'
import { after, before, test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { chromium } from 'playwright-core'
import { preview } from 'vite'

const servers = []
let browser
let counterURL
let xrURL

async function serve(relativeDirectory) {
  const root = fileURLToPath(new URL(relativeDirectory, import.meta.url))
  const server = await preview({
    root, configFile: false, logLevel: 'silent',
    build: { outDir: '.' }, preview: { host: '127.0.0.1', port: 0 },
  })
  servers.push(server)
  return 'http://127.0.0.1:' + server.httpServer.address().port
}

before(async () => {
  browser = await chromium.launch({ args: ['--enable-unsafe-swiftshader', '--use-angle=swiftshader'] })
  counterURL = await serve('../dist/')
  xrURL = await serve('../../webxr-webspatial/')
})
after(async () => {
  await browser?.close()
  await Promise.all(servers.map(server => server.close()))
})

test('concurrent counter changes, storage failures and focus across edit/reset', async t => {
  const context = await browser.newContext()
  t.after(() => context.close())
  await context.addInitScript(() => {
    localStorage.setItem('spacepro.webspatial.counter', JSON.stringify({ name: '旧版计数', count: 5 }))
  })
  const main = await context.newPage()
  const peer = await context.newPage()
  await Promise.all([main.goto(counterURL), peer.goto(counterURL)])
  const [display] = await Promise.all([
    main.waitForEvent('popup'), main.getByRole('button', { name: '独立查看' }).click(),
  ])
  const windows = [main, peer, display]
  const countIs = value => Promise.all(windows.map(page => page.waitForFunction(
    count => document.querySelector('output')?.textContent === String(count), value,
  )))
  const nameIs = value => Promise.all(windows.map(page => page.waitForFunction(
    name => document.querySelector('.sp-label')?.textContent === name, value,
  )))
  const add = page => page.getByRole('button', { name: '计数一次' })
  const clickMany = (button, times) => button.evaluate((el, n) => {
    for (let i = 0; i < n; i++) el.click()
  }, times)
  const focusOnTitle = () => main.waitForFunction(() => document.activeElement?.id === 'panel-title')
  await countIs(5)
  await Promise.all([main, peer].map(page => clickMany(add(page), 30)))
  await countIs(65)
  await main.getByRole('button', { name: '编辑名称' }).click()
  await focusOnTitle()
  await main.getByRole('button', { name: '重置计数' }).click()
  await focusOnTitle()
  assert.equal(await main.locator('#panel-title').textContent(), '将计数归零？')
  await main.getByRole('button', { name: '取消' }).click()
  await focusOnTitle()
  await main.getByLabel('计数器名称').fill('并发计数')
  await Promise.all([
    main.getByRole('button', { name: '保存' }).click(),
    clickMany(peer.getByRole('button', { name: '减去一次' }), 12),
  ])
  await countIs(53)
  await nameIs('并发计数')

  await main.getByRole('button', { name: '编辑名称' }).click()
  await main.getByLabel('计数器名称').fill('保留草稿')
  await main.evaluate(() => {
    const put = IDBObjectStore.prototype.put
    IDBObjectStore.prototype.put = function () {
      IDBObjectStore.prototype.put = put
      this.transaction.abort()
    }
  })
  await main.getByRole('button', { name: '保存' }).click()
  await main.getByRole('alert').waitFor()
  assert.equal(await main.getByLabel('计数器名称').inputValue(), '保留草稿')
  await nameIs('并发计数')
  await main.getByRole('button', { name: '保存' }).click()
  await nameIs('保留草稿')
  await peer.reload()
  await countIs(53)
  await nameIs('保留草稿')
})

test('immersive setup can exit, stale work and render errors cannot strand a session', async t => {
  const page = await browser.newPage()
  t.after(() => page.close())
  await page.addInitScript(() => {
    window.sessions = []
    window.pendingSetup = true
    Object.defineProperty(navigator, 'xr', { value: {
      isSessionSupported: async mode => mode === 'immersive-vr',
      requestSession: async () => {
        const session = new EventTarget()
        session.updateRenderState = () => {}
        session.requestReferenceSpace = async () => ({})
        session.requestAnimationFrame = callback => { session.frame = callback }
        session.end = async () => { session.dispatchEvent(new Event('end')) }
        window.sessions.push(session)
        return session
      },
    } })
    WebGLRenderingContext.prototype.makeXRCompatible = async function () {
      if (window.pendingSetup) {
        window.pendingSetup = false
        return new Promise((_, reject) => { window.rejectOldSetup = reject })
      }
    }
    window.XRWebGLLayer = class { constructor() { this.framebuffer = null } }
  })
  await page.goto(xrURL)
  const enter = () => page.getByRole('button', { name: '进入虚拟现实' }).click()
  const leave = () => page.getByRole('button', { name: '退出空间' }).click()
  const statusIncludes = text => page.waitForFunction(
    expected => document.querySelector('#status').textContent.includes(expected), text,
  )
  await enter()
  await page.waitForFunction(() => typeof window.rejectOldSetup === 'function')
  await leave()
  await enter()
  await statusIncludes('已进入')
  await page.evaluate(async () => {
    window.rejectOldSetup(Error('late initialization'))
    await new Promise(resolve => setTimeout(resolve, 0))
  })
  assert.match(await page.locator('#status').textContent(), /已进入/)
  await page.evaluate(() => {
    const session = window.sessions.at(-1)
    session.frame(0, { getViewerPose: () => null })
    session.frame(1, { getViewerPose() { throw Error('test frame failure') } })
  })
  await statusIncludes('test frame failure')
  await enter()
  await statusIncludes('已进入')
  await page.locator('canvas').dispatchEvent('webglcontextlost')
  await statusIncludes('图形上下文已丢失')
  await enter()
  await statusIncludes('已进入')
  await leave()
  await statusIncludes('已退出')
})

test('shareable material scenes retain their controls and accessibility fallbacks', async t => {
  const page = await browser.newPage({ viewport: { width: 1000, height: 760 } })
  t.after(() => page.close())
  await page.goto(counterURL + '/?view=materials&environment=softbox&lang=en')
  const selector = page.getByRole('combobox', { name: 'Preview environment' })
  const frosted = page.getByRole('button', { name: /Frosted glass/ })
  const opaque = page.getByRole('button', { name: /Opaque/ })
  const rim = () => frosted.evaluate(el => getComputedStyle(el, '::before').backgroundImage)
  await page.locator('.sp-landscape').evaluate(img => img.decode())
  assert.equal(await selector.inputValue(), 'softbox')
  const frontLight = await rim()
  await selector.selectOption('rim')
  await page.locator('.sp-landscape').evaluate(img => img.decode())
  assert.notEqual(await rim(), frontLight)
  assert.match(page.url(), /environment=rim/)
  assert.match(page.url(), /lang=en/)
  for (const value of ['dunes', 'white', 'black']) {
    await selector.selectOption(value)
    assert.equal(await frosted.getAttribute('aria-pressed'), 'true')
    assert.equal(await frosted.evaluate(el => getComputedStyle(el).borderTopWidth), '0px')
  }
  await selector.focus()
  await page.keyboard.press('Tab')
  assert.ok(await frosted.evaluate(el => el.matches(':focus-visible')))
  assert.equal(await frosted.evaluate(el => getComputedStyle(el).outlineWidth), '3px')
  const client = await page.context().newCDPSession(page)
  await client.send('Emulation.setEmulatedMedia', { features: [
    { name: 'prefers-reduced-transparency', value: 'reduce' }, { name: 'prefers-reduced-motion', value: 'reduce' },
  ] })
  await page.waitForFunction(() => document.querySelector('.sp-sample-frosted').disabled)
  await frosted.hover({ force: true })
  assert.equal(await frosted.evaluate(el => getComputedStyle(el).backdropFilter), 'none')
  assert.equal(await opaque.getAttribute('aria-pressed'), 'true')
  await page.goto(counterURL + '/?view=materials&environment=softbox&panel=inspector&lang=en')
  assert.ok(await page.getByRole('heading', { name: 'Count display' }).isVisible())
  assert.match(page.url(), /panel=inspector/)
})

test('the frosted sample caption stays readable on dark, light and photographic backgrounds', async t => {
  const page = await browser.newPage({ viewport: { width: 360, height: 740 }, deviceScaleFactor: 1 })
  t.after(() => page.close())

  for (const environment of ['black', 'white', 'dunes']) {
    await page.goto(counterURL + '/?view=materials&environment=' + environment + '&lang=en')
    if (environment === 'dunes') await page.locator('.sp-landscape').evaluate(image => image.decode())
    const caption = page.locator('.sp-sample-frosted .sp-sample-label > span')
    await caption.waitFor()
    await page.evaluate(() => document.fonts.ready)
    await page.locator('.sp-view-panel').evaluate(element =>
      Promise.all(element.getAnimations().map(animation => animation.finished)),
    )
    const sample = await caption.evaluate(element => {
      const range = document.createRange()
      range.selectNodeContents(element)
      const box = range.getBoundingClientRect()
      const x = Math.ceil(box.left), y = Math.ceil(box.top)
      return {
        foreground: getComputedStyle(element).color.match(/\d+/g).slice(0, 3).map(Number),
        clip: { x, y, width: Math.floor(box.right) - x, height: Math.floor(box.bottom) - y },
      }
    })
    // Remove the letters without moving them so that their whole text area can be sampled.
    await caption.evaluate(element => { element.style.visibility = 'hidden' })
    const background = await page.screenshot({ clip: sample.clip })
    const ratio = await page.evaluate(async ({ screenshot, foreground }) => {
      const luminance = (red, green, blue) => {
        const linear = channel => {
          const value = channel / 255
          return value <= .04045 ? value / 12.92 : ((value + .055) / 1.055) ** 2.4
        }
        return .2126 * linear(red) + .7152 * linear(green) + .0722 * linear(blue)
      }
      const image = new Image()
      image.src = 'data:image/png;base64,' + screenshot
      await image.decode()
      const canvas = document.createElement('canvas')
      canvas.width = image.width
      canvas.height = image.height
      const context = canvas.getContext('2d')
      context.drawImage(image, 0, 0)
      const { data } = context.getImageData(0, 0, image.width, image.height)
      const ink = luminance(...foreground)
      let minimum = Infinity
      for (let i = 0; i < data.length; i += 4) {
        const paper = luminance(data[i], data[i + 1], data[i + 2])
        minimum = Math.min(minimum, (Math.max(ink, paper) + .05) / (Math.min(ink, paper) + .05))
      }
      return minimum
    }, { screenshot: background.toString('base64'), foreground: sample.foreground })
    assert.ok(ratio >= 4.5, environment + ' caption contrast was ' + ratio.toFixed(2))
  }
})
