package errtracking

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/getsentry/sentry-go"
	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

func TestEventFromEntry(t *testing.T) {
	base := fmt.Errorf("connection refused")
	entry := log.WithFields(log.Fields{
		"tags":        Tags{"coin": "btc"},
		"fingerprint": []string{"client_errors"},
		log.ErrorKey:  fmt.Errorf("fetch block: %w", base),
		"block":       42,
	})
	entry.Level = log.ErrorLevel
	entry.Message = "Fetch Blocks Errors"

	event := eventFromEntry(entry)

	assert.Equal(t, sentry.LevelError, event.Level)
	assert.Equal(t, "Fetch Blocks Errors", event.Message)
	assert.Equal(t, "btc", event.Tags["coin"])
	assert.Equal(t, []string{"client_errors"}, event.Fingerprint)
	if assert.Len(t, event.Exception, 2) {
		assert.Equal(t, "connection refused", event.Exception[0].Value)
		assert.Equal(t, "fetch block: connection refused", event.Exception[1].Value)
		assert.NotNil(t, event.Exception[1].Stacktrace)
	}
	assert.Equal(t, 42, event.Contexts["log_fields"]["block"])
}

func TestSetupWithEmptyDSNIsNoop(t *testing.T) {
	hooks := len(log.StandardLogger().Hooks[log.ErrorLevel])
	assert.NoError(t, Setup(""))
	assert.Len(t, log.StandardLogger().Hooks[log.ErrorLevel], hooks)
}

func TestHTTPErrorHandlerIgnoresOKAndNotFound(t *testing.T) {
	for _, code := range []int{http.StatusOK, http.StatusNotFound, http.StatusBadGateway} {
		res := &http.Response{
			StatusCode: code,
			Request:    &http.Request{URL: &url.URL{Host: "api.example.com", Path: "/v1/block"}},
		}
		assert.NoError(t, HTTPErrorHandler(res, "https://api.example.com/v1/block"))
	}
}
