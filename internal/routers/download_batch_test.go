package routers

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// GET 版把 bvid 列表塞进查询串，1 万个 bvid 约 130KB，超过 nginx 默认 8KB
// 请求头缓冲后直接拿不到响应（线上实测 HTTP 000）。批量场景必须走 POST。
func TestDLCheckVideoDownloadBatchPOST(t *testing.T) {
	e := newAPI(t, RegisterDownloadRoutes)
	dlWriteDownloadFile(t, filepath.Join("dlbatch", "批量视频_BVDLBATCH00001.mp4"), []byte("x"))

	resp := expectStatus(t, e, "POST", "/api/download/check_video_download",
		`{"bvids":["BVDLBATCH00001","BVDLBATCH00002","BVDLBATCH00001",""]}`, 200, "success").dataMap(t)
	if len(resp) != 2 {
		t.Fatalf("blank/duplicate bvids must be dropped, got %v", resp)
	}
	if resp["BVDLBATCH00001"] != true {
		t.Fatalf("BVDLBATCH00001 = %v, want true", resp["BVDLBATCH00001"])
	}
	if resp["BVDLBATCH00002"] != false {
		t.Fatalf("BVDLBATCH00002 = %v, want false", resp["BVDLBATCH00002"])
	}

	// 空列表要报错，而不是返回一个空 map 让前端以为「都没下载」。
	expectStatus(t, e, "POST", "/api/download/check_video_download", `{"bvids":[]}`, 400, "error")
}

// GET 版超过上限时必须给出明确错误，而不是让请求在 nginx 层就失败。
func TestDLCheckVideoDownloadGETCap(t *testing.T) {
	e := newAPI(t, RegisterDownloadRoutes)

	bvids := make([]string, 0, maxBVidsPerQuery+1)
	for i := 0; i <= maxBVidsPerQuery; i++ {
		bvids = append(bvids, fmt.Sprintf("BVDLCAP%07d", i))
	}
	resp := expectStatus(t, e, "GET",
		"/api/download/check_video_download?bvids="+strings.Join(bvids, ","), "", 400, "error")
	expectMessageContains(t, resp, "POST")
}
