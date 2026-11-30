package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/getsentry/sentry-go"
	log "github.com/sirupsen/logrus"
)

// Tags are Sentry tags attached to a log entry via the "tags" field.
type Tags map[string]string

const flushTimeout = 2 * time.Second

// SetupSentry initialises sentry-go and forwards logrus Error, Fatal and
// Panic entries to Sentry. An empty DSN leaves Sentry disabled.
func SetupSentry(dsn string) error {
	if dsn == "" {
		return nil
	}
	if err := sentry.Init(sentry.ClientOptions{
		Dsn:              dsn,
		AttachStacktrace: true,
	}); err != nil {
		return err
	}
	log.AddHook(sentryHook{hub: sentry.CurrentHub()})
	return nil
}

type sentryHook struct {
	hub *sentry.Hub
}

func (sentryHook) Levels() []log.Level {
	return []log.Level{log.PanicLevel, log.FatalLevel, log.ErrorLevel}
}

func (h sentryHook) Fire(entry *log.Entry) error {
	h.hub.WithScope(func(scope *sentry.Scope) {
		scope.SetLevel(sentryLevel(entry.Level))

		extra := make(map[string]interface{}, len(entry.Data))
		var cause error
		for k, v := range entry.Data {
			switch k {
			case "tags":
				if tags, ok := v.(Tags); ok {
					scope.SetTags(tags)
				}
			case "fingerprint":
				if fp, ok := v.([]string); ok {
					scope.SetFingerprint(fp)
				}
			case log.ErrorKey:
				if err, ok := v.(error); ok {
					cause = err
				}
				extra[k] = fmt.Sprint(v)
			default:
				extra[k] = v
			}
		}
		scope.SetContext("log", extra)

		if cause != nil {
			h.hub.CaptureException(fmt.Errorf("%s: %w", entry.Message, cause))
		} else {
			h.hub.CaptureException(errors.New(entry.Message))
		}
	})
	if entry.Level <= log.FatalLevel {
		// Fatal and Panic stop the process: send before it exits.
		h.hub.Flush(flushTimeout)
	}
	return nil
}

func sentryLevel(l log.Level) sentry.Level {
	switch l {
	case log.PanicLevel, log.FatalLevel:
		return sentry.LevelFatal
	default:
		return sentry.LevelError
	}
}

// SentryErrorHandler logs (and so reports) upstream HTTP responses other than
// 200 and 404. It never fails the request.
var SentryErrorHandler = func(res *http.Response, url string) error {
	if res.StatusCode == http.StatusOK || res.StatusCode == http.StatusNotFound {
		return nil
	}
	fields := log.Fields{
		"url":         url,
		"fingerprint": []string{"client_errors"},
	}
	tags := Tags{"status_code": strconv.Itoa(res.StatusCode)}
	if res.Request != nil && res.Request.URL != nil {
		tags["host"] = res.Request.URL.Host
		tags["path"] = res.Request.URL.Path
	}
	fields["tags"] = tags
	log.WithFields(fields).Error("Client Errors")
	return nil
}
