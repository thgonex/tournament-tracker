package response

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func EncodeJson(rw http.ResponseWriter, dest any, code int) error {
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(code)
	if err := json.NewEncoder(rw).Encode(dest); err != nil {
		return fmt.Errorf("failed to encoden json: %w", err)
	}

	return nil
}