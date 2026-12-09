package routers

import "strings"

// EndpointMeta 描述一个 API 端点的元信息。
// 用于 /scheduler/available-endpoints 接口，向调用方（如前端的任务创建页面）
// 展示每个端点的用途说明。
type EndpointMeta struct {
	Summary     string   // 简短描述
	Tags        []string // 分类标签
	OperationID string   // 操作标识符
}

// endpointRegistry 是 "METHOD path" -> EndpointMeta 的注册表。
// key 的格式为 "METHOD /path"，与 gin.RouteInfo 的 Method + Path 对应。
var endpointRegistry = map[string]EndpointMeta{}

// RegisterEndpointMeta 注册一个端点的元信息。
// 在各路由文件的 init() 中调用。
func RegisterEndpointMeta(method, path string, meta EndpointMeta) {
	key := method + " " + path
	endpointRegistry[key] = meta
}

// GetEndpointMeta 查找指定路由的元信息。
// 若未注册则返回零值（空 summary / 空 tags）。
// 自动兼容带 /api 前缀和不带前缀的路径。
func GetEndpointMeta(method, path string) EndpointMeta {
	key := method + " " + path
	if meta, ok := endpointRegistry[key]; ok {
		return meta
	}
	stripped := strings.TrimPrefix(path, "/api")
	if stripped != path {
		key2 := method + " " + stripped
		if meta, ok := endpointRegistry[key2]; ok {
			return meta
		}
	}
	return EndpointMeta{
		Summary:     "",
		Tags:        []string{},
		OperationID: "",
	}
}

