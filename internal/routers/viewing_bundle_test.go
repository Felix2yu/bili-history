package routers

import (
	"fmt"
	"reflect"
	"testing"
)

// /viewing/overview 的每个分区必须与对应单接口的 data 完全一致，
// 否则前端从"12 个请求"切到"1 个请求"后图表会出现口径差异。
func TestViewingBundleMatchesIndividualEndpoints(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterViewingRoutes)

	bundle := expectStatus(t, e, "GET", fmt.Sprintf("/api/viewing/overview?year=%d", yearPrimary), "", 200, "success").dataMap(t)
	if fmt.Sprint(bundle["year"]) != fmt.Sprint(float64(yearPrimary)) {
		t.Fatalf("bundle year = %v, want %d", bundle["year"], yearPrimary)
	}
	if _, ok := bundle["errors"]; ok {
		t.Fatalf("bundle reported errors: %v", bundle["errors"])
	}

	cases := []struct{ section, path string }{
		{"monthly_stats", "/api/viewing/monthly-stats?year=%d"},
		{"weekly_stats", "/api/viewing/weekly-stats?year=%d"},
		{"time_slots", "/api/viewing/time-slots?year=%d"},
		{"continuity", "/api/viewing/continuity?year=%d"},
		{"overview", "/api/viewing/?year=%d"},
		{"watch_counts", "/api/viewing/watch-counts?year=%d"},
		{"completion_rates", "/api/viewing/completion-rates?year=%d"},
		{"author_completion", "/api/viewing/author-completion?year=%d"},
		{"tag_analysis", "/api/viewing/tag-analysis?year=%d"},
		{"duration_analysis", "/api/viewing/duration-analysis?year=%d"},
	}
	for _, tc := range cases {
		single := expectStatus(t, e, "GET", fmt.Sprintf(tc.path, yearPrimary), "", 200, "success").dataMap(t)
		bundleSection, _ := bundle[tc.section].(map[string]interface{})
		if bundleSection == nil {
			t.Fatalf("%s 缺失于 overview", tc.section)
		}
		// title_keywords 是 map 遍历得到的列表，同分词的顺序在两次调用间不保证一致，
		// 先摘出来按集合比较，其余字段仍做严格深比较。
		bundleCopy := withoutKey(bundleSection, "title_keywords")
		singleCopy := withoutKey(map[string]interface{}(single), "title_keywords")
		if !reflect.DeepEqual(bundleCopy, singleCopy) {
			t.Fatalf("%s 在 overview 与单接口之间不一致:\n bundle=%v\n single=%v", tc.section, bundleSection, single)
		}
		if bw, sw := keywordSet(bundleSection), keywordSet(single); !reflect.DeepEqual(bw, sw) {
			t.Fatalf("%s.title_keywords 集合不一致: bundle=%v single=%v", tc.section, bw, sw)
		}
	}

	// 跨年份的三个模块也必须在场。
	for _, key := range []string{"likes_analysis", "favorites_analysis", "watchlater_analysis"} {
		if bundle[key] == nil {
			t.Fatalf("%s 缺失: %v", key, bundle)
		}
	}
}

// 非法年份要与单接口一样返回业务错误，而不是 panic。
func TestViewingBundleRejectsBadYear(t *testing.T) {
	newHistoryFixture(t)
	e := newAPI(t, RegisterViewingRoutes)

	expectStatus(t, e, "GET", "/api/viewing/overview?year=1999", "", 200, "error")
	expectStatus(t, e, "GET", "/api/viewing/overview?year=abc", "", 400, "error")
}

// withoutKey 返回去掉指定键的浅拷贝，用于忽略顺序不稳定的字段。
func withoutKey(src map[string]interface{}, key string) map[string]interface{} {
	dst := make(map[string]interface{}, len(src))
	for k, v := range src {
		if k == key {
			continue
		}
		dst[k] = v
	}
	return dst
}

// keywordSet 把 title_keywords 规整成可比较的集合（word=count）。
func keywordSet(section map[string]interface{}) map[string]int {
	set := map[string]int{}
	raw, ok := section["title_keywords"].([]interface{})
	if !ok {
		return set
	}
	for _, item := range raw {
		entry, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		word := fmt.Sprint(entry["word"])
		count := 0
		if v, ok := entry["count"].(float64); ok {
			count = int(v)
		}
		set[word] = count
	}
	return set
}
