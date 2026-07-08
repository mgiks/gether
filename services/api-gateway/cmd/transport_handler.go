package main

import (
	"net/http"

	wsmanager "github.com/mgiks/gether/services/api-gateway/internal/ws-manager"
	"github.com/mgiks/gether/shared/logging"
	"github.com/mgiks/gether/shared/messaging"
)

type transportHandler struct {
	logger    logging.Logger
	wsManager *wsmanager.WsManager
	rmq       messaging.RabbitMq
}

func (h transportHandler) internalServerError(w http.ResponseWriter, r *http.Request, err error) {
	h.logger.Errorw("internal server error", "method", r.Method, "path", r.URL.Path, "status", http.StatusInternalServerError, "err", err)
	jsonError(w, http.StatusInternalServerError, "internal server error")
}

func (h transportHandler) badRequestResponse(w http.ResponseWriter, msg string) {
	jsonError(w, http.StatusBadRequest, msg)
}

func (h transportHandler) unauthorizedResponse(w http.ResponseWriter, msg string) {
	jsonError(w, http.StatusUnauthorized, msg)
}

func newTransportHandler(logger logging.Logger, wsManager *wsmanager.WsManager, rmq messaging.RabbitMq) transportHandler {
	return transportHandler{
		logger:    logger,
		wsManager: wsManager,
		rmq:       rmq,
	}
}
