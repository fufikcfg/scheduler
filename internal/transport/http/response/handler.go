package response

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/fufikcfg/scheduler/internal/apperrors"
	"github.com/fufikcfg/scheduler/internal/logger"
	"go.uber.org/zap"
)

type Response struct {
	logger *logger.Logger
	rw     http.ResponseWriter
}

func NewResponse(
	logger *logger.Logger,
	rw http.ResponseWriter,
) *Response {
	return &Response{
		logger: logger,
		rw:     rw,
	}
}

func (r *Response) Response(
	statusCode int,
	body any,
) {
	r.rw.WriteHeader(statusCode)

	if err := json.NewEncoder(r.rw).Encode(body); err != nil {
		r.logger.Error("encoding response body", zap.Error(err))
	}

}

func (r *Response) ErrorResponse(err error, msg string) {
	var (
		statusCode int
		logFunc    func(string, ...zap.Field)
	)

	switch {
	case errors.Is(err, apperrors.ErrorInvalidArgument):
		statusCode = http.StatusBadRequest
		logFunc = r.logger.Warn
	case errors.Is(err, apperrors.ErrorNotFound):
		statusCode = http.StatusNotFound
		logFunc = r.logger.Info
	case errors.Is(err, apperrors.ErrorConflict):
		statusCode = http.StatusConflict
		logFunc = r.logger.Warn

	default:
		statusCode = http.StatusInternalServerError
		logFunc = r.logger.Error
	}

	logFunc(msg, zap.Error(err))

	r.rw.WriteHeader(statusCode)
	response := map[string]string{
		"message": msg,
		"error":   err.Error(),
	}

	r.Response(statusCode, response)
}
