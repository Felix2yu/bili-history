package routers

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// clientETag caches GET responses for the read-only client channel. The archive
// changes at most once an hour (crawler) plus occasional reports, so a short TTL
// removes repeat transfer cost without serving stale marks for long.
//
// A 304 is returned when If-None-Match matches, so a returning Mac with an
// unchanged archive transfers no payload at all. The response is buffered
// before headers are committed: Gin writes headers as soon as c.JSON runs, so
// setting ETag after c.Next() on the live writer would be too late.
func clientETag(ttl time.Duration) gin.HandlerFunc {
	type entry struct {
		etag string
		at   time.Time
	}
	var mu sync.Mutex
	entries := make(map[string]entry)

	return func(c *gin.Context) {
		key := c.Request.Method + " " + c.FullPath() + " " + c.Request.URL.RawQuery
		now := time.Now()

		mu.Lock()
		cached, ok := entries[key]
		if ok && now.Sub(cached.at) > ttl {
			delete(entries, key)
			ok = false
		}
		mu.Unlock()

		if ok && c.GetHeader("If-None-Match") == cached.etag {
			c.Header("ETag", cached.etag)
			c.Header("Cache-Control", "public, max-age="+strconv.Itoa(int(ttl.Seconds())))
			c.Status(http.StatusNotModified)
			c.Abort()
			return
		}

		// Buffer the handler's response so the ETag can be committed together
		// with the status and the original headers.
		capture := &responseCapture{ResponseWriter: c.Writer, buf: &bytes.Buffer{}}
		c.Writer = capture
		c.Next()
		c.Writer = capture.ResponseWriter

		status := capture.Status()
		body := capture.buf.Bytes()
		if status == http.StatusOK && len(body) > 0 {
			sum := sha256.Sum256(body)
			etag := `"` + hex.EncodeToString(sum[:]) + `"`
			c.Header("ETag", etag)
			c.Header("Cache-Control", "public, max-age="+strconv.Itoa(int(ttl.Seconds())))

			mu.Lock()
			entries[key] = entry{etag: etag, at: now}
			// Bound the cache so a long-running server cannot grow without limit.
			if len(entries) > 256 {
				for k, v := range entries {
					if now.Sub(v.at) > ttl {
						delete(entries, k)
					}
				}
			}
			mu.Unlock()
		}

		capture.ResponseWriter.WriteHeader(status)
		if len(body) > 0 {
			_, _ = capture.ResponseWriter.Write(body)
		}
	}
}

// responseCapture buffers writes and defers the status code until the cache
// middleware has had a chance to set headers.
type responseCapture struct {
	gin.ResponseWriter
	buf    *bytes.Buffer
	status int
}

func (w *responseCapture) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
}

func (w *responseCapture) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.buf.Write(b)
}

func (w *responseCapture) WriteString(s string) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.buf.WriteString(s)
}

func (w *responseCapture) Status() int {
	if w.status == 0 {
		return http.StatusOK
	}
	return w.status
}

