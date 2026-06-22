package main

import (
	"log"
	"net"

	grpcserver "github.com/mgiks/gether/services/room-service/internal/grpc-server"
	"github.com/mgiks/gether/services/room-service/internal/service"
	"github.com/mgiks/gether/services/room-service/internal/store"
	"github.com/mgiks/gether/shared/proto/room"
	"google.golang.org/grpc"
)

const port = ":9090"

func main() {
	log.Println("starting Room service...")

	storage := store.NewInMemStore()

	svc := service.NewService(storage)

	srv := grpcserver.NewServer(svc)

	// TODO: add appropriate grpc options
	grpcOpts := []grpc.ServerOption{}
	grpcServer := grpc.NewServer(grpcOpts...)

	room.RegisterRoomServiceServer(grpcServer, srv)

	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Printf("Room service failed to start listening on %v: %v\n", port, err)
		return
	}

	log.Printf("Room service's grpc server listening on %s\n", port)

	log.Fatalf("Room service failed to serve: %v\n", grpcServer.Serve(lis))
}
