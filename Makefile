# bili-history —— 目标约定见 Felix2yu/.github/docs/makefile.md
#
# 七个必备目标：build / dev / test / lint / fmt / docker / clean
# 其余目标按仓库自身需要添加。
.PHONY: build dev test lint lint-strict fmt docker clean

BIN  := bin/bili-history
MAIN := ./cmd/bili-history

## 产出 $(BIN)。SvelteKit adapter 直接把产物写进 internal/web/dist（go:embed 位），
## 不再经 web/.output 中转拷贝；.gitkeep 是 go:embed 的占位，构建后补回。
build:
	cd web && pnpm install --frozen-lockfile && pnpm run build
	@touch internal/web/dist/.gitkeep
	mkdir -p bin
	go build -trimpath -ldflags "-s -w" -o $(BIN) $(MAIN)

## 前端热更新另开终端：cd web && pnpm run dev
dev:
	go run $(MAIN)

## services/routers 覆盖 liuying-engine 库调用与 SSE 链路，是重构 liuying-engine 时唯一的回归防线；
## database 包带纯 Go 驱动的守卫测试，backup 包是 `bili-history backup` 的产物契约测试
test:
	go test ./internal/config/... ./internal/utils/... ./internal/models/... ./internal/database/... ./internal/backup/... ./internal/services/... ./internal/routers/...

lint:
	go vet ./...
	cd web && pnpm run typecheck

lint-strict: lint
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run; else echo "  （未安装 golangci-lint，跳过）"; fi

fmt:
	gofmt -w $$(git ls-files '*.go')

docker: build
	docker build -t bili-history:dev .

clean:
	rm -rf bin web/dist web/.svelte-kit internal/web/dist/*
