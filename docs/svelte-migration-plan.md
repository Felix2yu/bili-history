# bili-history 前端迁移方案：Nuxt/Vue → SvelteKit 3 + Svelte 5

> 调研日期：2027-01-01。目标：与舰队其余仓库（已全部 Svelte 5）统一。
> 本文只做方案与分阶段落地表；执行按「落地阶段 N」逐段推进，每段独立验收。

## 一、结论与决策点

### 决策 1：迁还是留？

| 选项 | 内容 | 影响 |
|---|---|---|
| **A. 迁移（建议）** | Nuxt4 SPA → SvelteKit 3 + adapter-static，产物直落 `internal/web/dist` | 舰队七仓已统一 Svelte 5，本仓是唯一遗留；迁完后全舰队单一栈，工具链/告警阈值/冒烟模式全部复用 |
| B. 维持 Nuxt | 现状继续 | AGENTS 写着 Nuxt 3（实际已是 nuxt 4.7.1，文档已失真）；React→Svelte 迁移中踩过的坑（embed 断言、PWA kit3 模式、冒烟脚本）无法复用，双栈维护成本永久化 |

**建议 A**。本仓是纯 SPA（`ssr: false`，无服务端渲染、无登录中间件），Nuxt 的核心卖点用不上；迁移是纯前端工程改造，不动 Go 后端与 API 契约。

### 决策 2：Vant 怎么办？（本仓最大难点）

**证据**：Vant 组件模板只用了5处（progress/loading/field/dialog/calendar），但**命令式 API 调用约418处**——`showNotify ×235`、`showLoading ×73`、`showToast ×46`、`showDialog ×42`、`showImagePreview ×22`，另有全量 `vant/lib/index.css` 与插件注册。

| 选项 | 内容 | 影响 |
|---|---|---|
| **A. Shim 层（建议）** | 新建 `lib/vant-shim.ts`：以**同名同签名**导出 showNotify/showToast/showDialog/showLoading/showImagePreview，内部接到 Svelte 实现（toast 状态、confirm 弹窗、图片灯箱）。418处调用点**只改 import 来源，不改调用写法** | 改动面缩到一个文件；`showDialog` 返回 Promise<boolean> 的语义用 qingye `confirm.svelte.ts` 模式复刻；`showImagePreview` 用 tuqie Lightbox 模式复刻；showLoading/showToast/showNotify 合并为一个轻量 toast 系统 |
| B. 逐点改写 | 每处调用改成各组件的直接调用 | 418处机械改动，diff 巨大、易漏易错，收益为零 |

**建议 A**；Vant 的组件级用法仅5处，逐个换成 Tailwind 实现（dialog→Modal 基元，field→Input，calendar→轻量日历或按需引库）。

### 决策 3：echarts / artplayer / axios / gsap

| 依赖 | 现状证据 | 处理 | 风险 |
|---|---|---|---|
| vue-echarts + echarts-wordcloud | ~16个分析组件使用 | 去 wrapper，直接 `echarts.init`（舰队先例：youlv/fengyue 均为纯 echarts） | 低：echarts 本身框架无关，只换挂载/销毁写法（onMount/onDestroy） |
| artplayer + danmuku | `ArtPlayerWithDanmaku.vue` 单一组件 | artplayer 核心框架无关，仅重写这个 .vue 包装（生命周期绑定） | 低 |
| axios | **只有 `utils/api.js` 一处**，且该文件已 import 了同步预置 `utils/http-client.ts` | 收敛到舰队同步预置 http-client（与其它七仓同一份逐字节副本），baseUrl/localStorage 多服务器逻辑原样保留 | 低 |
| gsap | AnimatedAnalytics 等特效 | 框架无关，原样保留 | 无 |
| @vueuse | 少量 | 换 Svelte 等价（或直接内联，用量小） | 低 |
| Tailwind | `@tailwindcss/postcss` | 换 `@tailwindcss/vite`（舰队标准） | 低 |
| PWA | @vite-pwa/nuxt，manifest 内联于 nuxt.config | 照 qingye 的 kit3 模式（globDirectory/additionalManifestEntries/denylist），manifest 移入 vite.config | 中：有 kit3 专属坑位，照抄 qingye 可避 |

