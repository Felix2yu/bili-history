package routers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bilibili-history-go/internal/database"
	"bilibili-history-go/internal/models"
)

// yearClient is this file's private history namespace, so the archive and
// summary queries have a deterministic scope. The 继续观看 fixtures also live
// here but carry 2026 view_at values: that query reads every year table and
// ranks by view_at, so they must sit above the other suites' older rows. The
// archive test scopes itself with a keyword instead of a second table, because
// adding a newer table would change what "the latest year" means for every
// other suite.
const yearClient = 2009

func clientBvid(suffix string) string { return "BVclient" + suffix }

// insertClientRow seeds one archive row. bvid must be unique per
// (bvid, view_at) pair because insertHistory is idempotent on that key.
func insertClientRow(t *testing.T, bvid string, at int64, progress, duration int, business string) {
	t.Helper()
	insertHistory(t, yearClient, map[string]interface{}{
		"bvid":        bvid,
		"title":       "客户端样本 " + bvid,
		"author_name": "样本UP",
		"author_mid":  int64(900001),
		"view_at":     at,
		"progress":    progress,
		"duration":    duration,
		"business":    business,
	})
}

func TestClientRecentSkipsFinishedAndDedupes(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)

	newest := time.Date(2026, time.November, 20, 21, 0, 0, 0, time.Local).Unix()
	older := newest - 3600
	oldest := newest - 7200
	// Two sessions of the same video: the queue must offer it once, at the
	// latest position, not twice at two positions.
	insertClientRow(t, clientBvid("A"), newest, 120, 600, "video")
	insertClientRow(t, clientBvid("A"), oldest, 60, 600, "video")
	// Finished: progress equal to the duration.
	insertClientRow(t, clientBvid("B"), older, 600, 600, "video")
	// -1 is Bilibili's "watched to the end" marker.
	insertClientRow(t, clientBvid("C"), older, -1, 600, "video")
	// A live room has no playable position and must never enter the queue.
	insertClientRow(t, clientBvid("L"), older, 30, 0, "live")

	resp := expectStatus(t, e, "POST", "/api/client/recent", `{"limit":50}`, 200, "success")
	records := dataArray(t, resp.dataMap(t)["records"])

	var found map[string]interface{}
	for _, raw := range records {
		item, ok := raw.(map[string]interface{})
		if !ok {
			t.Fatalf("record = %T, want object", raw)
		}
		if item["bvid"] == clientBvid("A") {
			if found != nil {
				t.Fatalf("继续观看 listed the same video twice: %s", resp.Data)
			}
			found = item
		}
		if item["bvid"] == clientBvid("B") || item["bvid"] == clientBvid("C") || item["bvid"] == clientBvid("L") {
			t.Fatalf("finished or live video %v entered the queue", item["bvid"])
		}
	}
	if found == nil {
		t.Fatalf("unfinished video missing from 继续观看: %s", resp.Data)
	}
	if got := int(found["progress"].(float64)); got != 120 {
		t.Fatalf("progress = %d, want the newest session's 120", got)
	}
	if found["finished"] != false {
		t.Fatalf("finished = %v, want false", found["finished"])
	}
}

// Rows sharing one second must not make the candidate window at the LIMIT
// boundary nondeterministic: the SQL order and the Go tie-breaker must agree.
func TestClientRecentSameSecondTieBreaker(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)
	at := time.Now().Add(2 * time.Hour).Unix()
	small := clientBvid("T1")
	large := clientBvid("T2")
	insertClientRow(t, large, at, 30, 600, "video")
	insertClientRow(t, small, at, 30, 600, "video")

	for i := 0; i < 3; i++ {
		resp := expectStatus(t, e, "POST", "/api/client/recent", `{"limit":1}`, 200, "success")
		records := dataArray(t, resp.dataMap(t)["records"])
		if len(records) != 1 {
			t.Fatalf("run %d: 继续观看 = %d records, want 1", i, len(records))
		}
		if got := records[0].(map[string]interface{})["bvid"]; got != small {
			t.Fatalf("run %d: first bvid = %v, want %s (deterministic tie-break)", i, got, small)
		}
	}
}

func TestClientHistoryCursorPages(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)

	base := time.Date(2009, time.May, 12, 20, 0, 0, 0, time.Local).Unix()
	insertClientRow(t, clientBvid("H1"), base, 10, 600, "video")
	insertClientRow(t, clientBvid("H2"), base-100, 20, 600, "video")
	insertClientRow(t, clientBvid("H3"), base-200, 30, 600, "video")

	// The keyword scopes the page to this suite's rows: the table is shared with
	// the 继续观看 fixtures above (2026 timestamps) and with other suites.
	first := expectStatus(t, e, "POST", "/api/client/history", `{"limit":2,"year":2009,"keyword":"BVclientH"}`, 200, "success")
	firstData := first.dataMap(t)
	firstRecords := dataArray(t, firstData["records"])
	if len(firstRecords) != 2 {
		t.Fatalf("first page = %d records, want 2: %s", len(firstRecords), first.Data)
	}
	firstTop := firstRecords[0].(map[string]interface{})
	next := int64(firstData["next"].(float64))
	if next == 0 {
		t.Fatal("next = 0 on a full page; the client would stop early")
	}
	if firstTop["bvid"] != clientBvid("H1") {
		t.Fatalf("first record = %v, want the newest bvid", firstTop["bvid"])
	}

	// The cursor is the previous page's last view_at, so the page boundary does
	// not move even if a new row arrives at the top meanwhile.
	body := fmt.Sprintf(`{"limit":2,"year":2009,"keyword":"BVclientH","cursor":%d}`, next)
	second := expectStatus(t, e, "POST", "/api/client/history", body, 200, "success")
	secondData := second.dataMap(t)
	secondRecords := dataArray(t, secondData["records"])
	if len(secondRecords) != 1 {
		t.Fatalf("second page = %d records, want 1: %s", len(secondRecords), second.Data)
	}
	if bvid := secondRecords[0].(map[string]interface{})["bvid"]; bvid != clientBvid("H3") {
		t.Fatalf("second page record = %v, want the oldest bvid", bvid)
	}
	if got := int64(secondData["next"].(float64)); got != 0 {
		t.Fatalf("next = %d on a partial page, want 0", got)
	}
}

