package services

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"bilibili-history-go/internal/biliapi"
	"bilibili-history-go/internal/config"
	"bilibili-history-go/internal/database"
	"bilibili-history-go/internal/utils"
)

// watchlaterRotateMu serializes every operation that writes to the official
// watch later list. The app runs in a single container, and the remote calls are
// not transactional, so a process-wide lock is the only way to keep the capacity
// arithmetic honest when the scheduler and a user click overlap.
var watchlaterRotateMu sync.Mutex

// watchlaterPaceMs is read only while watchlaterRotateMu is held, so the batch
// loops can throttle remote writes without threading the config through every
// helper. It exists to keep burst writes from tripping Bilibili's risk control.
var watchlaterPaceMs = 600

func applyPace(wcfg config.WatchLaterConfig) {
	if wcfg.AddIntervalMs >= 0 {
		watchlaterPaceMs = wcfg.AddIntervalMs
	}
}

func paceSleep(i int) {
	if i > 0 && watchlaterPaceMs > 0 {
		time.Sleep(time.Duration(watchlaterPaceMs) * time.Millisecond)
	}
}

const (
	watchlaterSlotReserve = 5 // keep this many free slots for other clients
	batchLimit            = 50
)

// WatchLaterSyncResult reports what one snapshot ingestion changed.
type WatchLaterSyncResult struct {
	RunID        string                          `json:"run_id,omitempty"`
	Mode         string                          `json:"mode"`
	RemoteCount  int                             `json:"remote_count"`
	ListLen      int                             `json:"list_len"`
	Total        int                             `json:"total"`
	Complete     bool                            `json:"complete"`
	Added        int                             `json:"added"`
	Updated      int                             `json:"updated"`
	Classified   map[string]int                  `json:"classified"`
	Evicted      int                             `json:"evicted"`
	Consumed     int                             `json:"consumed"`
	PendingEvict int                             `json:"pending_evict"`
	Candidates   []database.WatchLaterLedgerItem `json:"candidates,omitempty"`
	Warnings     []string                        `json:"warnings,omitempty"`
}

// WatchLaterStats is the capacity strip the UI renders.
type WatchLaterStats struct {
	Counts       map[string]int    `json:"counts"`
	Total        int               `json:"total"`
	HotCount     int               `json:"hot_count"`
	Capacity     int               `json:"capacity"`
	HighWater    int               `json:"high_watermark"`
	LowWater     int               `json:"low_watermark"`
	Mode         string            `json:"mode"`
	Disabled     bool              `json:"disabled"`
	PendingEvict int               `json:"pending_evict"`
	LastRun      *database.SyncRun `json:"last_run,omitempty"`
}

// LedgerItemResult is the per-bvid outcome of a restore / evict / consume call.
type LedgerItemResult struct {
	Bvid   string `json:"bvid"`
	OK     bool   `json:"ok"`
	State  string `json:"state,omitempty"`
	Reason string `json:"reason,omitempty"`
}

// WatchLaterRotateResult aggregates a batch operation.
type WatchLaterRotateResult struct {
	Results  []LedgerItemResult `json:"results"`
	Success  int                `json:"success"`
	Failed   int                `json:"failed"`
	Evicted  []string           `json:"evicted,omitempty"` // slots freed to make room
	HotCount int                `json:"hot_count"`
}

func apiCode(err error) int { return biliapi.APIErrorCode(err) }

func isFatalAuthCode(code int) bool {
	return code == biliapi.WatchLaterCodeNotLogin || code == biliapi.WatchLaterCodeCSRF
}

func buildLedgerUpserts(list []biliapi.WatchLaterItem) []database.LedgerUpsert {
	out := make([]database.LedgerUpsert, 0, len(list))
	for _, item := range list {
		out = append(out, database.LedgerUpsert{
			Bvid: item.Bvid, Aid: item.Aid, Title: item.Title, Pic: item.Pic, Desc: item.Desc,
			Duration: item.Duration, Tid: item.Tid, Tname: item.Tname,
			OwnerMid: int64(item.Owner.Mid), OwnerName: item.Owner.Name, OwnerFace: item.Owner.Face,
			Pubdate: item.Pubdate, AddAt: item.AddAt, Progress: item.Progress,
		})
	}
	return out
}

