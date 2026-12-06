package routers

import (
	"net/http"
	"strconv"
	"strings"

	"bilibili-history-go/internal/biliapi"
	"bilibili-history-go/internal/config"
	"bilibili-history-go/internal/database"
	"bilibili-history-go/internal/models"
	"bilibili-history-go/internal/utils"

	"github.com/gin-gonic/gin"
)

func RegisterHistoryRoutes(r *gin.RouterGroup) {
	history := r.Group("/history")
	{
		history.GET("/available-years", getAvailableYears)
		history.GET("/dates", getHistoryDates)
		history.GET("/all", getHistoryPage)
		history.GET("/search", searchHistory)
		history.POST("/reset-database", resetDatabase)
		history.GET("/sqlite-version", getSQLiteVersion)
		history.GET("/by_cid/:cid", getVideoByCID)
		history.POST("/batch-remarks", batchGetRemarks)
		history.GET("/remarks", listRemarks)
		history.POST("/update-remark", updateRemark)
		history.POST("/check-deleted", checkDeletedVideos)
		history.POST("/deleted-status", getDeletedStatus)
	}

	daily := r.Group("/daily")
	{
		daily.GET("/daily-count", getDailyCount)
		daily.POST("/batch-counts", getDailyCountsBatch)
	}
}

func getDailyCount(c *gin.Context) {
	date := c.Query("date")
	year := c.Query("year")

	count, totalSeconds, err := database.GetDailyStats(date, year)
	if err != nil {
		c.JSON(http.StatusOK, models.SuccessResponse(map[string]interface{}{
			"total_count":         0,
			"total_watch_seconds": 0,
			"unique_authors":      0,
			"total_duration":      0,
		}))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(map[string]interface{}{
		"total_count":         count,
		"total_watch_seconds": totalSeconds,
		"unique_authors":      0,
		"total_duration":      0,
	}))
}

// getDailyCountsBatch 一次返回多个日期（MMDD）的统计。
// 列表页每个不同日期都单独请求一次 /daily/daily-count 时，首页实测 189 次
// 请求、每次整表扫描；合并成一次区间聚合后只剩 1 次请求。
// maxHistoryPageSize 是 /history/all 的单页上限。
// Web 首页是"按天浏览"，单日取数按 size=2000 请求即可；上限用来挡住
// size=9999 这类把整张年份表一次性拉走的请求（响应可达 9MB）。
const maxHistoryPageSize = 2000

func getDailyCountsBatch(c *gin.Context) {
	var req struct {
		Year  string   `json:"year"`
		Dates []string `json:"dates"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse("参数错误: "+err.Error()))
		return
	}
	if req.Year == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse("缺少 year 参数"))
		return
	}
	if len(req.Dates) == 0 {
		c.JSON(http.StatusOK, models.SuccessResponse(map[string]interface{}{"days": map[string]interface{}{}}))
		return
	}
	// 单次最多 400 个日期（一年最多 366 天，留些余量）。
	if len(req.Dates) > 400 {
		req.Dates = req.Dates[:400]
	}

	stats, err := database.GetDailyStatsBatch(req.Dates, req.Year)
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse(err.Error()))
		return
	}

	days := make(map[string]interface{}, len(stats))
	for date, stat := range stats {
		days[date] = map[string]interface{}{
			"total_count":         stat.Count,
			"total_watch_seconds": stat.Seconds,
			// 这两个字段旧接口就恒为 0，保持一致避免前端处理分支。
			"unique_authors": 0,
			"total_duration": 0,
		}
	}

	c.JSON(http.StatusOK, models.SuccessResponse(map[string]interface{}{"days": days}))
}

func getAvailableYears(c *gin.Context) {
	db := database.GetSQLiteDB()
	years, err := db.GetAvailableYears()
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(years))
}

func getHistoryDates(c *gin.Context) {
	dates, err := database.GetHistoryDates()
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(dates))
}

func getHistoryPage(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	sortOrder, _ := strconv.Atoi(c.DefaultQuery("sort_order", "0"))
	tagName := c.Query("tag_name")
	mainCategory := c.Query("main_category")
	dateRange := c.Query("date_range")
	useLocalImages := c.DefaultQuery("use_local_images", "false") == "true"
	useSessdata := c.DefaultQuery("use_sessdata", "true") == "true"
	business := c.Query("business")

	// 单页上限：前端分页一次取 30~50 条即可。旧前端传 size=9999 一次拉全量，
	// 既产生 9MB 响应，也只能拿到最新的 9999 条（其余历史静默丢失）。
	if size <= 0 {
		size = 30
	}
	if size > maxHistoryPageSize {
		size = maxHistoryPageSize
	}
	if page <= 0 {
		page = 1
	}

	params := database.HistoryQueryParams{
		Page:           page,
		Size:           size,
		SortOrder:      sortOrder,
		TagName:        tagName,
		MainCategory:   mainCategory,
		DateRange:      dateRange,
		Business:       business,
		Year:           c.Query("year"),
		UseLocalImages: useLocalImages,
		UseSessdata:    useSessdata,
	}

	result, availableYears, err := database.GetHistoryPage(params)
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse(err.Error()))
		return
	}

	data := map[string]interface{}{
		"records":         result.Records,
		"total":           result.Total,
		"size":            result.Size,
		"current":         result.Current,
		"available_years": availableYears,
	}

	c.JSON(http.StatusOK, models.SuccessResponse(data))
}

func searchHistory(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "30"))
	sortOrder, _ := strconv.Atoi(c.DefaultQuery("sortOrder", "0"))
	search := c.Query("search")
	searchType := c.DefaultQuery("search_type", "all")
	useLocalImages := c.DefaultQuery("use_local_images", "false") == "true"
	useSessdata := c.DefaultQuery("use_sessdata", "true") == "true"

	params := database.HistorySearchParams{
		Page:           page,
		Size:           size,
		SortOrder:      sortOrder,
		Search:         search,
		SearchType:     searchType,
		UseLocalImages: useLocalImages,
		UseSessdata:    useSessdata,
	}

	result, availableYears, err := database.SearchHistory(params)
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse(err.Error()))
		return
	}

	data := map[string]interface{}{
		"records":         result.Records,
		"total":           result.Total,
		"size":            result.Size,
		"current":         result.Current,
		"available_years": availableYears,
		"search_info": map[string]interface{}{
			"keyword":     search,
			"type":        searchType,
			"exact_match": false,
			"sort_by":     "view_at",
		},
	}

	c.JSON(http.StatusOK, models.SuccessResponse(data))
}

func resetDatabase(c *gin.Context) {
	db := database.GetSQLiteDB()
	err := db.ResetDatabase()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "数据库已重置",
	})
}

func getSQLiteVersion(c *gin.Context) {
	db := database.GetSQLiteDB()
	versionInfo, err := db.GetVersionInfo()
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(versionInfo))
}

func getVideoByCID(c *gin.Context) {
	cidStr := c.Param("cid")
	cid, err := strconv.ParseInt(cidStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse("无效的CID"))
		return
	}

	useLocalImages := c.DefaultQuery("use_local_images", "false") == "true"
	useSessdata := c.DefaultQuery("use_sessdata", "true") == "true"

	result, err := database.GetVideoByCID(cid, useLocalImages, useSessdata)
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse(result))
}

func batchGetRemarks(c *gin.Context) {
	var req struct {
		Items []struct {
			Bvid   string `json:"bvid"`
			ViewAt int64  `json:"view_at"`
		} `json:"items"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse("参数错误: "+err.Error()))
		return
	}

	// Collect unique bvids
	bvidSet := make(map[string]bool)
	for _, item := range req.Items {
		if item.Bvid != "" {
			bvidSet[item.Bvid] = true
		}
	}
	bvids := make([]string, 0, len(bvidSet))
	for bvid := range bvidSet {
		bvids = append(bvids, bvid)
	}

	results := database.BatchGetRemarksByBvid(bvids)
	c.JSON(http.StatusOK, models.SuccessResponse(results))
}

