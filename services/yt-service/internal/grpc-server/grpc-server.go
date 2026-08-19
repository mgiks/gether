package grpcserver

import (
	"context"

	"github.com/mgiks/gether/services/yt-service/internal/service"
	ytPb "github.com/mgiks/gether/shared/proto/yt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ytServiceServer struct {
	ytPb.UnimplementedYtServiceServer
	svc service.Service
}

func (s ytServiceServer) GetSearchSuggestions(ctx context.Context, r *ytPb.GetSearchSuggestionsRequest) (*ytPb.GetSearchSuggestionsResponse, error) {
	suggestions, err := s.svc.GetSearchSuggestions(ctx, r.GetQuery())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &ytPb.GetSearchSuggestionsResponse{Suggestions: suggestions}, nil
}

func (s ytServiceServer) GetSearchResults(ctx context.Context, r *ytPb.GetSearchResultsRequest) (*ytPb.GetSearchResultsResponse, error) {
	videos, nextPageToken, err := s.svc.GetSearchResults(ctx, r.GetQuery(), r.PageToken)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &ytPb.GetSearchResultsResponse{Videos: videos.ToProto(), NextPageToken: nextPageToken}, nil
}

func NewServer(svc service.Service) (ytServiceServer, error) {
	srv := ytServiceServer{svc: svc}
	return srv, nil
}