func TestClientHistoryDedupeAndCompositeCursor(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)
	base := time.Date(2009, time.March, 8, 10, 0, 0, 0, time.Local).Unix()

	// Two sessions of one bvid at different times, plus three distinct bvids
	// sharing one second: a view_at-only cursor would skip rows at that boundary.
	insertClientRow(t, clientBvid("D1"), base-100, 10, 600, "video")
	insertClientRow(t, clientBvid("D1"), base, 20, 600, "video")
	insertClientRow(t, clientBvid("D2"), base, 30, 600, "video")
	insertClientRow(t, clientBvid("D3"), base, 40, 600, "video")
	insertClientRow(t, clientBvid("D4"), base, 50, 600, "video")
	kw := `"keyword":"BVclientD"`

	// Without dedupe every session is listed (5 rows: D1 twice + D2..D4).
	resp := expectStatus(t, e, "POST", "/api/client/history",
		`{"limit":10,"year":2009,`+kw+`}`, 200, "success")
	if n := len(dataArray(t, resp.dataMap(t)["records"])); n != 5 {
		t.Fatalf("all sessions = %d, want 5", n)
	}

	// With dedupe the newest session of D1 wins and only 4 rows remain.
	resp = expectStatus(t, e, "POST", "/api/client/history",
		`{"limit":10,"year":2009,"dedupe":true,`+kw+`}`, 200, "success")
	records := dataArray(t, resp.dataMap(t)["records"])
	if len(records) != 4 {
		t.Fatalf("deduped = %d, want 4", len(records))
	}

	// Walk two pages using the composite cursor; all three bvids appear once.
	first := expectStatus(t, e, "POST", "/api/client/history",
		`{"limit":2,"year":2009,"dedupe":true,`+kw+`}`, 200, "success")
	firstData := first.dataMap(t)
	seen := map[string]bool{}
	for _, raw := range dataArray(t, firstData["records"]) {
		seen[raw.(map[string]interface{})["bvid"].(string)] = true
	}
	next := int64(firstData["next"].(float64))
	nextBvid := firstData["next_bvid"].(string)
	if next == 0 || nextBvid == "" {
		t.Fatalf("composite next = (%d,%q), want both set", next, nextBvid)
	}
	body := fmt.Sprintf(`{"limit":2,"year":2009,"dedupe":true,"cursor":%d,"cursor_bvid":%q,%s}`,
		next, nextBvid, kw)
	second := expectStatus(t, e, "POST", "/api/client/history", body, 200, "success")
	for _, raw := range dataArray(t, second.dataMap(t)["records"]) {
		seen[raw.(map[string]interface{})["bvid"].(string)] = true
	}
	if len(seen) != 4 {
		t.Fatalf("paged bvids = %v, want all 4 with no loss or repeat", seen)
	}
}

// Repeated sessions of one bvid collapse before paging, so a full page can be
// reached from more raw rows than the limit and paging must still continue.
func TestClientHistoryDedupeFullPageStillPages(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)
	base := time.Date(2009, time.March, 9, 10, 0, 0, 0, time.Local).Unix()
	old := clientBvid("Q1")
	mid := clientBvid("Q2")
	older := clientBvid("Q3")
	for i := int64(0); i < 3; i++ {
		insertClientRow(t, old, base-i, 10, 600, "video")
	}
	insertClientRow(t, mid, base-3, 10, 600, "video")
	insertClientRow(t, older, base-4, 10, 600, "video")
	kw := `"keyword":"BVclientQ"`

	first := expectStatus(t, e, "POST", "/api/client/history",
		`{"limit":2,"year":2009,"dedupe":true,`+kw+`}`, 200, "success")
	firstData := first.dataMap(t)
	if n := len(dataArray(t, firstData["records"])); n != 2 {
		t.Fatalf("deduped first page = %d records, want 2: %s", n, first.Data)
	}
	next := int64(firstData["next"].(float64))
	nextBvid := firstData["next_bvid"].(string)
	if next == 0 || nextBvid == "" {
		t.Fatalf("deduped full page next = (%d,%q), want both set", next, nextBvid)
	}

	body := fmt.Sprintf(`{"limit":2,"year":2009,"dedupe":true,"cursor":%d,"cursor_bvid":%q,%s}`,
		next, nextBvid, kw)
	second := expectStatus(t, e, "POST", "/api/client/history", body, 200, "success")
	seen := map[string]bool{}
	counts := map[string]int{}
	for _, raw := range append(dataArray(t, firstData["records"]), dataArray(t, second.dataMap(t)["records"])...) {
		bvid := raw.(map[string]interface{})["bvid"].(string)
		seen[bvid] = true
		counts[bvid]++
	}
	if len(seen) != 3 || !seen[old] || !seen[mid] || !seen[older] {
		t.Fatalf("paged deduped bvids = %v, want Q1/Q2/Q3", seen)
	}
	for b, n := range counts {
		if n != 1 {
			t.Fatalf("bvid %s appeared %d times, want 1", b, n)
		}
	}
}

