package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"stepabank/internal/apperrors"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func WriteJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		_ = json.NewEncoder(w).Encode(data)
	}
}

func WriteError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	msg := "internal server error"

	switch {
	case errors.Is(err, apperrors.ErrNotFound):
		status = http.StatusNotFound
		msg = "not found"
	case errors.Is(err, apperrors.ErrUnauthorized):
		status = http.StatusUnauthorized
		msg = "unauthorized"
	case errors.Is(err, apperrors.ErrForbidden):
		status = http.StatusForbidden
		msg = "forbidden"
	case errors.Is(err, apperrors.ErrConflict), errors.Is(err, apperrors.ErrDuplicate):
		status = http.StatusConflict
		msg = "conflict"
	case errors.Is(err, apperrors.ErrInsufficient):
		status = http.StatusBadRequest
		msg = "insufficient funds"
	case errors.Is(err, apperrors.ErrInvalidInput):
		status = http.StatusBadRequest
		msg = err.Error()
	default:
		if err != nil {
			msg = err.Error()
		}
	}

	WriteJSON(w, status, ErrorResponse{Error: msg})
}

func DecodeJSON(r *http.Request, v interface{}) error {
	if r.Body == nil {
		return apperrors.ErrInvalidInput
	}
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(v); err != nil {
		return errors.Join(apperrors.ErrInvalidInput, err)
	}
	return nil
}
