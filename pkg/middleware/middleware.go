// Package middleware holds the HTTP, logging and process helpers used by the
// blockatlas services (response cache, request logger, Sentry reporting,
// graceful shutdown).
package middleware

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

// Logger returns a gin access logger with a compact single-line format.
func Logger() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(p gin.LogFormatterParams) string {
		return fmt.Sprintf("%s - \"%s %s %s %d %s \"%s\" %s\"\n",
			p.ClientIP, p.Method, p.Path, p.Request.Proto, p.StatusCode,
			p.Latency, p.Request.UserAgent(), p.ErrorMessage)
	})
}

// SetupGracefulShutdown blocks until SIGINT or SIGTERM, then waits timeout so
// in-flight work can finish before the caller returns.
func SetupGracefulShutdown(timeout time.Duration) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("Shutdown timeout: ", timeout)
	time.Sleep(timeout)
	log.Info("Exiting gracefully")
}
