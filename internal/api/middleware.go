package handler

import (
	"errors"
	"log"
	"net/http"
)

func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic recovered: %v", err)
				WriteErrorResponse(w, http.StatusInternalServerError, "Internal Server Error",
					errors.New("Internal Server Error"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
