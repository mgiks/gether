package main

import (
	"context"
	"fmt"

	"github.com/mgiks/gether/services/email-service/internal/service"
	"github.com/mgiks/gether/shared/logging"
	"github.com/mgiks/gether/shared/messaging"
)

type msgHandler struct {
	svc       service.Service
	msgBroker messaging.MessageBroker
	logger    logging.Logger
}

func (h msgHandler) consumeMsgs() error {
	queues := []string{messaging.SendEmailQueue}

	for _, queue := range queues {
		ctx := context.Background()

		msgs, err := h.msgBroker.ConsumeMessages(ctx, queue)
		if err != nil {
			return fmt.Errorf("failed to start consuming messages: %w", err)
		}

		go func() {
			for msg := range msgs {
				h.logger.Debugw("message received", "type", msg.Type, "data", string(msg.Data))

				err := h.svc.HandleEmailMessage(ctx,
					service.EmailMessage{
						Type: msg.Type,
						Data: msg.Data,
					},
				)

				if err != nil {
					h.logger.Errorw("failed to handle email message", "err", err)
				}
			}
		}()
	}

	return nil
}

func newMsgHandler(svc service.Service, msgBroker messaging.MessageBroker, logger logging.Logger) msgHandler {
	return msgHandler{svc: svc, msgBroker: msgBroker, logger: logger}
}