// BuildMirrorVideos converts the remote payload to the legacy mirror rows, so
// the existing /watchlater/local and /client/watchlater pages keep working.
func BuildMirrorVideos(list []biliapi.WatchLaterItem) []database.WatchLaterVideo {
	out := make([]database.WatchLaterVideo, 0, len(list))
	for _, item := range list {
		out = append(out, database.WatchLaterVideo{
			Bvid: item.Bvid, Aid: item.Aid, Title: item.Title, Pic: item.Pic, Desc: item.Desc,
			Duration: item.Duration, Tid: item.Tid, Tname: item.Tname,
			OwnerName: item.Owner.Name, OwnerMid: int64(item.Owner.Mid), OwnerFace: item.Owner.Face,
			AddAt: item.AddAt, Pubdate: item.Pubdate, View: item.Stat.View, Danmaku: item.Stat.Danmaku,
			Link: "https://www.bilibili.com/video/" + item.Bvid,
		})
	}
	return out
}

// IngestSnapshot writes one remote snapshot into the ledger. complete must only
// be true when the list really is the whole list (len == server count); a
// truncated response may add and update rows but must never imply absence,
// otherwise one bad response would mark the whole list as removed.
func IngestSnapshot(list []biliapi.WatchLaterItem, remoteCount int, complete bool, now int64) (*WatchLaterSyncResult, error) {
	watchlaterRotateMu.Lock()
	defer watchlaterRotateMu.Unlock()
	return ingestSnapshotLocked(list, remoteCount, complete, now)
}

// ingestSnapshotLocked assumes the caller holds watchlaterRotateMu. Holding the
// lock matters: a page load and a maintenance run can otherwise interleave and
// resurrect a row the other just moved out.
func ingestSnapshotLocked(list []biliapi.WatchLaterItem, remoteCount int, complete bool, now int64) (*WatchLaterSyncResult, error) {
	res := &WatchLaterSyncResult{
		RemoteCount: remoteCount, ListLen: len(list), Total: len(list), Complete: complete,
		Classified: map[string]int{},
	}
	runID, err := database.StartSyncRun(now, remoteCount, len(list), complete)
	if err != nil {
		utils.LogError("Failed to start watchlater sync run: %v", err)
	}
	res.RunID = runID

	added, updated, err := database.UpsertLedgerFromRemote(buildLedgerUpserts(list), now)
	if err != nil {
		database.FinishSyncRun(runID, now, 0, 0, 0, 0, 0, err.Error())
		return res, err
	}
	res.Added, res.Updated = added, updated

	if complete {
		seen := make(map[string]struct{}, len(list))
		for _, item := range list {
			if item.Bvid != "" {
				seen[item.Bvid] = struct{}{}
			}
		}
		hotBvids, err := database.HotLedgerBvids()
		if err != nil {
			utils.LogError("Failed to load hot ledger rows: %v", err)
		}
		var absent []string
		for _, bvid := range hotBvids {
			if _, ok := seen[bvid]; !ok {
				absent = append(absent, bvid)
			}
		}
		finished := map[string]bool{}
		if len(absent) > 0 {
			if states, err := database.BatchGetWatchProgress(absent); err == nil {
				for bvid, state := range states {
					finished[bvid] = state.Finished
				}
			} else {
				res.Warnings = append(res.Warnings, "观看历史不可用，缺失条目统一标记为外部移除")
			}
		}
		classified, err := database.ClassifyAbsentHot(seen, finished, now, runID)
		if err != nil {
			utils.LogError("Failed to classify absent watchlater rows: %v", err)
		}
		res.Classified = classified
	} else {
		res.Warnings = append(res.Warnings,
			fmt.Sprintf("远端返回 %d 条但计数为 %d，判定为部分快照，本轮不做缺失归类", len(list), remoteCount))
	}

	if err := database.SaveWatchLaterVideos(BuildMirrorVideos(list)); err != nil {
		utils.LogError("Failed to refresh watchlater mirror: %v", err)
	}
	if runID != "" {
		removed := 0
		for _, n := range res.Classified {
			removed += n
		}
		database.FinishSyncRun(runID, time.Now().Unix(), res.Added, res.Updated, 0, removed, 0, "")
	}
	return res, nil
}

