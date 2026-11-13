package messaging

import (
	"context"

	"github.com/mgiks/gether/shared/conn-closer"
)

type MessageBroker interface {
	conncloser.ConnCloser
	MessagePublisher
	MessageConsumer
}

type MessagePublisher interface {
	PublishToRoomExchangeWithContext(ctx context.Context, msg Message) error
	PublishToEmailExchangeWithContext(ctx context.Context, msg Message) error
}

type MessageConsumer interface {
	ConsumeMessages(ctx context.Context, queue string) (chan Message, error)
}
