package handler

import (
	"net/http"

	"ecommerce-api/internal/middleware"
)

func Routes(authHandler *AuthHandler, categoryHandler *CategoryHandler, productHandler *ProductHandler, jwtSecret string) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/health", healthHandler)

	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.Handle("GET /api/v1/auth/me", middleware.Auth(jwtSecret)(http.HandlerFunc(authHandler.Me)))
	mux.Handle("PUT /api/v1/auth/me", middleware.Auth(jwtSecret)(http.HandlerFunc(authHandler.UpdateMe)))

	mux.HandleFunc("GET /api/v1/categories", categoryHandler.List)
	mux.Handle("POST /api/v1/categories", middleware.Auth(jwtSecret)(middleware.RequireAdmin(http.HandlerFunc(categoryHandler.Create))))
	mux.Handle("PUT /api/v1/categories/{id}", middleware.Auth(jwtSecret)(middleware.RequireAdmin(http.HandlerFunc(categoryHandler.Update))))
	mux.Handle("DELETE /api/v1/categories/{id}", middleware.Auth(jwtSecret)(middleware.RequireAdmin(http.HandlerFunc(categoryHandler.Delete))))

	mux.HandleFunc("GET /api/v1/products", productHandler.List)
	mux.HandleFunc("GET /api/v1/products/{id}", productHandler.GetByID)
	mux.Handle("POST /api/v1/products", middleware.Auth(jwtSecret)(middleware.RequireAdmin(http.HandlerFunc(productHandler.Create))))
	mux.Handle("PUT /api/v1/products/{id}", middleware.Auth(jwtSecret)(middleware.RequireAdmin(http.HandlerFunc(productHandler.Update))))
	mux.Handle("DELETE /api/v1/products/{id}", middleware.Auth(jwtSecret)(middleware.RequireAdmin(http.HandlerFunc(productHandler.Delete))))

	mux.HandleFunc("GET /api/v1/products/{id}/variants", productHandler.ListVariants)
	mux.Handle("POST /api/v1/products/{id}/variants", middleware.Auth(jwtSecret)(middleware.RequireAdmin(http.HandlerFunc(productHandler.CreateVariant))))
	mux.Handle("PUT /api/v1/products/{id}/variants/{variantId}", middleware.Auth(jwtSecret)(middleware.RequireAdmin(http.HandlerFunc(productHandler.UpdateVariant))))
	mux.Handle("DELETE /api/v1/products/{id}/variants/{variantId}", middleware.Auth(jwtSecret)(middleware.RequireAdmin(http.HandlerFunc(productHandler.DeleteVariant))))

	mux.Handle("POST /api/v1/products/{id}/images", middleware.Auth(jwtSecret)(middleware.RequireAdmin(http.HandlerFunc(productHandler.CreateImage))))
	mux.Handle("PUT /api/v1/products/{id}/images/{imageId}", middleware.Auth(jwtSecret)(middleware.RequireAdmin(http.HandlerFunc(productHandler.UpdateImage))))
	mux.Handle("DELETE /api/v1/products/{id}/images/{imageId}", middleware.Auth(jwtSecret)(middleware.RequireAdmin(http.HandlerFunc(productHandler.DeleteImage))))

	return mux
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusOK, map[string]string{"status": "ok"}, nil)
}