### 决策 4：Nuxt 专属 API 与约定

**证据（仅源码目录精确统计，已排除 .nuxt/.output 生成物）**：`useRoute ×11`、`useAsyncData ×7`、`useRouter ×6`、`useNuxtApp ×1`、`useHead ×1`、`navigateTo ×1`，**无 middleware、无 auth 守卫**；82/83 个文件是 `<script setup>`。

映射：useRoute/useRouter → `$app/state` 的 `page` 与 `goto`；useAsyncData → 普通 fetch + `$state`（7处）；navigateTo → `goto`；useHead → `<svelte:head>`；useNuxtApp/useNuxtApp 唯一一处读其用途后内联。**auto-import 消失**是最大机械面：组件/组合式函数需补显式 import（svelte-check 会逐个报出，属于可控的机械修复）。

### 决策 5：路由映射

Nuxt pages → SvelteKit 文件路由一一对应（18个页面）：
`index`、`favorites`、`likes`、`media`、`downloads`、`report`、`scheduler`、`settings`、`watchlater`、`analytics`、`date/[date]`、`record/[bvid]`、`record/[bvid]/[viewAt]`、`search/[keyword]`、`search/[keyword]/page/[pageNumber]` 等。`layouts/main.vue`（9行）→ `+layout.svelte`。路由 query/params 共约35处，全部有 SvelteKit 直接等价物。

## 二、现状画像（证据）

| 维度 | 数据 |
|---|---|
| 框架 | Nuxt 4.7.1（AGENTS 写 Nuxt 3，**文档已失真**）、`ssr: false` 纯 SPA |
| 规模 | **83 个 .vue / 28,537 行**（.ts 仅约500行）——舰队最大前端，约为 shenshi 的1.5倍 |
| 最大文件 | HistoryContent 2039、Settings 1764、DownloadDialog 1313、Favorites 1311、VideoDownloader 1046、SchedulerTasks 1032（前6个约8.5k行） |
| 分析模块 | 15个 analytics 页组件共3,056行 + AnimatedAnalytics/ReportSummary |
| 构建链 | `nuxt generate` → `.output/public` → **手工 cp 到 `internal/web/dist`**（Makefile + CI 三处 web-build-command 均如此）；`//go:embed all:dist` 带 .gitkeep 占位 |
| 数据层 | 无登录；baseUrl 存 localStorage、多服务器列表切换；`utils/api.js`（axios）+ `utils/http-client.ts`（舰队同步预置副本，**已在仓内**） |
| 首屏 | nuxt.config head 内联 darkMode/themeColor/fontSize 三段式引导脚本（与舰队 app.html 模式同源） |
| 测试 | 前端零测试；CI：lint（`pnpm run lint`=eslint only）+ generate + go 测试 |

## 三、与舰队标准的差异清单（阶段0 要对齐的契约）

1. 产物目录：adapter 直出 `internal/web/dist`（先例：chuanyan），**删掉 Makefile/CI 的三处 cp 步骤**
2. 脚本名保留 `lint`/`format:check`，新增 `typecheck`（svelte-kit sync && svelte-check --threshold warning）；`lint` 加 `eslint --max-warnings=0`；`generate` 语义由 `build` 承接（CI web-build-command 改 `pnpm run build`）
3. AGENTS.md：Nuxt 3/Vant 4 描述改为 Svelte 5；pnpm/lockfile 约定不变
4. `.gitignore`：加 `web/.svelte-kit/`；保留 `.output/.nuxt` 清理项（迁移完成后可删）
5. embed 占位 `.gitkeep` 必须保住（chuanyan 迁移时被构建清掉过一次，已列入验收）
6. 首屏主题脚本进 `src/app.html`，排在 `%sveltekit.head%` 之前（embed/冒烟断言会检查先后顺序）

## 四、分阶段落地表