// listRemarks 汇总各年度表里的非空备注，供前端「备注管理」页使用。
func listRemarks(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	rows, total, err := database.ListRemarks(page, size)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("读取备注失败: "+err.Error()))
		return
	}
	if rows == nil {
		rows = []database.RemarkRow{}
	}
	c.JSON(http.StatusOK, models.SuccessResponse(gin.H{
		"records": rows,
		"total":   total,
		"size":    size,
		"page":    page,
	}))
}

// updateRemark 按 bvid + view_at 写入备注。
func updateRemark(c *gin.Context) {
	var body struct {
		Bvid   string `json:"bvid"`
		ViewAt int64  `json:"view_at"`
		Remark string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse("参数错误: "+err.Error()))
		return
	}
	bvid := strings.TrimSpace(body.Bvid)
	remark := strings.TrimSpace(body.Remark)
	if bvid == "" || body.ViewAt <= 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse("缺少 bvid 或 view_at"))
		return
	}
	if len([]rune(remark)) > 2000 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse("备注过长（最多 2000 字）"))
		return
	}
	affected, err := database.UpdateRemark(bvid, body.ViewAt, remark)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse("写入备注失败: "+err.Error()))
		return
	}
	if affected == 0 {
		c.JSON(http.StatusOK, models.ErrorResponse("没有找到这条观看记录"))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(gin.H{
		"bvid":    bvid,
		"view_at": body.ViewAt,
		"remark":  remark,
	}))
}

func checkDeletedVideos(c *gin.Context) {
	var body struct {
		Bvids []string `json:"bvids"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || len(body.Bvids) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "参数错误"})
		return
	}

	cfg := config.GetConfig()
	if cfg == nil || cfg.SESSDATA == "" {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "SESSDATA 未配置"})
		return
	}

	client := biliapi.NewClient(cfg.SESSDATA)
	deleted := []string{}
	unchecked := 0

	seen := make(map[string]bool, len(body.Bvids))
	for _, bvid := range body.Bvids {
		bvid = strings.TrimSpace(bvid)
		if bvid == "" || seen[bvid] {
			continue
		}
		seen[bvid] = true
		_, err := client.GetVideoInfo(bvid)
		switch {
		case err == nil:
			// Still available.
		case biliapi.IsVideoGone(err):
			if err := database.MarkVideoDeleted(bvid); err != nil {
				utils.LogError("标记视频删除失败 bvid=%s: %v", bvid, err)
			}
			deleted = append(deleted, bvid)
		default:
			// Network, rate limit, 权限不足, 审核中: conclusions we must not write
			// into the archive as "deleted". The next check will ask again.
			unchecked++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":   true,
		"deleted":   deleted,
		"checked":   len(seen),
		"unchecked": unchecked,
	})
}

func getDeletedStatus(c *gin.Context) {
	var body struct {
		Bvids []string `json:"bvids"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "参数错误"})
		return
	}

	status := database.GetDeletedStatus(body.Bvids)
	c.JSON(http.StatusOK, gin.H{"success": true, "data": status})
}
