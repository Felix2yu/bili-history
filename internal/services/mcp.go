package services

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"bilibili-history-go/internal/config"
	"bilibili-history-go/internal/database"
	"bilibili-history-go/internal/utils"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// 实现对齐 .github/docs/mcp-contract.md：官方 go-sdk、无状态 Streamable HTTP、
// 只读工具统一带 readOnlyHint 注解；HTTP 与 stdio 之外这里只暴露 HTTP（供主服务挂载）。

var (
	mcpServer  *mcp.Server
	mcpHandler http.Handler
)

const instructions = "Bilibili 历史记录管理工具只读 MCP 服务：可查询 B 站观看历史、统计、" +
	"年度分析、视频详情、点赞/稍后再看与收藏夹。先读 bili://project/overview、" +
	"bili://project/data-status、bili://project/tool-guide 了解数据与工具用法；" +
	"查询明细时分页，优先用统计/摘要工具再按需取 records。"

func GenerateToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func GetMCPServerURL(cfg *config.Config) string {
	// 监听 0.0.0.0/:: 时对外仍应给本机地址
	var host string
	port := 8899
	if cfg.Server.Host == "0.0.0.0" || cfg.Server.Host == "::" || cfg.Server.Host == "" {
		host = "127.0.0.1"
	} else {
		host = cfg.Server.Host
	}
	if cfg.Server.Port > 0 {
		port = cfg.Server.Port
	}
	path := cfg.Mcp.Path
	if path == "" {
		path = "/mcp"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return fmt.Sprintf("http://%s:%d%s/", host, port, path)
}

func GetMCPSkillContent(cfg *config.Config) string {
	mcpURL := GetMCPServerURL(cfg)
	authLine := "Authorization: not required"
	if cfg.Mcp.AuthEnabled {
		authLine = fmt.Sprintf("Authorization: Bearer %s", cfg.Mcp.Token)
	}
	return fmt.Sprintf(`请通过 MCP Streamable HTTP 连接我的 BilibiliHistoryFetcher 只读服务。

MCP URL: %s
%s

连接后请先读取以下 Resources：
- bili://project/overview
- bili://project/data-status
- bili://project/tool-guide

使用规则：
- 这是只读 MCP，不要请求同步、下载、删除、登录、重置数据库或修改配置。
- 查询明细时必须分页，优先使用统计/摘要工具，再按需读取 records。
- 观看历史属于隐私数据，只在当前任务需要时读取。`, mcpURL, authLine)
}

// newMCPServer 组装 MCP server；HTTP 与测试共用同一份注册表。
func newMCPServer(cfg *config.Config) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "BilibiliHistoryFetcher", Version: "1.0.0"},
		&mcp.ServerOptions{Instructions: instructions})
	registerMCPResources(s)
	registerMCPTools(s, cfg)
	return s
}

// newMCPHTTPHandler 用无状态 Streamable HTTP 暴露 MCP：
// 不分配 Mcp-Session-Id、响应为 application/json。配了 Bearer 门禁时关闭 SDK 的
// 环回 DNS rebinding 保护（反代到 127.0.0.1 的正常拓扑），门禁由 authMiddleware 承担。
func newMCPHTTPHandler(s *mcp.Server, cfg *config.Config) http.Handler {
	return mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return s },
		&mcp.StreamableHTTPOptions{
			Stateless:                  true,
			JSONResponse:               true,
			DisableLocalhostProtection: cfg.Mcp.AuthEnabled && cfg.Mcp.Token != "",
		},
	)
}

func SetupMCPServer(cfg *config.Config) {
	mcpServer = newMCPServer(cfg)
	mcpHandler = newMCPHTTPHandler(mcpServer, cfg)
	utils.LogSuccess("MCP 服务器已初始化")
}

func GetMCPHandler() http.Handler {
	return mcpHandler
}

