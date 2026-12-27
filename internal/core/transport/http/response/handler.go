package response

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	core_errors "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/errors"
	core_logger "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/logger"
	"go.uber.org/zap"
)

type HandlerResponse struct {
	log *core_logger.Logger
	rw  http.ResponseWriter
}

func (h *HandlerResponse) HTMLResponse(html []byte) {
	h.rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	h.rw.WriteHeader(http.StatusOK)

	if _, err := h.rw.Write(html); err != nil {
		h.log.Error("Failed to write HTML response", zap.Error(err))
	}
}

func NewHandlerResponse(logger *core_logger.Logger, rw http.ResponseWriter) *HandlerResponse {
	return &HandlerResponse{
		log: logger,
		rw:  rw,
	}
}

func (h *HandlerResponse) JSONResponseHandler(statuscode int, data any) {
	isContent := statuscode != http.StatusNoContent
	if isContent {
		h.rw.Header().Set("Content-Type", "application/json")
	}

	h.rw.WriteHeader(statuscode)
	if !isContent {
		return
	}

	if err := json.NewEncoder(h.rw).Encode(data); err != nil {
		h.log.Error("Failed to encode response", zap.Error(err))
	}
}

func (h *HandlerResponse) ErrorResponse(err error, msg string) {
	var (
		statusCode int
		logfunc    func(string, ...zap.Field)
	)

	switch {
	case errors.Is(err, core_errors.ErrBadRequest):
		statusCode = http.StatusBadRequest
		logfunc = h.log.Warn

	case errors.Is(err, core_errors.ErrUnauthorized):
		statusCode = http.StatusUnauthorized
		logfunc = h.log.Warn

	case errors.Is(err, core_errors.ErrValidation):
		statusCode = http.StatusUnprocessableEntity
		logfunc = h.log.Warn

	case errors.Is(err, core_errors.ErrNotFound):
		statusCode = http.StatusNotFound
		logfunc = h.log.Warn

	case errors.Is(err, core_errors.ErrHealthCheck):
		statusCode = http.StatusServiceUnavailable
		logfunc = h.log.Warn

	case errors.Is(err, core_errors.ErrConflict):
		statusCode = http.StatusConflict
		logfunc = h.log.Warn

	case errors.Is(err, core_errors.ErrTimeout):
		statusCode = http.StatusGatewayTimeout
		logfunc = h.log.Warn

	default:
		statusCode = http.StatusInternalServerError
		logfunc = h.log.Error
	}

	logfunc(msg, zap.Error(err))

	h.errorResponse(msg, statusCode)
}

func (h *HandlerResponse) PanicResponse(p any, msg string) {
	statuscode := http.StatusInternalServerError
	err := fmt.Errorf("unexepted punic: %v", p)

	h.log.Error(msg, zap.Error(err))
	h.errorResponse(msg, statuscode)
}

func (h *HandlerResponse) errorResponse(msg string, status int) {
	h.rw.WriteHeader(status)

	response := ErrorResponse{
		Error:   http.StatusText(status),
		Message: msg,
	}

	if err := json.NewEncoder(h.rw).Encode(response); err != nil {
		h.log.Error("write HTTP error response", zap.Error(err))
	}
}