// With global dedupe the cursor is the last displayed row, and paging still
// reaches older-year rows without skipping them.
func TestClientHistoryDedupeCursorFromPageNotRawTail(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)
	base := time.Date(2009, time.June, 12, 10, 0, 0, 0, time.Local).Unix()
	kw := `"keyword":"BVclientP"`
	oldest := clientBvid("P3")
	// Two year tables: the 2009 table supplies the whole first page (P1/P2),
	// while the 2008 table's tail is far older. The pre-dedupe raw window thus
	// ends at P3, but the page must continue from P2 -- not jump to P3.
	insertClientRow(t, clientBvid("P1"), base, 10, 600, "video")
	insertClientRow(t, clientBvid("P2"), base-10, 10, 600, "video")
	insertHistory(t, 2008, map[string]interface{}{
		"bvid": oldest, "title": "客户端样本 " + oldest, "author_name": "样本UP",
		"author_mid": int64(900001), "view_at": base - 20, "progress": 10,
		"duration": 600, "business": "video",
	})

	first := expectStatus(t, e, "POST", "/api/client/history",
		`{"limit":2,"dedupe":true,`+kw+`}`, 200, "success")
	firstData := first.dataMap(t)
	firstRecords := dataArray(t, firstData["records"])
	if len(firstRecords) != 2 {
		t.Fatalf("first page = %d records, want 2: %s", len(firstRecords), first.Data)
	}
	next := int64(firstData["next"].(float64))
	if next != base-10 {
		t.Fatalf("next = %d, want displayed page tail %d", next, base-10)
	}

	body := fmt.Sprintf(`{"limit":2,"dedupe":true,"cursor":%d,%s}`, next, kw)
	second := expectStatus(t, e, "POST", "/api/client/history", body, 200, "success")
	seen := map[string]int{}
	for _, raw := range append(dataArray(t, firstData["records"]), dataArray(t, second.dataMap(t)["records"])...) {
		seen[raw.(map[string]interface{})["bvid"].(string)]++
	}
	if len(seen) != 3 || seen[oldest] != 1 {
		t.Fatalf("paged deduped bvids = %v, want P1/P2/P3 each once (no skip, no repeat)", seen)
	}
}

// A bvid with several sessions in the newer year must appear once, and older
// year rows must still be reachable. Global dedupe keeps the cursor in the
// deduplicated order so neither repeats nor skips occur.
func TestClientHistoryDedupeDoesNotSkipNewerYear(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)
	base := time.Date(2009, time.June, 12, 10, 0, 0, 0, time.Local).Unix()
	kw := `"keyword":"BVclientS"`
	// Newer year (2009): two sessions of S1 plus S2/S3 -- four raw rows, but
	// dedupe collapses S1 so only three unique rows survive.
	insertClientRow(t, clientBvid("S1"), base, 10, 600, "video")
	insertClientRow(t, clientBvid("S1"), base-1, 10, 600, "video")
	insertClientRow(t, clientBvid("S2"), base-2, 10, 600, "video")
	insertClientRow(t, clientBvid("S3"), base-3, 10, 600, "video")
	// Older year (2008): one row that would fill the dedupe-shortened page.
	insertHistory(t, 2008, map[string]interface{}{
		"bvid": clientBvid("S4"), "title": "客户端样本 " + clientBvid("S4"), "author_name": "样本UP",
		"author_mid": int64(900001), "view_at": base - 100, "progress": 10,
		"duration": 600, "business": "video",
	})

	// Global dedupe collapses S1's two sessions, so the newer year has three
	// unique rows (S1/S2/S3). limit=3 returns all three; the cursor is S3 and
	// never falls into the older year (S4 at base-100).
	first := expectStatus(t, e, "POST", "/api/client/history",
		`{"limit":3,"dedupe":true,`+kw+`}`, 200, "success")
	firstData := first.dataMap(t)
	next := int64(firstData["next"].(float64))
	if next != base-3 {
		t.Fatalf("next = %d, want deduped page tail S3 at %d", next, base-3)
	}
	if nb := firstData["next_bvid"].(string); nb != clientBvid("S3") {
		t.Fatalf("next_bvid = %s, want %s", nb, clientBvid("S3"))
	}

	// The older year's row is reachable on the following page, exactly once.
	body := fmt.Sprintf(`{"limit":3,"dedupe":true,"cursor":%d,%s}`, next, kw)
	second := expectStatus(t, e, "POST", "/api/client/history", body, 200, "success")
	records := dataArray(t, second.dataMap(t)["records"])
	if len(records) != 1 || records[0].(map[string]interface{})["bvid"] != clientBvid("S4") {
		t.Fatalf("second page = %v, want only older-year S4", records)
	}
}

// Cross-year paging must visit every unique bvid even when the newer year has
// repeated sessions that dedupe collapses. A cursor taken from the displayed
// tail would jump into the older year and skip the rest of the newer one.
func TestClientHistoryCrossYearFullCoverage(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)
	base := time.Date(2009, time.June, 12, 10, 0, 0, 0, time.Local).Unix()
	kw := `"keyword":"BVclientX"`

	want := map[string]bool{}
	// Newer year: 8 unique bvids, each with 2 sessions (raw 16 rows, dedupe 8).
	for i := 0; i < 8; i++ {
		bvid := clientBvid(fmt.Sprintf("X%02d", i))
		want[bvid] = true
		insertClientRow(t, bvid, base-int64(i)*2, 10, 600, "video")
		insertClientRow(t, bvid, base-int64(i)*2-1, 10, 600, "video")
	}
	// Older year: 5 more unique bvids.
	for i := 0; i < 5; i++ {
		bvid := clientBvid(fmt.Sprintf("X%02d", i+8))
		want[bvid] = true
		insertHistory(t, 2008, map[string]interface{}{
			"bvid": bvid, "title": "客户端样本 " + bvid, "author_name": "样本UP",
			"author_mid": int64(900001), "view_at": base - 100 - int64(i),
			"progress": 10, "duration": 600, "business": "video",
		})
	}

	var cursor int64
	var cursorBvid string
	seen := map[string]bool{}
	for page := 0; page < 100; page++ {
		body := fmt.Sprintf(`{"limit":4,"dedupe":true,"cursor":%d,%s}`, cursor, kw)
		if cursorBvid != "" {
			body = fmt.Sprintf(`{"limit":4,"dedupe":true,"cursor":%d,"cursor_bvid":%q,%s}`, cursor, cursorBvid, kw)
		}
		resp := expectStatus(t, e, "POST", "/api/client/history", body, 200, "success")
		data := resp.dataMap(t)
		records := dataArray(t, data["records"])
		for _, raw := range records {
			seen[raw.(map[string]interface{})["bvid"].(string)] = true
		}
		if len(records) == 0 {
			break
		}
		next := int64(data["next"].(float64))
		if next == 0 {
			break
		}
		cursor = next
		cursorBvid = data["next_bvid"].(string)
	}
	if len(seen) != len(want) {
		t.Fatalf("cross-year coverage = %d unique bvids, want %d; missing=%v", len(seen), len(want), missingBvids(want, seen))
	}
}

