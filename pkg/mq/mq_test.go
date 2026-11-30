package mq

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"
)

type ackRecorder struct {
	acks, rejects atomic.Int32
}

func (a *ackRecorder) Ack(uint64, bool) error        { a.acks.Add(1); return nil }
func (a *ackRecorder) Nack(uint64, bool, bool) error { return nil }
func (a *ackRecorder) Reject(uint64, bool) error     { a.rejects.Add(1); return nil }

type callbackFunc func(amqp.Delivery) error

func (f callbackFunc) Callback(d amqp.Delivery) error { return f(d) }

func TestWorkerAcksSuccessAndRequeuesErrors(t *testing.T) {
	rec := &ackRecorder{}
	jobs := make(chan amqp.Delivery, 2)
	jobs <- amqp.Delivery{Acknowledger: rec, Body: []byte("ok")}
	jobs <- amqp.Delivery{Acknowledger: rec, Body: []byte("fail")}
	close(jobs)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		worker(jobs, callbackFunc(func(d amqp.Delivery) error {
			if string(d.Body) == "fail" {
				return assert.AnError
			}
			return nil
		}), ConsumerOptions{RetryOnError: true, RetryDelay: time.Millisecond})
	}()
	wg.Wait()

	assert.EqualValues(t, 1, rec.acks.Load())
	assert.EqualValues(t, 1, rec.rejects.Load())
}
