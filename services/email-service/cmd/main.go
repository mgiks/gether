package main

import (
	"net"

	grpcserver "github.com/mgiks/gether/services/email-service/internal/grpc-server"
	"github.com/mgiks/gether/services/email-service/internal/service"
	"github.com/mgiks/gether/shared/env"
	"github.com/mgiks/gether/shared/logging"
	"github.com/mgiks/gether/shared/messaging"
	"github.com/mgiks/gether/shared/proto/email"
	"google.golang.org/grpc"
)

const port = ":9093"

func main() {
	debugMode := env.GetBool("DEBUG", false)

	logger, err := logging.NewZapLogger("email service", debugMode)
	if err != nil {
		logger.Fatalw("failed to initialize logger", "err", err)
	}

	logger.Info("starting...")

	logger.Info("connecting to rabbitMq...")
	rmq, err := messaging.NewRabbitMq(logger)
	if err != nil {
		logger.Fatalw("failed to connect to rabbitMq", "err", err)
	}
	defer rmq.CloseConn()
	logger.Info("successfully connected to rabbitMq")

	apiToken := env.GetString("MAILTRAP_API_TOKEN", "")
	service.NewService(apiToken)

	logger.Info("initializing grpc server...")
	srv, err := grpcserver.NewServer(logger, rmq)
	if err != nil {
		logger.Fatalw("failed to create grpc server", "err", err)
	}

	// TODO: add appropriate grpc options
	grpcOpts := []grpc.ServerOption{}
	grpcServer := grpc.NewServer(grpcOpts...)

	email.RegisterEmailServiceServer(grpcServer, srv)

	lis, err := net.Listen("tcp", port)
	if err != nil {
		logger.Fatalw("failed to announce on local network", "port", port, "err", err)
		return
	}

	logger.Infow("grpc server has started listening", "port", port)
	logger.Fatalw("grpc server encountered an error", "err", grpcServer.Serve(lis))
}