func missingBvids(want, seen map[string]bool) []string {
	var missing []string
	for b := range want {
		if !seen[b] {
			missing = append(missing, b)
		}
	}
	return missing
}

func TestClientGETCacheSendsETagAnd304(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)

	firstReq := httptest.NewRequest("GET", "/api/client/summary?year=2009", nil)
	first := httptest.NewRecorder()
	e.ServeHTTP(first, firstReq)
	if first.Code != http.StatusOK {
		t.Fatalf("first summary = %d, want 200", first.Code)
	}
	etag := first.Header().Get("ETag")
	if etag == "" {
		t.Fatalf("first summary has no ETag: %v", first.Header())
	}
	if cache := first.Header().Get("Cache-Control"); cache == "" {
		t.Fatal("first summary has no Cache-Control")
	}

	secondReq := httptest.NewRequest("GET", "/api/client/summary?year=2009", nil)
	secondReq.Header.Set("If-None-Match", etag)
	second := httptest.NewRecorder()
	e.ServeHTTP(second, secondReq)
	if second.Code != http.StatusNotModified {
		t.Fatalf("conditional summary = %d, want 304: %s", second.Code, second.Body.String())
	}
	if second.Body.Len() != 0 {
		t.Fatalf("304 body = %q, want empty", second.Body.String())
	}
}

func TestClientHistoryKeywordAndValidation(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)

	at := time.Date(2009, time.June, 1, 9, 0, 0, 0, time.Local).Unix()
	insertClientRow(t, clientBvid("K1"), at, 10, 600, "video")

	resp := expectStatus(t, e, "POST", "/api/client/history", `{"keyword":"BVclientK1"}`, 200, "success")
	if n := len(dataArray(t, resp.dataMap(t)["records"])); n != 1 {
		t.Fatalf("keyword search = %d records, want 1", n)
	}
	resp = expectStatus(t, e, "POST", "/api/client/history", `{"keyword":"没有这个标题"}`, 200, "success")
	if n := len(dataArray(t, resp.dataMap(t)["records"])); n != 0 {
		t.Fatalf("unmatched keyword = %d records, want 0", n)
	}

	expectCode(t, e, "POST", "/api/client/history", `{"cursor":-1}`, 400)
	expectCode(t, e, "POST", "/api/client/history", `{"year":1600}`, 400)
	expectCode(t, e, "POST", "/api/client/history", `{bad`, 400)
}

func TestClientHistoryPartitionAndDurationFilters(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)
	base := time.Date(2009, time.September, 1, 12, 0, 0, 0, time.Local).Unix()
	for i, duration := range []int{0, 1, 300, 301, 1200, 1201, 3600, 3601} {
		insertHistory(t, yearClient, map[string]interface{}{
			"bvid": clientBvid(fmt.Sprintf("F%d", i)), "title": "客户端样本 " + clientBvid(fmt.Sprintf("F%d", i)), "view_at": base - int64(i*10),
			"duration": duration, "main_category": "知识", "tag_name": "科普",
		})
	}
	insertHistory(t, yearClient, map[string]interface{}{
		"bvid": clientBvid("Fother"), "view_at": base - 100,
		"duration": 600, "main_category": "知识", "tag_name": "人文历史",
	})
	insertHistory(t, yearClient, map[string]interface{}{
		"bvid": clientBvid("Fmusic"), "view_at": base - 110,
		"duration": 600, "main_category": "音乐", "tag_name": "科普",
	})

	query := func(body string) []map[string]interface{} {
		t.Helper()
		resp := expectStatus(t, e, "POST", "/api/client/history", body, 200, "success")
		data := resp.dataMap(t)
		if data["supports_filtering"] != true {
			t.Fatalf("supports_filtering = %v, want true: %s", data["supports_filtering"], resp.Data)
		}
		records := dataArray(t, data["records"])
		result := make([]map[string]interface{}, 0, len(records))
		for _, raw := range records {
			result = append(result, raw.(map[string]interface{}))
		}
		return result
	}
	bvids := func(records []map[string]interface{}) []string {
		result := make([]string, 0, len(records))
		for _, item := range records {
			result = append(result, item["bvid"].(string))
		}
		return result
	}

	all := query(`{"year":2009,"main_category":"知识","sub_category":"科普"}`)
	if len(all) != 8 || all[0]["main_category"] != "知识" || all[0]["sub_category"] != "科普" {
		t.Fatalf("combined partition query = %v", bvids(all))
	}
	for _, tc := range []struct {
		name string
		body string
		want []string
	}{
		{"up to five minutes", `{"year":2009,"main_category":"知识","sub_category":"科普","min_duration":1,"max_duration":300}`, []string{clientBvid("F1"), clientBvid("F2")}},
		{"five to twenty minutes", `{"year":2009,"main_category":"知识","sub_category":"科普","min_duration":301,"max_duration":1200}`, []string{clientBvid("F3"), clientBvid("F4")}},
		{"twenty to sixty minutes", `{"year":2009,"main_category":"知识","sub_category":"科普","min_duration":1201,"max_duration":3600}`, []string{clientBvid("F5"), clientBvid("F6")}},
		{"over sixty minutes", `{"year":2009,"main_category":"知识","sub_category":"科普","min_duration":3601}`, []string{clientBvid("F7")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := bvids(query(tc.body))
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Fatalf("bvids = %v, want %v", got, tc.want)
			}
		})
	}

	first := query(`{"year":2009,"limit":2,"keyword":"BVclientF","main_category":"知识","sub_category":"科普","min_duration":301}`)
	if len(first) != 2 || first[0]["bvid"] != clientBvid("F3") || first[1]["bvid"] != clientBvid("F4") {
		t.Fatalf("first filtered page = %v", bvids(first))
	}
	secondResp := expectStatus(t, e, "POST", "/api/client/history",
		fmt.Sprintf(`{"year":2009,"limit":2,"keyword":"BVclientF","main_category":"知识","sub_category":"科普","min_duration":301,"cursor":%d}`, int64(first[1]["view_at"].(float64))), 200, "success")
	second := secondResp.dataMap(t)
	secondRecords := dataArray(t, second["records"])
	if len(secondRecords) != 2 || secondRecords[0].(map[string]interface{})["bvid"] != clientBvid("F5") || secondRecords[1].(map[string]interface{})["bvid"] != clientBvid("F6") {
		t.Fatalf("second filtered page = %s", secondResp.Data)
	}
	if second["next"].(float64) == 0 {
		t.Fatal("next = 0 while a filtered row remains")
	}
	thirdResp := expectStatus(t, e, "POST", "/api/client/history",
		fmt.Sprintf(`{"year":2009,"limit":2,"keyword":"BVclientF","main_category":"知识","sub_category":"科普","min_duration":301,"cursor":%d}`, int64(secondRecords[1].(map[string]interface{})["view_at"].(float64))), 200, "success")
	third := thirdResp.dataMap(t)
	thirdRecords := dataArray(t, third["records"])
	if len(thirdRecords) != 1 || thirdRecords[0].(map[string]interface{})["bvid"] != clientBvid("F7") || third["next"].(float64) != 0 {
		t.Fatalf("final filtered page = %s", thirdResp.Data)
	}

	expectCode(t, e, "POST", "/api/client/history", `{"min_duration":-1}`, 400)
	expectCode(t, e, "POST", "/api/client/history", `{"max_duration":-1}`, 400)
	expectCode(t, e, "POST", "/api/client/history", `{"min_duration":301,"max_duration":300}`, 400)
}

