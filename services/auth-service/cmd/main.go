package main

import (
	"net"

	grpcserver "github.com/mgiks/gether/services/auth-service/internal/grpc-server"
	"github.com/mgiks/gether/services/auth-service/internal/service"
	"github.com/mgiks/gether/services/auth-service/internal/store"
	"github.com/mgiks/gether/shared/env"
	"github.com/mgiks/gether/shared/logging"
	"github.com/mgiks/gether/shared/proto/auth"
	"google.golang.org/grpc"
)

const port = ":9091"

func main() {
	debugMode := env.GetBool("DEBUG", false)

	logger, err := logging.NewZapLogger("auth service", debugMode)
	if err != nil {
		logger.Fatalw("failed to initialize logger", "err", err)
	}

	logger.Info("starting...")

	storage := store.NewInMemStore()
	svc := service.NewService(storage)

	logger.Info("initializing grpc server...")

	srv, err := grpcserver.NewServer(svc, logger)
	if err != nil {
		logger.Fatalw("failed to create grpc server", "err", err)
	}

	// TODO: add appropriate grpc options
	grpcOpts := []grpc.ServerOption{}
	grpcServer := grpc.NewServer(grpcOpts...)

	auth.RegisterAuthServiceServer(grpcServer, srv)

	lis, err := net.Listen("tcp", port)
	if err != nil {
		logger.Fatalw("failed to announce on local network", "port", port, "err", err)
		return
	}

	logger.Infow("grpc server has started listening", "port", port)
	logger.Fatalw("grpc server encountered an error", "err", grpcServer.Serve(lis))
}
