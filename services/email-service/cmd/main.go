package main

import (
	"github.com/mgiks/gether/services/email-service/internal/service"
	"github.com/mgiks/gether/shared/env"
	"github.com/mgiks/gether/shared/logging"
	"github.com/mgiks/gether/shared/messaging"
)

func main() {
	debugMode := env.GetBool("DEBUG", false)

	logger, err := logging.NewZapLogger("email service", debugMode)
	if err != nil {
		logger.Fatalw("failed to initialize logger", "err", err)
	}

	logger.Info("starting...")

	logger.Info("connecting to rabbitMq...")
	rmq, err := messaging.NewRabbitMq(logger, 5)
	if err != nil {
		logger.Fatalw("failed to connect to rabbitMq", "err", err)
	}
	defer rmq.CloseConn()
	logger.Info("successfully connected to rabbitMq")

	apiToken := env.GetString("MAILTRAP_API_TOKEN", "")
	svc := service.NewService(apiToken)

	msgHandler := newMsgHandler(svc, rmq, logger)

	if err := msgHandler.consumeMsgs(); err != nil {
		logger.Fatalw("failed to start listening for incoming messages")
	}

	logger.Info("has started listening for incoming messages")
	select {}
}
