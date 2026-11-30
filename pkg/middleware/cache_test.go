package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func newRouter(status *int, calls *int) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/x", CacheMiddleware(time.Minute, func(c *gin.Context) {
		*calls++
		c.JSON(*status, gin.H{"n": *calls})
	}))
	return r
}

func get(r *gin.Engine, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestCacheMiddleware_CachesOK(t *testing.T) {
	responseCache.Flush()
	status, calls := http.StatusOK, 0
	r := newRouter(&status, &calls)

	first := get(r, "/x?a=1")
	second := get(r, "/x?a=1")

	assert.Equal(t, 1, calls, "handler should run once")
	assert.Equal(t, http.StatusOK, second.Code)
	assert.Equal(t, first.Body.String(), second.Body.String())
	assert.Contains(t, second.Header().Get("Content-Type"), "application/json")
	assert.Equal(t, "max-age=60", first.Header().Get("Cache-Control"))
	assert.Equal(t, "max-age=60", second.Header().Get("Cache-Control"))

	get(r, "/x?a=2")
	assert.Equal(t, 2, calls, "different URL is a different key")
}

func TestCacheMiddleware_DoesNotCacheErrors(t *testing.T) {
	responseCache.Flush()
	status, calls := http.StatusBadGateway, 0
	r := newRouter(&status, &calls)

	get(r, "/x")
	w := get(r, "/x")

	assert.Equal(t, 2, calls)
	assert.Equal(t, http.StatusBadGateway, w.Code)
}

func TestCacheMiddleware_EntryLimit(t *testing.T) {
	responseCache.Flush()
	status, calls := http.StatusOK, 0
	r := newRouter(&status, &calls)

	for i := 0; i < maxCacheEntries+50; i++ {
		get(r, "/x?junk="+strconv.Itoa(i))
	}
	assert.Equal(t, maxCacheEntries, responseCache.ItemCount())
}

func TestCacheMiddleware_LargeBodyBypassesCache(t *testing.T) {
	responseCache.Flush()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	var gotLen int
	r.POST("/p", CacheMiddleware(time.Minute, func(c *gin.Context) {
		b, _ := io.ReadAll(c.Request.Body)
		gotLen = len(b)
		c.String(http.StatusOK, "ok")
	}))

	big := strings.Repeat("a", maxKeyBodyBytes+10)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/p", strings.NewReader(big)))

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, len(big), gotLen, "handler must still see the full body")
	assert.Equal(t, 0, responseCache.ItemCount())
}

func TestCacheMiddleware_ErrorsAreNoStore(t *testing.T) {
	responseCache.Flush()
	status, calls := http.StatusInternalServerError, 0
	r := newRouter(&status, &calls)

	w := get(r, "/x")
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
}
