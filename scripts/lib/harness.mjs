/**
 * 浏览器冒烟脚本的公共设施。
 *
 * ui-smoke.mjs（界面主流程）与 pwa-smoke.mjs（离线 / PWA）共用同一套：
 * 找 Chromium、起隔离实例、收集控制台错误。两条脚本的取样口径必须一致，
 * 否则 CI 上会出现「一个过了另一个挂」的怪事。
 */

import { spawn } from 'node:child_process'
import { createRequire } from 'node:module'
import fs from 'node:fs'
import net from 'node:net'
import os from 'node:os'
import path from 'node:path'
import process from 'node:process'
import { fileURLToPath } from 'node:url'

export const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..')
export const defaultBinary = process.env.BILI_HISTORY_BIN || path.join(repoRoot, 'bin', 'bili-history')

/** 找出项目内（优先）或全局的 playwright-core。 */
export function loadPlaywright() {
  for (const target of [path.join(repoRoot, 'web', 'node_modules', 'playwright-core'), 'playwright-core']) {
    try {
      return createRequire(import.meta.url)(target)
    } catch {
      /* 换下一个候选 */
    }
  }
  throw new Error('未找到 playwright-core，请先执行：cd web && pnpm install --frozen-lockfile')
}

/** 要一个空闲端口：并行跑测试时写死端口会撞车。 */
export function freePort() {
  return new Promise((resolve, reject) => {
    const srv = net.createServer()
    srv.unref()
    srv.on('error', reject)
    srv.listen(0, '127.0.0.1', () => {
      const { port } = srv.address()
      srv.close(() => resolve(port))
    })
  })
}

/** 探活：/healthz 是跨仓库统一的探活入口。 */
export async function waitHealthy(base, timeoutMs = 15000) {
  const deadline = Date.now() + timeoutMs
  while (Date.now() < deadline) {
    try {
      const r = await fetch(`${base}/healthz`)
      if (r.ok) return await r.json()
    } catch {
      /* 还没起来 */
    }
    await new Promise((r) => setTimeout(r, 150))
  }
  throw new Error('服务未在预期时间内就绪')
}

/** Playwright 在各平台存放浏览器的缓存根目录。 */
function playwrightCacheDirs() {
  const dirs = []
  if (process.env.PLAYWRIGHT_BROWSERS_PATH) dirs.push(process.env.PLAYWRIGHT_BROWSERS_PATH)
  if (process.env.XDG_CACHE_HOME) dirs.push(path.join(process.env.XDG_CACHE_HOME, 'ms-playwright'))
  dirs.push(path.join(os.homedir(), '.cache', 'ms-playwright'))
  dirs.push(path.join(os.homedir(), 'Library', 'Caches', 'ms-playwright'))
  return [...new Set(dirs)].filter((d) => fs.existsSync(d))
}

export function findChromium() {
  if (process.env.CHROMIUM_PATH) return process.env.CHROMIUM_PATH

  for (const cache of playwrightCacheDirs()) {
    const dirs = fs
      .readdirSync(cache)
      .filter((d) => d.startsWith('chromium-') || d.startsWith('chromium_headless_shell-'))
    for (const d of dirs.sort().reverse()) {
      const cand = [
        path.join(
          cache,
          d,
          'chrome-mac-arm64',
          'Google Chrome for Testing.app',
          'Contents',
          'MacOS',
          'Google Chrome for Testing',
        ),
        path.join(cache, d, 'chrome-mac', 'Google Chrome for Testing.app', 'Contents', 'MacOS', 'Google Chrome for Testing'),
        path.join(cache, d, 'chrome-mac-arm64', 'Chromium.app', 'Contents', 'MacOS', 'Chromium'),
        path.join(cache, d, 'chrome-linux', 'chrome'),
        path.join(cache, d, 'chrome-linux64', 'chrome'),
        path.join(cache, d, 'chrome-headless-shell-linux64', 'chrome-headless-shell'),
        path.join(cache, d, 'chrome-headless-shell-mac-arm64', 'chrome-headless-shell'),
      ].find((p) => fs.existsSync(p))
      if (cand) return cand
    }
  }

  const system = [
    '/usr/bin/chromium',
    '/usr/bin/chromium-browser',
    '/usr/bin/google-chrome',
    '/usr/bin/google-chrome-stable',
    '/snap/bin/chromium',
  ].find((p) => fs.existsSync(p))
  if (system) return system

  throw new Error(
    '找不到 Chromium。可执行 `cd web && pnpm exec playwright-core install --with-deps chromium` 安装，' +
      '或用 CHROMIUM_PATH 指定可执行文件。',
  )
}

/**
 * 起一个临时实例。
 *
 * 本仓的配置路径按可执行文件目录解析、数据目录按进程工作目录解析。为了让两条
 * 路径都落在临时目录里（不碰仓库内的 bin/ 与 output/），把二进制复制进临时目录、
 * 并以该目录为 cwd 启动。
 */
export async function spawnInstance(binary, { env = {}, copyBinary = true } = {}) {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'bili-history-browser-'))
  const port = await freePort()
  const base = `http://127.0.0.1:${port}`
  const binPath = copyBinary ? path.join(tmp, 'bili-history') : binary
  if (copyBinary) {
    fs.copyFileSync(binary, binPath)
    fs.chmodSync(binPath, 0o755)
  }
  // 配置路径按可执行文件目录解析，且 SaveConfig 不会自动建目录。
  // 先放一份空配置（所有字段走默认值 + 环境变量覆盖），设置页保存外观时才不会 500。
  fs.mkdirSync(path.join(tmp, 'config'), { recursive: true })
  fs.writeFileSync(path.join(tmp, 'config', 'config.yaml'), '# 冒烟实例配置（由 scripts/lib/harness.mjs 生成）\n', 'utf8')
  const logFile = fs.openSync(path.join(tmp, 'server.log'), 'w')
  const proc = spawn(binPath, [], {
    cwd: tmp,
    env: {
      ...process.env,
      BILI_HISTORY_SERVER_HOST: '127.0.0.1',
      BILI_HISTORY_SERVER_PORT: String(port),
      ...env,
    },
    stdio: ['ignore', logFile, logFile],
  })
  return { proc, base, tmp, logFile, port }
}

export function shutdown(proc) {
  return new Promise((resolve) => {
    if (!proc || proc.exitCode !== null) return resolve()
    proc.once('exit', () => resolve())
    proc.kill('SIGTERM')
    setTimeout(() => {
      if (proc.exitCode === null) proc.kill('SIGKILL')
      resolve()
    }, 3000)
  })
}

/** 收集控制台错误、未捕获异常与 5xx 响应：界面能渲染不代表能用。 */
export function watchPageErrors(page, { ignorable } = {}) {
  const consoleErrors = []
  const pageErrors = []
  const serverErrors = []
  page.on('console', (msg) => {
    if (msg.type() !== 'error') return
    const text = msg.text()
    if (ignorable?.test(text)) return
    consoleErrors.push(text)
  })
  page.on('pageerror', (err) => pageErrors.push(String(err)))
  page.on('response', (resp) => {
    if (resp.status() >= 500) serverErrors.push(`${resp.status()} ${resp.request().method()} ${resp.url()}`)
  })
  return { consoleErrors, pageErrors, serverErrors }
}
