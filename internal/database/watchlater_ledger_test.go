package database

import (
	"testing"
	"time"
)

// 台账测试使用固定前缀，避免与其它测试文件共享库时互相干扰。
const ledgerTestPrefix = "BVled"

func resetLedger(t *testing.T) {
	t.Helper()
	db := GetWatchLaterDB()
	if db == nil {
		t.Skip("watchlater database unavailable")
	}
	if _, err := db.Exec("DELETE FROM watchlater_ledger WHERE bvid LIKE ?", ledgerTestPrefix+"%"); err != nil {
		t.Fatalf("reset ledger: %v", err)
	}
	if _, err := db.Exec("DELETE FROM watchlater_ops WHERE bvid LIKE ?", ledgerTestPrefix+"%"); err != nil {
		t.Fatalf("reset ledger ops: %v", err)
	}
}

func ledgerUpsert(bvid, title string, addAt int64, duration, progress int) LedgerUpsert {
	return LedgerUpsert{
		Bvid: bvid, Aid: 1000 + int64(len(bvid)), Title: title, Duration: duration,
		Progress: progress, AddAt: addAt, OwnerMid: 42, OwnerName: "台账UP",
	}
}

func TestLedgerUpsertLifecycle(t *testing.T) {
	resetLedger(t)
	now := time.Now().Unix()
	bvid := ledgerTestPrefix + "0001"
	if _, _, err := UpsertLedgerFromRemote([]LedgerUpsert{ledgerUpsert(bvid, "第一条", now-3600, 600, 0)}, now); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	item, err := GetLedgerItem(bvid)
	if err != nil || item == nil {
		t.Fatalf("get item: %v, %v", item, err)
	}
	if item.State != string(LedgerStateHot) {
		t.Fatalf("state = %q, want hot", item.State)
	}
	if item.FirstSeenAt != now {
		t.Fatalf("first_seen_at = %d, want %d", item.FirstSeenAt, now)
	}

	if err := MarkLedgerEvicted(bvid, "watermark", now+10); err != nil {
		t.Fatalf("evict: %v", err)
	}
	item, _ = GetLedgerItem(bvid)
	if item.State != string(LedgerStateCold) || item.EvictCount != 1 || item.EvictedAt != now+10 {
		t.Fatalf("after evict = %+v", item)
	}

	if err := MarkLedgerRestored(bvid, now+20); err != nil {
		t.Fatalf("restore: %v", err)
	}
	item, _ = GetLedgerItem(bvid)
	if item.State != string(LedgerStateHot) || item.RestoreCount != 1 || item.LastAddAt != now+20 {
		t.Fatalf("after restore = %+v", item)
	}

	// 再次出现在快照里不得重置 first_seen_at，且状态回到 hot。
	if _, _, err := UpsertLedgerFromRemote([]LedgerUpsert{ledgerUpsert(bvid, "改名", now+30, 600, 120)}, now+40); err != nil {
		t.Fatalf("re-upsert: %v", err)
	}
	item, _ = GetLedgerItem(bvid)
	if item.FirstSeenAt != now || item.Title != "改名" || item.Progress != 120 || item.ProgressAt != now+40 {
		t.Fatalf("after re-upsert = %+v", item)
	}
}

func TestClassifyAbsentHot(t *testing.T) {
	resetLedger(t)
	now := time.Now().Unix()
	finishedBvid := ledgerTestPrefix + "1001"
	unknownBvid := ledgerTestPrefix + "1002"
	keptBvid := ledgerTestPrefix + "1003"
	items := []LedgerUpsert{
		ledgerUpsert(finishedBvid, "看完了", now-100, 300, 300),
		ledgerUpsert(unknownBvid, "莫名消失", now-100, 300, 0),
		ledgerUpsert(keptBvid, "还在列表", now-100, 300, 0),
	}
	if _, _, err := UpsertLedgerFromRemote(items, now); err != nil {
		t.Fatalf("seed: %v", err)
	}

	seen := map[string]struct{}{keptBvid: {}}
	counts, err := ClassifyAbsentHot(seen, map[string]bool{finishedBvid: true}, now+5, "run_test")
	if err != nil {
		t.Fatalf("classify: %v", err)
	}
	if counts[string(LedgerStateConsumed)] != 1 || counts[string(LedgerStateRemovedExternal)] != 1 {
		t.Fatalf("counts = %v", counts)
	}
	f, _ := GetLedgerItem(finishedBvid)
	if f.State != string(LedgerStateConsumed) || !f.Finished || f.ConsumedAt == 0 {
		t.Fatalf("finished row = %+v", f)
	}
	u, _ := GetLedgerItem(unknownBvid)
	if u.State != string(LedgerStateRemovedExternal) {
		t.Fatalf("unknown row = %+v", u)
	}
	k, _ := GetLedgerItem(keptBvid)
	if k.State != string(LedgerStateHot) {
		t.Fatalf("kept row = %+v", k)
	}
}

