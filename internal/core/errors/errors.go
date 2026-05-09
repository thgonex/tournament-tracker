package core_errors

import (
	"encoding/json"
	"errors"
	"net/http"
)

var ErrNotFound = errors.New("resource not found")

type APIError struct {
	Msg string `json:"msg"`
	Code int `json:"code"`
}

func WriteError(rw http.ResponseWriter, code int, msg string) {
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(code)

	json.NewEncoder(rw).Encode(APIError{
		Msg: msg,
		Code: code,
	})
}

