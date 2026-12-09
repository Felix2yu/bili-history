package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"bilibili-history-go/internal/biliapi"
	"bilibili-history-go/internal/config"
	"bilibili-history-go/internal/database"
)

// rotStub is a minimal Bilibili watch later server. It keeps the remote list in
// memory so the test can assert both the local ledger and what the "server" saw.
type rotStub struct {
	mu       sync.Mutex
	items    []map[string]interface{}
	cap      int
	truncate bool
	added    []string
	removed  []int64
}

func (s *rotStub) listJSON() []byte {
	count := len(s.items)
	items := s.items
	if s.truncate {
		items = s.items[:1]
	}
	payload := map[string]interface{}{
		"code": 0, "message": "0", "ttl": 1,
		"data": map[string]interface{}{"count": count, "list": items},
	}
	b, _ := json.Marshal(payload)
	return b
}

func (s *rotStub) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/x/v2/history/toview", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		_, _ = w.Write(s.listJSON())
	})
	mux.HandleFunc("/x/v2/history/toview/add", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		_ = r.ParseForm()
		bvid := r.Form.Get("bvid")
		code := 0
		if s.cap > 0 && len(s.items) >= s.cap {
			code = biliapi.WatchLaterCodeFull
		} else if bvid == "" {
			code = -400
		} else {
			s.items = append(s.items, rotItem(bvid, len(s.items)+1))
			s.added = append(s.added, bvid)
		}
		fmt.Fprintf(w, `{"code":%d,"message":"0","ttl":1}`, code)
	})
	mux.HandleFunc("/x/web-interface/view", func(w http.ResponseWriter, r *http.Request) {
		bvid := r.URL.Query().Get("bvid")
		payload := map[string]interface{}{
			"code": 0, "message": "0", "ttl": 1,
			"data": map[string]interface{}{
				"aid": 80000 + len(bvid), "bvid": bvid, "title": "导入 " + bvid,
				"pic": "https://example.com/" + bvid + ".jpg", "duration": 300,
				"tid": 17, "tname": "测试分区", "pubdate": time.Now().Unix(),
				"owner": map[string]interface{}{"mid": 777, "name": "轮换UP", "face": ""},
				"stat":  map[string]interface{}{"view": 1, "danmaku": 0},
			},
		}
		b, _ := json.Marshal(payload)
		_, _ = w.Write(b)
	})
	mux.HandleFunc("/x/v2/history/toview/del", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		_ = r.ParseForm()
		aid, _ := strconv.ParseInt(r.Form.Get("aid"), 10, 64)
		kept := s.items[:0]
		for _, it := range s.items {
			if int64(it["aid"].(int)) != aid {
				kept = append(kept, it)
			}
		}
		s.items = kept
		s.removed = append(s.removed, aid)
		fmt.Fprint(w, `{"code":0,"message":"0","ttl":1}`)
	})
	return mux
}

func rotItem(bvid string, n int) map[string]interface{} {
	return map[string]interface{}{
		"aid": 90000 + n, "bvid": bvid, "title": "轮换测试 " + bvid,
		"pic": "https://example.com/" + bvid + ".jpg", "desc": "",
		"duration": 600, "tid": 17, "tname": "测试分区",
		"owner":  map[string]interface{}{"mid": 777, "name": "轮换UP", "face": ""},
		"stat":   map[string]interface{}{"view": 100, "danmaku": 1},
		"add_at": time.Now().Unix() - 100000, "pubdate": time.Now().Unix() - 200000,
		"progress": 0,
	}
}

