package routers

import (
	"net/http"
	"strconv"

	"bilibili-history-go/internal/database"
	"bilibili-history-go/internal/models"

	"github.com/gin-gonic/gin"
)

// RegisterViewingRoutes 注册观看分析相关路由
func RegisterViewingRoutes(r *gin.RouterGroup) {
	viewing := r.Group("/viewing")
	{
		viewing.GET("/monthly-stats", getMonthlyStats)
		viewing.GET("/weekly-stats", getWeeklyStats)
		viewing.GET("/time-slots", getTimeSlots)
		viewing.GET("/continuity", getContinuity)
		viewing.GET("/", getViewingOverview)
		viewing.GET("/watch-counts", getWatchCounts)
		viewing.GET("/completion-rates", getCompletionRates)
		viewing.GET("/author-completion", getAuthorCompletion)
		viewing.GET("/tag-analysis", getTagAnalysis)
		viewing.GET("/duration-analysis", getDurationAnalysis)
		// 额外模块分析
		viewing.GET("/likes-analysis", getLikesAnalysis)
		viewing.GET("/favorites-analysis", getFavoritesAnalysis)
		viewing.GET("/watchlater-analysis", getWatchLaterAnalysis)
		viewing.GET("/extra-overview", getExtraOverview)
		// 聚合总览：分析页原本要并发 12 个请求，合并成一次
		viewing.GET("/overview", getViewingBundle)
	}
}

// getYearFromQuery 从查询参数获取年份，不指定则使用最新年份
func getYearFromQuery(c *gin.Context) (int, []int, bool) {
	yearStr := c.Query("year")

	db := database.GetSQLiteDB()
	availableYears, err := db.GetAvailableYears()
	if err != nil || len(availableYears) == 0 {
		c.JSON(http.StatusOK, models.ErrorResponse("未找到任何历史记录数据"))
		return 0, nil, false
	}

	if yearStr != "" {
		year, err := strconv.Atoi(yearStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse("无效的年份参数"))
			return 0, nil, false
		}

		found := false
		for _, y := range availableYears {
			if y == year {
				found = true
				break
			}
		}
		if !found {
			c.JSON(http.StatusOK, models.ErrorResponse("未找到指定年份的历史记录数据"))
			return 0, nil, false
		}
		return year, availableYears, true
	}

	return availableYears[0], availableYears, true
}

// 下面每个 buildXxx 返回与对应单接口 data 完全一致的对象。
// 单接口与 /overview 共用同一份装配逻辑，避免两条口径分叉。

func buildMonthlyStats(year int, availableYears []int) (map[string]interface{}, error) {
	result, err := database.AnalyzeHistory(year)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"monthly_stats":        result.MonthlyStats,
		"total_videos":         result.TotalVideos,
		"total_duration":       result.TotalDuration,
		"unique_authors":       result.UniqueAuthors,
		"tag_ranking":          result.TagRanking,
		"author_ranking":       result.AuthorRanking,
		"device_distribution":  result.DeviceDistribution,
		"title_keywords":       result.TitleKeywords,
		"duration_preference":  result.DurationPreference,
		"top_videos":           result.TopVideos,
		"weekday_distribution": result.WeekdayDistribution,
		"active_days":          result.ActiveDays,
		"year":                 year,
		"available_years":      availableYears,
	}, nil
}

func buildWeeklyStats(year int, availableYears []int) (map[string]interface{}, error) {
	result, err := database.AnalyzeWeekly(year)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"weekly_stats":      result.WeeklyStats,
		"seasonal_patterns": result.SeasonalPatterns,
		"active_days":       result.ActiveDays,
		"year":              year,
		"available_years":   availableYears,
	}, nil
}

func buildTimeSlots(year int, availableYears []int) (map[string]interface{}, error) {
	result, err := database.AnalyzeTimeSlots(year)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"daily_time_slots": result.DailyTimeSlots,
		"peak_hours":       result.PeakHours,
		"time_investment":  result.TimeInvestment,
		"max_daily_record": result.MaxDailyRecord,
		"year":             year,
		"available_years":  availableYears,
	}, nil
}

func buildContinuity(year int, availableYears []int) (map[string]interface{}, error) {
	result, err := database.AnalyzeContinuity(year)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"viewing_continuity": result,
		"year":               year,
		"available_years":    availableYears,
	}, nil
}

func buildViewingOverview(year int, availableYears []int) (map[string]interface{}, error) {
	result, err := database.GetViewingOverview(year)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"details":         result.Details,
		"report":          result.Report,
		"year":            year,
		"available_years": availableYears,
	}, nil
}

func buildWatchCounts(year int, availableYears []int) (map[string]interface{}, error) {
	result, err := database.AnalyzeWatchCounts(year)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"watch_counts":    result,
		"year":            year,
		"available_years": availableYears,
	}, nil
}

func buildCompletionRates(year int, availableYears []int) (map[string]interface{}, error) {
	result, err := database.AnalyzeCompletionRates(year)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"completion_rates": result,
		"year":             year,
		"available_years":  availableYears,
	}, nil
}

