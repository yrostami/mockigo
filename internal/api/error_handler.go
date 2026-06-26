package handler

import (
	"encoding/json"
	"errors"
	mkgoErrs "mockigo/internal/error"
	"net/http"
)

func HandleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.As(err, &mkgoErrs.NotFoundError{}):
		WriteErrorResponse(w, http.StatusNotFound, "Not Found", err)
	case errors.As(err, &mkgoErrs.DuplicatedIdError{}):
		WriteErrorResponse(w, http.StatusConflict, "Conflict", err)
	case errors.As(err, &mkgoErrs.UnsupportedError{}):
		WriteErrorResponse(w, http.StatusBadRequest, "Bad Request", err)
	case errors.As(err, &mkgoErrs.InternalError{}):
		fallthrough
	default:
		WriteErrorResponse(w, http.StatusInternalServerError, "Internal Error", errors.New("Internal Server Error"))
	}
}

func HandleDecodeError(w http.ResponseWriter, err error) {
	WriteErrorResponse(w, http.StatusBadRequest, "Invalid Request Body", err)
}

func HandleValidationError(w http.ResponseWriter, errs []error) {
	WriteErrorResponse(w, http.StatusBadRequest, "Invalid Request Body", errs...)
}

func WriteErrorResponse(w http.ResponseWriter, statusCode int, msg string, errs ...error) {
	errStrings := make([]string, len(errs))
	for i, e := range errs {
		if e != nil {
			errStrings[i] = e.Error()
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{Message: msg, Errors: errStrings})
}
