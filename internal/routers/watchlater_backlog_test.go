package routers

// watchlater_backlog_test.go drives the 稍后再看冷库 handlers (watchlater_backlog.go)
// offline. The suite config has an empty SESSDATA, so every handler that needs
// the Bilibili API must short-circuit before any request is attempted; the
// scheduled entry point additionally has to report "skipped" instead of an
// error so a default-enabled task does not write a failure row every interval.
// Seeded bvids use the BVwb prefix and never collide with other fixtures.

import (
	"net/url"
	"testing"

	"bilibili-history-go/internal/database"
)

const (
	wbColdBvid  = "BVwb0000001"
	wbHotBvid   = "BVwb0000002"
	wbPinnedBvi = "BVwb0000003"
)

func seedWbLedger(t *testing.T) {
	t.Helper()
	if now := database.GetWatchLaterDB(); now == nil {
		t.Fatal("watchlater database not available")
	}
	rows := []struct {
		u      database.LedgerUpsert
		state  database.LedgerState
		reason string
	}{
		{
			database.LedgerUpsert{Bvid: wbColdBvid, Aid: 20330001, Title: "冷库里的旧视频 推荐算法", OwnerName: "老王", Duration: 600, Tid: 21},
			database.LedgerStateCold, "evicted",
		},
		{
			database.LedgerUpsert{Bvid: wbHotBvid, Aid: 20330002, Title: "热区里的新视频 Go 并发", OwnerName: "小李", Duration: 300, Tid: 188},
			database.LedgerStateHot, "seen_remote",
		},
		{
			database.LedgerUpsert{Bvid: wbPinnedBvi, Aid: 20330003, Title: "置顶保留的教程", OwnerName: "小张", Duration: 120},
			database.LedgerStateCold, "evicted",
		},
	}
	for _, r := range rows {
		if _, err := database.InsertLedgerItem(r.u, r.state, r.reason, 1700000000); err != nil {
			t.Fatalf("seed %s: %v", r.u.Bvid, err)
		}
	}
}

// TestWatchLaterBacklogSyncSkipsWithoutCredentials pins the scheduler contract:
// the default-enabled 稍后再看库存维护 task calls this endpoint on an interval,
// so an unconfigured login must be a benign skip, not an error.
func TestWatchLaterBacklogSyncSkipsWithoutCredentials(t *testing.T) {
	e := newAPI(t, RegisterFavoriteRoutes)

	resp := expectStatus(t, e, "POST", "/api/watchlater/backlog/sync/wait", "", 200, "success")
	data := resp.dataMap(t)
	if data["skipped"] != true {
		t.Fatalf("data.skipped = %#v, want true (data=%#v)", data["skipped"], data)
	}
	if msg, _ := data["message"].(string); msg == "" {
		t.Error("skipped response must explain why it did nothing")
	}
}

// TestWatchLaterBacklogRemoteEndpointsNeedCredentials covers the handlers that
// genuinely require a logged-in session.
func TestWatchLaterBacklogRemoteEndpointsNeedCredentials(t *testing.T) {
	e := newAPI(t, RegisterFavoriteRoutes)

	cases := []struct{ path, body string }{
		{"/api/watchlater/backlog/restore", `{"bvids":["` + wbColdBvid + `"]}`},
		{"/api/watchlater/backlog/evict", `{"bvids":["` + wbHotBvid + `"]}`},
		{"/api/watchlater/backlog/consume", `{"bvids":["` + wbHotBvid + `"]}`},
		{"/api/watchlater/backlog/import", `{"text":"https://www.bilibili.com/video/` + wbColdBvid + `"}`},
		{"/api/watchlater/backlog/maintain", `{}`},
		{"/api/watchlater/backlog/maintain/wait", `{}`},
	}
	for _, c := range cases {
		resp := expectStatus(t, e, "POST", c.path, c.body, 200, "error")
		expectMessage(t, resp, "未配置 SESSDATA，无法访问 B 站稍后再看")
	}
}