func TestClientCategoriesExposesMainAndSubCategories(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)
	resp := expectStatus(t, e, "GET", "/api/client/categories", "", 200, "success")
	categories := dataArray(t, resp.dataMap(t)["categories"])
	found := false
	for _, raw := range categories {
		category := raw.(map[string]interface{})
		if category["name"] != "动画" {
			continue
		}
		subs := dataArray(t, category["sub_categories"])
		for _, sub := range subs {
			item := sub.(map[string]interface{})
			if item["name"] == "MAD·AMV" && item["tid"].(float64) == 24 {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("动画/MAD·AMV missing from category directory: %s", resp.Data)
	}
}

func TestClientWatchLaterPartitionAndDurationFilters(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)
	wl := database.GetWatchLaterDB()
	if wl == nil {
		t.Skip("watch later database unavailable in this environment")
	}
	for i, tc := range []struct {
		bvid, tname string
		duration    int
	}{
		{clientBvid("WLF0"), "科学科普", 300}, {clientBvid("WLF1"), "科学科普", 301},
		{clientBvid("WLF2"), "科学科普", 1200}, {clientBvid("WLF3"), "科学科普", 1201},
		{clientBvid("WLF4"), "科学科普", 3600}, {clientBvid("WLF5"), "科学科普", 3601},
		{clientBvid("WLO0"), "人文历史", 600}, {clientBvid("WLM0"), "翻唱", 600},
	} {
		if _, err := wl.Exec(`INSERT OR REPLACE INTO watchlater_videos
			(bvid, aid, title, pic, duration, tid, tname, owner_name, add_at, view, fetch_time)
			VALUES (?, ?, ?, '', ?, 0, ?, '样本UP', ?, 0, 1)`,
			tc.bvid, i+1, "稍后再看筛选 "+tc.bvid, tc.duration, tc.tname, 9000000000+int64(i)); err != nil {
			t.Fatalf("seed watch later: %v", err)
		}
	}

	query := func(query string) (*models.ClientWatchLaterPage, string) {
		t.Helper()
		resp := expectStatus(t, e, "GET", "/api/client/watchlater?size=100&"+query, "", 200, "success")
		var page models.ClientWatchLaterPage
		raw, _ := json.Marshal(resp.dataMap(t))
		if err := json.Unmarshal(raw, &page); err != nil {
			t.Fatalf("decode page: %v", err)
		}
		if !page.SupportsFiltering {
			t.Fatalf("supports_filtering = false: %s", resp.Data)
		}
		return &page, string(resp.Data)
	}

	page, _ := query("main_category=知识&sub_category=科学科普")
	got := map[string]bool{}
	for _, item := range page.Records {
		got[item.Bvid] = true
		if item.MainCategory != "知识" || item.SubCategory != "科学科普" {
			t.Fatalf("record partitions = %s/%s", item.MainCategory, item.SubCategory)
		}
	}
	for _, bvid := range []string{clientBvid("WLF0"), clientBvid("WLF1"), clientBvid("WLF2"), clientBvid("WLF3"), clientBvid("WLF4"), clientBvid("WLF5")} {
		if !got[bvid] {
			t.Fatalf("%s missing from combined partition result", bvid)
		}
	}
	if got[clientBvid("WLO0")] || got[clientBvid("WLM0")] {
		t.Fatal("a different partition leaked into the result")
	}

	for _, tc := range []struct {
		name  string
		query string
		want  []string
	}{
		{"up to five minutes", "min_duration=1&max_duration=300", []string{clientBvid("WLF0")}},
		{"five to twenty minutes", "min_duration=301&max_duration=1200", []string{clientBvid("WLF2"), clientBvid("WLF1")}},
		{"twenty to sixty minutes", "min_duration=1201&max_duration=3600", []string{clientBvid("WLF4"), clientBvid("WLF3")}},
		{"over sixty minutes", "min_duration=3601", []string{clientBvid("WLF5")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page, raw := query("main_category=知识&sub_category=科学科普&" + tc.query)
			if strings.Join(bvidList(page.Records), ",") != strings.Join(tc.want, ",") {
				t.Fatalf("bvids = %v, want %v: %s", bvidList(page.Records), tc.want, raw)
			}
		})
	}

	expectCode(t, e, "GET", "/api/client/watchlater?min_duration=-1", "", 400)
	expectCode(t, e, "GET", "/api/client/watchlater?min_duration=301&max_duration=300", "", 400)
}

