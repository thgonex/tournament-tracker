package request

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func DecodeJSONRequest(r *http.Request, dest any) error {
	if err := json.NewDecoder(r.Body).Decode(dest); err != nil {
		return fmt.Errorf("failed to decode request: %w", err)
	}

	if err := validate.Struct(dest); err != nil {
		return fmt.Errorf("failed to validate request: %w", err)
	}

	return nil
}