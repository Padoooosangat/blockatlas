package middleware

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	gocache "github.com/patrickmn/go-cache"
)

type cachedResponse struct {
	status int
	header http.Header
	body   []byte
}

var responseCache = gocache.New(5*time.Minute, 5*time.Minute)

// CacheMiddleware wraps handle and caches successful (200) responses in memory
// for expiration, keyed by request URL and body. Every response carries a
// matching Cache-Control max-age header.
func CacheMiddleware(expiration time.Duration, handle gin.HandlerFunc) gin.HandlerFunc {
	maxAge := fmt.Sprintf("max-age=%d", uint(expiration.Seconds()))
	return func(c *gin.Context) {
		key := cacheKey(c)

		if v, ok := responseCache.Get(key); ok {
			cached := v.(cachedResponse)
			h := c.Writer.Header()
			for k, vals := range cached.header {
				h[k] = append([]string(nil), vals...)
			}
			h.Set("Cache-Control", maxAge)
			c.Data(cached.status, h.Get("Content-Type"), cached.body)
			c.Abort()
			return
		}

		rec := &recordingWriter{ResponseWriter: c.Writer}
		c.Writer = rec
		c.Header("Cache-Control", maxAge)
		handle(c)
		c.Writer = rec.ResponseWriter

		if !c.IsAborted() && rec.Status() == http.StatusOK {
			responseCache.Set(key, cachedResponse{
				status: http.StatusOK,
				header: rec.Header().Clone(),
				body:   rec.buf.Bytes(),
			}, expiration)
		}
	}
}

func cacheKey(c *gin.Context) string {
	var body []byte
	if c.Request.Body != nil {
		body, _ = io.ReadAll(c.Request.Body)
		c.Request.Body = io.NopCloser(bytes.NewReader(body))
	}
	sum := sha256.Sum256(append([]byte(c.Request.Method+" "+c.Request.URL.String()+"\n"), body...))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// recordingWriter passes the response through and keeps a copy of the body.
type recordingWriter struct {
	gin.ResponseWriter
	buf bytes.Buffer
}

func (w *recordingWriter) Write(b []byte) (int, error) {
	w.buf.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *recordingWriter) WriteString(s string) (int, error) {
	w.buf.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}
