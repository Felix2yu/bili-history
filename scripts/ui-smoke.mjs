/**
 * 「拾帧集」前端 UI 冒烟测试。
 *
 * 用真实 Chromium 打开构建好的单二进制服务，走一遍主流程（未登录态、各功能页、
 * 分析页、设置页、路由重定向），并在过程中收集控制台错误、未捕获异常与 5xx 响应。
 * 界面能渲染不代表能用，这里要求「无报错且可交互」。
 *
 * 本仓没有登录流程（不引入账号体系），SESSDATA 未配置时所有页面都处于未登录态：
 * 首页给出「请先登录」引导、功能页给出空态，这本身就是需要守住的主流程。
 *
 * 用法：
 *   make build && node scripts/ui-smoke.mjs
 *
 * 可选环境变量：
 *   BILI_HISTORY_BIN  被测二进制（默认 <repo>/bin/bili-history）
 *   CHROMIUM_PATH     指定 Chromium 可执行文件（默认自动探测）
 *   SHOT_DIR          截图输出目录（默认 /tmp/bili-history-shots）
 */

import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'

import {
  defaultBinary,
  findChromium,
  loadPlaywright,
  shutdown,
  spawnInstance,
  waitHealthy,
  watchPageErrors,
} from './lib/harness.mjs'

const { chromium } = loadPlaywright()
const shotDir = process.env.SHOT_DIR || '/tmp/bili-history-shots'

const passed = []
const failed = []

/** 无历史数据的库里，分析页聚合接口会带 errors（各模块 null），页面打印一条聚合提示属预期。 */
const IGNORABLE = /部分分析模块加载失败/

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

/** 轮询等待条件成立，避免写死延时在 CI 上偶发失败。 */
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

