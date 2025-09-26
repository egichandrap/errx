package http

import (
	"encoding/json"

	"github.com/egichandrap/errx/cores"

	"net/http"
)

// Response structure
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// Default mapping: override in your app
func DefaultMap(c cores.Code) int {
	switch c {
	case "NOT_FOUND":
		return http.StatusNotFound
	case "BAD_REQUEST":
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

func WriteError(w http.ResponseWriter, r *http.Request, err error, status int) {
	e := cores.FromError(err)
	res := ErrorResponse{Code: string(e.Code), Message: e.Message, Details: e.Metadata}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(res)
}

// Handler that returns error
type HandlerFunc func(http.ResponseWriter, *http.Request) error

func Middleware(h HandlerFunc, mapper func(cores.Code) int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			ce := cores.FromError(err)
			status := http.StatusInternalServerError
			if mapper != nil {
				status = mapper(ce.Code)
			} else {
				status = DefaultMap(ce.Code)
			}
			WriteError(w, r, ce, status)
		}
	}
}