// SyncFromRemote pulls the full list, ingests it, then runs the rotation policy
// when the configuration allows automatic eviction.
func SyncFromRemote(client *biliapi.Client, wcfg config.WatchLaterConfig) (*WatchLaterSyncResult, error) {
	watchlaterRotateMu.Lock()
	defer watchlaterRotateMu.Unlock()
	applyPace(wcfg)

	data, err := client.GetWatchLaterList()
	if err != nil {
		return nil, fmt.Errorf("获取稍后再看失败: %w", err)
	}
	complete := data.Count == len(data.List)
	res, err := ingestSnapshotLocked(data.List, data.Count, complete, time.Now().Unix())
	if err != nil {
		return nil, err
	}
	res.Mode = wcfg.Mode

	maint, err := maintainLocked(client, wcfg, false)
	if err != nil {
		res.Warnings = append(res.Warnings, err.Error())
	}
	if maint != nil {
		res.Evicted = maint.Success
		res.Consumed = maint.Consumed
	}
	if !wcfg.AutoEvictAllowed() {
		if pending := pendingEvictionCount(wcfg); pending > 0 {
			res.PendingEvict = pending
		}
	}
	removed := 0
	for _, n := range res.Classified {
		removed += n
	}
	database.FinishSyncRun(res.RunID, time.Now().Unix(), res.Added, res.Updated,
		res.Consumed, removed, res.Evicted, "")
	return res, nil
}

func startOfToday() int64 {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local).Unix()
}

func pendingEvictionCount(wcfg config.WatchLaterConfig) int {
	hot, err := database.LedgerHotCount()
	if err != nil || hot <= wcfg.HighWatermark {
		return 0
	}
	need := hot - wcfg.LowWatermark
	if need > wcfg.EvictBatch {
		need = wcfg.EvictBatch
	}
	return need
}

// MaintainResult is returned by both the dry-run and the real maintenance call.
type MaintainResult struct {
	DryRun     bool                            `json:"dry_run"`
	Mode       string                          `json:"mode"`
	HotCount   int                             `json:"hot_count"`
	Consumed   int                             `json:"consumed"`
	Success    int                             `json:"evicted"`
	Failed     int                             `json:"failed"`
	Candidates []database.WatchLaterLedgerItem `json:"candidates,omitempty"`
	Results    []LedgerItemResult              `json:"results,omitempty"`
}

// MaintainWatchLater exposes the rotation policy to the API and the scheduler.
func MaintainWatchLater(client *biliapi.Client, wcfg config.WatchLaterConfig, dryRun bool) (*MaintainResult, error) {
	watchlaterRotateMu.Lock()
	defer watchlaterRotateMu.Unlock()
	applyPace(wcfg)
	return maintainLocked(client, wcfg, dryRun)
}

