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

	params := database.HistoryQueryParams{
		Page:           page,
		Size:           size,
		SortOrder:      sortOrder,
		TagName:        tagName,
		MainCategory:   mainCategory,
		DateRange:      dateRange,
		Business:       business,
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
