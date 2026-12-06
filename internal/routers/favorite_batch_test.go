package routers

import (
	"fmt"
	"strings"
	"testing"

	"bilibili-history-go/internal/database"
)

// 线上采集下来的 favorites_content.bvid 是空串，真正的视频 ID 在 content_id。
// 旧实现按 CAST(bvid AS INTEGER) 匹配，于是每个 oid 都落到 0，收藏标记永远
// 是 false；这里锁住真实数据形状必须命中。
func TestFTBatchCheckFavoriteStatusMatchesContentIDWhenBvidEmpty(t *testing.T) {
	fav := database.GetFavoritesDB()
	if fav == nil {
		t.Skip("favorites database unavailable")
	}

	const (
		mediaID   int64 = 2013920001
		contentID int64 = 2013920002
		rowID     int64 = 2013920003
	)
	ftFavoriteFolderRow(t, 2013920004, mediaID, "FT真实形状收藏夹", 1, 1, 1357000400)
	ftFavoriteContentRow(t, rowID, mediaID, contentID, "", "FT真实形状内容", 1357000401)

	e := newAPI(t, RegisterFavoriteRoutes)
	resp := expectStatus(t, e, "POST", "/api/favorite/check/batch",
		fmt.Sprintf(`{"oids":[%d]}`, contentID), 200, "success").dataMap(t)
	result := ftListEntry(t, resp["results"], "oid", fmt.Sprint(contentID))
	if result["is_favorited"] != true {
		t.Fatalf("result = %v, want the content_id row to be recognised when bvid is empty", result)
	}
	folders := dataArray(t, result["favorite_folders"])
	if len(folders) != 1 {
		t.Fatalf("favorite_folders = %v, want exactly one folder", folders)
	}
	if entry := folders[0].(map[string]interface{}); entry["title"] != "FT真实形状收藏夹" {
		t.Fatalf("folder = %v, want the joined folder title", entry)
	}
}

// 大批量 oid 必须整批命中，且结果顺序与请求顺序一致：
// 旧实现的逐 oid 查询在 1 万个 oid 上要 10.5s，且配合 bvid 空串会全部漏判。
func TestFTBatchCheckFavoriteStatusLargeBatch(t *testing.T) {
	fav := database.GetFavoritesDB()
	if fav == nil {
		t.Skip("favorites database unavailable")
	}

	const (
		mediaID int64 = 2013930001
		base    int64 = 2013931000
		count         = 1200 // 跨过 500 的分块边界
	)
	ftFavoriteFolderRow(t, 2013930002, mediaID, "FT批量收藏夹", 1, count, 1357000500)

	ids := make([]string, 0, count)
	for i := 0; i < count; i++ {
		id := base + int64(i)
		// 真实形状：bvid 为空，content_id 才是视频 ID。
		ftFavoriteContentRow(t, 2013932000+int64(i), mediaID, id, "", fmt.Sprintf("FT批量内容%d", i), 1357000501)
		ids = append(ids, fmt.Sprint(id))
	}

	e := newAPI(t, RegisterFavoriteRoutes)
	resp := expectStatus(t, e, "POST", "/api/favorite/check/batch",
		fmt.Sprintf(`{"oids":[%s]}`, strings.Join(ids, ",")), 200, "success").dataMap(t)
	results := dataArray(t, resp["results"])
	if len(results) != count {
		t.Fatalf("results = %d, want %d (order-preserving, one entry per oid)", len(results), count)
	}
	for i, raw := range results {
		entry := raw.(map[string]interface{})
		want := fmt.Sprint(base + int64(i))
		if got := fmt.Sprint(int64(entry["oid"].(float64))); got != want {
			t.Fatalf("results[%d].oid = %s, want %s (input order must be preserved)", i, got, want)
		}
		if entry["is_favorited"] != true {
			t.Fatalf("results[%d] = %v, want is_favorited true", i, entry)
		}
	}

	// 重复 oid 只应返回一条，且仍然命中。
	dup := expectStatus(t, e, "POST", "/api/favorite/check/batch",
		fmt.Sprintf(`{"oids":[%d,%d,%d]}`, base, base, base), 200, "success").dataMap(t)
	if n := len(dataArray(t, dup["results"])); n != 1 {
		t.Fatalf("duplicate oids returned %d results, want 1 after dedupe", n)
	}
}
