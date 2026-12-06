package routers

import (
	"fmt"
	"testing"
	"time"
)

// 年份参数必须只查对应年份表：前端年份选择器过去完全没生效，
// 切换年份只会重新拉一遍全量数据。
func TestHistoryPageYearFilter(t *testing.T) {
	f := newHistoryFixture(t)
	e := newAPI(t, RegisterHistoryRoutes)

	resp := expectStatus(t, e, "GET", fmt.Sprintf("/api/history/all?page=1&size=10&year=%d", yearPrimary), "", 200, "success").dataMap(t)
	if int(resp["total"].(float64)) == 0 {
		t.Fatalf("year=%d returned no rows", yearPrimary)
	}
	records := dataArray(t, resp["records"])
	for _, raw := range records {
		record := raw.(map[string]interface{})
		viewAt := int64(record["view_at"].(float64))
		if got := time.Unix(viewAt, 0).Year(); got != yearPrimary {
			t.Fatalf("year=%d returned a row from %d (bvid=%v)", yearPrimary, got, record["bvid"])
		}
	}

	// 换年份后总数必须变化，证明过滤真的进了 SQL 而不是被忽略。
	other := expectStatus(t, e, "GET", fmt.Sprintf("/api/history/all?page=1&size=10&year=%d", yearSecondary), "", 200, "success").dataMap(t)
	if int(other["total"].(float64)) == 0 {
		t.Fatalf("year=%d returned no rows although the fixture seeds it", yearSecondary)
	}
	if resp["total"].(float64) == other["total"].(float64) && len(f.bvids) > 0 {
		t.Fatalf("two different years returned the same total %v", resp["total"])
	}
}

// 单页上限挡住 size=9999 这种全量拉取：回应 9MB 且只能拿到最新 9999 条。
func TestHistoryPageSizeIsCapped(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterHistoryRoutes)

	resp := expectStatus(t, e, "GET", "/api/history/all?page=1&size=9999", "", 200, "success").dataMap(t)
	if got := int(resp["size"].(float64)); got != maxHistoryPageSize {
		t.Fatalf("size = %d, want %d after capping", got, maxHistoryPageSize)
	}
	if n := len(dataArray(t, resp["records"])); n > maxHistoryPageSize {
		t.Fatalf("returned %d records, want at most %d", n, maxHistoryPageSize)
	}

	// size 非法值回落到默认 30，page 非法值回落到 1。
	loose := expectStatus(t, e, "GET", "/api/history/all?page=0&size=0", "", 200, "success").dataMap(t)
	if int(loose["size"].(float64)) != 30 || int(loose["current"].(float64)) != 1 {
		t.Fatalf("page/size fallback = current %v size %v, want 1/30", loose["current"], loose["size"])
	}
}
