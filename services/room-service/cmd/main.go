package main

import (
	"net"

	grpcserver "github.com/mgiks/gether/services/room-service/internal/grpc-server"
	"github.com/mgiks/gether/services/room-service/internal/service"
	"github.com/mgiks/gether/services/room-service/internal/store"
	"github.com/mgiks/gether/shared/env"
	"github.com/mgiks/gether/shared/logging"
	"github.com/mgiks/gether/shared/proto/room"
	"google.golang.org/grpc"
)

const port = ":9090"

func main() {
	environment := env.GetString("ENVIRONMENT", "development")

	logger, err := logging.NewZapLogger(environment, "room service")
	if err != nil {
		logger.Fatalw("failed to initialize logger", "err", err)
	}

	logger.Infow("starting...")

	storage := store.NewInMemStore()

	svc := service.NewService(storage)

	srv := grpcserver.NewServer(svc, logger)

	// TODO: add appropriate grpc options
	grpcOpts := []grpc.ServerOption{}
	grpcServer := grpc.NewServer(grpcOpts...)

	room.RegisterRoomServiceServer(grpcServer, srv)

	lis, err := net.Listen("tcp", port)
	if err != nil {
		logger.Fatalw("failed to announce on local network", "port", port, "err", err)
		return
	}

	logger.Infow("grpc server has started listening", "port", port)
	logger.Fatalw("grpc server encountered an error", "err", grpcServer.Serve(lis))
}
