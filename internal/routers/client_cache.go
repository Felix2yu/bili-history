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
// removes repeat transfer cost without serving stale marks for long. POST reads
// (history/recent/video-status) are left uncached: their bodies are request-
// scoped and the client already dedupes them locally.
//
// A 304 is returned when If-None-Match matches, so a returning Mac with an
// unchanged archive transfers no payload at all.
func clientETag(ttl time.Duration) gin.HandlerFunc {
	type entry struct {
		etag string
		body []byte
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

		if ok {
			if match := c.GetHeader("If-None-Match"); match != "" && match == cached.etag {
				c.Header("ETag", cached.etag)
				c.Header("Cache-Control", "public, max-age="+strconv.Itoa(int(ttl.Seconds())))
				c.Status(http.StatusNotModified)
				c.Abort()
				return
			}
		}

		// Capture the body so the next identical request can answer from memory.
		w := &responseCapture{ResponseWriter: c.Writer, buf: &bytes.Buffer{}}
		c.Writer = w
		c.Next()

		if c.Writer.Status() != http.StatusOK || w.buf.Len() == 0 {
			return
		}
		sum := sha256.Sum256(w.buf.Bytes())
		etag := `"` + hex.EncodeToString(sum[:]) + `"`
		c.Header("ETag", etag)
		c.Header("Cache-Control", "public, max-age="+strconv.Itoa(int(ttl.Seconds())))

		mu.Lock()
		entries[key] = entry{etag: etag, body: append([]byte(nil), w.buf.Bytes()...), at: now}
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
}

// responseCapture mirrors written bytes to the real writer and a buffer.
type responseCapture struct {
	gin.ResponseWriter
	buf *bytes.Buffer
}

func (w *responseCapture) Write(b []byte) (int, error) {
	w.buf.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *responseCapture) WriteString(s string) (int, error) {
	w.buf.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}
