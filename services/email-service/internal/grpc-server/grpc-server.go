package grpcserver

import (
	"context"

	"github.com/mgiks/gether/shared/logging"
	"github.com/mgiks/gether/shared/messaging"
	emailPb "github.com/mgiks/gether/shared/proto/email"
)

type emailServiceServer struct {
	emailPb.UnimplementedEmailServiceServer
	logger    logging.Logger
	msgBroker messaging.MessageBroker
}

func (s emailServiceServer) SendEmail(ctx context.Context, r *emailPb.SendEmailRequest) (*emailPb.SendEmailResponse, error) {
	return &emailPb.SendEmailResponse{}, nil
}

func NewServer(logger logging.Logger, msgBroker messaging.MessageBroker) (emailServiceServer, error) {
	srv := emailServiceServer{
		logger:    logger,
		msgBroker: msgBroker,
	}

	return srv, nil
}