func setupRotStub(t *testing.T) (*rotStub, *biliapi.Client, config.WatchLaterConfig) {
	t.Helper()
	stub := &rotStub{}
	srv := httptest.NewServer(stub.handler())
	t.Cleanup(srv.Close)

	origList, origAdd, origDel := biliapi.WatchLaterURL, biliapi.WatchLaterAddURL, biliapi.WatchLaterDelURL
	origInfo := biliapi.VideoInfoURL
	biliapi.WatchLaterURL = srv.URL + "/x/v2/history/toview"
	biliapi.WatchLaterAddURL = srv.URL + "/x/v2/history/toview/add"
	biliapi.WatchLaterDelURL = srv.URL + "/x/v2/history/toview/del"
	biliapi.VideoInfoURL = srv.URL + "/x/web-interface/view"
	t.Cleanup(func() {
		biliapi.WatchLaterURL, biliapi.WatchLaterAddURL, biliapi.WatchLaterDelURL = origList, origAdd, origDel
		biliapi.VideoInfoURL = origInfo
	})

	db := database.GetWatchLaterDB()
	if db == nil {
		t.Skip("watchlater database unavailable")
	}
	if _, err := db.Exec("DELETE FROM watchlater_ledger WHERE bvid LIKE 'BVrot%'"); err != nil {
		t.Fatalf("reset ledger: %v", err)
	}
	if _, err := db.Exec("DELETE FROM watchlater_ops WHERE bvid LIKE 'BVrot%'"); err != nil {
		t.Fatalf("reset ops: %v", err)
	}

	// 测试里不使用 Normalize：它会把 grace/interval 抬回生产默认值，拖慢并改变断言。
	wcfg := config.WatchLaterConfig{
		Mode: "auto", HotLimit: 20, HighWatermark: 10, LowWatermark: 6,
		GraceHours: 0, ActiveProgressHours: 0, DailyEvictCap: 100, EvictBatch: 10,
		AddIntervalMs: 0, DisableAutoConsume: true,
	}
	client := biliapi.NewClientWithConfig("sess", "jct", "uid")
	return stub, client, wcfg
}

func TestSyncFromRemoteEvictsAboveWatermark(t *testing.T) {
	stub, client, wcfg := setupRotStub(t)
	for i := 1; i <= 8; i++ {
		stub.items = append(stub.items, rotItem(fmt.Sprintf("BVrot%04d", i), i))
	}

	res, err := SyncFromRemote(client, wcfg)
	if err != nil {
		t.Fatalf("first sync: %v", err)
	}
	if res.Added != 8 || res.Evicted != 0 || !res.Complete {
		t.Fatalf("first sync = %+v", res)
	}
	if hot, _ := database.LedgerHotCount(); hot != 8 {
		t.Fatalf("hot = %d, want 8", hot)
	}

	// 远端新增 4 条，超过 high watermark 10，应降到 low watermark 6。
	for i := 9; i <= 12; i++ {
		stub.items = append(stub.items, rotItem(fmt.Sprintf("BVrot%04d", i), i))
	}
	res, err = SyncFromRemote(client, wcfg)
	if err != nil {
		t.Fatalf("second sync: %v", err)
	}
	if res.Added != 4 || res.Evicted != 6 {
		t.Fatalf("second sync = %+v", res)
	}
	if hot, _ := database.LedgerHotCount(); hot != 6 {
		t.Fatalf("hot = %d, want 6", hot)
	}
	if len(stub.removed) != 6 {
		t.Fatalf("remote removals = %d, want 6", len(stub.removed))
	}
	if len(stub.items) != 6 {
		t.Fatalf("remote list = %d, want 6", len(stub.items))
	}

	// 冷库条目必须完整保留，且没有被误删。
	cold, total, err := database.ListLedger(database.LedgerQuery{States: []string{"cold"}, Size: 50})
	if err != nil {
		t.Fatalf("list cold: %v", err)
	}
	if total != 6 || len(cold) != 6 {
		t.Fatalf("cold total = %d, rows = %d", total, len(cold))
	}
}