async function main() {
  if (!fs.existsSync(defaultBinary)) {
    throw new Error(`未找到被测二进制 ${defaultBinary}，请先执行 make build`)
  }
  fs.mkdirSync(shotDir, { recursive: true })

  const { proc, base, tmp } = await spawnInstance(defaultBinary)
  let browser
  try {
    section('① 服务启动')
    const health = await waitHealthy(base)
    check('健康检查返回运行中', health.status === 'running', JSON.stringify(health))

    const shell = await (await fetch(base)).text()
    check('内嵌前端首页可访问', shell.includes('拾帧集') && shell.includes('/_app/'))
    check('页面声明 manifest', shell.includes('manifest.webmanifest'))
    const sw = await fetch(`${base}/sw.js`)
    check('sw.js 可访问', sw.ok, String(sw.status))
    const manifest = await fetch(`${base}/manifest.webmanifest`)
    check('manifest.webmanifest 可访问', manifest.ok, String(manifest.status))

    browser = await chromium.launch({ executablePath: findChromium(), headless: true })
    const context = await browser.newContext({ viewport: { width: 1440, height: 900 }, locale: 'zh-CN' })
    const page = await context.newPage()
    const { consoleErrors, pageErrors, serverErrors } = watchPageErrors(page, { ignorable: IGNORABLE })

    const apiPaths = []
    page.on('response', (resp) => {
      const url = new URL(resp.url())
      if (url.pathname.startsWith('/api/')) apiPaths.push(`${resp.status()} ${url.pathname}`)
    })

    section('② 首页未登录态')
    await page.goto(base, { waitUntil: 'domcontentloaded' })
    await page.waitForSelector('text=请先登录', { timeout: 15000 })
    check('未登录首页给出引导', (await page.getByText('请先登录').count()) > 0)
    check('提供登录入口按钮', (await page.getByText('点击登录').count()) > 0)
    check('页头日期区渲染', (await page.getByText('今日浏览').count()) > 0)
    for (const [label, href] of [
      ['我的收藏', '/favorites'],
      ['稍后再看', '/watchlater'],
      ['我的点赞', '/likes'],
      ['数据概览', '/report'],
      ['媒体管理', '/media'],
      ['计划任务', '/scheduler'],
      ['设置', '/settings'],
    ]) {
      const link = page.locator(`a[href="${href}"]`).first()
      check(`侧栏「${label}」链接存在`, (await link.count()) > 0 && (await link.innerText()).includes(label))
    }
    await page.screenshot({ path: path.join(shotDir, '01-home-logged-out.png') })

    section('③ 列表、日期、搜索、备注')
    await page.goto(`${base}/date/20270101`, { waitUntil: 'domcontentloaded' })
    await page.waitForSelector('text=请先登录', { timeout: 10000 })
    check('日期路由保留并渲染当天标题', (await page.getByText('2027年1月1日').count()) > 0)

    await page.goto(`${base}/remarks`, { waitUntil: 'domcontentloaded' })
    await page.waitForSelector('text=我的备注', { timeout: 10000 })
    check('备注页空态渲染', (await page.getByText('暂无备注').count()) > 0)

    await page.goto(`${base}/search/test`, { waitUntil: 'domcontentloaded' })
    await page.waitForSelector('text=/条数据和/', { timeout: 10000 })
    check('搜索页渲染关键词与计数', (await page.locator('body').innerText()).includes('和 test 相关'))
    check('搜索页保留关键词路由', page.url().endsWith('/search/test'))

    await page.goto(`${base}/record/BV1xx411c7mD/1700000000`, { waitUntil: 'domcontentloaded' })
    await page.waitForSelector('text=未找到这条记录', { timeout: 10000 })
    check('详情页未登录/无记录时给出提示', (await page.getByText('未找到这条记录，请从列表重新进入。').count()) > 0)
    check('详情页标题区渲染', (await page.getByText('移动端详情与操作页').count()) > 0)

    section('④ 功能页空态')
    const featurePages = [
      { path: '/favorites', expect: '您需要登录B站账号才能查看收藏夹' },
      { path: '/watchlater', expect: '稍后再看列表为空' },
      { path: '/likes', expect: '暂无点赞视频' },
      { path: '/media', expect: '暂无下载记录' },
      { path: '/downloads', expect: '暂无下载记录' },
      { path: '/scheduler', expect: '新建任务' },
    ]
    for (const item of featurePages) {
      await page.goto(`${base}${item.path}`, { waitUntil: 'domcontentloaded' })
      const ok = await until(async () => {
        const text = await page.locator('body').innerText()
        return text.includes(item.expect)
      })
      check(`${item.path} 渲染（${item.expect}）`, !!ok)
    }

    section('⑤ 分析页')
    apiPaths.length = 0
    await page.goto(`${base}/report`, { waitUntil: 'domcontentloaded' })
    await page.waitForSelector('text=选择概览类型', { timeout: 10000 })
    check('分析页给出类型选择', (await page.getByText('数据概览').count()) > 0)
    await page.getByRole('button', { name: /全年观看数据总览与分析/ }).click()
    const yearlyRendered = await until(async () => {
      const text = await page.locator('body').innerText()
      return /年度回顾/.test(text) && text.includes('点赞分析') && text.includes('收藏分析')
    }, 12000)
    check('年度分析渲染（含点赞/收藏/稍后再看模块）', !!yearlyRendered)
    const bundleOk = await until(async () => apiPaths.some((x) => x === '200 /api/viewing/overview'), 10000)
    check('年度分析拉取聚合接口成功', !!bundleOk, JSON.stringify(apiPaths))
    await page.screenshot({ path: path.join(shotDir, '02-report-yearly.png') })

    apiPaths.length = 0
    await page.locator('button', { hasText: /^月度$/ }).first().click()
    const monthlyRendered = await until(async () => {
      const text = await page.locator('body').innerText()
      return /年\d+月/.test(text) && text.includes('暂无观看记录')
    }, 10000)
    check('月度分析空态渲染', !!monthlyRendered)
    check(
      '月度报表接口成功',
      apiPaths.some((x) => x === '200 /api/report/monthly'),
      JSON.stringify(apiPaths),
    )
    await page.screenshot({ path: path.join(shotDir, '03-report-monthly.png') })

    section('⑥ 设置页外观切换')
    await page.goto(`${base}/settings`, { waitUntil: 'domcontentloaded' })
    await page.waitForSelector('text=外观设置', { timeout: 10000 })
    for (const label of ['深色模式', '主题色', '字体大小']) {
      check(`设置分区「${label}」存在`, (await page.getByText(label).count()) > 0)
    }

    await page.getByRole('button', { name: '深色', exact: true }).click()
    await page.waitForTimeout(600)
    check(
      '切深色模式后 html.dark 生效',
      await page.evaluate(() => document.documentElement.classList.contains('dark')),
    )
    await page.getByRole('button', { name: '海洋蓝' }).click()
    await page.waitForTimeout(600)
    check(
      '切主题色后 data-theme 生效',
      (await page.evaluate(() => document.documentElement.getAttribute('data-theme'))) === 'ocean',
    )
    await page.getByRole('button', { name: '大', exact: true }).click()
    await page.waitForTimeout(600)
    check(
      '切字体大小后根字号生效',
      (await page.evaluate(() => document.documentElement.style.fontSize)) === '18px',
    )
    await page.screenshot({ path: path.join(shotDir, '04-settings-appearance.png') })

    await page.reload({ waitUntil: 'domcontentloaded' })
    await page.waitForSelector('text=外观设置', { timeout: 10000 })
    const persisted = await page.evaluate(() => ({
      dark: document.documentElement.classList.contains('dark'),
      theme: document.documentElement.getAttribute('data-theme'),
      font: document.documentElement.style.fontSize,
    }))
    check(
      '外观设置刷新后仍生效',
      persisted.dark && persisted.theme === 'ocean' && persisted.font === '18px',
      JSON.stringify(persisted),
    )

    section('⑦ 路由与重定向')
    await page.goto(base, { waitUntil: 'domcontentloaded' })
    await page.waitForSelector('text=请先登录', { timeout: 10000 })
    await page.locator('a[href="/settings"]').first().click()
    check('侧栏点击进入设置页', !!(await until(async () => page.url().endsWith('/settings'), 6000)))

    await page.goto(`${base}/analytics`, { waitUntil: 'domcontentloaded' })
    const redirected = await until(async () => page.url().endsWith('/report'), 6000)
    check('/analytics 重定向到 /report', !!redirected, page.url())

    section('⑧ 零报错')
    check('无未捕获异常', pageErrors.length === 0, pageErrors.slice(0, 3).join(' | '))
    check('无控制台错误', consoleErrors.length === 0, consoleErrors.slice(0, 3).join(' | '))
    check('无 5xx 响应', serverErrors.length === 0, serverErrors.slice(0, 3).join(' | '))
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
