// Package mq is a small RabbitMQ helper built on github.com/rabbitmq/amqp091-go,
// the maintained successor of github.com/streadway/amqp.
//
// Queue, exchange and message parameters (durable, persistent, manual ack,
// requeue on error) are kept identical to the previously used helper so
// existing brokers and queues keep working unchanged.
package mq

import (
	"context"
	"errors"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	log "github.com/sirupsen/logrus"
)

type (
	Queue    string
	Exchange string
)

// Consumer handles one delivery. Returning an error requeues the message
// when ConsumerOptions.RetryOnError is set, otherwise it is acknowledged.
type Consumer interface {
	Callback(msg amqp.Delivery) error
}

type ConsumerOptions struct {
	Workers       int
	PrefetchLimit int
	RetryOnError  bool
	RetryDelay    time.Duration
}

func InitDefaultConsumerOptions(workers int) ConsumerOptions {
	return ConsumerOptions{
		Workers:       workers,
		PrefetchLimit: 10,
		RetryOnError:  true,
		RetryDelay:    time.Second,
	}
}

var (
	mu   sync.RWMutex
	conn *amqp.Connection
	ch   *amqp.Channel
)

var errNotInitialized = errors.New("mq: not initialized, call Init first")

// Init dials the broker and opens the shared channel.
func Init(url string) error {
	c, err := amqp.Dial(url)
	if err != nil {
		return err
	}
	channel, err := c.Channel()
	if err != nil {
		_ = c.Close()
		return err
	}
	mu.Lock()
	conn, ch = c, channel
	mu.Unlock()
	return nil
}

// Close closes the shared channel and connection.
func Close() error {
	mu.Lock()
	defer mu.Unlock()
	if conn == nil {
		return nil
	}
	if ch != nil {
		if err := ch.Close(); err != nil {
			log.Error(err)
		}
	}
	return conn.Close()
}

func channel() (*amqp.Channel, error) {
	mu.RLock()
	defer mu.RUnlock()
	if ch == nil {
		return nil, errNotInitialized
	}
	return ch, nil
}

func isClosed() bool {
	mu.RLock()
	defer mu.RUnlock()
	return conn == nil || conn.IsClosed()
}

func publish(exchange, key string, body []byte) error {
	c, err := channel()
	if err != nil {
		return err
	}
	return c.PublishWithContext(context.Background(), exchange, key, false, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent,
		ContentType:  "text/plain",
		Body:         body,
	})
}

// Declare declares a durable, non-exclusive queue.
func (q Queue) Declare() error {
	c, err := channel()
	if err != nil {
		return err
	}
	_, err = c.QueueDeclare(string(q), true, false, false, false, nil)
	return err
}

// Publish sends a persistent message to the queue via the default exchange.
func (q Queue) Publish(body []byte) error {
	return publish("", string(q), body)
}

// Declare declares a durable exchange of the given kind.
func (e Exchange) Declare(kind string) error {
	c, err := channel()
	if err != nil {
		return err
	}
	return c.ExchangeDeclare(string(e), kind, true, false, false, false, nil)
}

// Bind binds the queues to the exchange with an empty routing key.
func (e Exchange) Bind(queues []Queue) error {
	c, err := channel()
	if err != nil {
		return err
	}
	for _, q := range queues {
		if err := c.QueueBind(string(q), "", string(e), false, nil); err != nil {
			return err
		}
	}
	return nil
}

// Publish sends a persistent message to the exchange.
func (e Exchange) Publish(body []byte) error {
	return publish(string(e), "", body)
}

// RunConsumer consumes the queue with options.Workers goroutines until ctx is
// cancelled or the delivery channel closes. Each consumer gets its own AMQP
// channel, so its prefetch limit applies to it alone.
func (q Queue) RunConsumer(consumer Consumer, options ConsumerOptions, ctx context.Context) {
	mu.RLock()
	c := conn
	mu.RUnlock()
	if c == nil {
		log.Fatal(errNotInitialized)
	}
	consumerCh, err := c.Channel()
	if err != nil {
		log.Fatal("mq: open channel for ", string(q), ": ", err)
	}
	defer func() { _ = consumerCh.Close() }()

	// Per-consumer prefetch (global=false), set before Consume so it applies.
	if err := consumerCh.Qos(options.PrefetchLimit, 0, false); err != nil {
		log.Error("mq: no qos limit: ", err)
	}
	deliveries, err := consumerCh.Consume(string(q), "", false, false, false, false, nil)
	if err != nil {
		log.Fatal("mq: consume ", string(q), ": ", err)
	}

	// On return: stop feeding workers, wait for in-flight callbacks to
	// ack/reject, and only then (earlier defer) close the channel, so acks are
	// not lost and messages are not redelivered and processed twice.
	jobs := make(chan amqp.Delivery)
	var wg sync.WaitGroup
	defer func() {
		close(jobs)
		wg.Wait()
	}()
	for w := 0; w < options.Workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			worker(jobs, consumer, options)
		}()
	}

	for {
		select {
		case <-ctx.Done():
			log.Info("Consumer stopped")
			return
		case msg, ok := <-deliveries:
			if !ok {
				log.Error("mq: delivery channel closed for queue ", string(q))
				return
			}
			jobs <- msg
		}
	}
}

func worker(jobs <-chan amqp.Delivery, consumer Consumer, options ConsumerOptions) {
	for msg := range jobs {
		err := consumer.Callback(msg)
		if err != nil {
			log.Error(err)
		}
		if err != nil && options.RetryOnError {
			time.Sleep(options.RetryDelay)
			if err := msg.Reject(true); err != nil {
				log.Error(err)
			}
			continue
		}
		if err := msg.Ack(false); err != nil {
			log.Error(err)
		}
	}
}

// FatalWorker exits the process when the broker connection is lost.
func FatalWorker(timeout time.Duration) {
	log.Info("Run MQ FatalWorker")
	for {
		if isClosed() {
			log.Fatal("MQ is not available now")
		}
		time.Sleep(timeout)
	}
}
