# Project Rules

## Package Manager
- Use **pnpm 11.22.0** as the package manager for this project
- Dependencies live in `web/`: run `pnpm install` from that directory
- Never use `npm`, `yarn`, or `bun`
- The lock file is `web/pnpm-lock.yaml`, never commit `package-lock.json`

## Frontend
- Framework: Nuxt 3
- UI Library: Vant 4
- Styling: Tailwind CSS

## Backend
- Language: Go
- Binary: `bilibili-history-go` (do not commit, add to .gitignore)
- MCP server (`/mcp`, read-only) follows `.github/docs/mcp-contract.md`: official go-sdk, stateless Streamable HTTP, `readOnlyHint` annotations