// maintainLocked assumes the caller holds watchlaterRotateMu.
func maintainLocked(client *biliapi.Client, wcfg config.WatchLaterConfig, dryRun bool) (*MaintainResult, error) {
	hot, err := database.LedgerHotCount()
	if err != nil {
		return nil, fmt.Errorf("读取热区数量失败: %w", err)
	}
	result := &MaintainResult{DryRun: dryRun, Mode: wcfg.Mode, HotCount: hot}

	if wcfg.Disabled || wcfg.Mode == "observe" {
		return result, nil
	}

	// Finished videos no longer need a slot; removing them is the least
	// surprising kind of cleanup and it directly reduces manual deletion. Only
	// auto mode acts on its own — observe and semi never touch the remote list.
	if wcfg.Mode == "auto" && !wcfg.DisableAutoConsume {
		budget := wcfg.DailyEvictCap
		if used, _ := database.CountEvictionsSince(startOfToday()); used < budget {
			budget -= used
		} else {
			budget = 0
		}
		if budget > 0 {
			finished, err := database.FinishedHotItems(budget, time.Now().Unix()-int64(wcfg.GraceHours)*3600)
			if err == nil && len(finished) > 0 {
				if dryRun {
					result.Candidates = append(result.Candidates, finished...)
					result.Consumed = len(finished)
				} else {
					consumed, _ := consumeLocked(client, bvidsOf(finished), "auto_finished")
					result.Consumed = consumed
					hot -= consumed
					result.HotCount = hot
				}
			}
		}
	}

	if hot <= wcfg.HighWatermark {
		return result, nil
	}
	if wcfg.Mode != "auto" {
		result.Candidates = nil
		return result, nil
	}

	need := hot - wcfg.LowWatermark
	if need > wcfg.EvictBatch {
		need = wcfg.EvictBatch
	}
	usedToday, _ := database.CountEvictionsSince(startOfToday())
	if remaining := wcfg.DailyEvictCap - usedToday; remaining < need {
		need = remaining
	}
	if need <= 0 {
		return result, nil
	}

	now := time.Now().Unix()
	candidates, err := database.EvictionCandidates(now, wcfg.GraceHours*3600, wcfg.ActiveProgressHours*3600, need)
	if err != nil {
		return result, fmt.Errorf("计算腾位候选失败: %w", err)
	}
	result.Candidates = candidates
	if dryRun {
		return result, nil
	}

	evicted, results := evictLocked(client, candidates, "watermark", "system")
	result.Success = evicted
	result.Results = results
	result.HotCount = hot - evicted
	return result, nil
}

func bvidsOf(items []database.WatchLaterLedgerItem) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.Bvid)
	}
	return out
}

// EvictWatchLater removes explicit bvids from the official list but keeps their
// ledger rows in the cold pool.
func EvictWatchLater(client *biliapi.Client, wcfg config.WatchLaterConfig, bvids []string, reason, actor string) (*WatchLaterRotateResult, error) {
	watchlaterRotateMu.Lock()
	defer watchlaterRotateMu.Unlock()
	applyPace(wcfg)
	if client.BiliJct == "" {
		return nil, fmt.Errorf("未配置 bili_jct，无法修改 B 站稍后再看")
	}

	res := &WatchLaterRotateResult{Results: []LedgerItemResult{}}
	for _, bvid := range bvids {
		item, err := database.GetLedgerItem(bvid)
		if err != nil || item == nil {
			res.Results = append(res.Results, LedgerItemResult{Bvid: bvid, Reason: "台账中没有该视频"})
			continue
		}
		if item.State != string(database.LedgerStateHot) {
			res.Results = append(res.Results, LedgerItemResult{Bvid: bvid, OK: true, State: item.State, Reason: "不在官方列表中"})
			continue
		}
		res.Results = append(res.Results, evictOneLocked(client, *item, reason, actor, ""))
	}
	for _, r := range res.Results {
		if r.OK {
			res.Success++
		} else {
			res.Failed++
		}
	}
	res.HotCount, _ = database.LedgerHotCount()
	return res, nil
}

func evictLocked(client *biliapi.Client, items []database.WatchLaterLedgerItem, reason, actor string) (int, []LedgerItemResult) {
	evicted := 0
	results := make([]LedgerItemResult, 0, len(items))
	for i, item := range items {
		paceSleep(i)
		r := evictOneLocked(client, item, reason, actor, "")
		results = append(results, r)
		if r.OK {
			evicted++
		}
	}
	return evicted, results
}

