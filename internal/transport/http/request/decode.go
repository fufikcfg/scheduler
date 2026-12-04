package request

import (
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"reflect"
	"strings"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/go-playground/validator/v10"
)

var _validator = validator.New()

func init() {
	_validator.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" || name == "" {
			return fld.Name
		}
		return name
	})
}

func Validate(w http.ResponseWriter, r *http.Request, dest any) error {
	if err := requireJSONContentType(r); err != nil {
		return err
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dest); err != nil {
		return apperr.NewValidationError(apperr.FieldError{
			Name:    "body",
			Message: "invalid JSON body: " + err.Error(),
		})
	}
	if err := _validator.Struct(dest); err != nil {
		return formatValidationError(err)
	}
	return nil
}

// requireJSONContentType требует Content-Type: application/json
// (с параметрами вида charset тоже подходит).
func requireJSONContentType(r *http.Request) error {
	header := strings.TrimSpace(r.Header.Get("Content-Type"))
	if header == "" {
		return fmt.Errorf("%w: Content-Type: application/json is required", apperr.ErrUnsupportedMediaType)
	}
	mediaType, _, err := mime.ParseMediaType(header)
	if err != nil || mediaType != "application/json" {
		return fmt.Errorf("%w: Content-Type must be application/json, got %q", apperr.ErrUnsupportedMediaType, header)
	}
	return nil
}

func formatValidationError(err error) error {
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		return fmt.Errorf("%w: %s", apperr.ErrInvalidArgument, err.Error())
	}

	fields := make([]apperr.FieldError, 0, len(ve))
	for _, fe := range ve {
		fields = append(fields, apperr.FieldError{
			Name:    fe.Field(),
			Message: fieldMessage(fe),
		})
	}
	return apperr.NewValidationError(fields...)
}

func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fe.Field() + " is required"
	case "gte":
		return fe.Field() + " must be greater than or equal to " + fe.Param()
	case "min":
		return fe.Field() + " must be at least " + fe.Param() + " characters"
	case "max":
		return fe.Field() + " must be at most " + fe.Param() + " characters"
	case "json":
		return fe.Field() + " must be valid JSON"
	default:
		return fe.Field() + " is invalid"
	}
}
