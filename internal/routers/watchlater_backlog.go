package routers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"bilibili-history-go/internal/biliapi"
	"bilibili-history-go/internal/config"
	"bilibili-history-go/internal/database"
	"bilibili-history-go/internal/models"
	"bilibili-history-go/internal/services"

	"github.com/gin-gonic/gin"
)

// watchlaterBacklogContext resolves the config and a client for the backlog
// endpoints. It writes the error response itself so each handler stays short.
func watchlaterBacklogContext(c *gin.Context) (*biliapi.Client, config.WatchLaterConfig, bool) {
	cfg := config.GetConfig()
	if cfg == nil || cfg.SESSDATA == "" {
		c.JSON(http.StatusOK, models.ErrorResponse("未配置 SESSDATA，无法访问 B 站稍后再看"))
		return nil, config.WatchLaterConfig{}, false
	}
	wcfg := cfg.WatchLater
	wcfg.Normalize()
	return biliapi.NewClientWithConfig(cfg.SESSDATA, cfg.BiliJct, cfg.DedeUserID), wcfg, true
}

func getWatchLaterBacklog(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "40"))
	ownerMid, _ := strconv.ParseInt(c.DefaultQuery("owner_mid", "0"), 10, 64)
	tid, _ := strconv.Atoi(c.DefaultQuery("tid", "0"))

	q := database.LedgerQuery{
		Page: page, Size: size, OwnerMid: ownerMid, Tid: tid,
		Keyword: c.Query("keyword"),
		Sort:    c.DefaultQuery("sort", "last_add_at"),
		Order:   c.DefaultQuery("order", "desc"),
	}
	for _, raw := range strings.Split(c.Query("state"), ",") {
		s := strings.TrimSpace(raw)
		if database.IsValidLedgerState(s) {
			q.States = append(q.States, s)
		}
	}
	switch c.Query("pinned") {
	case "1":
		v := true
		q.Pinned = &v
	case "0":
		v := false
		q.Pinned = &v
	}

	list, total, err := database.ListLedger(q)
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse("读取待看台账失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(map[string]interface{}{
		"list": list, "total": total, "page": q.Page, "size": q.Size,
	}))
}

func getWatchLaterBacklogStats(c *gin.Context) {
	cfg := config.GetConfig()
	wcfg := cfg.WatchLater
	wcfg.Normalize()
	stats, err := services.GetWatchLaterStats(wcfg)
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse("读取待看统计失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(stats))
}

func getWatchLaterBacklogEvents(c *gin.Context) {
	bvid := c.Query("bvid")
	if bvid == "" {
		c.JSON(http.StatusOK, models.ErrorResponse("缺少 bvid"))
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	ops, err := database.LedgerOpsForBvid(bvid, limit)
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse("读取操作记录失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(map[string]interface{}{"list": ops}))
}

type backlogBvidsRequest struct {
	Bvids  []string `json:"bvids"`
	Reason string   `json:"reason"`
}

func postWatchLaterBacklogRestore(c *gin.Context) {
	client, wcfg, ok := watchlaterBacklogContext(c)
	if !ok {
		return
	}
	var req backlogBvidsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse("请求体格式错误: "+err.Error()))
		return
	}
	bvids := services.NormalizeBvids(req.Bvids)
	if len(bvids) == 0 {
		c.JSON(http.StatusOK, models.ErrorResponse("请选择要补回的视频"))
		return
	}
	res, err := services.RestoreWatchLater(client, wcfg, bvids, "user")
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse("补回失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(res))
}

func postWatchLaterBacklogEvict(c *gin.Context) {
	client, wcfg, ok := watchlaterBacklogContext(c)
	if !ok {
		return
	}
	var req backlogBvidsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse("请求体格式错误: "+err.Error()))
		return
	}
	bvids := services.NormalizeBvids(req.Bvids)
	if len(bvids) == 0 {
		c.JSON(http.StatusOK, models.ErrorResponse("请选择要移出的视频"))
		return
	}
	reason := req.Reason
	if reason == "" {
		reason = "manual_evict"
	}
	res, err := services.EvictWatchLater(client, wcfg, bvids, reason, "user")
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse("移出失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(res))
}

func postWatchLaterBacklogConsume(c *gin.Context) {
	client, _, ok := watchlaterBacklogContext(c)
	if !ok {
		return
	}
	var req backlogBvidsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse("请求体格式错误: "+err.Error()))
		return
	}
	bvids := services.NormalizeBvids(req.Bvids)
	if len(bvids) == 0 {
		c.JSON(http.StatusOK, models.ErrorResponse("请选择视频"))
		return
	}
	res, err := services.ConsumeWatchLater(client, bvids, "user")
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse("标记已看完失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(res))
}