func bvidList(items []models.ClientWatchLaterItem) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		result = append(result, item.Bvid)
	}
	return result
}

func TestClientVideoStatusReadsCacheOnly(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)

	// A private row: MarkVideoDeleted flips status across every year table, and
	// the shared fixture's bvids are asserted "not deleted" by history_test.go.
	gone := clientBvid("D1")
	alive := clientBvid("D2")
	at := time.Date(2009, time.August, 1, 12, 0, 0, 0, time.Local).Unix()
	insertClientRow(t, gone, at, 10, 600, "video")
	insertClientRow(t, alive, at-60, 10, 600, "video")
	if err := database.MarkVideoDeleted(gone); err != nil {
		t.Fatalf("MarkVideoDeleted: %v", err)
	}

	body := fmt.Sprintf(`{"bvids":["%s","%s","%s"]}`, gone, alive, gone)
	resp := expectStatus(t, e, "POST", "/api/client/video-status", body, 200, "success")
	list := dataArray(t, resp.dataMap(t)["deleted"])
	if len(list) != 1 || list[0] != gone {
		t.Fatalf("deleted = %v, want exactly the marked bvid (deduplicated)", list)
	}

	// The batch is capped at the same size the watch-progress channel allows.
	tooMany := make([]string, 501)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("BVcap%04d", i)
	}
	payload, _ := json.Marshal(map[string]interface{}{"bvids": tooMany})
	expectCode(t, e, "POST", "/api/client/video-status", string(payload), 400)
}

func TestClientSummaryMatchesReportDefinitions(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)

	// Two videos in the same month: one finished at 23:00 (深夜), one partial at
	// 10:00. duration is the video's own length, not the seconds watched.
	night := time.Date(2009, time.July, 3, 23, 10, 0, 0, time.Local).Unix()
	morning := time.Date(2009, time.July, 4, 10, 0, 0, 0, time.Local).Unix()
	insertClientRow(t, clientBvid("S1"), night, 600, 600, "video")
	insertClientRow(t, clientBvid("S2"), morning, 100, 600, "video")

	resp := expectStatus(t, e, "GET", "/api/client/summary?year=2009&month=7", "", 200, "success")
	data := resp.dataMap(t)
	if got := int(data["videos"].(float64)); got != 2 {
		t.Fatalf("videos = %d, want 2", got)
	}
	if got := int64(data["seconds"].(float64)); got != 1200 {
		t.Fatalf("seconds = %d, want 1200 (sum of durations)", got)
	}
	if got := int(data["finished"].(float64)); got != 1 {
		t.Fatalf("finished = %d, want 1", got)
	}
	if got := data["finished_rate"].(float64); got < 0.49 || got > 0.51 {
		t.Fatalf("finished_rate = %v, want 0.5", got)
	}
	if got := data["late_night_ratio"].(float64); got < 0.49 || got > 0.51 {
		t.Fatalf("late_night_ratio = %v, want 0.5 (22:00–06:00)", got)
	}
	if got := int(data["unique_days"].(float64)); got != 2 {
		t.Fatalf("unique_days = %d, want 2", got)
	}

	// A month with no data is a zero summary, not an error.
	resp = expectStatus(t, e, "GET", "/api/client/summary?year=2009&month=1", "", 200, "success")
	if got := int(resp.dataMap(t)["videos"].(float64)); got != 0 {
		t.Fatalf("empty month videos = %d, want 0", got)
	}
	expectCode(t, e, "GET", "/api/client/summary?year=2009&month=13", "", 400)
	expectCode(t, e, "GET", "/api/client/summary?year=1600", "", 400)
}

func TestClientMirrorsAreReadOnly(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)

	// Watch later: the archive copy is what survives a deletion on Bilibili.
	wl := database.GetWatchLaterDB()
	if wl == nil {
		t.Skip("watch later database unavailable in this environment")
	}
	if _, err := wl.Exec(`INSERT OR REPLACE INTO watchlater_videos
		(bvid, aid, title, pic, duration, owner_name, add_at, view, fetch_time)
		VALUES (?, 1, '稍后再看样本', 'https://example.invalid/cover.jpg', 300, '样本UP', 9000000000, 42, 1)`,
		clientBvid("WL")); err != nil {
		t.Fatalf("seed watch later: %v", err)
	}
	resp := expectStatus(t, e, "GET", "/api/client/watchlater?page=1&size=100", "", 200, "success")
	records := dataArray(t, resp.dataMap(t)["records"])
	found := false
	for _, raw := range records {
		if raw.(map[string]interface{})["bvid"] == clientBvid("WL") {
			found = true
		}
	}
	if !found {
		t.Fatalf("seeded watch later entry missing: %s", resp.Data)
	}

	// Favorites: a folder and one item inside it.
	fav := database.GetFavoritesDB()
	if fav == nil {
		t.Skip("favorites database unavailable in this environment")
	}
	const mediaID int64 = 20099001
	if _, err := fav.Exec(`INSERT OR REPLACE INTO favorites_folder
		(media_id, fid, mid, title, cover, mtime, media_count, folder_type, fetch_time)
		VALUES (?, 1, 1, '归档收藏夹', '', 9000000000, 1, 0, 1)`, mediaID); err != nil {
		t.Fatalf("seed favorite folder: %v", err)
	}
	if _, err := fav.Exec(`INSERT OR REPLACE INTO favorites_content
		(media_id, content_id, title, cover, bvid, creator_name, upper_mid, duration, fav_time, fetch_time)
		VALUES (?, 1, '收藏样本', '', ?, '样本UP', 900001, 420, 9000000000, 1)`,
		mediaID, clientBvid("F1")); err != nil {
		t.Fatalf("seed favorite content: %v", err)
	}

	resp = expectStatus(t, e, "GET", "/api/client/favorites", "", 200, "success")
	folders := dataArray(t, resp.dataMap(t)["folders"])
	found = false
	for _, raw := range folders {
		folder := raw.(map[string]interface{})
		if int64(folder["media_id"].(float64)) == mediaID {
			found = true
		}
	}
	if !found {
		t.Fatalf("seeded favorite folder missing: %s", resp.Data)
	}

	resp = expectStatus(t, e, "GET", fmt.Sprintf("/api/client/favorites/contents?media_id=%d", mediaID), "", 200, "success")
	contents := dataArray(t, resp.dataMap(t)["records"])
	if len(contents) != 1 || contents[0].(map[string]interface{})["bvid"] != clientBvid("F1") {
		t.Fatalf("favorite contents = %s, want the seeded bvid", resp.Data)
	}

	// media_id is required.
	expectCode(t, e, "GET", "/api/client/favorites/contents", "", 400)

	// The channel is read-only: no mutating verb is registered.
	for _, route := range fullAPIRoutes() {
		if strings.HasPrefix(route, "DELETE /api/client") || strings.HasPrefix(route, "PUT /api/client") {
			t.Fatalf("client channel exposes a mutating route: %s", route)
		}
	}
}