// TestWatchLaterBacklogPinMetaAreLocalOnly: pin/note editing must keep working
// without a session because it only touches the local ledger.
func TestWatchLaterBacklogPinMetaAreLocalOnly(t *testing.T) {
	seedWbLedger(t)
	e := newAPI(t, RegisterFavoriteRoutes)

	resp := expectStatus(t, e, "POST", "/api/watchlater/backlog/pin",
		`{"bvid":"`+wbPinnedBvi+`","pinned":true,"priority":10}`, 200, "success")
	if d := resp.dataMap(t); d["pinned"] != true {
		t.Fatalf("pin response = %#v", d)
	}
	item, err := database.GetLedgerItem(wbPinnedBvi)
	if err != nil || item == nil {
		t.Fatalf("ledger item after pin: %v / %#v", err, item)
	}
	if !item.Pinned || item.Priority != 10 {
		t.Errorf("pin not persisted: pinned=%v priority=%d", item.Pinned, item.Priority)
	}

	expectStatus(t, e, "POST", "/api/watchlater/backlog/meta",
		`{"bvid":"`+wbColdBvid+`","tags":"算法,教程","note":"周末看"}`, 200, "success")
	item, err = database.GetLedgerItem(wbColdBvid)
	if err != nil || item == nil {
		t.Fatalf("ledger item after meta: %v / %#v", err, item)
	}
	if item.Tags != "算法,教程" || item.Note != "周末看" {
		t.Errorf("meta not persisted: tags=%q note=%q", item.Tags, item.Note)
	}

	// Unknown bvid is a normal business error, not a panic.
	resp = expectStatus(t, e, "POST", "/api/watchlater/backlog/pin",
		`{"bvid":"BVwb9999999","pinned":true}`, 200, "error")
	expectMessage(t, resp, "台账中没有该视频")
	expectStatus(t, e, "POST", "/api/watchlater/backlog/pin", ``, 200, "error")
}

// TestWatchLaterBacklogListFiltersAndStats exercises the read paths: LIKE search
// with an escaped wildcard, state filtering, pagination and the counters used by
// the capacity strip.
func TestWatchLaterBacklogListFiltersAndStats(t *testing.T) {
	seedWbLedger(t)
	e := newAPI(t, RegisterFavoriteRoutes)

	resp := expectStatus(t, e, "GET", "/api/watchlater/backlog?state=cold&size=50", "", 200, "success")
	data := resp.dataMap(t)
	list, ok := data["list"].([]interface{})
	if !ok {
		t.Fatalf("list = %#v", data["list"])
	}
	if len(list) < 2 {
		t.Errorf("cold list len = %d, want at least 2", len(list))
	}
	for _, raw := range list {
		row := raw.(map[string]interface{})
		if row["state"] != "cold" {
			t.Errorf("state filter leaked a %v row", row["state"])
		}
		bvid, _ := row["bvid"].(string)
		if bvid == "" || row["link"] == "" {
			t.Errorf("row missing bvid/link: %#v", row)
		}
	}

	// Keyword search hits title, tags and note.
	for keyword, wantBvid := range map[string]string{
		"并发":  wbHotBvid,
		"周末看": wbColdBvid,
		"教程":  wbPinnedBvi,
	} {
		resp := expectStatus(t, e, "GET", "/api/watchlater/backlog?keyword="+url.QueryEscape(keyword), "", 200, "success")
		found := false
		for _, raw := range resp.dataMap(t)["list"].([]interface{}) {
			if raw.(map[string]interface{})["bvid"] == wantBvid {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("keyword %q did not return %s", keyword, wantBvid)
		}
	}

	// A bare "%" must be treated as a literal, not a wildcard.
	resp = expectStatus(t, e, "GET", "/api/watchlater/backlog?keyword=%25", "", 200, "success")
	if n := len(resp.dataMap(t)["list"].([]interface{})); n != 0 {
		t.Errorf("literal %% matched %d rows, want 0", n)
	}

	stats := expectStatus(t, e, "GET", "/api/watchlater/backlog/stats", "", 200, "success").dataMap(t)
	counts, ok := stats["counts"].(map[string]interface{})
	if !ok {
		t.Fatalf("stats.counts = %#v", stats["counts"])
	}
	if stats["capacity"] != float64(1000) {
		t.Errorf("capacity = %#v, want 1000", stats["capacity"])
	}
	if total, _ := stats["total"].(float64); total < 3 {
		t.Errorf("stats.total = %#v, want at least 3", stats["total"])
	}
	if hot, _ := stats["hot_count"].(float64); hot < 1 {
		t.Errorf("stats.hot_count = %#v, want at least 1", stats["hot_count"])
	}
	if cold, _ := counts["cold"].(float64); cold < 2 {
		t.Errorf("counts.cold = %#v, want at least 2", counts["cold"])
	}
}

// TestWatchLaterBacklogEventsRequiresBvid covers the audit-trail reader.
func TestWatchLaterBacklogEventsRequiresBvid(t *testing.T) {
	e := newAPI(t, RegisterFavoriteRoutes)

	expectStatus(t, e, "GET", "/api/watchlater/backlog/events", "", 200, "error")
	resp := expectStatus(t, e, "GET", "/api/watchlater/backlog/events?bvid="+wbColdBvid, "", 200, "success")
	if _, ok := resp.dataMap(t)["list"].([]interface{}); !ok {
		t.Errorf("events payload = %s", string(resp.Data))
	}
}
