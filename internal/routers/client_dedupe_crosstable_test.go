package routers

import (
	"fmt"
	"testing"
	"time"
)

// A single bvid can live in two year tables (re-watched across New Year). The
// newest session wins globally, and paging with dedupe must emit that bvid
// exactly once. The earlier per-table ROW_NUMBER collapsed repeat sessions only
// inside each table, so the older year's session resurfaced on a later page.
func TestClientHistoryDedupeSameBvidAcrossYearTables(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)
	base := time.Date(2009, time.June, 12, 10, 0, 0, 0, time.Local).Unix()
	kw := `"keyword":"BVclientZZ"`
	bvid := clientBvid("ZZ")

	// Newer year: the winning session, a collapsed older session, and fillers
	// that push the older year's duplicate past the first page.
	insertClientRow(t, bvid, base, 10, 600, "video")
	insertClientRow(t, bvid, base-1, 10, 600, "video")
	insertClientRow(t, clientBvid("ZZA"), base-2, 10, 600, "video")
	insertClientRow(t, clientBvid("ZZB"), base-3, 10, 600, "video")

	// Older year: the same bvid with an older session, plus fillers.
	for _, row := range []struct {
		bvid string
		at   int64
	}{
		{bvid, base - 100},
		{clientBvid("ZZC"), base - 101},
		{clientBvid("ZZD"), base - 102},
	} {
		insertHistory(t, 2008, map[string]interface{}{
			"bvid": row.bvid, "title": "客户端样本 " + row.bvid, "author_name": "样本UP",
			"author_mid": int64(900001), "view_at": row.at, "progress": 10,
			"duration": 600, "business": "video",
		})
	}

	seen := map[string]int{}
	prevView := int64(1 << 62)
	var prevBvid string
	var cursor int64
	var cursorBvid string
	for page := 0; page < 50; page++ {
		body := fmt.Sprintf(`{"limit":2,"dedupe":true,"cursor":%d,"cursor_bvid":%q,%s}`, cursor, cursorBvid, kw)
		if cursor == 0 {
			body = fmt.Sprintf(`{"limit":2,"dedupe":true,%s}`, kw)
		}
		resp := expectStatus(t, e, "POST", "/api/client/history", body, 200, "success")
		data := resp.dataMap(t)
		records := dataArray(t, data["records"])
		if len(records) == 0 {
			break
		}
		for _, raw := range records {
			m := raw.(map[string]interface{})
			b := m["bvid"].(string)
			seen[b]++
			v := int64(m["view_at"].(float64))
			if v > prevView || (v == prevView && b <= prevBvid) {
				t.Errorf("page %d: cursor not monotonic: (%d,%s) after (%d,%s)", page, v, b, prevView, prevBvid)
			}
			prevView, prevBvid = v, b
		}
		next := int64(data["next"].(float64))
		if next == 0 {
			break
		}
		cursor = next
		cursorBvid = data["next_bvid"].(string)
	}

	if seen[bvid] != 1 {
		t.Fatalf("bvid %s appeared %d times across pages, want exactly 1 (newest session wins): %v", bvid, seen[bvid], seen)
	}
	if len(seen) != 5 {
		t.Fatalf("unique bvids = %d, want 5: %v", len(seen), seen)
	}
}

// Large-scale version of the cross-table case: every bvid lives in both year
// tables, with the older session interleaved across many pages. This mirrors
// production (265 duplicate rows from bvids re-watched across New Year) and
// asserts all three paging invariants at once at a realistic shape.
func TestClientHistoryDedupeCrossTableAtScale(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)
	conn := db(t)

	const (
		count    = 3000
		seedYear = 2009
		oldYear  = 2008
	)
	for _, year := range []int{seedYear, oldYear} {
		ensureYear(t, year)
	}
	base := time.Date(2009, time.June, 12, 10, 0, 0, 0, time.Local).Unix()

	insertStmt := fmt.Sprintf(`INSERT OR REPLACE INTO bilibili_history_%%d
		(bvid, title, long_title, business, view_at, progress, duration, author_name, author_mid, oid, cid, dt)
		VALUES (?, ?, ?, 'video', ?, 10, 600, '样本UP', 900001, ?, ?, ?)`)
	tx, err := conn.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	want := map[string]bool{}
	for i := 0; i < count; i++ {
		bvid := fmt.Sprintf("BVxTbl%05d", i)
		want[bvid] = true
		// Newer year: the winning session, clustered into a few seconds.
		newAt := base - int64(i%50)
		stN, _ := tx.Prepare(fmt.Sprintf(insertStmt, seedYear))
		if _, err := stN.Exec(bvid, "跨表 "+bvid, "跨表 "+bvid, newAt, i*10, i*100, newAt); err != nil {
			t.Fatal(err)
		}
		stN.Close()
		// Older year: the SAME bvid, older session scattered across the range
		// the cursor will walk. Per-table dedupe alone lets these resurface.
		oldAt := base - 1000 - int64(i%900)
		stO, _ := tx.Prepare(fmt.Sprintf(insertStmt, oldYear))
		if _, err := stO.Exec(bvid, "跨表 "+bvid, "跨表 "+bvid, oldAt, i*10, i*100, oldAt); err != nil {
			t.Fatal(err)
		}
		stO.Close()
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	kw := `"keyword":"BVxTbl"`
	var cursor int64
	var cursorBvid string
	counts := map[string]int{}
	prevView := int64(1 << 62)
	var prevBvid string
	pages := 0
	for page := 0; page < 500; page++ {
		body := fmt.Sprintf(`{"limit":100,"dedupe":true,"cursor":%d,"cursor_bvid":%q,%s}`, cursor, cursorBvid, kw)
		if cursor == 0 {
			body = fmt.Sprintf(`{"limit":100,"dedupe":true,%s}`, kw)
		}
		resp := expectStatus(t, e, "POST", "/api/client/history", body, 200, "success")
		data := resp.dataMap(t)
		records := dataArray(t, data["records"])
		if len(records) == 0 {
			break
		}
		pages++
		for _, raw := range records {
			m := raw.(map[string]interface{})
			b := m["bvid"].(string)
			counts[b]++
			v := int64(m["view_at"].(float64))
			if v > prevView || (v == prevView && b <= prevBvid) {
				t.Fatalf("page %d: cursor not monotonic: (%d,%s) after (%d,%s)", page, v, b, prevView, prevBvid)
			}
			prevView, prevBvid = v, b
		}
		next := int64(data["next"].(float64))
		if next == 0 {
			break
		}
		cursor = next
		cursorBvid = data["next_bvid"].(string)
	}
	if len(counts) != len(want) {
		t.Fatalf("coverage: got %d unique bvids, want %d", len(counts), len(want))
	}
	dups := 0
	for b, n := range counts {
		if n != 1 {
			dups++
			if dups <= 5 {
				t.Errorf("bvid %s appeared %d times", b, n)
			}
		}
	}
	if dups > 0 {
		t.Fatalf("%d bvids appeared more than once across pages", dups)
	}
	for b := range want {
		if counts[b] != 1 {
			t.Fatalf("bvid %s missing", b)
		}
	}
	t.Logf("cross-table scale OK: %d bvids in 2 year tables, %d pages, no dups, monotonic", len(counts), pages)
}
