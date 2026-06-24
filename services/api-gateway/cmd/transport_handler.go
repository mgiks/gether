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
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

func (h transportHandler) badRequest(w http.ResponseWriter, msg string) {
	http.Error(w, msg, http.StatusBadRequest)
}

func newTransportHandler(logger logging.Logger, wsManager *wsmanager.WsManager, rmq messaging.RabbitMq) transportHandler {
	return transportHandler{
		logger:    logger,
		wsManager: wsManager,
		rmq:       rmq,
	}
}
