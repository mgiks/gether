package grpcclients

import (
	"context"
	"fmt"

	"github.com/mgiks/gether/shared/conn-closer"
	"github.com/mgiks/gether/shared/env"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/mgiks/gether/shared/proto/yt"
)

type YtServiceClient interface {
	conncloser.ConnCloser
	pb.YtServiceClient
}

type ytServiceClient struct {
	ysc  pb.YtServiceClient
	conn *grpc.ClientConn
}

func (c ytServiceClient) GetSearchSuggestions(ctx context.Context, in *pb.GetSearchSuggestionsRequest, opts ...grpc.CallOption) (*pb.GetSearchSuggestionsResponse, error) {
	return c.ysc.GetSearchSuggestions(ctx, in, opts...)
}

func (c ytServiceClient) GetSearchResults(ctx context.Context, in *pb.GetSearchResultsRequest, opts ...grpc.CallOption) (*pb.GetSearchResultsResponse, error) {
	return c.ysc.GetSearchResults(ctx, in, opts...)
}

func (c ytServiceClient) CloseConn() error {
	return c.conn.Close()
}

func NewYtServiceClient() (ytServiceClient, error) {
	url := env.GetString("YT_SERVICE_URL", "yt-service:9092")

	// TODO: add more proper client options
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
	}

	conn, err := grpc.NewClient(url, opts...)
	if err != nil {
		return ytServiceClient{}, fmt.Errorf("failed to create grpc client: %w", err)
	}

	ysc := pb.NewYtServiceClient(conn)

	return ytServiceClient{
		conn: conn,
		ysc:  ysc,
	}, nil
}
