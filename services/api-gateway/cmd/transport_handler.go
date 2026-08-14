package main

import (
	"net/http"

	grpcclients "github.com/mgiks/gether/services/api-gateway/internal/grpc-clients"
	wsmanager "github.com/mgiks/gether/services/api-gateway/internal/ws-manager"
	"github.com/mgiks/gether/shared/logging"
	"github.com/mgiks/gether/shared/messaging"
)

type transportHandler struct {
	roomService grpcclients.RoomServiceClient
	authService grpcclients.AuthServiceClient
	ytService   grpcclients.YtServiceClient
	wsManager   *wsmanager.WsManager
	msgBroker   messaging.MessageBroker
	logger      logging.Logger
}

func (h transportHandler) internalServerError(w http.ResponseWriter, r *http.Request, err error) {
	h.logger.Errorw("internal server error", "method", r.Method, "path", r.URL.Path, "status", http.StatusInternalServerError, "err", err)
	jsonError(w, http.StatusInternalServerError, "internal server error")
}

func (h transportHandler) badRequestResponse(w http.ResponseWriter, msg any) {
	jsonError(w, http.StatusBadRequest, msg)
}

func (h transportHandler) unauthorizedResponse(w http.ResponseWriter, msg string) {
	jsonError(w, http.StatusUnauthorized, msg)
}

func newTransportHandler(
	roomService grpcclients.RoomServiceClient,
	authService grpcclients.AuthServiceClient,
	ytService grpcclients.YtServiceClient,
	wsManager *wsmanager.WsManager,
	msgBroker messaging.MessageBroker, logger logging.Logger,
) transportHandler {
	return transportHandler{
		roomService: roomService,
		authService: authService,
		ytService:   ytService,
		wsManager:   wsManager,
		msgBroker:   msgBroker,
		logger:      logger,
	}
}
