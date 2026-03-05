package queue

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/require"
)

type testAcknowledger struct{}

func (testAcknowledger) Ack(tag uint64, multiple bool) error {
	return nil
}

func (testAcknowledger) Nack(tag uint64, multiple bool, requeue bool) error {
	return nil
}

func (testAcknowledger) Reject(tag uint64, requeue bool) error {
	return nil
}

func newLifecycleTestService() *rabbitMQService {
	return NewQueueService(rabbitMQTestConfig()).(*rabbitMQService)
}

func TestStopConsumingCancelsConsumerAndRemovesLifecycle(t *testing.T) {
	svc := newLifecycleTestService()

	doneCh := make(chan struct{})
	cancelCalled := 0
	svc.consumers["test.queue"] = &consumerLifecycle{
		handler: func(msg *QueueMessage) error { return nil },
		running: true,
		stopCh:  make(chan struct{}),
		doneCh:  doneCh,
		cancelFn: func() error {
			cancelCalled++
			close(doneCh)
			return nil
		},
	}

	err := svc.StopConsuming("test.queue")
	require.NoError(t, err)
	require.Equal(t, 1, cancelCalled)

	_, exists := svc.consumers["test.queue"]
	require.False(t, exists)
}

func TestRecoverConsumersIsIdempotent(t *testing.T) {
	svc := newLifecycleTestService()
	recovered := 0

	svc.recoverConsumeFn = func(queueName string, handler MessageHandler) error {
		recovered++
		svc.mu.Lock()
		if lifecycle, ok := svc.consumers[queueName]; ok {
			lifecycle.running = true
		}
		svc.mu.Unlock()
		return nil
	}

	svc.consumers["running.queue"] = &consumerLifecycle{
		handler: func(msg *QueueMessage) error { return nil },
		running: true,
	}
	svc.consumers["recover.queue"] = &consumerLifecycle{
		handler: func(msg *QueueMessage) error { return nil },
		running: false,
	}

	err := svc.recoverConsumers()
	require.NoError(t, err)
	require.Equal(t, 1, recovered)

	err = svc.recoverConsumers()
	require.NoError(t, err)
	require.Equal(t, 1, recovered)
}

func TestStopConsumingQueueWillNotBeRecovered(t *testing.T) {
	svc := newLifecycleTestService()
	svc.consumers["test.queue"] = &consumerLifecycle{
		handler: func(msg *QueueMessage) error { return nil },
		running: false,
		stopCh:  make(chan struct{}),
		doneCh:  make(chan struct{}),
	}

	require.NoError(t, svc.StopConsuming("test.queue"))

	recovered := 0
	svc.recoverConsumeFn = func(queueName string, handler MessageHandler) error {
		recovered++
		return nil
	}

	err := svc.recoverConsumers()
	require.NoError(t, err)
	require.Equal(t, 0, recovered)
}

func TestConsumeMessagesIsIdempotentForSameQueue(t *testing.T) {
	svc := newLifecycleTestService()
	svc.connected = true
	svc.channel = &amqp091.Channel{}

	deliveries := make(chan amqp091.Delivery)
	t.Cleanup(func() {
		close(deliveries)
	})

	consumeCalls := 0
	svc.declareQueueFn = func(queueName string) error {
		return nil
	}
	svc.consumeDeliveries = func(ch *amqp091.Channel, queueName, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp091.Table) (<-chan amqp091.Delivery, error) {
		consumeCalls++
		return deliveries, nil
	}
	svc.cancelConsumer = func(ch *amqp091.Channel, consumer string, noWait bool) error {
		return nil
	}

	handler := func(msg *QueueMessage) error { return nil }

	require.NoError(t, svc.ConsumeMessages("idempotent.queue", handler))
	require.NoError(t, svc.ConsumeMessages("idempotent.queue", handler))
	require.Equal(t, 1, consumeCalls)

	require.NoError(t, svc.StopConsuming("idempotent.queue"))
}

func TestStopConsumingPreventsFurtherHandling(t *testing.T) {
	svc := newLifecycleTestService()
	deliveries := make(chan amqp091.Delivery, 1)

	var handled atomic.Int32
	doneCh := make(chan struct{})
	lifecycle := &consumerLifecycle{
		handler: func(msg *QueueMessage) error {
			handled.Add(1)
			return nil
		},
		running:  true,
		stopCh:   make(chan struct{}),
		doneCh:   doneCh,
		cancelFn: func() error { return nil },
	}
	svc.consumers["stop.queue"] = lifecycle

	go svc.processMessages("stop.queue", deliveries, lifecycle.handler, lifecycle.stopCh, lifecycle.doneCh)

	require.NoError(t, svc.StopConsuming("stop.queue"))

	deliveries <- amqp091.Delivery{
		Acknowledger: testAcknowledger{},
		DeliveryTag:  1,
		Body:         []byte(`{"id":"after-stop","type":"notification"}`),
	}
	close(deliveries)

	time.Sleep(50 * time.Millisecond)
	require.Equal(t, int32(0), handled.Load())
}