func TestClientTokenGuard(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)

	cfg := loadCfg(t)
	previous := cfg.APIToken
	cfg.APIToken = "client-secret"
	defer func() { cfg.APIToken = previous }()

	expectCode(t, e, "POST", "/api/client/recent", `{"limit":1}`, 401)
	expectCode(t, e, "GET", "/api/client/summary", "", 401)

	// Both header forms are accepted, matching /watch-progress.
	resp, err := doWithHeader(t, e, "POST", "/api/client/recent", `{"limit":1}`, "Authorization", "Bearer client-secret")
	if err != nil {
		t.Fatalf("authorized request: %v", err)
	}
	if resp.Status != "success" {
		t.Fatalf("authorized status = %q, message = %q", resp.Status, resp.Message)
	}
	resp, err = doWithHeader(t, e, "GET", "/api/client/summary", "", "X-API-Token", "client-secret")
	if err != nil {
		t.Fatalf("authorized request: %v", err)
	}
	if resp.Status != "success" {
		t.Fatalf("authorized status = %q, message = %q", resp.Status, resp.Message)
	}
}

// Paging with dedupe must visit each unique bvid exactly once. A cursor built
// from raw rows re-emits a bvid whose older sessions sit past the cursor, so
// this test fails on the raw-row-cursor implementation even though coverage
// looks complete.
func TestClientHistoryDedupePagingNoDuplicates(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)
	kw := `"keyword":"BVclientdup"`
	base := time.Date(2009, time.June, 12, 10, 0, 0, 0, time.Local).Unix()
	older := time.Date(2008, time.June, 12, 10, 0, 0, 0, time.Local).Unix()

	// Newer year: repeated sessions of some bvids, interleaved with others.
	rows := []struct {
		bvid string
		at   int64
	}{
		{clientBvid("dupA"), base}, {clientBvid("dupA"), base - 1}, {clientBvid("dupA"), base - 2},
		{clientBvid("dupB"), base - 3}, {clientBvid("dupB"), base - 4},
		{clientBvid("dupC"), base - 5}, {clientBvid("dupC"), base - 6},
		{clientBvid("dupD"), base - 7},
	}
	for _, r := range rows {
		insertClientRow(t, r.bvid, r.at, 10, 600, "video")
	}
	for _, suffix := range []string{"dupE", "dupF"} {
		bvid := clientBvid(suffix)
		insertHistory(t, 2008, map[string]interface{}{
			"bvid": bvid, "title": "客户端样本 " + bvid, "author_name": "样本UP",
			"author_mid": int64(900001), "view_at": older, "progress": 10,
			"duration": 600, "business": "video",
		})
		older--
	}

	want := map[string]bool{
		clientBvid("dupA"): true, clientBvid("dupB"): true, clientBvid("dupC"): true,
		clientBvid("dupD"): true, clientBvid("dupE"): true, clientBvid("dupF"): true,
	}

	var cursor int64
	var cursorBvid string
	seen := map[string]int{}
	prevView := int64(1<<62)
	var prevBvid string
	for page := 0; page < 100; page++ {
		body := fmt.Sprintf(`{"limit":2,"dedupe":true,"cursor":%d,"cursor_bvid":%q,%s}`, cursor, cursorBvid, kw)
		if cursor == 0 {
			body = fmt.Sprintf(`{"limit":2,"dedupe":true,%s}`, kw)
		}
		resp := expectStatus(t, e, "POST", "/api/client/history", body, 200, "success")
		data := resp.dataMap(t)
		records := dataArray(t, data["records"])
		for _, raw := range records {
			m := raw.(map[string]interface{})
			bvid := m["bvid"].(string)
			seen[bvid]++
			v := int64(m["view_at"].(float64))
			if v > prevView || (v == prevView && bvid <= prevBvid) {
				t.Errorf("page %d: cursor not monotonic: (%d,%s) after (%d,%s)", page, v, bvid, prevView, prevBvid)
			}
			prevView, prevBvid = v, bvid
		}
		next := int64(data["next"].(float64))
		if next == 0 {
			break
		}
		cursor = next
		cursorBvid = data["next_bvid"].(string)
	}
	for b, n := range seen {
		if n != 1 {
			t.Errorf("bvid %s appeared %d times, want 1", b, n)
		}
	}
	if len(seen) != len(want) {
		t.Errorf("unique bvids = %d, want %d: got %v", len(seen), len(want), seen)
	}
	for b := range want {
		if seen[b] == 0 {
			t.Errorf("bvid %s missing", b)
		}
	}
}