type backlogPinRequest struct {
	Bvid     string `json:"bvid"`
	Pinned   bool   `json:"pinned"`
	Priority int    `json:"priority"`
}

func postWatchLaterBacklogPin(c *gin.Context) {
	var req backlogPinRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Bvid == "" {
		c.JSON(http.StatusOK, models.ErrorResponse("请求体格式错误"))
		return
	}
	item, err := database.GetLedgerItem(req.Bvid)
	if err != nil || item == nil {
		c.JSON(http.StatusOK, models.ErrorResponse("台账中没有该视频"))
		return
	}
	if err := database.SetLedgerPinned(req.Bvid, req.Pinned, req.Priority, time.Now().Unix()); err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse("更新置顶失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(map[string]interface{}{
		"bvid": req.Bvid, "pinned": req.Pinned, "priority": req.Priority,
	}))
}

type backlogMetaRequest struct {
	Bvid string `json:"bvid"`
	Tags string `json:"tags"`
	Note string `json:"note"`
}

func postWatchLaterBacklogMeta(c *gin.Context) {
	var req backlogMetaRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Bvid == "" {
		c.JSON(http.StatusOK, models.ErrorResponse("请求体格式错误"))
		return
	}
	if err := database.SetLedgerMeta(req.Bvid, strings.TrimSpace(req.Tags), strings.TrimSpace(req.Note), time.Now().Unix()); err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse("保存标签失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(map[string]interface{}{"bvid": req.Bvid, "tags": req.Tags, "note": req.Note}))
}

type backlogImportRequest struct {
	Text string `json:"text"`
}

func postWatchLaterBacklogImport(c *gin.Context) {
	client, wcfg, ok := watchlaterBacklogContext(c)
	if !ok {
		return
	}
	var req backlogImportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse("请求体格式错误: "+err.Error()))
		return
	}
	res, err := services.ImportWatchLater(client, wcfg, req.Text, "user")
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse("导入失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(res))
}

type backlogMaintainRequest struct {
	DryRun bool `json:"dry_run"`
}

func postWatchLaterBacklogMaintain(c *gin.Context) {
	client, wcfg, ok := watchlaterBacklogContext(c)
	if !ok {
		return
	}
	var req backlogMaintainRequest
	_ = c.ShouldBindJSON(&req)
	res, err := services.MaintainWatchLater(client, wcfg, req.DryRun)
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse("库存维护失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(res))
}

// postWatchLaterBacklogMaintainWait is the scheduler entry point: the standard
// scheduler marks a task complete as soon as the HTTP call returns, so the task
// must run synchronously to report a real outcome.
func postWatchLaterBacklogMaintainWait(c *gin.Context) {
	postWatchLaterBacklogMaintain(c)
}

// postWatchLaterBacklogSync is the entry point the scheduler and the UI use for
// "库存维护". It must pull a fresh snapshot first: the ledger alone cannot see
// videos the user added from the phone, and without the pull the hot count
// stays stale until someone opens the page and the list silently hits 1000.
func postWatchLaterBacklogSync(c *gin.Context) {
	// 该端点由默认定时任务按固定间隔调用：未配置登录态时按「跳过」返回成功，
	// 否则每轮都会写入一条失败记录（执行历史没有自动裁剪）。
	if cfg := config.GetConfig(); cfg == nil || cfg.SESSDATA == "" {
		c.JSON(http.StatusOK, models.SuccessResponse(map[string]interface{}{
			"skipped": true,
			"message": "未配置 SESSDATA，已跳过本次库存维护",
		}))
		return
	}

	client, wcfg, ok := watchlaterBacklogContext(c)
	if !ok {
		return
	}
	res, err := services.SyncFromRemote(client, wcfg)
	if err != nil {
		c.JSON(http.StatusOK, models.ErrorResponse("库存维护失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(res))
}