func TestRestoreFreesSlotAndReAdds(t *testing.T) {
	stub, client, wcfg := setupRotStub(t)
	for i := 1; i <= 12; i++ {
		stub.items = append(stub.items, rotItem(fmt.Sprintf("BVrot1%03d", i), i))
	}
	if _, err := SyncFromRemote(client, wcfg); err != nil {
		t.Fatalf("sync: %v", err)
	}
	cold, _, _ := database.ListLedger(database.LedgerQuery{States: []string{"cold"}, Size: 50})
	if len(cold) != 6 {
		t.Fatalf("expected 6 cold, got %d", len(cold))
	}

	target := cold[0].Bvid
	res, err := RestoreWatchLater(client, wcfg, []string{target}, "test")
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if res.Success != 1 || res.Failed != 0 {
		t.Fatalf("restore result = %+v", res)
	}
	item, _ := database.GetLedgerItem(target)
	if item.State != string(database.LedgerStateHot) || item.RestoreCount != 1 {
		t.Fatalf("restored row = %+v", item)
	}
	found := false
	for _, b := range stub.added {
		if b == target {
			found = true
		}
	}
	if !found {
		t.Fatalf("remote add calls = %v, want %s", stub.added, target)
	}
	if len(stub.items) != 7 {
		t.Fatalf("remote list = %d, want 7", len(stub.items))
	}
}

func TestSyncClassifiesExternalRemovalButNotOnTruncatedList(t *testing.T) {
	stub, client, wcfg := setupRotStub(t)
	for i := 1; i <= 5; i++ {
		stub.items = append(stub.items, rotItem(fmt.Sprintf("BVrot2%03d", i), i))
	}
	if _, err := SyncFromRemote(client, wcfg); err != nil {
		t.Fatalf("seed sync: %v", err)
	}

	// 模拟用户在别的客户端删掉一条：远端少一条，本地没有任何出库记录。
	gone := stub.items[0]["bvid"].(string)
	stub.items = stub.items[1:]
	res, err := SyncFromRemote(client, wcfg)
	if err != nil {
		t.Fatalf("sync after external removal: %v", err)
	}
	if res.Classified[string(database.LedgerStateRemovedExternal)] != 1 {
		t.Fatalf("classified = %v, want one removed_external", res.Classified)
	}
	item, _ := database.GetLedgerItem(gone)
	if item == nil || item.State != string(database.LedgerStateRemovedExternal) {
		t.Fatalf("gone row = %+v", item)
	}

	// 截断响应（len < count）不得触发任何缺失归类。
	stub.items = append(stub.items, rotItem("BVrot2999", 99))
	if _, err := SyncFromRemote(client, wcfg); err != nil {
		t.Fatalf("sync before truncation: %v", err)
	}
	before, _ := database.LedgerCounts()
	stub.truncate = true
	res, err = SyncFromRemote(client, wcfg)
	if err != nil {
		t.Fatalf("truncated sync: %v", err)
	}
	after, _ := database.LedgerCounts()
	if res.Complete {
		t.Fatalf("truncated snapshot reported complete")
	}
	if len(res.Warnings) == 0 {
		t.Fatalf("truncated snapshot should warn")
	}
	if before[string(database.LedgerStateRemovedExternal)] != after[string(database.LedgerStateRemovedExternal)] {
		t.Fatalf("truncated snapshot changed removed_external: %d -> %d",
			before[string(database.LedgerStateRemovedExternal)], after[string(database.LedgerStateRemovedExternal)])
	}
}

func TestImportDedupesAndQueuesCold(t *testing.T) {
	_, client, wcfg := setupRotStub(t)
	wcfg.HotLimit = 5
	wcfg.HighWatermark = 4
	wcfg.LowWatermark = 2

	text := "看这个 https://www.bilibili.com/video/BVrot0003001 和 BVrot0003001 还有 BVrot0003002"
	res, err := ImportWatchLater(client, wcfg, text, "test")
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if len(res.Results) != 2 {
		t.Fatalf("results = %+v, want 2 after dedupe", res.Results)
	}
	if _, err := database.GetLedgerItem("BVrot0003001"); err != nil {
		t.Fatalf("ledger row missing: %v", err)
	}
}
