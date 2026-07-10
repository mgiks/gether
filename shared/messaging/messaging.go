package messaging

import (
	"context"

	"github.com/mgiks/gether/shared/contracts"
	"github.com/mgiks/gether/shared/types"
)

type MessageBroker interface {
	types.ConnCloser
	PublishWithContext(ctx context.Context, exchange string, routingKey contracts.Contract, msg Message) error
	ConsumeMessages(ctx context.Context, queue string) (chan Message, error)
}
