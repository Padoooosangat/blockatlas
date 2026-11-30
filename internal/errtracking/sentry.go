// Package errtracking reports errors to Sentry through the maintained
// sentry-go SDK. It replaces the deprecated raven-go based helpers.
package errtracking

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/getsentry/sentry-go"
	log "github.com/sirupsen/logrus"
)

const flushTimeout = 2 * time.Second

// Tags is the value type of the "tags" log field. Entries are sent to Sentry
// as event tags.
type Tags map[string]string

// Setup initialises Sentry and forwards error, fatal and panic log entries to
// it. An empty DSN leaves error reporting disabled.
func Setup(dsn string) error {
	if dsn == "" {
		return nil
	}
	if err := sentry.Init(sentry.ClientOptions{
		Dsn:              dsn,
		AttachStacktrace: true,
	}); err != nil {
		return err
	}
	log.AddHook(&hook{hub: sentry.CurrentHub()})
	return nil
}

// HTTPErrorHandler logs unexpected HTTP responses from blockchain APIs so they
// reach Sentry, grouped under one fingerprint.
func HTTPErrorHandler(res *http.Response, url string) error {
	if res.StatusCode == http.StatusOK || res.StatusCode == http.StatusNotFound {
		return nil
	}
	log.WithFields(log.Fields{
		"tags": Tags{
			"status_code": strconv.Itoa(res.StatusCode),
			"host":        res.Request.URL.Host,
			"path":        res.Request.URL.Path,
		},
		"url":         url,
		"fingerprint": []string{"client_errors"},
	}).Error("Client Errors")
	return nil
}

type hook struct {
	hub *sentry.Hub
}

func (h *hook) Levels() []log.Level {
	return []log.Level{log.PanicLevel, log.FatalLevel, log.ErrorLevel}
}

func (h *hook) Fire(entry *log.Entry) error {
	event := eventFromEntry(entry)
	h.hub.CaptureEvent(event)
	if entry.Level <= log.FatalLevel {
		h.hub.Flush(flushTimeout)
	}
	return nil
}

func eventFromEntry(entry *log.Entry) *sentry.Event {
	event := sentry.NewEvent()
	event.Level = sentryLevel(entry.Level)
	event.Message = entry.Message
	event.Timestamp = entry.Time

	fields := sentry.Context{}
	for key, value := range entry.Data {
		switch key {
		case "tags":
			if tags, ok := value.(Tags); ok {
				for k, v := range tags {
					event.Tags[k] = v
				}
				continue
			}
		case "fingerprint":
			if fp, ok := value.([]string); ok {
				event.Fingerprint = fp
				continue
			}
		case log.ErrorKey:
			if err, ok := value.(error); ok {
				event.Exception = exceptions(err)
				continue
			}
		}
		fields[key] = value
	}
	if len(fields) > 0 {
		event.Contexts["log_fields"] = fields
	}
	return event
}

func exceptions(err error) []sentry.Exception {
	var list []sentry.Exception
	for err != nil {
		list = append(list, sentry.Exception{
			Type:  "error",
			Value: err.Error(),
		})
		err = errors.Unwrap(err)
	}
	// Sentry expects the outermost error last.
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}
	if len(list) > 0 {
		list[len(list)-1].Stacktrace = sentry.NewStacktrace()
	}
	return list
}

func sentryLevel(level log.Level) sentry.Level {
	switch level {
	case log.PanicLevel, log.FatalLevel:
		return sentry.LevelFatal
	case log.ErrorLevel:
		return sentry.LevelError
	case log.WarnLevel:
		return sentry.LevelWarning
	case log.InfoLevel:
		return sentry.LevelInfo
	default:
		return sentry.LevelDebug
	}
}