func TestEvictionCandidatesOrderAndGuards(t *testing.T) {
	resetLedger(t)
	now := time.Now().Unix()
	old := now - 10*86400

	rows := []LedgerUpsert{
		ledgerUpsert(ledgerTestPrefix+"2001", "最老未看", old, 600, 0),
		ledgerUpsert(ledgerTestPrefix+"2002", "看完的", old+100, 600, 600),
		ledgerUpsert(ledgerTestPrefix+"2003", "看了一半", old+200, 600, 300),
		ledgerUpsert(ledgerTestPrefix+"2004", "刚加入", now-60, 600, 0),
		ledgerUpsert(ledgerTestPrefix+"2005", "置顶的", old-100, 600, 0),
	}
	if _, _, err := UpsertLedgerFromRemote(rows, now); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := SetLedgerPinned(ledgerTestPrefix+"2005", true, 0, now); err != nil {
		t.Fatalf("pin: %v", err)
	}

	candidates, err := EvictionCandidates(now, 3600, 0, 10)
	if err != nil {
		t.Fatalf("candidates: %v", err)
	}
	order := []string{}
	for _, c := range candidates {
		if len(c.Bvid) >= len(ledgerTestPrefix) && c.Bvid[:len(ledgerTestPrefix)] == ledgerTestPrefix {
			order = append(order, c.Bvid)
		}
	}
	want := []string{
		ledgerTestPrefix + "2002", // 已看完优先
		ledgerTestPrefix + "2003", // 看过一部分次之
		ledgerTestPrefix + "2001", // 最久未动
	}
	if len(order) != len(want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order = %v, want %v", order, want)
		}
	}
}

func TestListLedgerFiltersAndSearch(t *testing.T) {
	resetLedger(t)
	now := time.Now().Unix()
	rows := []LedgerUpsert{
		ledgerUpsert(ledgerTestPrefix+"3001", "SQLite 深入浅出", now-300, 600, 0),
		ledgerUpsert(ledgerTestPrefix+"3002", "Go 并发模式", now-200, 900, 0),
		ledgerUpsert(ledgerTestPrefix+"3003", "前端性能优化", now-100, 300, 0),
	}
	if _, _, err := UpsertLedgerFromRemote(rows, now); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := MarkLedgerEvicted(ledgerTestPrefix+"3002", "watermark", now); err != nil {
		t.Fatalf("evict: %v", err)
	}
	if err := SetLedgerMeta(ledgerTestPrefix+"3003", "前端,性能", "周五看", now); err != nil {
		t.Fatalf("meta: %v", err)
	}

	got, total, err := ListLedger(LedgerQuery{States: []string{"cold"}, Size: 10})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 1 || len(got) != 1 || got[0].Bvid != ledgerTestPrefix+"3002" {
		t.Fatalf("cold list = %v total=%d", got, total)
	}

	got, total, err = ListLedger(LedgerQuery{Keyword: "性能", Size: 10})
	if err != nil || total != 1 || got[0].Bvid != ledgerTestPrefix+"3003" {
		t.Fatalf("keyword list = %v total=%d err=%v", got, total, err)
	}

	// 标签也要能命中，否则冷库找不回自己标注过的内容。
	got, total, err = ListLedger(LedgerQuery{Keyword: "前端", Size: 10})
	if err != nil || total != 1 {
		t.Fatalf("tag search total=%d err=%v", total, err)
	}

	got, total, err = ListLedger(LedgerQuery{Keyword: "%", Size: 10})
	if err != nil {
		t.Fatalf("wildcard search: %v", err)
	}
	if total != 0 {
		t.Fatalf("escaped wildcard should match nothing, got %d", total)
	}
}
