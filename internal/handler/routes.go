package handler

import (
	"net/http"

	"ecommerce-api/internal/middleware"
)

func Routes(authHandler *AuthHandler, jwtSecret string) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/health", healthHandler)

	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.Handle("GET /api/v1/auth/me", middleware.Auth(jwtSecret)(http.HandlerFunc(authHandler.Me)))
	mux.Handle("PUT /api/v1/auth/me", middleware.Auth(jwtSecret)(http.HandlerFunc(authHandler.UpdateMe)))

	return mux
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusOK, map[string]string{"status": "ok"}, nil)
}