func init() {
	tagHistory := []string{"历史记录"}
	tagClient := []string{"外部客户端"}
	tagCategory := []string{"分类管理"}
	tagLogin := []string{"登录认证"}
	tagAnalysis := []string{"数据分析"}
	tagViewing := []string{"观看分析"}
	tagFavorite := []string{"收藏管理"}
	tagConfig := []string{"系统配置"}
	tagScheduler := []string{"计划任务"}
	tagDataSync := []string{"数据同步"}
	tagExport := []string{"数据导出"}
	tagImport := []string{"数据导入"}
	tagClean := []string{"数据清理"}
	tagLog := []string{"日志管理"}
	tagFetch := []string{"数据抓取"}
	tagDelete := []string{"删除操作"}
	tagVideo := []string{"视频详情"}
	tagImage := []string{"图片管理"}
	tagTitle := []string{"标题分析"}
	tagInteraction := []string{"互动记录"}
	tagDownload := []string{"视频下载"}
	tagReport := []string{"周报月报"}

	// ========== 历史记录 ==========
	RegisterEndpointMeta("GET", "/history/available-years", EndpointMeta{
		Summary:     "获取可用年份列表",
		Tags:        tagHistory,
		OperationID: "get_available_years",
	})
	RegisterEndpointMeta("GET", "/history/all", EndpointMeta{
		Summary:     "分页查询历史记录（支持按标签/分类/日期/业务类型筛选）",
		Tags:        tagHistory,
		OperationID: "get_history_all",
	})
	RegisterEndpointMeta("GET", "/history/search", EndpointMeta{
		Summary:     "搜索历史记录",
		Tags:        tagHistory,
		OperationID: "search_history",
	})
	RegisterEndpointMeta("POST", "/history/reset-database", EndpointMeta{
		Summary:     "清空并重建所有历史记录表（不可恢复）",
		Tags:        tagHistory,
		OperationID: "reset_database",
	})
	RegisterEndpointMeta("GET", "/history/sqlite-version", EndpointMeta{
		Summary:     "获取SQLite版本信息",
		Tags:        tagHistory,
		OperationID: "get_sqlite_version",
	})
	RegisterEndpointMeta("GET", "/history/by_cid/:cid", EndpointMeta{
		Summary:     "按CID查找视频",
		Tags:        tagHistory,
		OperationID: "get_video_by_cid",
	})
	RegisterEndpointMeta("POST", "/watch-progress/query", EndpointMeta{
		Summary:     "批量查询视频观看状态与进度（外部客户端）",
		Tags:        tagHistory,
		OperationID: "query_watch_progress",
	})
	RegisterEndpointMeta("POST", "/watch-progress/sync", EndpointMeta{
		Summary:     "聚合查询全部已观看状态，支持 since 增量（外部客户端）",
		Tags:        tagHistory,
		OperationID: "sync_watch_progress",
	})
	RegisterEndpointMeta("POST", "/watch-progress/report", EndpointMeta{
		Summary:     "上报视频观看进度（外部客户端）",
		Tags:        tagHistory,
		OperationID: "report_watch_progress",
	})
	RegisterEndpointMeta("POST", "/watch-progress/report-batch", EndpointMeta{
		Summary:     "批量上报视频观看进度（外部客户端）",
		Tags:        tagHistory,
		OperationID: "report_watch_progress_batch",
	})
	RegisterEndpointMeta("POST", "/watch-progress/ping", EndpointMeta{
		Summary:     "检查外部客户端访问令牌是否有效",
		Tags:        tagHistory,
		OperationID: "ping_watch_progress",
	})

	// ========== 外部客户端（满屏）只读通道 ==========
	RegisterEndpointMeta("POST", "/client/recent", EndpointMeta{
		Summary:     "继续观看：已开始但未看完的视频，按最新观看排序",
		Tags:        tagClient,
		OperationID: "client_recent",
	})
	RegisterEndpointMeta("POST", "/client/history", EndpointMeta{
		Summary:     "永久归档历史分页（按 view_at 游标）",
		Tags:        tagClient,
		OperationID: "client_history",
	})
	RegisterEndpointMeta("POST", "/client/video-status", EndpointMeta{
		Summary:     "批量查询失效视频（只读缓存，不请求B站）",
		Tags:        tagClient,
		OperationID: "client_video_status",
	})
	RegisterEndpointMeta("GET", "/client/categories", EndpointMeta{
		Summary:     "归档筛选用的一级、二级视频分区（只读）",
		Tags:        tagClient,
		OperationID: "client_categories",
	})
	RegisterEndpointMeta("GET", "/client/summary", EndpointMeta{
		Summary:     "观看统计摘要（与月报口径一致）",
		Tags:        tagClient,
		OperationID: "client_summary",
	})
	RegisterEndpointMeta("GET", "/client/watchlater", EndpointMeta{
		Summary:     "稍后再看归档副本（只读）",
		Tags:        tagClient,
		OperationID: "client_watchlater",
	})
	RegisterEndpointMeta("GET", "/client/favorites", EndpointMeta{
		Summary:     "收藏夹归档列表（只读）",
		Tags:        tagClient,
		OperationID: "client_favorites",
	})
	RegisterEndpointMeta("GET", "/client/favorites/contents", EndpointMeta{
		Summary:     "收藏夹内容归档副本（只读）",
		Tags:        tagClient,
		OperationID: "client_favorite_contents",
	})
	RegisterEndpointMeta("POST", "/history/batch-remarks", EndpointMeta{
		Summary:     "批量获取用户备注",
		Tags:        tagHistory,
		OperationID: "batch_get_remarks",
	})
	RegisterEndpointMeta("GET", "/history/remarks", EndpointMeta{
		Summary:     "分页列出所有非空备注",
		Tags:        tagHistory,
		OperationID: "list_remarks",
	})
	RegisterEndpointMeta("POST", "/history/update-remark", EndpointMeta{
		Summary:     "按 bvid + view_at 更新备注",
		Tags:        tagHistory,
		OperationID: "update_remark",
	})
	RegisterEndpointMeta("POST", "/history/check-deleted", EndpointMeta{
		Summary:     "检测B站视频是否已删除",
		Tags:        tagHistory,
		OperationID: "check_deleted_videos",
	})
	RegisterEndpointMeta("POST", "/history/deleted-status", EndpointMeta{
		Summary:     "获取视频删除状态缓存",
		Tags:        tagHistory,
		OperationID: "get_deleted_status",
	})
	RegisterEndpointMeta("GET", "/daily/daily-count", EndpointMeta{
		Summary:     "获取指定日期的观看次数和总时长",
		Tags:        tagHistory,
		OperationID: "get_daily_count",
	})
	RegisterEndpointMeta("POST", "/daily/batch-counts", EndpointMeta{
		Summary:     "批量获取多个日期的观看次数和总时长",
		Tags:        tagHistory,
		OperationID: "get_daily_counts_batch",
	})

	// ========== 分类管理 ==========
	RegisterEndpointMeta("POST", "/categories/init", EndpointMeta{
		Summary:     "初始化分类表",
		Tags:        tagCategory,
		OperationID: "init_categories",
	})
	RegisterEndpointMeta("GET", "/categories/categories", EndpointMeta{
		Summary:     "获取全部分类（含主分类和子分类）",
		Tags:        tagCategory,
		OperationID: "get_categories",
	})
	RegisterEndpointMeta("GET", "/categories/main-categories", EndpointMeta{
		Summary:     "获取主分类列表",
		Tags:        tagCategory,
		OperationID: "get_main_categories",
	})
	RegisterEndpointMeta("GET", "/categories/sub-categories/:main_category", EndpointMeta{
		Summary:     "获取指定主分类下的子分类",
		Tags:        tagCategory,
		OperationID: "get_sub_categories",
	})

	// ========== 登录认证 ==========
	RegisterEndpointMeta("GET", "/login/qrcode/generate", EndpointMeta{
		Summary:     "生成登录二维码",
		Tags:        tagLogin,
		OperationID: "generate_qrcode",
	})
	RegisterEndpointMeta("GET", "/login/qrcode/image", EndpointMeta{
		Summary:     "获取二维码图片（暂未实现）",
		Tags:        tagLogin,
		OperationID: "get_qrcode_image",
	})
	RegisterEndpointMeta("GET", "/login/qrcode/poll", EndpointMeta{
		Summary:     "轮询二维码扫描状态",
		Tags:        tagLogin,
		OperationID: "poll_qrcode",
	})
	RegisterEndpointMeta("POST", "/login/logout", EndpointMeta{
		Summary:     "退出登录",
		Tags:        tagLogin,
		OperationID: "logout",
	})
	RegisterEndpointMeta("GET", "/login/check", EndpointMeta{
		Summary:     "检查登录状态",
		Tags:        tagLogin,
		OperationID: "check_login",
	})
	RegisterEndpointMeta("GET", "/login/check-and-notify", EndpointMeta{
		Summary:     "检查登录状态并发送通知（暂未实现）",
		Tags:        tagLogin,
		OperationID: "check_and_notify",
	})

	// ========== 数据分析 ==========
	RegisterEndpointMeta("POST", "/analysis/analyze", EndpointMeta{
		Summary:     "分析指定年份的完整观看数据（含月度/时段/分类等）",
		Tags:        tagAnalysis,
		OperationID: "analyze_history",
	})
	RegisterEndpointMeta("GET", "/daily/stats", EndpointMeta{
		Summary:     "获取指定日期（MMDD格式）的观看详情",
		Tags:        tagAnalysis,
		OperationID: "get_daily_stats",
	})
	RegisterEndpointMeta("GET", "/heatmap/data", EndpointMeta{
		Summary:     "获取热力图数据",
		Tags:        tagAnalysis,
		OperationID: "get_heatmap_data",
	})
	RegisterEndpointMeta("GET", "/viewing/stats", EndpointMeta{
		Summary:     "获取观看统计概要（旧版）",
		Tags:        tagAnalysis,
		OperationID: "get_viewing_stats",
	})

	// ========== 观看分析 ==========
	RegisterEndpointMeta("GET", "/viewing/monthly-stats", EndpointMeta{
		Summary:     "月度观看统计",
		Tags:        tagViewing,
		OperationID: "get_monthly_stats",
	})
	RegisterEndpointMeta("GET", "/viewing/weekly-stats", EndpointMeta{
		Summary:     "周度观看统计",
		Tags:        tagViewing,
		OperationID: "get_weekly_stats",
	})
	RegisterEndpointMeta("GET", "/viewing/time-slots", EndpointMeta{
		Summary:     "观看时段分析",
		Tags:        tagViewing,
		OperationID: "get_time_slots",
	})
	RegisterEndpointMeta("GET", "/viewing/continuity", EndpointMeta{
		Summary:     "观看连续性分析",
		Tags:        tagViewing,
		OperationID: "get_continuity",
	})
	RegisterEndpointMeta("GET", "/viewing/", EndpointMeta{
		Summary:     "观看行为总览",
		Tags:        tagViewing,
		OperationID: "get_viewing_overview",
	})
	RegisterEndpointMeta("GET", "/viewing/watch-counts", EndpointMeta{
		Summary:     "重复观看分析",
		Tags:        tagViewing,
		OperationID: "get_watch_counts",
	})
	RegisterEndpointMeta("GET", "/viewing/completion-rates", EndpointMeta{
		Summary:     "视频完成率分析",
		Tags:        tagViewing,
		OperationID: "get_completion_rates",
	})
	RegisterEndpointMeta("GET", "/viewing/author-completion", EndpointMeta{
		Summary:     "UP主完成率分析",
		Tags:        tagViewing,
		OperationID: "get_author_completion",
	})
	RegisterEndpointMeta("GET", "/viewing/tag-analysis", EndpointMeta{
		Summary:     "标签观看分析",
		Tags:        tagViewing,
		OperationID: "get_tag_analysis",
	})
	RegisterEndpointMeta("GET", "/viewing/duration-analysis", EndpointMeta{
		Summary:     "视频时长分布分析",
		Tags:        tagViewing,
		OperationID: "get_duration_analysis",
	})
	RegisterEndpointMeta("GET", "/viewing/overview", EndpointMeta{
		Summary:     "一次性返回分析页所需的全部观看分析模块",
		Tags:        tagViewing,
		OperationID: "get_viewing_bundle",
	})

	// ========== 收藏管理 ==========
	RegisterEndpointMeta("GET", "/favorite/list", EndpointMeta{
		Summary:     "获取收藏夹列表",
		Tags:        tagFavorite,
		OperationID: "get_favorite_list",
	})
	RegisterEndpointMeta("GET", "/favorite/collected/list", EndpointMeta{
		Summary:     "获取收藏的收藏夹列表",
		Tags:        tagFavorite,
		OperationID: "get_collected_favorite_folders",
	})
	RegisterEndpointMeta("GET", "/favorite/content/list", EndpointMeta{
		Summary:     "获取收藏夹内容列表",
		Tags:        tagFavorite,
		OperationID: "get_favorite_contents",
	})
	RegisterEndpointMeta("POST", "/favorite/sync", EndpointMeta{
		Summary:     "从B站同步收藏夹及内容到本地",
		Tags:        tagFavorite,
		OperationID: "sync_favorites",
	})
	RegisterEndpointMeta("POST", "/favorite/resource/deal", EndpointMeta{
		Summary:     "收藏/取消收藏单个视频",
		Tags:        tagFavorite,
		OperationID: "favorite_resource",
	})
	RegisterEndpointMeta("POST", "/favorite/resource/batch-deal", EndpointMeta{
		Summary:     "批量收藏/取消收藏视频",
		Tags:        tagFavorite,
		OperationID: "batch_favorite_resource",
	})
	RegisterEndpointMeta("POST", "/favorite/resource/local-batch-deal", EndpointMeta{
		Summary:     "本地批量处理收藏",
		Tags:        tagFavorite,
		OperationID: "local_batch_favorite_resource",
	})
	RegisterEndpointMeta("POST", "/favorite/check/batch", EndpointMeta{
		Summary:     "批量检查收藏状态",
		Tags:        tagFavorite,
		OperationID: "batch_check_favorite_status",
	})

	// ========== 点赞 ==========
	RegisterEndpointMeta("GET", "/like/list", EndpointMeta{
		Summary:     "获取B站点赞列表",
		Tags:        tagFavorite,
		OperationID: "get_like_list",
	})
	RegisterEndpointMeta("GET", "/like/local", EndpointMeta{
		Summary:     "获取本地点赞数据",
		Tags:        tagFavorite,
		OperationID: "get_like_local",
	})
	RegisterEndpointMeta("POST", "/like/sync", EndpointMeta{
		Summary:     "从B站同步点赞数据到本地",
		Tags:        tagFavorite,
		OperationID: "sync_likes",
	})

	// ========== 稍后再看 ==========
	RegisterEndpointMeta("GET", "/watchlater/list", EndpointMeta{
		Summary:     "获取稍后再看列表（同步远程并缓存本地）",
		Tags:        tagFavorite,
		OperationID: "get_watchlater_list",
	})
	RegisterEndpointMeta("GET", "/watchlater/local", EndpointMeta{
		Summary:     "获取本地稍后再看数据",
		Tags:        tagFavorite,
		OperationID: "get_watchlater_local",
	})
	RegisterEndpointMeta("POST", "/watchlater/sync", EndpointMeta{
		Summary:     "同步稍后再看数据",
		Tags:        tagFavorite,
		OperationID: "sync_watchlater",
	})
	RegisterEndpointMeta("DELETE", "/watchlater/:bvid", EndpointMeta{
		Summary:     "删除单个稍后再看视频",
		Tags:        tagFavorite,
		OperationID: "delete_watchlater_video",
	})
	RegisterEndpointMeta("POST", "/watchlater/batch-delete", EndpointMeta{
		Summary:     "批量删除稍后再看视频",
		Tags:        tagFavorite,
		OperationID: "batch_delete_watchlater_videos",
	})
	RegisterEndpointMeta("GET", "/watchlater/backlog", EndpointMeta{
		Summary:     "待看台账列表（冷库检索）",
		Tags:        tagFavorite,
		OperationID: "get_watchlater_backlog",
	})
	RegisterEndpointMeta("GET", "/watchlater/backlog/stats", EndpointMeta{
		Summary:     "待看台账容量统计",
		Tags:        tagFavorite,
		OperationID: "get_watchlater_backlog_stats",
	})
	RegisterEndpointMeta("POST", "/watchlater/backlog/maintain/wait", EndpointMeta{
		Summary:     "稍后再看库存维护（按台账腾位，同步等待结果）",
		Tags:        tagFavorite,
		OperationID: "maintain_watchlater_sync",
	})
	RegisterEndpointMeta("POST", "/watchlater/backlog/sync/wait", EndpointMeta{
		Summary:     "拉取远端快照并维护库存（同步等待结果）",
		Tags:        tagFavorite,
		OperationID: "sync_watchlater_backlog",
	})
	RegisterEndpointMeta("POST", "/watchlater/backlog/restore", EndpointMeta{
		Summary:     "把冷库视频补回官方稍后再看",
		Tags:        tagFavorite,
		OperationID: "restore_watchlater_backlog",
	})
	RegisterEndpointMeta("GET", "/watchlater/backlog/events", EndpointMeta{
		Summary:     "查看单个视频的台账操作记录",
		Tags:        tagFavorite,
		OperationID: "get_watchlater_backlog_events",
	})
	RegisterEndpointMeta("POST", "/watchlater/backlog/evict", EndpointMeta{
		Summary:     "把视频移出官方稍后再看并保留在冷库",
		Tags:        tagFavorite,
		OperationID: "evict_watchlater_backlog",
	})
	RegisterEndpointMeta("POST", "/watchlater/backlog/consume", EndpointMeta{
		Summary:     "标记已看完并释放热区名额",
		Tags:        tagFavorite,
		OperationID: "consume_watchlater_backlog",
	})
	RegisterEndpointMeta("POST", "/watchlater/backlog/pin", EndpointMeta{
		Summary:     "置顶或调整优先级",
		Tags:        tagFavorite,
		OperationID: "pin_watchlater_backlog",
	})
	RegisterEndpointMeta("POST", "/watchlater/backlog/meta", EndpointMeta{
		Summary:     "保存标签与备注",
		Tags:        tagFavorite,
		OperationID: "meta_watchlater_backlog",
	})
	RegisterEndpointMeta("POST", "/watchlater/backlog/import", EndpointMeta{
		Summary:     "粘贴 BV 号或链接导入冷库",
		Tags:        tagFavorite,
		OperationID: "import_watchlater_backlog",
	})
	RegisterEndpointMeta("POST", "/watchlater/backlog/maintain", EndpointMeta{
		Summary:     "同步快照并按水位腾位（可预览）",
		Tags:        tagFavorite,
		OperationID: "maintain_watchlater_backlog",
	})

	// ========== 动态 ==========
	RegisterEndpointMeta("GET", "/dynamic/db/hosts", EndpointMeta{
		Summary:     "获取已抓取的UP主列表",
		Tags:        tagFavorite,
		OperationID: "get_dynamic_db_hosts",
	})
	RegisterEndpointMeta("GET", "/dynamic/db/space/:host_mid", EndpointMeta{
		Summary:     "获取指定UP的动态列表",
		Tags:        tagFavorite,
		OperationID: "get_dynamic_db_space",
	})
	RegisterEndpointMeta("GET", "/dynamic/space/auto/:host_mid", EndpointMeta{
		Summary:     "启动自动抓取动态",
		Tags:        tagFavorite,
		OperationID: "start_dynamic_auto_fetch",
	})
	RegisterEndpointMeta("GET", "/dynamic/space/auto/:host_mid/progress", EndpointMeta{
		Summary:     "动态抓取进度SSE",
		Tags:        tagFavorite,
		OperationID: "dynamic_progress_sse",
	})
	RegisterEndpointMeta("POST", "/dynamic/space/auto/:host_mid/stop", EndpointMeta{
		Summary:     "停止动态抓取",
		Tags:        tagFavorite,
		OperationID: "stop_dynamic_auto_fetch",
	})
	RegisterEndpointMeta("DELETE", "/dynamic/space/:host_mid", EndpointMeta{
		Summary:     "删除指定UP的动态",
		Tags:        tagFavorite,
		OperationID: "delete_dynamic_space",
	})
	RegisterEndpointMeta("GET", "/dynamic/list", EndpointMeta{
		Summary:     "获取动态列表（旧版，已废弃）",
		Tags:        tagFavorite,
		OperationID: "get_dynamic_list_legacy",
	})
	RegisterEndpointMeta("POST", "/dynamic/sync", EndpointMeta{
		Summary:     "同步动态数据（旧版，已废弃）",
		Tags:        tagFavorite,
		OperationID: "sync_dynamic_legacy",
	})

	// ========== 系统配置 ==========
	RegisterEndpointMeta("GET", "/config/notify", EndpointMeta{
		Summary:     "获取通知配置",
		Tags:        tagConfig,
		OperationID: "get_notify_config",
	})
	RegisterEndpointMeta("POST", "/config/notify", EndpointMeta{
		Summary:     "保存通知配置",
		Tags:        tagConfig,
		OperationID: "save_notify_config",
	})
	RegisterEndpointMeta("POST", "/config/notify/test", EndpointMeta{
		Summary:     "测试通知推送",
		Tags:        tagConfig,
		OperationID: "test_notify_config",
	})
	RegisterEndpointMeta("GET", "/config/server", EndpointMeta{
		Summary:     "获取服务器配置",
		Tags:        tagConfig,
		OperationID: "get_server_config",
	})
	RegisterEndpointMeta("POST", "/config/server", EndpointMeta{
		Summary:     "保存服务器配置",
		Tags:        tagConfig,
		OperationID: "save_server_config",
	})

	// ========== 日志管理 ==========
	RegisterEndpointMeta("POST", "/log/send", EndpointMeta{
		Summary:     "发送每日报告（通知）",
		Tags:        tagLog,
		OperationID: "send_daily_report",
	})
	RegisterEndpointMeta("GET", "/log/list", EndpointMeta{
		Summary:     "获取日志列表（待实现）",
		Tags:        tagLog,
		OperationID: "get_log_list",
	})

	// ========== 数据导出 ==========
	RegisterEndpointMeta("POST", "/export/excel", EndpointMeta{
		Summary:     "导出历史记录到Excel",
		Tags:        tagExport,
		OperationID: "export_to_excel",
	})

	// ========== 数据导入 ==========
	RegisterEndpointMeta("POST", "/importMysql/start", EndpointMeta{
		Summary:     "从MySQL导入数据（待实现）",
		Tags:        tagImport,
		OperationID: "import_from_mysql",
	})
	RegisterEndpointMeta("GET", "/importMysql/status", EndpointMeta{
		Summary:     "获取MySQL导入状态（待实现）",
		Tags:        tagImport,
		OperationID: "get_import_mysql_status",
	})
	RegisterEndpointMeta("POST", "/importSqlite/start", EndpointMeta{
		Summary:     "从SQLite导入数据（待实现）",
		Tags:        tagImport,
		OperationID: "import_from_sqlite",
	})
	RegisterEndpointMeta("GET", "/importSqlite/status", EndpointMeta{
		Summary:     "获取SQLite导入状态（待实现）",
		Tags:        tagImport,
		OperationID: "get_import_sqlite_status",
	})

	// ========== 数据清理 ==========
	RegisterEndpointMeta("POST", "/clean/start", EndpointMeta{
		Summary:     "开始清理无效数据",
		Tags:        tagClean,
		OperationID: "clean_data",
	})
	RegisterEndpointMeta("GET", "/clean/status", EndpointMeta{
		Summary:     "获取清理任务状态",
		Tags:        tagClean,
		OperationID: "get_clean_status",
	})

	// ========== 删除操作 ==========
	RegisterEndpointMeta("POST", "/delete/history", EndpointMeta{
		Summary:     "删除历史记录（待实现）",
		Tags:        tagDelete,
		OperationID: "delete_history_records",
	})
	RegisterEndpointMeta("DELETE", "/delete/batch-delete", EndpointMeta{
		Summary:     "批量删除历史记录（待实现）",
		Tags:        tagDelete,
		OperationID: "batch_delete_history",
	})
	RegisterEndpointMeta("POST", "/bilibili/history/delete", EndpointMeta{
		Summary:     "删除B站历史记录（待实现）",
		Tags:        tagDelete,
		OperationID: "delete_bili_history",
	})
	RegisterEndpointMeta("GET", "/bilibili/history/status", EndpointMeta{
		Summary:     "获取删除任务状态（待实现）",
		Tags:        tagDelete,
		OperationID: "get_delete_bili_status",
	})
	RegisterEndpointMeta("DELETE", "/bilibili/history/single", EndpointMeta{
		Summary:     "删除单条B站历史记录（待实现）",
		Tags:        tagDelete,
		OperationID: "delete_single_bili_history",
	})
	RegisterEndpointMeta("DELETE", "/bilibili/history/batch", EndpointMeta{
		Summary:     "批量删除B站历史记录（待实现）",
		Tags:        tagDelete,
		OperationID: "delete_batch_bili_history",
	})

	// ========== 标题分析 ==========
	RegisterEndpointMeta("GET", "/title/stats", EndpointMeta{
		Summary:     "标题统计分析（待实现）",
		Tags:        tagTitle,
		OperationID: "get_title_stats",
	})
	RegisterEndpointMeta("GET", "/title/patterns", EndpointMeta{
		Summary:     "标题模式分析（待实现）",
		Tags:        tagTitle,
		OperationID: "get_title_patterns",
	})
	RegisterEndpointMeta("GET", "/title/sentiment", EndpointMeta{
		Summary:     "标题情感分析（待实现）",
		Tags:        tagTitle,
		OperationID: "get_title_sentiment",
	})
	RegisterEndpointMeta("GET", "/title/length", EndpointMeta{
		Summary:     "标题长度分析（待实现）",
		Tags:        tagTitle,
		OperationID: "get_title_length_analysis",
	})
	RegisterEndpointMeta("GET", "/title/trend", EndpointMeta{
		Summary:     "标题趋势分析（待实现）",
		Tags:        tagTitle,
		OperationID: "get_title_trend",
	})

	// ========== 互动记录 ==========
	RegisterEndpointMeta("GET", "/interactions/list", EndpointMeta{
		Summary:     "获取互动记录列表（待实现）",
		Tags:        tagInteraction,
		OperationID: "get_interaction_records",
	})
	RegisterEndpointMeta("POST", "/interactions/sync", EndpointMeta{
		Summary:     "同步互动记录（待实现）",
		Tags:        tagInteraction,
		OperationID: "sync_interaction_records",
	})

	// ========== 计划任务 ==========
	RegisterEndpointMeta("GET", "/scheduler/tasks", EndpointMeta{
		Summary:     "获取计划任务列表",
		Tags:        tagScheduler,
		OperationID: "get_scheduler_tasks",
	})
	RegisterEndpointMeta("POST", "/scheduler/tasks", EndpointMeta{
		Summary:     "新建计划任务",
		Tags:        tagScheduler,
		OperationID: "add_scheduler_task",
	})
	RegisterEndpointMeta("PUT", "/scheduler/tasks/:id", EndpointMeta{
		Summary:     "更新计划任务配置",
		Tags:        tagScheduler,
		OperationID: "update_scheduler_task",
	})
	RegisterEndpointMeta("DELETE", "/scheduler/tasks/:id", EndpointMeta{
		Summary:     "删除计划任务",
		Tags:        tagScheduler,
		OperationID: "delete_scheduler_task",
	})
	RegisterEndpointMeta("POST", "/scheduler/tasks/:id/execute", EndpointMeta{
		Summary:     "立即执行计划任务",
		Tags:        tagScheduler,
		OperationID: "run_scheduler_task",
	})
	RegisterEndpointMeta("POST", "/scheduler/tasks/:id/enable", EndpointMeta{
		Summary:     "启用/禁用计划任务",
		Tags:        tagScheduler,
		OperationID: "enable_scheduler_task",
	})
	RegisterEndpointMeta("GET", "/scheduler/tasks/history", EndpointMeta{
		Summary:     "获取任务执行历史",
		Tags:        tagScheduler,
		OperationID: "get_task_history",
	})
	RegisterEndpointMeta("POST", "/scheduler/tasks/:id/subtasks", EndpointMeta{
		Summary:     "添加子任务",
		Tags:        tagScheduler,
		OperationID: "add_subtask",
	})
	RegisterEndpointMeta("DELETE", "/scheduler/tasks/:id/subtasks/:subId", EndpointMeta{
		Summary:     "删除子任务",
		Tags:        tagScheduler,
		OperationID: "delete_subtask",
	})
	RegisterEndpointMeta("GET", "/scheduler/status", EndpointMeta{
		Summary:     "获取调度器运行状态",
		Tags:        tagScheduler,
		OperationID: "get_scheduler_status",
	})

	// ========== 数据同步 ==========
	RegisterEndpointMeta("GET", "/data_sync/status", EndpointMeta{
		Summary:     "获取数据同步状态",
		Tags:        tagDataSync,
		OperationID: "get_data_sync_status",
	})
	RegisterEndpointMeta("GET", "/data_sync/config", EndpointMeta{
		Summary:     "获取数据同步配置",
		Tags:        tagDataSync,
		OperationID: "get_data_sync_config",
	})
	RegisterEndpointMeta("POST", "/data_sync/config", EndpointMeta{
		Summary:     "更新数据同步配置",
		Tags:        tagDataSync,
		OperationID: "update_data_sync_config",
	})
	RegisterEndpointMeta("GET", "/data_sync/sync-config", EndpointMeta{
		Summary:     "获取同步删除配置",
		Tags:        tagDataSync,
		OperationID: "get_sync_config",
	})
	RegisterEndpointMeta("POST", "/data_sync/sync-config", EndpointMeta{
		Summary:     "更新同步删除配置",
		Tags:        tagDataSync,
		OperationID: "update_sync_config",
	})
	RegisterEndpointMeta("GET", "/data_sync/appearance-config", EndpointMeta{
		Summary:     "获取外观配置",
		Tags:        tagDataSync,
		OperationID: "get_appearance_config",
	})
	RegisterEndpointMeta("POST", "/data_sync/appearance-config", EndpointMeta{
		Summary:     "更新外观配置",
		Tags:        tagDataSync,
		OperationID: "update_appearance_config",
	})
	RegisterEndpointMeta("POST", "/data_sync/check", EndpointMeta{
		Summary:     "检查数据完整性",
		Tags:        tagDataSync,
		OperationID: "check_data_integrity",
	})
	RegisterEndpointMeta("POST", "/data_sync/sync", EndpointMeta{
		Summary:     "执行数据同步",
		Tags:        tagDataSync,
		OperationID: "sync_data",
	})
	RegisterEndpointMeta("GET", "/data_sync/sync/result", EndpointMeta{
		Summary:     "获取上次同步结果",
		Tags:        tagDataSync,
		OperationID: "get_sync_result",
	})
	RegisterEndpointMeta("GET", "/data_sync/report", EndpointMeta{
		Summary:     "获取数据完整性报告",
		Tags:        tagDataSync,
		OperationID: "get_integrity_report",
	})

	// ========== 数据抓取 ==========
	RegisterEndpointMeta("POST", "/fetch/start", EndpointMeta{
		Summary:     "开始抓取B站历史记录（旧版）",
		Tags:        tagFetch,
		OperationID: "fetch_bili_history",
	})
	RegisterEndpointMeta("GET", "/fetch/status", EndpointMeta{
		Summary:     "获取抓取任务状态",
		Tags:        tagFetch,
		OperationID: "get_fetch_status",
	})
	RegisterEndpointMeta("GET", "/fetch/bili-history-realtime", EndpointMeta{
		Summary:     "增量获取最新观看记录",
		Tags:        tagFetch,
		OperationID: "fetch_bili_history_realtime",
	})
	RegisterEndpointMeta("GET", "/fetch/bili-history", EndpointMeta{
		Summary:     "全量获取B站历史记录",
		Tags:        tagFetch,
		OperationID: "fetch_bili_history_full",
	})
	RegisterEndpointMeta("POST", "/fetch/bili-history", EndpointMeta{
		Summary:     "全量获取B站历史记录（POST）",
		Tags:        tagFetch,
		OperationID: "fetch_bili_history_full_post",
	})
	RegisterEndpointMeta("GET", "/fetch/invalid-videos", EndpointMeta{
		Summary:     "获取失效视频列表",
		Tags:        tagFetch,
		OperationID: "get_invalid_videos",
	})

	// ========== 视频详情 ==========
	RegisterEndpointMeta("GET", "/video_details/fetch/:bvid", EndpointMeta{
		Summary:     "从B站抓取单个视频详情并保存",
		Tags:        tagVideo,
		OperationID: "fetch_video_detail",
	})
	RegisterEndpointMeta("GET", "/video_details/info/:bvid", EndpointMeta{
		Summary:     "从数据库获取视频详情",
		Tags:        tagVideo,
		OperationID: "get_video_info",
	})
	RegisterEndpointMeta("GET", "/video_details/search", EndpointMeta{
		Summary:     "搜索视频详情",
		Tags:        tagVideo,
		OperationID: "search_videos",
	})
	RegisterEndpointMeta("POST", "/video_details/batch_fetch", EndpointMeta{
		Summary:     "按BVID列表批量抓取视频详情",
		Tags:        tagVideo,
		OperationID: "batch_fetch_video_details",
	})
	RegisterEndpointMeta("GET", "/video_details/batch_fetch_from_history", EndpointMeta{
		Summary:     "从历史记录批量抓取视频详情",
		Tags:        tagVideo,
		OperationID: "batch_fetch_from_history",
	})
	RegisterEndpointMeta("GET", "/video_details/stats", EndpointMeta{
		Summary:     "获取视频详情表统计（已抓取数/总数/最近更新）",
		Tags:        tagVideo,
		OperationID: "get_video_stats",
	})
	RegisterEndpointMeta("GET", "/video_details/database_stats", EndpointMeta{
		Summary:     "获取 video_base_info 表的详细统计",
		Tags:        tagVideo,
		OperationID: "get_database_stats",
	})
	RegisterEndpointMeta("GET", "/video_details/uploaders", EndpointMeta{
		Summary:     "获取UP主列表",
		Tags:        tagVideo,
		OperationID: "get_uploader_list",
	})
	RegisterEndpointMeta("GET", "/video_details/tags", EndpointMeta{
		Summary:     "获取标签列表",
		Tags:        tagVideo,
		OperationID: "get_tag_list",
	})
	RegisterEndpointMeta("GET", "/video_details/uploader/:mid", EndpointMeta{
		Summary:     "获取UP主详情",
		Tags:        tagVideo,
		OperationID: "get_uploader_detail",
	})
	RegisterEndpointMeta("POST", "/video_details/stop", EndpointMeta{
		Summary:     "停止视频详情抓取",
		Tags:        tagVideo,
		OperationID: "stop_video_detail_fetch",
	})
	RegisterEndpointMeta("POST", "/video_details/reset", EndpointMeta{
		Summary:     "重置视频详情抓取进度",
		Tags:        tagVideo,
		OperationID: "reset_video_detail_progress",
	})
	RegisterEndpointMeta("GET", "/video_details/progress", EndpointMeta{
		Summary:     "获取视频详情抓取进度",
		Tags:        tagVideo,
		OperationID: "get_video_detail_progress",
	})
	RegisterEndpointMeta("POST", "/video_details/sync_tag_names", EndpointMeta{
		Summary:     "同步历史记录中的分区标签名称",
		Tags:        tagVideo,
		OperationID: "sync_history_tag_names",
	})

	// ========== 图片管理 ==========
	RegisterEndpointMeta("POST", "/images/start", EndpointMeta{
		Summary:     "开始下载图片",
		Tags:        tagImage,
		OperationID: "start_image_download",
	})
	RegisterEndpointMeta("POST", "/images/stop", EndpointMeta{
		Summary:     "停止下载图片",
		Tags:        tagImage,
		OperationID: "stop_image_download",
	})
	RegisterEndpointMeta("GET", "/images/status", EndpointMeta{
		Summary:     "获取图片下载状态",
		Tags:        tagImage,
		OperationID: "get_image_download_status",
	})
	RegisterEndpointMeta("POST", "/images/clear", EndpointMeta{
		Summary:     "清理已下载图片",
		Tags:        tagImage,
		OperationID: "clear_images",
	})
	RegisterEndpointMeta("GET", "/images/local/:image_type/:file_hash", EndpointMeta{
		Summary:     "获取本地图片",
		Tags:        tagImage,
		OperationID: "get_local_image",
	})
	RegisterEndpointMeta("GET", "/images/proxy", EndpointMeta{
		Summary:     "图片代理（转发B站CDN）",
		Tags:        tagImage,
		OperationID: "proxy_image",
	})

	// ========== 视频下载 ==========
	RegisterEndpointMeta("GET", "/download/video_info", EndpointMeta{
		Summary:     "提取视频信息",
		Tags:        tagDownload,
		OperationID: "get_video_info",
	})
	RegisterEndpointMeta("GET", "/download/user_videos", EndpointMeta{
		Summary:     "获取用户投稿视频列表",
		Tags:        tagDownload,
		OperationID: "get_user_videos",
	})
	RegisterEndpointMeta("GET", "/download/check_video_download", EndpointMeta{
		Summary:     "检查视频是否已下载",
		Tags:        tagDownload,
		OperationID: "check_video_download",
	})
	RegisterEndpointMeta("POST", "/download/check_video_download", EndpointMeta{
		Summary:     "批量检查视频是否已下载（推荐，支持上万个 bvid）",
		Tags:        tagDownload,
		OperationID: "check_video_download_batch",
	})
	RegisterEndpointMeta("GET", "/download/list_downloaded_videos", EndpointMeta{
		Summary:     "获取已下载视频列表",
		Tags:        tagDownload,
		OperationID: "list_downloaded_videos",
	})
	RegisterEndpointMeta("DELETE", "/download/delete_downloaded_video", EndpointMeta{
		Summary:     "删除已下载视频",
		Tags:        tagDownload,
		OperationID: "delete_downloaded_video",
	})
	RegisterEndpointMeta("GET", "/download/stream_video", EndpointMeta{
		Summary:     "视频流播放",
		Tags:        tagDownload,
		OperationID: "stream_video",
	})
	RegisterEndpointMeta("GET", "/download/stream_danmaku", EndpointMeta{
		Summary:     "读取已下载视频的弹幕文件",
		Tags:        tagDownload,
		OperationID: "stream_danmaku",
	})
	RegisterEndpointMeta("GET", "/download/check_ffmpeg", EndpointMeta{
		Summary:     "检查FFmpeg安装状态",
		Tags:        tagDownload,
		OperationID: "check_ffmpeg",
	})
	RegisterEndpointMeta("POST", "/download/download_video", EndpointMeta{
		Summary:     "下载单个视频（SSE流）",
		Tags:        tagDownload,
		OperationID: "download_video_sse",
	})
	RegisterEndpointMeta("POST", "/download/batch_download", EndpointMeta{
		Summary:     "批量下载视频（SSE流）",
		Tags:        tagDownload,
		OperationID: "batch_download_sse",
	})
	RegisterEndpointMeta("POST", "/download/download_user_videos", EndpointMeta{
		Summary:     "下载用户全部视频（SSE流）",
		Tags:        tagDownload,
		OperationID: "download_user_videos_sse",
	})
	RegisterEndpointMeta("POST", "/download/download_favorites", EndpointMeta{
		Summary:     "下载收藏夹全部视频（SSE流）",
		Tags:        tagDownload,
		OperationID: "download_favorites_sse",
	})
	RegisterEndpointMeta("GET", "/collection/check_collection", EndpointMeta{
		Summary:     "检查URL是否为合集",
		Tags:        tagDownload,
		OperationID: "check_collection",
	})
	RegisterEndpointMeta("POST", "/collection/download_collection", EndpointMeta{
		Summary:     "下载合集（SSE流）",
		Tags:        tagDownload,
		OperationID: "download_collection_sse",
	})

	// ========== 周报月报 ==========
	RegisterEndpointMeta("GET", "/report/weekly", EndpointMeta{
		Summary:     "获取周报数据",
		Tags:        tagReport,
		OperationID: "get_weekly_report",
	})
	RegisterEndpointMeta("GET", "/report/monthly", EndpointMeta{
		Summary:     "获取月报数据",
		Tags:        tagReport,
		OperationID: "get_monthly_report",
	})
	RegisterEndpointMeta("GET", "/report/available-weeks", EndpointMeta{
		Summary:     "获取有数据的周列表",
		Tags:        tagReport,
		OperationID: "get_available_weeks",
	})
	RegisterEndpointMeta("GET", "/report/available-months", EndpointMeta{
		Summary:     "获取有数据的月列表",
		Tags:        tagReport,
		OperationID: "get_available_months",
	})
}
