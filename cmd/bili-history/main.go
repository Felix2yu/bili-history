package main

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"time"

	"bilibili-history-go/internal/backup"
	"bilibili-history-go/internal/config"
	"bilibili-history-go/internal/database"
	"bilibili-history-go/internal/routers"
	"bilibili-history-go/internal/scheduler"
	"bilibili-history-go/internal/services"
	"bilibili-history-go/internal/utils"
	"bilibili-history-go/internal/web"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 外部备份工具（docker-db-auto-backup）经 `docker exec <容器> bili-history backup`
	// 调起本进程，把 stdout 当备份产物。所以这段拦截必须是 main() 的第一件事，
	// 早于配置加载、数据库初始化、迁移、调度器协程与 HTTP 服务：
	// 导出进程只读地打开既有的库并往外写快照，不建目录、不改 schema、不起后台任务。
	// 日志一律走 stderr（本仓库的 utils 日志会把部分级别写到 stdout，导出路径不碰它）。
	if len(os.Args) > 1 && os.Args[1] == "backup" {
		if err := backup.Run(os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "备份导出失败: %v\n", err)
			os.Exit(1)
		}
		return
	}

	utils.LogSuccess("=== 正在启动应用 %s ===", version)

	cfg, err := config.LoadConfig()
	if err != nil {
		utils.LogWarning("配置加载警告: %v", err)
	}
	utils.LogInfo("配置文件路径: %s", config.GetConfigPathValue())
	if cfg.SESSDATA != "" {
		utils.LogInfo("SESSDATA 已配置 (长度: %d)", len(cfg.SESSDATA))
	} else {
		utils.LogWarning("SESSDATA 未配置，请通过环境变量或配置文件设置")
	}

	db := database.GetSQLiteDB()
	if db == nil {
		utils.LogError("数据库初始化失败")
		return
	}
	utils.LogSuccess("数据库初始化完成")

	// Ensure all year tables have the status column
	database.MigrateStatusColumn()

	if err := database.InitCategories(); err != nil {
		utils.LogError("分类表初始化失败: %v", err)
	} else {
		utils.LogSuccess("分类表初始化完成")
	}

	sched := scheduler.GetScheduler()
	sched.Start()
	utils.LogSuccess("调度器已启动")

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{
		Formatter: func(params gin.LogFormatterParams) string {
			return fmt.Sprintf("[GIN] %s | %3d | %13v | %15s | %7s %s\n",
				params.TimeStamp.Format("2006/01/02 - 15:04:05"),
				params.StatusCode,
				params.Latency,
				params.ClientIP,
				params.Method,
				params.Path,
			)
		},
		SkipPaths: []string{"/health", "/healthz", "/api/images/proxy"},
	}))
	r.Use(gin.Recovery())
	// task_id may contain "/" (e.g., "/fetch/bili-history").
	// The frontend URL-encodes slashes as %2F. With UseRawPath=true Gin
	// matches routes against the raw path, so %2F is treated as a single
	// segment and ":id" params work correctly.
	r.UseRawPath = true
	r.UnescapePathValues = true

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"*"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	api := r.Group("/api")
	// 只读聚合接口（分析、报表、分类、日期清单）结果完全由本地库推出，
	// 而归档每小时才更新一次；缓存 5 分钟可去掉重复计算，也支持 ETag/304。
	api.Use(routers.CachedReads(5*time.Minute, 512<<10))
	{
		routers.RegisterHistoryRoutes(api)
		routers.RegisterWatchProgressRoutes(api)
		routers.RegisterClientRoutes(api)
		routers.RegisterCategoryRoutes(api)
		routers.RegisterLoginRoutes(api)
		routers.RegisterAnalysisRoutes(api)
		routers.RegisterViewingRoutes(api)
		routers.RegisterFavoriteRoutes(api)
		routers.RegisterConfigRoutes(api)
		routers.RegisterSchedulerRoutes(api)
		routers.RegisterDataSyncRoutes(api)
		routers.RegisterExportRoutes(api)
		routers.RegisterImportRoutes(api)
		routers.RegisterCleanRoutes(api)
		routers.RegisterLogRoutes(api)
		routers.RegisterFetchRoutes(api)
		routers.RegisterDeleteRoutes(api)
		routers.RegisterVideoDetailsRoutes(api)
		routers.RegisterInteractionRoutes(api)
		routers.RegisterTitleAnalyticsRoutes(api)
		routers.RegisterReportRoutes(api)
		routers.RegisterImageRoutes(api)
		routers.RegisterDownloadRoutes(api)
	}

	distFS := web.GetDistFS()
	if distFS != nil {
		registerFrontendRoutes(r, distFS)
		utils.LogSuccess("前端静态资源已嵌入")
	} else {
		utils.LogWarning("前端静态资源未嵌入（开发模式）")
	}

	// MCP 服务
	if cfg.Mcp.Enabled {
		services.SetupMCPServer(cfg)
		mcpHandler := services.GetMCPHandler()
		mcpHandler = services.WrapWithAuth(cfg, mcpHandler)
		mcpPath := cfg.Mcp.Path
		if mcpPath == "" {
			mcpPath = "/mcp"
		}
		// Strip the path prefix before passing to the MCP handler
		mcpHandler = http.StripPrefix(mcpPath, mcpHandler)
		r.Any(mcpPath+"/*path", gin.WrapH(mcpHandler))
		r.Any(mcpPath, gin.WrapH(mcpHandler))
		utils.LogSuccess("MCP 服务已启用，路径: %s", mcpPath)
	}

	// /healthz 是跨仓库统一探活入口（见 .github/docs/api-contract.md），/health 保留为别名。
	r.GET("/healthz", healthHandler(sched))
	r.GET("/health", healthHandler(sched))
	api.GET("/health", healthHandler(sched))

	r.GET("/routes", routesHandler(r))
	api.GET("/routes", routesHandler(r))

	r.GET("/scheduler/available-endpoints", availableEndpointsHandler(r))
	api.GET("/scheduler/available-endpoints", availableEndpointsHandler(r))

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	utils.LogSuccess("服务启动成功，监听地址: %s", addr)
	utils.LogSuccess("=== 应用启动完成 ===")

	if cfg.Server.DataIntegrity.CheckOnStartup {
		go func() {
			utils.LogInfo("启动时数据完整性检查...")
			result, err := services.RunIntegrityCheck(false)
			if err != nil {
				utils.LogWarning("启动时完整性检查失败: %v", err)
			} else {
				utils.LogInfo("完整性检查完成: JSON=%d条, DB=%d条, 差异=%d",
					result.TotalJSONRecords, result.TotalDBRecords, result.Difference)
			}
		}()
	}

	if cfg.Server.SSLEnabled && cfg.Server.SSLCertFile != "" && cfg.Server.SSLKeyFile != "" {
		utils.LogInfo("使用HTTPS启动服务")
		if err := r.RunTLS(addr, cfg.Server.SSLCertFile, cfg.Server.SSLKeyFile); err != nil {
			utils.LogError("HTTPS 服务启动失败: %v", err)
		}
	} else if err := r.Run(addr); err != nil {
		utils.LogError("服务启动失败: %v", err)
	}
}