| 阶段 | 内容 | 验收门槛 |
|---|---|---|
| **落地阶段0：基建** | SvelteKit 骨架（app.html 含首屏三段式脚本、+layout.ts ssr=false、adapter 直出 internal/web/dist、Tailwind vite、PWA 照 qingye kit3 模式、eslint/prettier/tsconfig 换舰队模板、脚本名与阈值按差异清单第2条）；Makefile/CI 去 cp；AGENTS 更正 | `pnpm build` 产物落 internal/web/dist 且含 index.html+manifest+sw；`go test ./...` 全绿（embed 占位在）；lint/typecheck 命令存在 |
| **落地阶段1：地基** | ① Vant shim（notify/toast/dialog/loading/imagePreview 五件套 + confirm 对话框 + 图片灯箱，签名对齐 Vant）；②5个 Vant 模板组件换 Tailwind 实现；③ api 层收敛到 http-client 预置（axios 退役，baseUrl/多服务器逻辑原样）；④ 主题/字号 store（darkMode.js → .svelte.ts）；⑤ 18条路由空壳 + layouts→+layout | shim 单测式冒烟（脚本里逐个调用断言 DOM 出现）；空路由树可导航；`pnpm typecheck/lint` 0 警告 |
| **落地阶段2：核心浏览面** | index + HistoryContent（2039行）、record/[bvid] 两段、date/[date]、search 两段——历史流、播放记录详情、日历/搜索 | 浏览器 DOM 冒烟：列表加载、详情、搜索跳转、分页 URL 正确；控制台零错误 |
| **落地阶段3：功能页** | favorites、watchlater、likes、media、downloads、scheduler、settings、report（含 DownloadDialog 1313、SchedulerTasks 1032、Settings 1764、VideoDownloader 1046 等大件） | 每页 DOM 冒烟 + 关键写操作（下载任务创建/设置保存）实测 |
| **落地阶段4：分析模块** | analytics 页 + 15个分析组件（3,056行）+ vue-echarts→纯 echarts + wordcloud；AnimatedAnalytics 的 gsap 特效 | 图表渲染出图（截图比对）、切页无报错 |
| **落地阶段5：媒体与收尾** | ArtPlayerWithDanmaku（artplayer+弹幕）、ReportSummary、杂项组件清尾 | 播放器起播、弹幕显示；全仓无 .vue 残留 |
| **落地阶段6：固化** | 警告清零（typecheck --threshold warning、lint --max-warnings=0 双零）；新建 ui-smoke/pwa-smoke（照 shenshi 模式，覆盖登录无、列表、详情、分析、设置主流程）；AGENTS/README 定稿 | 七仓同款双零 + 新冒烟全绿 + `go test ./...` + `./scripts/build.sh`（若无则 Makefile build）全绿 |

**推进方式**：阶段1-5 每阶段可拆2-4个并行代理（按功能簇独立、互不碰文件），每批完成后独立复验（typecheck/lint/build/go test + 浏览器 DOM 冒烟）再进下一批；阶段0与阶段6由主会话亲办。

## 五、风险与豁免

| 风险 | 说明 | 对策 |
|---|---|---|
| 体积 | 28.5k行是舰队之最，单代理必撞轮数上限（shenshi 373轮已撞过） | 按功能簇拆批；阶段2/3 内部再按大文件切分 |
| auto-import 消失 | 补 import 是纯机械但量大 | 以 svelte-check 报错清单为工作队列，禁止用通配 barrel 掩盖 |
| showNotify 语义漂移 | Vant notify 是顶部条、带类型/持续时间参数 | shim 内做参数→toast 变体映射；签名不变、样式重绘（舰队 toast 视觉） |
| PWA kit3 坑位 | globDirectory、index.html 预缓存补录 | 逐字节照抄 qingye 配置，只换 manifest 内容 |
| 既有缺陷 | 迁移中可能像 shenshi 一样撞出「迁移前就存在」的问题 | 逐个定性（HEAD 对照/CI 历史），存量问题单列不阻塞主链 |
| CI 三处 web-build-command | test/image/release 各一份 cp 逻辑 | 阶段0 一次改完，用 gh api 核对 workflow 文件已入库 |
| 无前端测试兜底 | 本仓原本零测试 | 阶段6 的冒烟脚本是新增的回归网；大件页迁移时优先保 DOM 冒烟覆盖 |

**明确豁免（与舰队既定口径一致）**：迁移不改 Go 后端与 `/api` 契约；不引入登录；不改 UI 文案与 Tailwind 类语义；`utils/http-client.ts` 作为同步预置逐字节保留。