// authMiddleware 校验 Authorization: Bearer <token>（定长时间比较，缺 Bearer 前缀即拒）。
func authMiddleware(cfg *config.Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !cfg.Mcp.AuthEnabled {
			next.ServeHTTP(w, r)
			return
		}
		auth := r.Header.Get("Authorization")
		if auth == "" {
			w.Header().Set("WWW-Authenticate", `Bearer realm="bili-history-mcp"`)
			w.Header().Set("Content-Type", "application/json")
			http.Error(w, `{"error":"missing authorization header"}`, http.StatusUnauthorized)
			return
		}
		// 整串比较（含 "Bearer " 前缀）：裸 token、Basic 头、头尾多空白都不算数。
		want := []byte("Bearer " + cfg.Mcp.Token)
		if subtle.ConstantTimeCompare([]byte(auth), want) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="bili-history-mcp"`)
			w.Header().Set("Content-Type", "application/json")
			http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func WrapWithAuth(cfg *config.Config, handler http.Handler) http.Handler {
	return authMiddleware(cfg, handler)
}

// --- Resources ---

func registerMCPResources(s *mcp.Server) {
	s.AddResource(&mcp.Resource{
		URI:         "bili://project/overview",
		Name:        "项目概览",
		Description: "Bilibili 历史记录管理工具的功能概览和使用说明",
		MIMEType:    "text/markdown",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		content := `# Bilibili 历史记录管理工具

## 功能
- 自动同步 B 站观看历史记录到本地 SQLite 数据库
- 按年份分表存储，支持多年数据管理
- 视频详情批量获取（标题、封面、分区、UP主信息等）
- 数据分析：年度统计、热力图、时段分析、分类分析等
- 支持搜索、收藏夹同步、稍后再看、点赞列表
- Apprise 多渠道通知（每日报告、SESSDATA 健康检查）
- MCP 只读服务，供 AI 客户端查询

## 数据结构
- 历史记录按年份存储在 bilibili_history_YYYY 表中
- 每条记录包含：bvid、标题、UP主、分类、观看时间、观看时长等
- 支持备注功能，可为视频添加个人备注

## 使用须知
- 本服务为只读 MCP，不支持写入操作
- 查询时请分页，避免一次性获取大量数据`
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{{
				URI:      "bili://project/overview",
				MIMEType: "text/markdown",
				Text:     content,
			}},
		}, nil
	})

	s.AddResource(&mcp.Resource{
		URI:         "bili://project/data-status",
		Name:        "数据状态",
		Description: "当前数据库中各年份的历史记录统计",
		MIMEType:    "application/json",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		years, err := database.GetSQLiteDB().GetAvailableYears()
		if err != nil {
			return nil, fmt.Errorf("获取年份失败: %w", err)
		}

		status := map[string]interface{}{
			"available_years": years,
			"year_stats":      make(map[string]int),
		}

		for _, year := range years {
			data, err := database.GenerateHeatmapData(year)
			if err == nil {
				status["year_stats"].(map[string]int)[strconv.Itoa(year)] = data.Total
			}
		}

		stats, err := database.GetVideoDetailStats()
		if err == nil {
			status["video_details"] = stats
		}

		jsonData, _ := json.MarshalIndent(status, "", "  ")
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{{
				URI:      "bili://project/data-status",
				MIMEType: "application/json",
				Text:     string(jsonData),
			}},
		}, nil
	})

	s.AddResource(&mcp.Resource{
		URI:         "bili://project/tool-guide",
		Name:        "工具使用指南",
		Description: "所有可用 MCP 工具的参数说明和使用示例",
		MIMEType:    "text/markdown",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		content := `# MCP 工具使用指南

## 观看历史

### search_history - 搜索历史记录
- keyword: 搜索关键词（匹配标题、UP主、分区、备注）
- year: 年份（可选，默认最新年份）
- page: 页码（默认 1）
- page_size: 每页数量（默认 20，最大 100）

### get_history - 获取历史记录列表
- year: 年份（可选）
- month: 月份（可选，1-12）
- day: 日期（可选，1-31）
- category: 分类名称（可选）
- page: 页码（默认 1）
- page_size: 每页数量（默认 20）

### get_daily_stats - 获取每日统计
- year: 年份（可选，默认今年）
- month: 月份（可选）
- day: 日期（可选）

### get_yearly_analysis - 获取年度分析
- year: 年份（必填）

### get_video_info - 获取视频详情
- bvid: 视频 BV 号（必填）

### get_categories - 获取分类列表
- 无需参数

### get_overview - 获取总览统计
- year: 年份（可选，默认最新年份）

## 点赞/收藏/稍后再看

### get_liked_videos - 获取点赞视频列表
- page: 页码（默认 1）
- page_size: 每页数量（默认 20）
- sort: 排序字段（pubdate/fetch_time/duration/view）
- order: 排序方向（desc/asc）

### get_watch_later - 获取稍后再看列表
- page: 页码（默认 1）
- page_size: 每页数量（默认 20）
- sort: 排序字段（add_at/pubdate/fetch_time/duration/view）
- order: 排序方向（desc/asc）

### get_favorite_folders - 获取收藏夹列表
- 无需参数

### get_favorite_contents - 获取收藏夹内容
- media_id: 收藏夹 ID（必填，从 get_favorite_folders 获取）
- page: 页码（默认 1）
- page_size: 每页数量（默认 20）

## 使用建议
1. 先用 get_overview 了解整体数据情况
2. 用 get_yearly_analysis 获取详细分析
3. 用 search_history 搜索特定内容
4. 用 get_video_info 查看单个视频详情
5. 用 get_favorite_folders + get_favorite_contents 浏览收藏夹
6. 所有分页查询请控制 page_size 不超过 50`
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{{
				URI:      "bili://project/tool-guide",
				MIMEType: "text/markdown",
				Text:     content,
			}},
		}, nil
	})
}

// --- Tools ---

// 工具入参结构体。pointer 用于可省略且有非零默认值的分页参数，区分「没传」和「传了 0」。
type searchHistoryInput struct {
	Keyword  string `json:"keyword" jsonschema:"搜索关键词"`
	Year     int    `json:"year,omitempty" jsonschema:"年份，如 2024"`
	Page     *int   `json:"page,omitempty" jsonschema:"页码，默认 1"`
	PageSize *int   `json:"page_size,omitempty" jsonschema:"每页数量，默认 20；超过服务端上限自动钳制"`
}

type getHistoryInput struct {
	Year     int    `json:"year,omitempty" jsonschema:"年份"`
	Month    int    `json:"month,omitempty" jsonschema:"月份 (1-12)"`
	Day      int    `json:"day,omitempty" jsonschema:"日期 (1-31)"`
	Category string `json:"category,omitempty" jsonschema:"分类名称"`
	Page     *int   `json:"page,omitempty" jsonschema:"页码，默认 1"`
	PageSize *int   `json:"page_size,omitempty" jsonschema:"每页数量，默认 20；超过服务端上限自动钳制"`
}

type dailyStatsInput struct {
	Year  int `json:"year,omitempty" jsonschema:"年份，默认今年"`
	Month int `json:"month,omitempty" jsonschema:"月份 (1-12)"`
	Day   int `json:"day,omitempty" jsonschema:"日期 (1-31)"`
}

type yearlyAnalysisInput struct {
	Year int `json:"year" jsonschema:"年份，如 2024"`
}

type videoInfoInput struct {
	Bvid string `json:"bvid" jsonschema:"视频 BV 号，如 BV1xx411c7mD"`
}

type categoriesInput struct{}

type overviewInput struct {
	Year int `json:"year,omitempty" jsonschema:"年份，默认最新年份"`
}

type likedVideosInput struct {
	Page     *int   `json:"page,omitempty" jsonschema:"页码，默认 1"`
	PageSize *int   `json:"page_size,omitempty" jsonschema:"每页数量，默认 20；超过服务端上限自动钳制"`
	Sort     string `json:"sort,omitempty" jsonschema:"排序字段：pubdate(发布时间)、fetch_time(同步时间)、duration(时长)、view(播放量)"`
	Order    string `json:"order,omitempty" jsonschema:"排序方向：desc(默认)、asc"`
}

type watchLaterInput struct {
	Page     *int   `json:"page,omitempty" jsonschema:"页码，默认 1"`
	PageSize *int   `json:"page_size,omitempty" jsonschema:"每页数量，默认 20；超过服务端上限自动钳制"`
	Sort     string `json:"sort,omitempty" jsonschema:"排序字段：add_at(添加时间)、pubdate(发布时间)、fetch_time(同步时间)、duration(时长)、view(播放量)"`
	Order    string `json:"order,omitempty" jsonschema:"排序方向：desc(默认)、asc"`
}

type favoriteFoldersInput struct{}

type favoriteContentsInput struct {
	MediaID  int64 `json:"media_id" jsonschema:"收藏夹 ID（从 get_favorite_folders 获取）"`
	Page     *int  `json:"page,omitempty" jsonschema:"页码，默认 1"`
	PageSize *int  `json:"page_size,omitempty" jsonschema:"每页数量，默认 20；超过服务端上限自动钳制"`
}

func readOnly() *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{ReadOnlyHint: true}
}

func registerMCPTools(s *mcp.Server, cfg *config.Config) {
	maxPageSize := cfg.Mcp.MaxPageSize
	if maxPageSize <= 0 {
		maxPageSize = 100
	}

	// search_history
	mcp.AddTool(s, &mcp.Tool{
		Name:        "search_history",
		Description: "搜索 B 站观看历史记录，支持按关键词搜索标题、UP主、分区、备注",
		Annotations: readOnly(),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in searchHistoryInput) (*mcp.CallToolResult, any, error) {
		page, pageSize := clampPaging(intOr(in.Page, 1), intOr(in.PageSize, 20), maxPageSize)

		params := database.HistorySearchParams{
			Page:       page,
			Size:       pageSize,
			SortOrder:  0,
			Search:     in.Keyword,
			SearchType: "all",
		}

		result, _, err := database.SearchHistory(params)
		if err != nil {
			return nil, nil, fmt.Errorf("搜索失败: %w", err)
		}
		return jsonResult(result)
	})

	// get_history
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_history",
		Description: "分页获取 B 站观看历史记录列表",
		Annotations: readOnly(),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in getHistoryInput) (*mcp.CallToolResult, any, error) {
		page, pageSize := clampPaging(intOr(in.Page, 1), intOr(in.PageSize, 20), maxPageSize)

		dateRange := ""
		if in.Year > 0 && in.Month > 0 && in.Day > 0 {
			dateRange = fmt.Sprintf("%d%02d%02d-%d%02d%02d", in.Year, in.Month, in.Day, in.Year, in.Month, in.Day)
		} else if in.Year > 0 && in.Month > 0 {
			dateRange = fmt.Sprintf("%d%02d01-%d%02d31", in.Year, in.Month, in.Year, in.Month)
		}

		params := database.HistoryQueryParams{
			Page:      page,
			Size:      pageSize,
			SortOrder: 0,
			DateRange: dateRange,
			Business:  in.Category,
		}

		result, _, err := database.GetHistoryPage(params)
		if err != nil {
			return nil, nil, fmt.Errorf("获取历史记录失败: %w", err)
		}
		return jsonResult(result)
	})

	// get_daily_stats
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_daily_stats",
		Description: "获取指定日期的观看统计",
		Annotations: readOnly(),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in dailyStatsInput) (*mcp.CallToolResult, any, error) {
		year := in.Year
		if year == 0 {
			year = time.Now().Year()
		}

		years, err := database.GetSQLiteDB().GetAvailableYears()
		if err != nil || len(years) == 0 {
			return nil, nil, fmt.Errorf("无可用数据")
		}

		var stats []map[string]interface{}
		if in.Month > 0 && in.Day > 0 {
			count, total, err := database.GetDailyStats(fmt.Sprintf("%02d%02d", in.Month, in.Day), strconv.Itoa(year))
			if err != nil {
				return nil, nil, fmt.Errorf("获取统计失败: %w", err)
			}
			stats = append(stats, map[string]interface{}{
				"year":  year,
				"month": in.Month,
				"day":   in.Day,
				"count": count,
				"total": total,
			})
		} else if in.Month > 0 {
			for d := 1; d <= 31; d++ {
				count, total, err := database.GetDailyStats(fmt.Sprintf("%02d%02d", in.Month, d), strconv.Itoa(year))
				if err != nil {
					continue
				}
				if count > 0 {
					stats = append(stats, map[string]interface{}{
						"month": in.Month,
						"day":   d,
						"count": count,
						"total": total,
					})
				}
			}
		}

		return jsonResult(stats)
	})

	// get_yearly_analysis
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_yearly_analysis",
		Description: "获取指定年份的完整观看分析，包含分类排行、UP主排行、月度/每日统计等",
		Annotations: readOnly(),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in yearlyAnalysisInput) (*mcp.CallToolResult, any, error) {
		result, err := database.AnalyzeHistory(in.Year)
		if err != nil {
			return nil, nil, fmt.Errorf("分析失败: %w", err)
		}
		return jsonResult(result)
	})

	// get_video_info
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_video_info",
		Description: "获取单个视频的详细信息（标题、UP主、分区、时长等）",
		Annotations: readOnly(),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in videoInfoInput) (*mcp.CallToolResult, any, error) {
		result, err := database.GetVideoBaseInfoByBvid(in.Bvid)
		if err != nil {
			return nil, nil, fmt.Errorf("获取视频信息失败: %w", err)
		}
		return jsonResult(result)
	})

	// get_categories
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_categories",
		Description: "获取所有视频分类列表（主分类和子分类）",
		Annotations: readOnly(),
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ categoriesInput) (*mcp.CallToolResult, any, error) {
		result, err := database.GetCategories()
		if err != nil {
			return nil, nil, fmt.Errorf("获取分类失败: %w", err)
		}
		return jsonResult(result)
	})

	// get_overview
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_overview",
		Description: "获取观看历史总览统计，包含总记录数、各年份数据概要",
		Annotations: readOnly(),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in overviewInput) (*mcp.CallToolResult, any, error) {
		year := in.Year
		years, err := database.GetSQLiteDB().GetAvailableYears()
		if err != nil || len(years) == 0 {
			return nil, nil, fmt.Errorf("无可用数据")
		}
		if year == 0 {
			year = years[0]
		}

		overview, err := database.GetViewingOverview(year)
		if err != nil {
			return nil, nil, fmt.Errorf("获取总览失败: %w", err)
		}

		result := map[string]interface{}{
			"available_years": years,
			"overview":        overview,
		}
		return jsonResult(result)
	})

	// get_liked_videos
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_liked_videos",
		Description: "获取点赞视频列表",
		Annotations: readOnly(),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in likedVideosInput) (*mcp.CallToolResult, any, error) {
		page, pageSize := clampPaging(intOr(in.Page, 1), intOr(in.PageSize, 20), maxPageSize)
		sortField := orDefault(in.Sort, "fetch_time")
		order := orDefault(in.Order, "desc")

		results, total, err := database.GetLikedVideos(page, pageSize, sortField, order)
		if err != nil {
			return nil, nil, fmt.Errorf("获取点赞列表失败: %w", err)
		}
		return jsonResult(map[string]interface{}{
			"total": total,
			"page":  page,
			"size":  pageSize,
			"data":  results,
		})
	})

	// get_watch_later
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_watch_later",
		Description: "获取稍后再看视频列表",
		Annotations: readOnly(),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in watchLaterInput) (*mcp.CallToolResult, any, error) {
		page, pageSize := clampPaging(intOr(in.Page, 1), intOr(in.PageSize, 20), maxPageSize)
		sortField := orDefault(in.Sort, "add_at")
		order := orDefault(in.Order, "desc")

		results, total, err := database.GetWatchLaterVideos(page, pageSize, sortField, order)
		if err != nil {
			return nil, nil, fmt.Errorf("获取稍后再看列表失败: %w", err)
		}
		return jsonResult(map[string]interface{}{
			"total": total,
			"page":  page,
			"size":  pageSize,
			"data":  results,
		})
	})

	// get_favorite_folders
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_favorite_folders",
		Description: "获取收藏夹列表",
		Annotations: readOnly(),
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ favoriteFoldersInput) (*mcp.CallToolResult, any, error) {
		results, total, err := database.GetFavoriteFolders(true)
		if err != nil {
			return nil, nil, fmt.Errorf("获取收藏夹列表失败: %w", err)
		}
		return jsonResult(map[string]interface{}{
			"total": total,
			"data":  results,
		})
	})

	// get_favorite_contents
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_favorite_contents",
		Description: "获取指定收藏夹内的视频列表",
		Annotations: readOnly(),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in favoriteContentsInput) (*mcp.CallToolResult, any, error) {
		mediaID := in.MediaID
		page, pageSize := clampPaging(intOr(in.Page, 1), intOr(in.PageSize, 20), maxPageSize)

		if mediaID == 0 {
			return nil, nil, fmt.Errorf("media_id 不能为空")
		}

		results, total, err := database.GetFavoriteContents(mediaID, page, pageSize)
		if err != nil {
			return nil, nil, fmt.Errorf("获取收藏夹内容失败: %w", err)
		}
		return jsonResult(map[string]interface{}{
			"total":    total,
			"media_id": mediaID,
			"page":     page,
			"size":     pageSize,
			"data":     results,
		})
	})
}

// jsonResult 工具统一返回缩进 JSON 文本（与迁移前一致，客户端解析方式不变）。
func jsonResult(v any) (*mcp.CallToolResult, any, error) {
	jsonData, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("结果序列化失败: %w", err)
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(jsonData)}}}, nil, nil
}

func clampPaging(page, pageSize, maxPageSize int) (int, int) {
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}
	if page < 1 {
		page = 1
	}
	return page, pageSize
}

func intOr(v *int, def int) int {
	if v == nil {
		return def
	}
	return *v
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
