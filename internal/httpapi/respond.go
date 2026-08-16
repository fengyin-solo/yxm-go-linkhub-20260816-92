package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/example/linkhub/internal/model"
)

type apiError struct {
	Error   string                  `json:"error"`
	Details []model.ValidationError `json:"details,omitempty"`
}

type listEnvelope struct {
	Total int         `json:"total"`
	Items interface{} `json:"items"`
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	status, message := mapError(err)
	writeJSON(w, status, apiError{Error: message})
}

func writeValidationErrors(w http.ResponseWriter, errs model.ValidationErrors) {
	writeJSON(w, http.StatusBadRequest, apiError{Error: "validation failed", Details: errs})
}

func mapError(err error) (int, string) {
	switch {
	case errors.Is(err, model.ErrNotFound):
		return http.StatusNotFound, "resource not found"
	case errors.Is(err, model.ErrAlreadyExists):
		return http.StatusConflict, "resource already exists"
	case errors.Is(err, model.ErrConflict):
		return http.StatusConflict, err.Error()
	case errors.Is(err, model.ErrInvalidInput):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, model.ErrUnauthorized):
		return http.StatusUnauthorized, "unauthorized"
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst interface{}, maxBytes int64) error {
	if r.Body == nil {
		return fmt.Errorf("%w: empty request body", model.ErrInvalidInput)
	}
	limited := http.MaxBytesReader(w, r.Body, maxBytes)
	defer limited.Close()
	dec := json.NewDecoder(limited)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return fmt.Errorf("%w: request body too large", model.ErrInvalidInput)
		}
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%w: empty request body", model.ErrInvalidInput)
		}
		return fmt.Errorf("%w: malformed JSON: %v", model.ErrInvalidInput, err)
	}
	if dec.More() {
		return fmt.Errorf("%w: unexpected trailing data", model.ErrInvalidInput)
	}
	return nil
}
