package response

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/logger"
	"go.uber.org/zap"
)

const (
	statusSuccess = "success"
	statusError   = "error"
)

type Response struct {
	logger *logger.Logger
	rw     http.ResponseWriter
}

type envelope struct {
	Status string `json:"status"`
	Data   any    `json:"data"`
}

type errorData struct {
	Message     string              `json:"message"`
	Code        int                 `json:"code"`
	Description string              `json:"description"`
	Fields      []apperr.FieldError `json:"fields"`
}

type ListMeta struct {
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
	Total  int64 `json:"total"`
}

type listData struct {
	Items any      `json:"items"`
	Meta  ListMeta `json:"meta"`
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

func (r *Response) Success(statusCode int, data any) {
	r.write(statusCode, envelope{Status: statusSuccess, Data: data})
}

// NoContent — 204 без тела: envelope и Content-Type не нужны,
// тела у ответа нет по определению кода.
func (r *Response) NoContent() {
	r.rw.WriteHeader(http.StatusNoContent)
}

func (r *Response) SuccessList(statusCode int, items any, meta ListMeta) {
	r.write(statusCode, envelope{
		Status: statusSuccess,
		Data: listData{
			Items: items,
			Meta:  meta,
		},
	})
}

func (r *Response) Error(err error, message string) {
	statusCode, description, fields := mapError(err)

	var logFunc func(string, ...zap.Field)
	switch {
	case statusCode >= 500:
		logFunc = r.logger.Error
	case statusCode == http.StatusNotFound:
		logFunc = r.logger.Info
	default:
		logFunc = r.logger.Warn
	}
	logFunc(message, zap.Error(err), zap.Int("code", statusCode))

	if fields == nil {
		fields = []apperr.FieldError{}
	}

	r.write(statusCode, envelope{
		Status: statusError,
		Data: errorData{
			Message:     message,
			Code:        statusCode,
			Description: description,
			Fields:      fields,
		},
	})
}

func (r *Response) write(statusCode int, body any) {
	r.rw.Header().Set("Content-Type", "application/json")
	r.rw.WriteHeader(statusCode)
	if err := json.NewEncoder(r.rw).Encode(body); err != nil {
		r.logger.Error("encoding response body", zap.Error(err))
	}
}

func mapError(err error) (int, string, []apperr.FieldError) {
	var ve *apperr.ValidationError
	if errors.As(err, &ve) {
		return http.StatusBadRequest, apperr.ErrInvalidArgument.Error(), ve.Fields
	}

	switch {
	case errors.Is(err, apperr.ErrInvalidArgument):
		return http.StatusBadRequest, apperr.ErrInvalidArgument.Error(), nil
	case errors.Is(err, apperr.ErrNotFound):
		return http.StatusNotFound, apperr.ErrNotFound.Error(), nil
	case errors.Is(err, apperr.ErrConflict):
		return http.StatusConflict, apperr.ErrConflict.Error(), nil
	case errors.Is(err, apperr.ErrUnauthorized):
		return http.StatusUnauthorized, apperr.ErrUnauthorized.Error(), nil
	case errors.Is(err, apperr.ErrForbidden):
		return http.StatusForbidden, apperr.ErrForbidden.Error(), nil
	case errors.Is(err, apperr.ErrUnsupportedMediaType):
		return http.StatusUnsupportedMediaType, apperr.ErrUnsupportedMediaType.Error(), nil
	default:
		return http.StatusInternalServerError, "internal server error", nil
	}
}
