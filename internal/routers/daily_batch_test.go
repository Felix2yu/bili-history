package routers

import (
	"fmt"
	"testing"
	"time"

	"bilibili-history-go/internal/database"
)

// 批量日统计必须与旧的单日口径（按本地时区的日历天）完全一致，
// 包括跨日边界：23:59:59 属于当天，次日 00:00:00 不属于。
func TestDailyBatchCountsMatchesCalendarDays(t *testing.T) {
	const year = yearPrimary

	// 边界三连：当天末尾、次日零点、次日后一秒。
	bvidEnd := uniqueBvid("BVDAYB", 1)
	bvidNext := uniqueBvid("BVDAYB", 2)
	insertHistory(t, year, map[string]interface{}{
		"bvid": bvidEnd, "title": "日统计边界一",
		"view_at": viewAt(t, year, time.March, 10, 23, 59), "duration": 100, "progress": 40,
	})
	insertHistory(t, year, map[string]interface{}{
		"bvid": bvidNext, "title": "日统计边界二",
		"view_at": viewAt(t, year, time.March, 11, 0, 0), "duration": 200, "progress": -1,
	})

	conn := database.GetSQLiteDB().GetDB()
	if conn == nil {
		t.Skip("database unavailable")
	}
	tableName := fmt.Sprintf("bilibili_history_%d", year)
	// 共享同一个测试库，跑完必须清掉，否则 TestDailyCount 会多数到这两行。
	t.Cleanup(func() {
		_, _ = conn.Exec(fmt.Sprintf("DELETE FROM %s WHERE bvid IN (?, ?)", tableName), bvidEnd, bvidNext)
	})
	reference := func(date string) (int, int) {
		var cnt, seconds int
		err := conn.QueryRow(fmt.Sprintf(`
			SELECT COUNT(*), COALESCE(SUM(CASE WHEN progress = -1 THEN duration ELSE progress END), 0)
			FROM %s
			WHERE strftime('%%m%%d', datetime(view_at, 'unixepoch', 'localtime')) = ?
		`, tableName), date).Scan(&cnt, &seconds)
		if err != nil {
			t.Fatalf("reference query for %s: %v", date, err)
		}
		return cnt, seconds
	}

	e := newAPI(t, RegisterHistoryRoutes)
	dates := []string{"0310", "0311", "0309"}
	resp := expectStatus(t, e, "POST", "/api/daily/batch-counts",
		fmt.Sprintf(`{"year":"%d","dates":["0310","0311","0309"]}`, year), 200, "success").dataMap(t)
	days := resp["days"].(map[string]interface{})
	if len(days) != len(dates) {
		t.Fatalf("days = %v, want an entry for each requested date", days)
	}

	for _, date := range dates {
		wantCount, wantSeconds := reference(date)
		entry, ok := days[date].(map[string]interface{})
		if !ok {
			t.Fatalf("days[%s] missing", date)
		}
		if got := int(entry["total_count"].(float64)); got != wantCount {
			t.Fatalf("%s total_count = %d, want %d (calendar-day semantics)", date, got, wantCount)
		}
		if got := int(entry["total_watch_seconds"].(float64)); got != wantSeconds {
			t.Fatalf("%s total_watch_seconds = %d, want %d", date, got, wantSeconds)
		}
	}

	// 单日接口必须与批量接口给出同一组数字，避免两条口径分叉。
	for _, date := range dates {
		single := expectStatus(t, e, "GET",
			fmt.Sprintf("/api/daily/daily-count?date=%s&year=%d", date, year), "", 200, "success").dataMap(t)
		batch := days[date].(map[string]interface{})
		if single["total_count"] != batch["total_count"] {
			t.Fatalf("%s single total_count = %v, batch = %v", date, single["total_count"], batch["total_count"])
		}
		if single["total_watch_seconds"] != batch["total_watch_seconds"] {
			t.Fatalf("%s single seconds = %v, batch = %v", date, single["total_watch_seconds"], batch["total_watch_seconds"])
		}
	}
}

// 参数校验：缺年份与空日期列表都不能 500。
func TestDailyBatchCountsValidation(t *testing.T) {
	e := newAPI(t, RegisterHistoryRoutes)
	expectStatus(t, e, "POST", "/api/daily/batch-counts", `{"dates":["0310"]}`, 400, "error")
	expectStatus(t, e, "POST", "/api/daily/batch-counts", `{"year":"2016","dates":[]}`, 200, "success")
}
