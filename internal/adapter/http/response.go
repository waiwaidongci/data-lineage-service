package httpadapter

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/example/data-lineage-service/internal/domain"
)

type envelope struct {
	Data  any        `json:"data,omitempty"`
	Error *errorBody `json:"error,omitempty"`
}
type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{Data: v})
}
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "internal_error"
	if errors.Is(err, domain.ErrInvalidInput) {
		status = http.StatusBadRequest
		code = "invalid_input"
	}
	if errors.Is(err, domain.ErrNotFound) {
		status = http.StatusNotFound
		code = "not_found"
	}
	if errors.Is(err, domain.ErrAlreadyExists) || errors.Is(err, domain.ErrConflict) || errors.Is(err, domain.ErrIdempotency) {
		status = http.StatusConflict
		code = "conflict"
	}
	if errors.Is(err, domain.ErrDepthExceeded) {
		status = http.StatusBadRequest
		code = "depth_exceeded"
	}
	if errors.Is(err, domain.ErrBatchFailed) || errors.Is(err, domain.ErrInvalidState) {
		status = http.StatusUnprocessableEntity
		code = "unprocessable_entity"
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{Error: &errorBody{Code: code, Message: err.Error()}})
}
func decode(r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 4<<20)
	defer r.Body.Close()
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	return d.Decode(v)
}
