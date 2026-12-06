package routers

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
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
