package types

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// ErrorResponse is the standard error format for the API.
type ErrorResponse struct {
	Error string `json:"error"`
	Code  int    `json:"code"`
}

// WriteError writes a JSON error response.
func WriteError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(ErrorResponse{Error: msg, Code: code})
}

// WriteErrorf writes a formatted JSON error response.
func WriteErrorf(w http.ResponseWriter, code int, format string, args ...interface{}) {
	WriteError(w, code, fmt.Sprintf(format, args...))
}

// WriteJSON writes a JSON response with the given status code.
func WriteJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
