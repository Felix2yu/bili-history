/**
 * 「拾帧集」PWA / 离线能力冒烟测试。
 *
 * UI 冒烟证明「联网时能用」，这个脚本证明另外两件事：
 *   1. 装得下来：manifest、图标、Service Worker 都真的到位（iOS 装 PWA 的硬门槛）。
 *   2. 断网不白屏：应用外壳与深链都能从 Service Worker 缓存里起来。
 *
 * 用法：
 *   make build && node scripts/pwa-smoke.mjs
 *
 * 可选环境变量：
 *   BILI_HISTORY_BIN  被测二进制（默认 <repo>/bin/bili-history）
 *   CHROMIUM_PATH     指定 Chromium 可执行文件（默认自动探测）
 *   SHOT_DIR          截图输出目录（默认 /tmp/bili-history-pwa-shots）
 *
 * 断网用 Playwright 的 context.setOffline(true)：它拦的是浏览器的网络栈，
 * Service Worker 的 fetch 同样被拦，与真机拔网线等价。
 */

import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'

import {
  defaultBinary,
  findChromium,
  loadPlaywright,
  spawnInstance,
  shutdown,
  waitHealthy,
  watchPageErrors,
} from './lib/harness.mjs'

const { chromium } = loadPlaywright()
const shotDir = process.env.SHOT_DIR || '/tmp/bili-history-pwa-shots'

const passed = []
const failed = []

/**
 * 断网阶段请求失败是预期行为：浏览器记「Failed to load resource」，应用自身也会
 * console.error 各接口的降级日志（外观 / 同步配置等）。只断言无脚本异常。
 */
const IGNORABLE =
  /Failed to load resource|net::ERR_INTERNET_DISCONNECTED|net::ERR_FAILED|Failed to fetch|SSR 初始数据获取失败|获取同步配置失败|数据获取失败|获取外观配置失败/i

function check(name, ok, detail = '') {
  if (ok) {
    passed.push(name)
    console.log(`  ✓ ${name}`)
  } else {
    failed.push(`${name}${detail ? ` — ${detail}` : ''}`)
    console.log(`  ✗ ${name}${detail ? ` — ${detail}` : ''}`)
  }
}

function section(title) {
  console.log(`\n${title}`)
}

/** 轮询等待某个条件成立，避免写死延时导致 CI 上偶发失败。 */
async function until(fn, timeoutMs = 8000, step = 200) {
  const deadline = Date.now() + timeoutMs
  let last
  while (Date.now() < deadline) {
    last = await fn()
    if (last) return last
    await new Promise((r) => setTimeout(r, step))
  }
  return last
}

/** ① 可安装性：装 PWA 的硬门槛，逐条查。 */
async function suiteInstallable(page, base) {
  section('① 可安装性')
  await page.goto(base, { waitUntil: 'domcontentloaded' })
  await page.waitForSelector('text=请先登录', { timeout: 15000 })

  const manifestHref = await page.getAttribute('link[rel="manifest"]', 'href')
  check('页面声明了 manifest', manifestHref === '/manifest.webmanifest', String(manifestHref))

  const manifest = await (await fetch(`${base}/manifest.webmanifest`)).json()
  check(
    'manifest 可解析且有 name',
    typeof manifest.name === 'string' && manifest.name.length > 0,
    JSON.stringify(manifest.name),
  )
  check('manifest 声明 standalone', manifest.display === 'standalone', String(manifest.display))
  check('manifest 声明 start_url', manifest.start_url === '/', String(manifest.start_url))

  // iOS 装 PWA 的两道硬门槛：apple-touch-icon 必须是 PNG 且不透明。
  const apple = await page.getAttribute('link[rel="apple-touch-icon"]', 'href')
  check('页面声明了 apple-touch-icon', !!apple, String(apple))
  const appleRes = await fetch(new URL(apple, base))
  const appleBuf = Buffer.from(await appleRes.arrayBuffer())
  const isPng = appleBuf
    .subarray(0, 8)
    .equals(Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]))
  check('apple-touch-icon 是真 PNG', isPng, appleBuf.subarray(0, 4).toString('hex'))
  // PNG 的第 25 字节是 color type：2=RGB，6=RGBA。iOS 不接受带 alpha 的图标。
  check('apple-touch-icon 不透明', appleBuf[25] === 2, `color type ${appleBuf[25]}`)

  const capable = await page.getAttribute('meta[name="apple-mobile-web-app-capable"]', 'content')
  check('声明 apple-mobile-web-app-capable', capable === 'yes', String(capable))

  for (const size of ['192x192', '512x512']) {
    const icon = manifest.icons.find((i) => i.sizes === size)
    const ok = icon && (await fetch(base + icon.src)).ok
    check(`manifest 图标 ${size} 可取到`, !!ok, String(icon?.src))
  }
  const maskable = manifest.icons.some((i) => (i.purpose || '').includes('maskable'))
  check('提供 maskable 图标', maskable, JSON.stringify(manifest.icons.map((i) => i.purpose)))
}