func buildAuthorCompletion(year int, availableYears []int) (map[string]interface{}, error) {
	result, err := database.AnalyzeAuthorCompletion(year)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"completion_rates": result,
		"year":             year,
		"available_years":  availableYears,
	}, nil
}

func buildTagAnalysis(year int, availableYears []int) (map[string]interface{}, error) {
	result, err := database.AnalyzeTagAnalysis(year)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"watch_counts": map[string]interface{}{
			"tag_distribution": result.TagDistribution,
		},
		"completion_rates": map[string]interface{}{
			"tag_completion_rates": result.TagCompletionRates,
		},
		"year":            year,
		"available_years": availableYears,
	}, nil
}

func buildDurationAnalysis(year int, availableYears []int) (map[string]interface{}, error) {
	result, err := database.AnalyzeDurationAnalysis(year)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"duration_correlation": result.DurationCorrelation,
		"year":                 year,
		"available_years":      availableYears,
	}, nil
}

// respondViewing 是「跑一个分析并序列化」的通用出口。
func respondViewing(c *gin.Context, build func(int, []int) (map[string]interface{}, error)) {
	year, availableYears, ok := getYearFromQuery(c)
	if !ok {
		return
	}
	data, err := build(year, availableYears)
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(data))
}

func getMonthlyStats(c *gin.Context)     { respondViewing(c, buildMonthlyStats) }
func getWeeklyStats(c *gin.Context)      { respondViewing(c, buildWeeklyStats) }
func getTimeSlots(c *gin.Context)        { respondViewing(c, buildTimeSlots) }
func getContinuity(c *gin.Context)       { respondViewing(c, buildContinuity) }
func getViewingOverview(c *gin.Context)  { respondViewing(c, buildViewingOverview) }
func getWatchCounts(c *gin.Context)      { respondViewing(c, buildWatchCounts) }
func getCompletionRates(c *gin.Context)  { respondViewing(c, buildCompletionRates) }
func getAuthorCompletion(c *gin.Context) { respondViewing(c, buildAuthorCompletion) }
func getTagAnalysis(c *gin.Context)      { respondViewing(c, buildTagAnalysis) }
func getDurationAnalysis(c *gin.Context) { respondViewing(c, buildDurationAnalysis) }

// getViewingBundle 一次返回分析页需要的全部模块。
//
// 前端进入分析页会并发 12 个请求，每个都要扫一遍当年的年份表；合并成一个
// 响应后只剩一次往返（配合响应缓存，二次访问直接命中）。
// 单个模块失败不会拖垮整体：失败项为 null 并记入 errors。
func getViewingBundle(c *gin.Context) {
	year, availableYears, ok := getYearFromQuery(c)
	if !ok {
		return
	}

	bundle := map[string]interface{}{
		"year":            year,
		"available_years": availableYears,
	}
	failures := map[string]string{}

	sections := []struct {
		key   string
		build func(int, []int) (map[string]interface{}, error)
	}{
		{"monthly_stats", buildMonthlyStats},
		{"weekly_stats", buildWeeklyStats},
		{"time_slots", buildTimeSlots},
		{"continuity", buildContinuity},
		{"overview", buildViewingOverview},
		{"watch_counts", buildWatchCounts},
		{"completion_rates", buildCompletionRates},
		{"author_completion", buildAuthorCompletion},
		{"tag_analysis", buildTagAnalysis},
		{"duration_analysis", buildDurationAnalysis},
	}
	for _, section := range sections {
		data, err := section.build(year, availableYears)
		if err != nil {
			failures[section.key] = err.Error()
			bundle[section.key] = nil
			continue
		}
		bundle[section.key] = data
	}

	// 这三个模块跨年份，不接受 year 参数。
	allTime := []struct {
		key   string
		build func() (interface{}, error)
	}{
		{"likes_analysis", func() (interface{}, error) { return database.AnalyzeLikes() }},
		{"favorites_analysis", func() (interface{}, error) { return database.AnalyzeFavorites() }},
		{"watchlater_analysis", func() (interface{}, error) { return database.AnalyzeWatchLater() }},
	}
	for _, item := range allTime {
		data, err := item.build()
		if err != nil {
			failures[item.key] = err.Error()
			bundle[item.key] = nil
			continue
		}
		bundle[item.key] = data
	}

	if len(failures) > 0 {
		bundle["errors"] = failures
	}

	c.JSON(http.StatusOK, models.SuccessResponse(bundle))
}

// getLikesAnalysis 获取点赞分析
func getLikesAnalysis(c *gin.Context) {
	result, err := database.AnalyzeLikes()
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(result))
}

// getFavoritesAnalysis 获取收藏分析
func getFavoritesAnalysis(c *gin.Context) {
	result, err := database.AnalyzeFavorites()
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(result))
}

// getWatchLaterAnalysis 获取稍后再看分析
func getWatchLaterAnalysis(c *gin.Context) {
	result, err := database.AnalyzeWatchLater()
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(result))
}

// getExtraOverview 获取额外模块概览
func getExtraOverview(c *gin.Context) {
	result := database.GetExtraStatsOverview()
	c.JSON(http.StatusOK, models.SuccessResponse(result))
}