// cacheableRead 判断某个请求是否值得进响应缓存：只缓存读多写少、参数空间小的
// 只读 GET。像 /history/all 这种带 page/date_range 组合的接口键空间太大，
// 缓存只会互相挤掉，因此不在此列。
func cacheableRead(c *gin.Context) bool {
	if c.Request.Method != http.MethodGet {
		return false
	}
	if c.Query("use_cache") == "false" {
		return false
	}
	path := c.Request.URL.Path
	prefixes := []string{
		"/api/viewing/",
		"/api/report/",
		"/api/title-analytics/",
		"/api/heatmap/",
		"/api/analysis/",
		"/api/categories/",
		"/api/history/available-years",
		"/api/history/dates",
		"/api/daily/",
	}
	for _, prefix := range prefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

// cachedReads 为只读聚合接口提供进程内 TTL 缓存。
//
// 分析页与报表的响应完全由本地 SQLite 推出，而归档每小时才更新一次；
// 每次访问都重算一遍是纯浪费（实测分析页 12 个接口合计 3.1s）。
// 命中时直接回放缓冲的响应体，并带 ETag 支持 304；前端传 use_cache=false
// 可强制穿透（"强制刷新"按钮即依赖它）。
//
// maxBody 限制单条缓存体积，避免把大响应塞满内存；超出上限的响应只加 ETag
// 不缓存本体，行为退化为"每次都算"，不会影响正确性。
func cachedReads(ttl time.Duration, maxBody int64) gin.HandlerFunc {
	type entry struct {
		etag   string
		at     time.Time
		body   []byte
		header http.Header
		status int
	}
	var mu sync.Mutex
	entries := make(map[string]entry)
	var totalBytes int64
	const maxEntries = 96

	return func(c *gin.Context) {
		if !cacheableRead(c) {
			c.Next()
			return
		}

		key := c.Request.Method + " " + c.FullPath() + " " + c.Request.URL.RawQuery
		now := time.Now()

		mu.Lock()
		cached, ok := entries[key]
		if ok && now.Sub(cached.at) > ttl {
			totalBytes -= int64(len(cached.body))
			delete(entries, key)
			ok = false
		}
		mu.Unlock()

		if ok {
			if c.GetHeader("If-None-Match") == cached.etag {
				c.Header("ETag", cached.etag)
				c.Header("Cache-Control", "private, max-age="+strconv.Itoa(int(ttl.Seconds())))
				c.Status(http.StatusNotModified)
				c.Abort()
				return
			}
			for name, values := range cached.header {
				for _, value := range values {
					c.Header(name, value)
				}
			}
			c.Header("ETag", cached.etag)
			c.Header("Cache-Control", "private, max-age="+strconv.Itoa(int(ttl.Seconds())))
			c.Header("X-Cache", "HIT")
			c.Status(cached.status)
			_, _ = c.Writer.Write(cached.body)
			c.Abort()
			return
		}

		capture := &responseCapture{ResponseWriter: c.Writer, buf: &bytes.Buffer{}}
		c.Writer = capture
		c.Next()
		c.Writer = capture.ResponseWriter

		status := capture.Status()
		body := capture.buf.Bytes()
		if status == http.StatusOK && len(body) > 0 {
			sum := sha256.Sum256(body)
			etag := `"` + hex.EncodeToString(sum[:]) + `"`
			c.Header("ETag", etag)
			c.Header("Cache-Control", "private, max-age="+strconv.Itoa(int(ttl.Seconds())))
			c.Header("X-Cache", "MISS")

			if int64(len(body)) <= maxBody {
				header := http.Header{}
				for name, values := range c.Writer.Header() {
					// 逐跳/重写类头不回放，避免把旧的长度或协商结果带到新响应里。
					if name == "Content-Length" || name == "X-Cache" || name == "Etag" || name == "ETag" {
						continue
					}
					header[name] = append([]string(nil), values...)
				}
				stored := make([]byte, len(body))
				copy(stored, body)

				mu.Lock()
				if old, exists := entries[key]; exists {
					totalBytes -= int64(len(old.body))
				}
				entries[key] = entry{etag: etag, at: now, body: stored, header: header, status: status}
				totalBytes += int64(len(stored))
				// 双重上限：条目数与总字节数，防止长期运行持续增长。
				if len(entries) > maxEntries || totalBytes > 32<<20 {
					for k, v := range entries {
						if k == key {
							continue
						}
						if now.Sub(v.at) > ttl/2 || len(entries) > maxEntries || totalBytes > 32<<20 {
							totalBytes -= int64(len(v.body))
							delete(entries, k)
						}
					}
				}
				mu.Unlock()
			}
		}

		capture.ResponseWriter.WriteHeader(status)
		if len(body) > 0 {
			_, _ = capture.ResponseWriter.Write(body)
		}
	}
}

// CachedReads 是 cachedReads 的导出包装，供 main 在 /api 组上挂载。
func CachedReads(ttl time.Duration, maxBody int64) gin.HandlerFunc {
	return cachedReads(ttl, maxBody)
}
