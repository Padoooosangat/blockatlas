package middleware

import (
	"net/http"
	"net/http/httptest"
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
