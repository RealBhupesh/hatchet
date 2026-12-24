package rabbitmq

import (
	"errors"
	"fmt"
	"testing"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"
)

func TestIsConsumerTimeoutUnsupported(t *testing.T) {
	unsupported := &amqp.Error{
		Code:   amqp.PreconditionFailed,
		Reason: "PRECONDITION_FAILED - invalid arg 'x-consumer-timeout' for queue 'q' in vhost '/' of queue type rabbit_classic_queue",
	}

	assert.True(t, isConsumerTimeoutUnsupported(unsupported))
	assert.True(t, isConsumerTimeoutUnsupported(fmt.Errorf("wrapped: %w", unsupported)))

	assert.False(t, isConsumerTimeoutUnsupported(nil))
	assert.False(t, isConsumerTimeoutUnsupported(errors.New(unsupported.Reason)))
	assert.False(t, isConsumerTimeoutUnsupported(&amqp.Error{
		Code:   amqp.PreconditionFailed,
		Reason: "PRECONDITION_FAILED - inequivalent arg 'x-message-ttl' for queue 'q' in vhost '/'",
	}))
}
