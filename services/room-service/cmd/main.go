package main

import (
	"encoding/base64"
	"net"

	grpcserver "github.com/mgiks/gether/services/room-service/internal/grpc-server"
	roommanager "github.com/mgiks/gether/services/room-service/internal/room-manager"
	"github.com/mgiks/gether/services/room-service/internal/service"
	"github.com/mgiks/gether/services/room-service/internal/store"
	"github.com/mgiks/gether/shared/env"
	"github.com/mgiks/gether/shared/logging"
	"github.com/mgiks/gether/shared/messaging"
	"github.com/mgiks/gether/shared/proto/room"
	"google.golang.org/grpc"
)

const port = ":9090"

func main() {
	debugMode := env.GetBool("DEBUG", false)

	logger, err := logging.NewZapLogger("room service", debugMode)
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

	key := env.GetString("JWT_TOKEN_SECRET", "c2VjcmV0") // c2VjcmV0 - base 64 encoding of string 'secret'
	environment := env.GetString("ENVIRONMENT", "development")

	if environment != "development" && key == "c2VjcmV0" {
		logger.Fatalw("environment variable not set", "key", "JWT_TOKEN_SECRET")
	}

	secret, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		logger.Fatalw("failed to decode key as a byte slice")
	}

	storage := store.NewInMemStore()
	roomMngr := roommanager.NewRoomManager()

	svc := service.NewService(storage, roomMngr, logger, rmq, secret)

	logger.Info("initializing grpc server...")
	srv, err := grpcserver.NewServer(svc, logger, rmq)
	if err != nil {
		logger.Fatalw("failed to create grpc server", "err", err)
	}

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