func evictOneLocked(client *biliapi.Client, item database.WatchLaterLedgerItem, reason, actor, runID string) LedgerItemResult {
	now := time.Now().Unix()
	aid := item.Aid
	if aid == 0 {
		if info, err := client.GetVideoInfo(item.Bvid); err == nil && info != nil {
			aid = int64(info.Aid)
		}
	}
	if aid == 0 {
		err := fmt.Errorf("缺少 aid，无法移出官方列表")
		database.RecordLedgerOp(database.LedgerOp{
			Ts: now, Bvid: item.Bvid, Action: "evict", Actor: actor, Reason: reason,
			FromState: item.State, ToState: item.State, RemoteOK: 0, Detail: err.Error(), RunID: runID,
		})
		return LedgerItemResult{Bvid: item.Bvid, Reason: err.Error()}
	}

	err := client.RemoveFromWatchLater(aid)
	if err != nil {
		code := apiCode(err)
		database.RecordLedgerOp(database.LedgerOp{
			Ts: now, Bvid: item.Bvid, Action: "evict", Actor: actor, Reason: reason,
			FromState: item.State, ToState: item.State, RemoteOK: 0, RemoteCode: code,
			Detail: err.Error(), RunID: runID,
		})
		return LedgerItemResult{Bvid: item.Bvid, Reason: err.Error()}
	}

	if err := database.MarkLedgerEvicted(item.Bvid, reason, now); err != nil {
		utils.LogError("远端已移出但台账更新失败 %s: %v", item.Bvid, err)
	}
	_ = database.DeleteWatchLaterVideo(item.Bvid)
	database.RecordLedgerOp(database.LedgerOp{
		Ts: now, Bvid: item.Bvid, Action: "evict", Actor: actor, Reason: reason,
		FromState: string(database.LedgerStateHot), ToState: string(database.LedgerStateCold),
		RemoteOK: 1, RunID: runID,
	})
	return LedgerItemResult{Bvid: item.Bvid, OK: true, State: string(database.LedgerStateCold)}
}

// ConsumeWatchLater marks videos as watched and releases their slot when they
// still sit in the official list.
func ConsumeWatchLater(client *biliapi.Client, bvids []string, actor string) (*WatchLaterRotateResult, error) {
	watchlaterRotateMu.Lock()
	defer watchlaterRotateMu.Unlock()

	res := &WatchLaterRotateResult{Results: []LedgerItemResult{}}
	for _, bvid := range bvids {
		item, err := database.GetLedgerItem(bvid)
		if err != nil || item == nil {
			res.Results = append(res.Results, LedgerItemResult{Bvid: bvid, Reason: "台账中没有该视频"})
			continue
		}
		res.Results = append(res.Results, consumeOneLocked(client, *item, actor))
	}
	for _, r := range res.Results {
		if r.OK {
			res.Success++
		} else {
			res.Failed++
		}
	}
	res.HotCount, _ = database.LedgerHotCount()
	return res, nil
}

func consumeLocked(client *biliapi.Client, bvids []string, actor string) (int, []LedgerItemResult) {
	n := 0
	results := make([]LedgerItemResult, 0, len(bvids))
	for i, bvid := range bvids {
		item, err := database.GetLedgerItem(bvid)
		if err != nil || item == nil {
			continue
		}
		paceSleep(i)
		r := consumeOneLocked(client, *item, actor)
		results = append(results, r)
		if r.OK {
			n++
		}
	}
	return n, results
}