// Raw paging (dedupe=false) must keep every session and page in monotonic
// key order using the composite cursor. This path shares the cursor predicate
// with the dedupe path, so a regression there must not break raw paging.
func TestClientHistoryRawPagingMonotonic(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)
	base := time.Date(2009, time.June, 12, 10, 0, 0, 0, time.Local).Unix()
	kw := `"keyword":"BVclientW"`
	for i := int64(0); i < 7; i++ {
		// Several sessions share one second to exercise the bvid tie-breaker.
		insertClientRow(t, clientBvid(fmt.Sprintf("W%02d", i%3)), base-(i/3), 10, 600, "video")
	}
	var cursor int64
	var cursorBvid string
	counts := map[string]int{}
	prevView := int64(1<<62)
	var prevBvid string
	for page := 0; page < 50; page++ {
		body := fmt.Sprintf(`{"limit":2,"dedupe":false,"cursor":%d,"cursor_bvid":%q,%s}`, cursor, cursorBvid, kw)
		if cursor == 0 {
			body = fmt.Sprintf(`{"limit":2,"dedupe":false,%s}`, kw)
		}
		resp := expectStatus(t, e, "POST", "/api/client/history", body, 200, "success")
		data := resp.dataMap(t)
		records := dataArray(t, data["records"])
		if len(records) == 0 {
			break
		}
		for _, raw := range records {
			m := raw.(map[string]interface{})
			key := fmt.Sprintf("%s@%v", m["bvid"], m["view_at"])
			counts[key]++
			v := int64(m["view_at"].(float64))
			bvid := m["bvid"].(string)
			if v > prevView || (v == prevView && bvid <= prevBvid) {
				t.Fatalf("page %d: key not monotonic: (%d,%s) after (%d,%s)", page, v, bvid, prevView, prevBvid)
			}
			prevView, prevBvid = v, bvid
		}
		next := int64(data["next"].(float64))
		if next == 0 {
			break
		}
		cursor = next
		cursorBvid = data["next_bvid"].(string)
	}
	if len(counts) != 7 {
		t.Fatalf("raw paging saw %d distinct sessions, want 7: %v", len(counts), counts)
	}
	for k, n := range counts {
		if n != 1 {
			t.Fatalf("session %s appeared %d times", k, n)
		}
	}
}

// Large-scale regression: production has ~37k rows with many repeated sessions
// per bvid, heavy same-second clusters, and multiple year tables. This exercises
// dedupe paging at that shape and asserts all three invariants at once:
// every unique bvid is seen, none is seen twice, and keys are monotonic.
func TestClientHistoryDedupePagingAtScale(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterClientRoutes)
	conn := db(t)

	const (
		newerCount = 4000
		olderCount = 3000
		seedYear   = 2009
		oldYear    = 2008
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
	seen := map[string]bool{}
	for i := 0; i < newerCount; i++ {
		bvid := fmt.Sprintf("BVstressN%05d", i)
		seen[bvid] = true
		// Many rows share the same second to mimic a bulk import.
		at := base - int64(i%50)
		st, _ := tx.Prepare(fmt.Sprintf(insertStmt, seedYear))
		for s := 0; s < 2+(i%2); s++ {
			if _, err := st.Exec(bvid, "压力 "+bvid, "压力 "+bvid, at-int64(s)*500, i*10+s, i*100+s, at-int64(s)*500); err != nil {
				t.Fatal(err)
			}
		}
		st.Close()
	}
	for i := 0; i < olderCount; i++ {
		bvid := fmt.Sprintf("BVstressO%05d", i)
		seen[bvid] = true
		st, _ := tx.Prepare(fmt.Sprintf(insertStmt, oldYear))
		at := base - 100000 - int64(i%40)
		for s := 0; s < 2+(i%2); s++ {
			if _, err := st.Exec(bvid, "压力 "+bvid, "压力 "+bvid, at-int64(s)*300, i*10+s, i*100+s, at-int64(s)*300); err != nil {
				t.Fatal(err)
			}
		}
		st.Close()
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	kw := `"keyword":"BVstress"`
	var cursor int64
	var cursorBvid string
	counts := map[string]int{}
	prevView := int64(1<<62)
	var prevBvid string
	pages := 0
	for page := 0; page < 2000; page++ {
		body := fmt.Sprintf(`{"limit":97,"dedupe":true,"cursor":%d,"cursor_bvid":%q,%s}`, cursor, cursorBvid, kw)
		if cursor == 0 {
			body = fmt.Sprintf(`{"limit":97,"dedupe":true,%s}`, kw)
		}
		resp := expectStatus(t, e, "POST", "/api/client/history", body, 200, "success")
		data := resp.dataMap(t)
		records := dataArray(t, data["records"])
		if len(records) == 0 {
			break
		}
		for _, raw := range records {
			m := raw.(map[string]interface{})
			bvid := m["bvid"].(string)
			counts[bvid]++
			v := int64(m["view_at"].(float64))
			if v > prevView || (v == prevView && bvid <= prevBvid) {
				t.Fatalf("page %d: key not monotonic: (%d,%s) after (%d,%s)", page, v, bvid, prevView, prevBvid)
			}
			prevView, prevBvid = v, bvid
		}
		next := int64(data["next"].(float64))
		if next == 0 {
			break
		}
		cursor = next
		cursorBvid = data["next_bvid"].(string)
		pages++
	}
	if len(counts) != len(seen) {
		t.Fatalf("coverage: got %d unique bvids, want %d", len(counts), len(seen))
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
		t.Fatalf("%d bvids appeared more than once", dups)
	}
	for b := range seen {
		if counts[b] != 1 {
			t.Fatalf("bvid %s missing or duplicated", b)
		}
	}
	t.Logf("scale test OK: %d unique bvids, %d pages, no dups, monotonic", len(counts), pages)
}

// doWithHeader is `do` plus one extra request header, for the token guard tests.
func doWithHeader(t *testing.T, h http.Handler, method, path, body, header, value string) (apiResp, error) {
	t.Helper()
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set(header, value)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	var resp apiResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		return resp, err
	}
	return resp, nil
}
