package routers

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// newCachedAPI 搭一个最小的路由树，只挂缓存中间件和被计数的处理器。
func newCachedAPI(t *testing.T, maxBody int64) (*gin.Engine, *int32) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	e := gin.New()
	var calls int32
	api := e.Group("/api")
	api.Use(cachedReads(time.Minute, maxBody))

	api.GET("/viewing/overview", func(c *gin.Context) {
		n := atomic.AddInt32(&calls, 1)
		c.JSON(http.StatusOK, gin.H{"status": "success", "data": gin.H{"n": n}})
	})
	// 键空间过大的接口不应进缓存。
	api.GET("/history/all", func(c *gin.Context) {
		n := atomic.AddInt32(&calls, 1)
		c.JSON(http.StatusOK, gin.H{"status": "success", "data": gin.H{"n": n}})
	})
	return e, &calls
}

func doRequest(e *gin.Engine, path string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

// 命中缓存时处理器不能再跑一遍：这正是「分析页 12 个接口各自重算整年数据」
// 想要省掉的开销。
func TestCachedReadsServesFromCache(t *testing.T) {
	e, calls := newCachedAPI(t, 1<<20)

	first := doRequest(e, "/api/viewing/overview?year=2016", nil)
	if first.Code != http.StatusOK {
		t.Fatalf("first = %d, want 200", first.Code)
	}
	if got := first.Header().Get("X-Cache"); got != "MISS" {
		t.Fatalf("first X-Cache = %q, want MISS", got)
	}
	etag := first.Header().Get("ETag")
	if etag == "" {
		t.Fatal("first response has no ETag")
	}

	second := doRequest(e, "/api/viewing/overview?year=2016", nil)
	if got := second.Header().Get("X-Cache"); got != "HIT" {
		t.Fatalf("second X-Cache = %q, want HIT", got)
	}
	if second.Body.String() != first.Body.String() {
		t.Fatalf("cached body differs:\n first=%s\n second=%s", first.Body.String(), second.Body.String())
	}
	if n := atomic.LoadInt32(calls); n != 1 {
		t.Fatalf("handler ran %d times, want 1 (second request must be served from cache)", n)
	}

	// 条件请求直接 304，同样不需要跑处理器。
	third := doRequest(e, "/api/viewing/overview?year=2016", map[string]string{"If-None-Match": etag})
	if third.Code != http.StatusNotModified {
		t.Fatalf("conditional = %d, want 304", third.Code)
	}
	if third.Body.Len() != 0 {
		t.Fatalf("304 body = %q, want empty", third.Body.String())
	}
	if n := atomic.LoadInt32(calls); n != 1 {
		t.Fatalf("handler ran %d times after 304, want 1", n)
	}

	// use_cache=false 是「强制刷新」，必须穿透缓存。
	bypass := doRequest(e, "/api/viewing/overview?year=2016&use_cache=false", nil)
	if got := bypass.Header().Get("X-Cache"); got == "HIT" {
		t.Fatal("use_cache=false must bypass the cache")
	}
	if n := atomic.LoadInt32(calls); n != 2 {
		t.Fatalf("handler ran %d times after bypass, want 2", n)
	}
}

// 键空间大的接口（分页/日期组合）不进缓存，避免互相挤占。
func TestCachedReadsSkipsWideKeySpaces(t *testing.T) {
	e, calls := newCachedAPI(t, 1<<20)

	doRequest(e, "/api/history/all?page=1&size=30", nil)
	doRequest(e, "/api/history/all?page=1&size=30", nil)
	if n := atomic.LoadInt32(calls); n != 2 {
		t.Fatalf("handler ran %d times for /history/all, want 2 (not cacheable)", n)
	}
}

// 超过体积上限的响应不进缓存，但仍要带 ETag，行为退化为每次都算。
func TestCachedReadsSkipsOversizedBody(t *testing.T) {
	e, calls := newCachedAPI(t, 8)

	first := doRequest(e, "/api/viewing/overview?year=2016", nil)
	if first.Header().Get("ETag") == "" {
		t.Fatal("oversized response should still carry an ETag")
	}
	second := doRequest(e, "/api/viewing/overview?year=2016", nil)
	if got := second.Header().Get("X-Cache"); got == "HIT" {
		t.Fatalf("oversized body must not be cached, got %q", got)
	}
	if n := atomic.LoadInt32(calls); n != 2 {
		t.Fatalf("handler ran %d times, want 2", n)
	}
}
