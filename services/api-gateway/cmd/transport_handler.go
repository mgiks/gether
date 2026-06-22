package main

import (
	"net/http"

	"github.com/mgiks/gether/shared/logging"
)

type transportHandler struct {
	logger logging.Logger
}

func (h transportHandler) internalServerError(w http.ResponseWriter, r *http.Request, err error) {
	h.logger.Errorw("internal server error", "method", r.Method, "path", r.URL.Path, "status", http.StatusInternalServerError, "err", err)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

func (h transportHandler) badRequest(w http.ResponseWriter, msg string) {
	http.Error(w, msg, http.StatusBadRequest)
}

func newTransportHandler(logger logging.Logger) transportHandler {
	return transportHandler{
		logger: logger,
	}
}
