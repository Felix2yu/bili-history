# Project Rules

## Package Manager
- Use **pnpm 11.22.0** as the package manager for this project
- Dependencies live in `web/`: run `pnpm install` from that directory
- Never use `npm`, `yarn`, or `bun`
- The lock file is `web/pnpm-lock.yaml`, never commit `package-lock.json`

## Frontend
- Framework: Svelte 5（SvelteKit 3 + adapter-static，纯 SPA，产物直落 `internal/web/dist` 由 `go:embed` 内嵌）
- UI: Tailwind CSS 4 + 舰队自研基元（Vant 已退役，命令式调用经 shim 收口）
- 构建：`pnpm run build`；类型检查 `pnpm run typecheck`；lint：`pnpm run lint`（prettier --check + eslint --max-warnings=0）

## Smoke (browser)
- `make build` 产出 `bin/bili-history` 后运行：`node scripts/ui-smoke.mjs` 与 `node scripts/pwa-smoke.mjs`
- 依赖 `web` 的 `playwright-core`，优先复用 Playwright 缓存里的 Chromium；可用 `CHROMIUM_PATH` 指定

## Backend
- Language: Go
- Binary: `bin/bili-history`（不入库，见 `.gitignore` 的 `/bin/`）
- MCP server (`/mcp`, read-only) follows `.github/docs/mcp-contract.md`: official go-sdk, stateless Streamable HTTP, `readOnlyHint` annotations