func consumeOneLocked(client *biliapi.Client, item database.WatchLaterLedgerItem, actor string) LedgerItemResult {
	now := time.Now().Unix()
	code := 0
	if item.State == string(database.LedgerStateHot) && item.Aid > 0 {
		if err := client.RemoveFromWatchLater(item.Aid); err != nil {
			code = apiCode(err)
			// A video already gone from the list is still legitimately consumed.
			if code != biliapi.WatchLaterCodeGone && !isFatalAuthCode(code) {
				database.RecordLedgerOp(database.LedgerOp{
					Ts: now, Bvid: item.Bvid, Action: "consume", Actor: actor, Reason: "failed_to_remove",
					FromState: item.State, ToState: item.State, RemoteOK: 0, RemoteCode: code, Detail: err.Error(),
				})
				return LedgerItemResult{Bvid: item.Bvid, Reason: err.Error()}
			}
		}
		_ = database.DeleteWatchLaterVideo(item.Bvid)
	}
	if err := database.MarkLedgerConsumed(item.Bvid, "user_or_auto_consumed", now); err != nil {
		return LedgerItemResult{Bvid: item.Bvid, Reason: err.Error()}
	}
	database.RecordLedgerOp(database.LedgerOp{
		Ts: now, Bvid: item.Bvid, Action: "consume", Actor: actor, Reason: "consumed",
		FromState: item.State, ToState: string(database.LedgerStateConsumed), RemoteOK: 1, RemoteCode: code,
	})
	return LedgerItemResult{Bvid: item.Bvid, OK: true, State: string(database.LedgerStateConsumed)}
}

// RestoreWatchLater puts cold videos back into the official list, freeing a slot
// first when the list is at the reserve boundary. If the add fails after a slot
// was freed, the evicted video is added back so the user never loses a place in
// line for nothing.
func RestoreWatchLater(client *biliapi.Client, wcfg config.WatchLaterConfig, bvids []string, actor string) (*WatchLaterRotateResult, error) {
	watchlaterRotateMu.Lock()
	defer watchlaterRotateMu.Unlock()
	applyPace(wcfg)
	if client.BiliJct == "" {
		return nil, fmt.Errorf("未配置 bili_jct，无法补回稍后再看")
	}

	res := &WatchLaterRotateResult{Results: []LedgerItemResult{}}
	maxAdd := wcfg.HotLimit - watchlaterSlotReserve
	hot, _ := database.LedgerHotCount()

	for i, bvid := range bvids {
		item, err := database.GetLedgerItem(bvid)
		if err != nil || item == nil {
			res.Results = append(res.Results, LedgerItemResult{Bvid: bvid, Reason: "台账中没有该视频，请先导入"})
			continue
		}
		if item.State == string(database.LedgerStateHot) {
			res.Results = append(res.Results, LedgerItemResult{Bvid: bvid, OK: true, State: "hot", Reason: "已在官方列表"})
			continue
		}
		if item.State == string(database.LedgerStateUnavailable) {
			res.Results = append(res.Results, LedgerItemResult{Bvid: bvid, Reason: "稿件已失效，无法补回"})
			continue
		}

		var freed []string
		if hot >= maxAdd {
			need := hot - maxAdd + 1 + watchlaterSlotReserve
			candidates, err := database.EvictionCandidates(time.Now().Unix(),
				wcfg.GraceHours*3600, wcfg.ActiveProgressHours*3600, need)
			if err != nil {
				res.Results = append(res.Results, LedgerItemResult{Bvid: bvid, Reason: "计算腾位候选失败"})
				continue
			}
			for j, cand := range candidates {
				if hot < maxAdd {
					break
				}
				paceSleep(j)
				r := evictOneLocked(client, cand, "restore_room", actor, "")
				if r.OK {
					freed = append(freed, cand.Bvid)
					hot--
					res.Evicted = append(res.Evicted, cand.Bvid)
				}
			}
			if hot >= maxAdd {
				res.Results = append(res.Results, LedgerItemResult{Bvid: bvid, Reason: "官方列表已满且没有可腾出的条目"})
				continue
			}
		}

		paceSleep(i)
		err = client.AddToWatchLater(bvid)
		if err != nil {
			code := apiCode(err)
			if code == biliapi.WatchLaterCodeFull {
				// Drift between our count and the server: free a few slots and retry once.
				more, _ := database.EvictionCandidates(time.Now().Unix(),
					wcfg.GraceHours*3600, wcfg.ActiveProgressHours*3600, watchlaterSlotReserve)
				for _, cand := range more {
					if r := evictOneLocked(client, cand, "restore_room_retry", actor, ""); r.OK {
						freed = append(freed, cand.Bvid)
						hot--
					}
				}
				err = client.AddToWatchLater(bvid)
				code = apiCode(err)
			}
			if err != nil {
				compensateLocked(client, freed, actor)
				if code == biliapi.WatchLaterCodeGone {
					_ = database.MarkLedgerUnavailable(bvid, "gone_on_restore", time.Now().Unix())
				}
				res.Results = append(res.Results, LedgerItemResult{Bvid: bvid, Reason: err.Error()})
				continue
			}
		}

		now := time.Now().Unix()
		if err := database.MarkLedgerRestored(bvid, now); err != nil {
			utils.LogError("远端已补回但台账更新失败 %s: %v", bvid, err)
		}
		_ = database.UpsertWatchLaterMirror(ledgerToMirror(*item, now))
		database.RecordLedgerOp(database.LedgerOp{
			Ts: now, Bvid: bvid, Action: "restore", Actor: actor, Reason: "restore",
			FromState: item.State, ToState: string(database.LedgerStateHot), RemoteOK: 1,
		})
		hot++
		res.Results = append(res.Results, LedgerItemResult{Bvid: bvid, OK: true, State: "hot"})
	}

	for _, r := range res.Results {
		if r.OK {
			res.Success++
		} else {
			res.Failed++
		}
	}
	res.HotCount = hot
	return res, nil
}

