package request

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
)

var _validator = validator.New()

func Validate(r *http.Request, dest any) error {
	if err := json.NewDecoder(r.Body).Decode(dest); err != nil {
		return fmt.Errorf("decode request body: %w", err)
	}
	if err := _validator.Struct(dest); err != nil {
		return fmt.Errorf("validate request body: %w", err)
	}
	return nil
}