func healthHandler(sched *scheduler.Scheduler) gin.HandlerFunc {
	return func(c *gin.Context) {
		schedStatus := sched.GetStatus()
		c.JSON(200, gin.H{
			"status":           "running",
			"timestamp":        time.Now().Format(time.RFC3339),
			"scheduler_status": schedStatus["running"],
		})
	}
}

func routesHandler(r *gin.Engine) gin.HandlerFunc {
	return func(c *gin.Context) {
		routes := r.Routes()
		var routeList []map[string]interface{}
		for _, route := range routes {
			routeList = append(routeList, map[string]interface{}{
				"method": route.Method,
				"path":   route.Path,
			})
		}
		c.JSON(200, gin.H{
			"total":  len(routeList),
			"routes": routeList,
		})
	}
}

func availableEndpointsHandler(r *gin.Engine) gin.HandlerFunc {
	return func(c *gin.Context) {
		routes := r.Routes()
		endpoints := make([]map[string]interface{}, 0)

		skipPaths := map[string]bool{
			"/health":     true,
			"/healthz":    true,
			"/routes":     true,
			"/api/health": true,
			"/api/routes": true,
		}

		apiRoutes := make(map[string]bool)
		for _, route := range routes {
			if strings.HasPrefix(route.Path, "/api/") {
				normalized := strings.TrimPrefix(route.Path, "/api")
				apiRoutes[route.Method+"|"+normalized] = true
			}
		}

		for _, route := range routes {
			if skipPaths[route.Path] {
				continue
			}
			if route.Method == "HEAD" || route.Method == "OPTIONS" {
				continue
			}

			displayPath := route.Path
			if !strings.HasPrefix(displayPath, "/api/") {
				normalized := displayPath
				if apiRoutes[route.Method+"|"+normalized] {
					continue
				}
				if !strings.HasPrefix(displayPath, "/mcp") {
					displayPath = "/api" + displayPath
				}
			}

			meta := routers.GetEndpointMeta(route.Method, route.Path)
			tags := meta.Tags
			if tags == nil {
				tags = []string{}
			}

			endpoints = append(endpoints, map[string]interface{}{
				"path":        displayPath,
				"method":      route.Method,
				"summary":     meta.Summary,
				"tags":        tags,
				"operationId": meta.OperationID,
			})
		}

		c.JSON(http.StatusOK, gin.H{
			"status":    "success",
			"message":   fmt.Sprintf("获取API端点列表成功，共 %d 个端点", len(endpoints)),
			"total":     len(endpoints),
			"endpoints": endpoints,
		})
	}
}

func registerFrontendRoutes(r *gin.Engine, distFS fs.FS) {
	fileServer := http.FileServer(http.FS(distFS))

	apiPrefixes := []string{
		"/fetch/", "/importSqlite/", "/importMysql/", "/analysis/",
		"/daily/", "/heatmap/", "/viewing/", "/log/", "/clean/",
		"/data_sync/", "/scheduler/", "/config/", "/export/",
		"/login/", "/like/", "/delete/", "/bilibili/", "/interactions/",
		"/report/", "/images/", "/download/", "/favorite/",
		"/history/", "/watch-progress/", "/categories/", "/video_details/", "/title_analytics/",
		"/mcp",
	}

	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		acceptHeader := c.GetHeader("Accept")
		contentType := c.GetHeader("Content-Type")

		if strings.HasPrefix(path, "/api/") || path == "/api" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Not Found"})
			return
		}

		for _, prefix := range apiPrefixes {
			if strings.HasPrefix(path, prefix) {
				c.JSON(http.StatusNotFound, gin.H{"error": "Not Found"})
				return
			}
		}

		if strings.Contains(acceptHeader, "application/json") ||
			strings.Contains(contentType, "application/json") {
			c.JSON(http.StatusNotFound, gin.H{"error": "Not Found"})
			return
		}

		if strings.HasPrefix(path, "/_nuxt/") ||
			strings.HasPrefix(path, "/icons/") ||
			strings.Contains(path, ".") {
			fileServer.ServeHTTP(c.Writer, c.Request)
			return
		}

		c.Request.URL.Path = "/"
		fileServer.ServeHTTP(c.Writer, c.Request)
	})
}