func compensateLocked(client *biliapi.Client, freed []string, actor string) {
	for _, bvid := range freed {
		if err := client.AddToWatchLater(bvid); err != nil {
			utils.LogError("补偿失败：未能把 %s 加回稍后再看: %v", bvid, err)
			continue
		}
		now := time.Now().Unix()
		_ = database.MarkLedgerRestored(bvid, now)
		database.RecordLedgerOp(database.LedgerOp{
			Ts: now, Bvid: bvid, Action: "compensate", Actor: actor, Reason: "restore_failed",
			FromState: string(database.LedgerStateCold), ToState: string(database.LedgerStateHot), RemoteOK: 1,
		})
	}
}

func ledgerToMirror(item database.WatchLaterLedgerItem, now int64) database.WatchLaterVideo {
	return database.WatchLaterVideo{
		Bvid: item.Bvid, Aid: item.Aid, Title: item.Title, Pic: item.Pic, Desc: item.Desc,
		Duration: item.Duration, Tid: item.Tid, Tname: item.Tname,
		OwnerName: item.OwnerName, OwnerMid: item.OwnerMid, OwnerFace: item.OwnerFace,
		AddAt: now, Pubdate: item.Pubdate,
		Link: "https://www.bilibili.com/video/" + item.Bvid,
	}
}

var bvidPattern = regexp.MustCompile(`BV[0-9A-Za-z]{10}`)