/** ② Service Worker 起来并建立预缓存。 */
async function suiteServiceWorker(page) {
  section('② Service Worker')
  const reg = await until(async () => {
    const r = await page.evaluate(async () => {
      const reg = await navigator.serviceWorker.ready
      return { active: !!reg.active, state: reg.active?.state, scope: reg.scope }
    })
    return r.active ? r : null
  }, 15000)
  check('Service Worker 已激活', !!reg, JSON.stringify(reg))

  const cacheNames = await page.evaluate(() => caches.keys())
  check(
    '已建立预缓存',
    cacheNames.some((n) => n.startsWith('workbox-precache')),
    JSON.stringify(cacheNames),
  )

  // 首次访问装的 SW 尚未接管页面，重载一次才进入 controller 状态。
  await page.reload({ waitUntil: 'domcontentloaded' })
  const controlled = await until(async () => page.evaluate(() => !!navigator.serviceWorker.controller), 10000)
  check('重载后页面由 Service Worker 接管', !!controlled, String(controlled))
}

/** ③ 深链注册不跑偏（曾因 registerSW 相对路径解析成 /date/sw.js 而 404）。 */
async function suiteDeepLinkRegister(browser, base) {
  section('③ 深链下的 Service Worker 注册')
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 }, locale: 'zh-CN' })
  const page = await context.newPage()
  const { consoleErrors, pageErrors } = watchPageErrors(page)
  try {
    await page.goto(`${base}/date/20270101`, { waitUntil: 'domcontentloaded' })
    await page.waitForSelector('text=请先登录', { timeout: 15000 })
    const reg = await until(
      async () =>
        page.evaluate(async () => {
          const r = await navigator.serviceWorker.ready
          return r.active && r.scope === location.origin + '/' ? { scope: r.scope } : null
        }),
      15000,
    )
    check('深链下 SW 注册到根作用域', !!reg, JSON.stringify(reg))
    check('深链首屏无控制台错误', consoleErrors.length === 0, consoleErrors.slice(0, 3).join(' | '))
    check('深链首屏无未捕获异常', pageErrors.length === 0, pageErrors.slice(0, 3).join(' | '))
  } finally {
    await context.close()
  }
}

/** ④ 断网：外壳与深链都从缓存起来。 */
async function suiteOffline(context, page, base) {
  section('④ 断网可用')
  await context.setOffline(true)
  await page.waitForTimeout(300)
  check('浏览器报告已离线', (await page.evaluate(() => navigator.onLine)) === false)

  await page.reload({ waitUntil: 'domcontentloaded' })
  await page.waitForSelector('text=请先登录', { timeout: 15000 })
  check('断网后应用外壳仍能启动', true)
  check('断网后导航仍可见', (await page.locator('a[href="/settings"]').count()) > 0)
  await page.screenshot({ path: path.join(shotDir, '01-offline-home.png') })

  // 深链导航：走 Service Worker 的导航回落（/index.html），不能落到离线错误页。
  await page.goto(`${base}/settings`, { waitUntil: 'domcontentloaded' })
  const offlineSettings = await until(async () => {
    const text = await page.locator('body').innerText()
    return text.includes('外观设置')
  }, 10000)
  check('断网后深链（/settings）回落可用', !!offlineSettings)
  await page.screenshot({ path: path.join(shotDir, '02-offline-settings.png') })

  await context.setOffline(false)
}

async function main() {
  if (!fs.existsSync(defaultBinary)) {
    throw new Error(`未找到被测二进制 ${defaultBinary}，请先执行 make build`)
  }
  fs.mkdirSync(shotDir, { recursive: true })

  const { proc, base, tmp } = await spawnInstance(defaultBinary)
  let browser
  try {
    await waitHealthy(base)
    browser = await chromium.launch({ executablePath: findChromium(), headless: true })

    const context = await browser.newContext({ viewport: { width: 1440, height: 900 }, locale: 'zh-CN' })
    const page = await context.newPage()
    const { consoleErrors, pageErrors, serverErrors } = watchPageErrors(page, { ignorable: IGNORABLE })

    await suiteInstallable(page, base)
    await suiteServiceWorker(page)
    await suiteOffline(context, page, base)

    section('⑤ 零报错')
    check('无未捕获异常', pageErrors.length === 0, pageErrors.slice(0, 3).join(' | '))
    check('无控制台错误', consoleErrors.length === 0, consoleErrors.slice(0, 3).join(' | '))
    check('无 5xx 响应', serverErrors.length === 0, serverErrors.slice(0, 3).join(' | '))
    await context.close()

    await suiteDeepLinkRegister(browser, base)
  } finally {
    if (browser) await browser.close()
    await shutdown(proc)
    fs.rmSync(tmp, { recursive: true, force: true })
  }

  const total = passed.length + failed.length
  console.log(`\n${'='.repeat(56)}`)
  console.log(`通过 ${passed.length}/${total}`)
  if (failed.length) {
    console.log('\n失败项:')
    for (const f of failed) console.log(`  - ${f}`)
    process.exit(1)
  }
  console.log('\u001b[32m全部通过 ✓\u001b[0m')
}

await main()
