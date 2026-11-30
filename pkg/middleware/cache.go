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

// Limits that keep the public, unauthenticated response cache bounded:
// unique query strings or request bodies cannot grow memory without limit.
const (
	maxCacheEntries   = 1024
	maxKeyBodyBytes   = 64 << 10 // larger request bodies bypass the cache
	maxCachedRespSize = 1 << 20  // larger responses are served but not stored
)

type cachedResponse struct {
	status int
	header http.Header
	body   []byte
}

var responseCache = gocache.New(5*time.Minute, 5*time.Minute)

// CacheMiddleware wraps handle and caches successful (200) responses in memory
// for expiration, keyed by method, URL and request body. 200 responses carry a
// matching Cache-Control max-age; other statuses get no-store so clients and
// proxies do not keep serving errors.
func CacheMiddleware(expiration time.Duration, handle gin.HandlerFunc) gin.HandlerFunc {
	maxAge := fmt.Sprintf("max-age=%d", uint(expiration.Seconds()))
	return func(c *gin.Context) {
		key, ok := cacheKey(c)
		if !ok {
			rec := &recordingWriter{ResponseWriter: c.Writer, maxAge: maxAge, noRecord: true}
			c.Writer = rec
			handle(c)
			c.Writer = rec.ResponseWriter
			return
		}

		if v, found := responseCache.Get(key); found {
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

		rec := &recordingWriter{ResponseWriter: c.Writer, maxAge: maxAge}
		c.Writer = rec
		handle(c)
		c.Writer = rec.ResponseWriter

		if !c.IsAborted() && rec.Status() == http.StatusOK && !rec.overflow &&
			responseCache.ItemCount() < maxCacheEntries {
			responseCache.Set(key, cachedResponse{
				status: http.StatusOK,
				header: rec.Header().Clone(),
				body:   rec.buf.Bytes(),
			}, expiration)
		}
	}
}

// cacheKey hashes method, URL and body. It reports false, leaving the body
// intact for the handler, when the body is too large to be worth caching.
func cacheKey(c *gin.Context) (string, bool) {
	var body []byte
	if c.Request.Body != nil {
		read, _ := io.ReadAll(io.LimitReader(c.Request.Body, maxKeyBodyBytes+1))
		if len(read) > maxKeyBodyBytes {
			c.Request.Body = readCloser{io.MultiReader(bytes.NewReader(read), c.Request.Body), c.Request.Body}
			return "", false
		}
		body = read
		c.Request.Body = io.NopCloser(bytes.NewReader(body))
	}
	sum := sha256.Sum256(append([]byte(c.Request.Method+" "+c.Request.URL.String()+"\n"), body...))
	return base64.RawURLEncoding.EncodeToString(sum[:]), true
}

type readCloser struct {
	io.Reader
	io.Closer
}

// recordingWriter passes the response through, sets Cache-Control from the
// final status just before headers are sent, and keeps a copy of the body up
// to maxCachedRespSize.
type recordingWriter struct {
	gin.ResponseWriter
	maxAge     string
	headerDone bool
	noRecord   bool
	buf        bytes.Buffer
	overflow   bool
}

func (w *recordingWriter) setCacheControl() {
	if w.headerDone {
		return
	}
	w.headerDone = true
	if w.Status() == http.StatusOK {
		w.Header().Set("Cache-Control", w.maxAge)
	} else {
		w.Header().Set("Cache-Control", "no-store")
	}
}

func (w *recordingWriter) WriteHeaderNow() {
	w.setCacheControl()
	w.ResponseWriter.WriteHeaderNow()
}

func (w *recordingWriter) record(n int, write func()) {
	w.setCacheControl()
	if w.noRecord || w.overflow {
		return
	}
	if w.buf.Len()+n > maxCachedRespSize {
		w.overflow = true
		w.buf = bytes.Buffer{}
		return
	}
	write()
}

func (w *recordingWriter) Write(b []byte) (int, error) {
	w.record(len(b), func() { w.buf.Write(b) })
	return w.ResponseWriter.Write(b)
}

func (w *recordingWriter) WriteString(s string) (int, error) {
	w.record(len(s), func() { w.buf.WriteString(s) })
	return w.ResponseWriter.WriteString(s)
}