// ImportWatchLater queues pasted BV ids into the cold pool. Items are only put
// straight into the hot list when there is room, so an import never triggers a
// cascade of evictions.
func ImportWatchLater(client *biliapi.Client, wcfg config.WatchLaterConfig, text, actor string) (*WatchLaterRotateResult, error) {
	watchlaterRotateMu.Lock()
	defer watchlaterRotateMu.Unlock()
	applyPace(wcfg)

	res := &WatchLaterRotateResult{Results: []LedgerItemResult{}}
	seen := map[string]struct{}{}
	var bvids []string
	for _, m := range bvidPattern.FindAllString(text, -1) {
		if _, ok := seen[m]; ok {
			continue
		}
		seen[m] = struct{}{}
		bvids = append(bvids, m)
		if len(bvids) >= batchLimit {
			break
		}
	}
	if len(bvids) == 0 {
		return res, fmt.Errorf("没有识别到 BV 号")
	}

	now := time.Now().Unix()
	maxAdd := wcfg.HotLimit - watchlaterSlotReserve
	hot, _ := database.LedgerHotCount()

	for _, bvid := range bvids {
		item, _ := database.GetLedgerItem(bvid)
		if item != nil {
			res.Results = append(res.Results, LedgerItemResult{Bvid: bvid, OK: true, State: item.State, Reason: "已收录"})
			continue
		}
		info, err := client.GetVideoInfo(bvid)
		if err != nil || info == nil {
			res.Results = append(res.Results, LedgerItemResult{Bvid: bvid, Reason: "获取视频信息失败"})
			continue
		}
		u := database.LedgerUpsert{
			Bvid: info.Bvid, Aid: int64(info.Aid), Title: info.Title, Pic: info.Pic, Desc: info.Desc,
			Duration: info.Duration, Tid: info.Tid, Tname: info.Tname,
			OwnerMid: int64(info.Owner.Mid), OwnerName: info.Owner.Name, OwnerFace: info.Owner.Face,
			Pubdate: info.Pubdate,
		}
		if _, err := database.InsertLedgerItem(u, database.LedgerStateCold, "imported", now); err != nil {
			res.Results = append(res.Results, LedgerItemResult{Bvid: bvid, Reason: err.Error()})
			continue
		}
		database.RecordLedgerOp(database.LedgerOp{
			Ts: now, Bvid: bvid, Action: "import", Actor: actor, Reason: "manual_import",
			ToState: string(database.LedgerStateCold), RemoteOK: -1,
		})

		if hot < maxAdd && client.BiliJct != "" {
			if err := client.AddToWatchLater(bvid); err == nil {
				_ = database.MarkLedgerRestored(bvid, now)
				_ = database.UpsertWatchLaterMirror(ledgerToMirror(*mustLedgerItem(bvid), now))
				hot++
				res.Results = append(res.Results, LedgerItemResult{Bvid: bvid, OK: true, State: "hot"})
				continue
			}
		}
		res.Results = append(res.Results, LedgerItemResult{Bvid: bvid, OK: true, State: "cold", Reason: "已入冷库"})
	}

	for _, r := range res.Results {
		if r.OK {
			res.Success++
		} else {
			res.Failed++
		}
	}
	res.HotCount = hot
	return res, nil
}

func mustLedgerItem(bvid string) *database.WatchLaterLedgerItem {
	item, _ := database.GetLedgerItem(bvid)
	if item == nil {
		return &database.WatchLaterLedgerItem{Bvid: bvid}
	}
	return item
}

// WatchLaterStats aggregates the numbers the capacity strip needs.
func GetWatchLaterStats(wcfg config.WatchLaterConfig) (*WatchLaterStats, error) {
	counts, err := database.LedgerCounts()
	if err != nil {
		return nil, err
	}
	stats := &WatchLaterStats{
		Counts: counts, Capacity: wcfg.HotLimit, HighWater: wcfg.HighWatermark,
		LowWater: wcfg.LowWatermark, Mode: wcfg.Mode, Disabled: wcfg.Disabled,
	}
	for _, n := range counts {
		stats.Total += n
	}
	stats.HotCount = counts[string(database.LedgerStateHot)]
	if !wcfg.AutoEvictAllowed() {
		stats.PendingEvict = pendingEvictionCount(wcfg)
	}
	if runs, err := database.RecentSyncRuns(1); err == nil && len(runs) > 0 {
		stats.LastRun = &runs[0]
	}
	return stats, nil
}

// NormalizeBvids trims and de-duplicates a request payload while preserving order.
func NormalizeBvids(in []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(in))
	for _, raw := range in {
		b := strings.TrimSpace(raw)
		if b == "" {
			continue
		}
		if _, ok := seen[b]; ok {
			continue
		}
		seen[b] = struct{}{}
		out = append(out, b)
		if len(out) >= batchLimit {
			break
		}
	}
	return out
}
