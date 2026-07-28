package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"ecommerce-api/internal/middleware"
	"ecommerce-api/internal/model"
	"ecommerce-api/internal/repository"
	"ecommerce-api/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
	userRepo    *repository.UserRepository
}

func NewAuthHandler(authService *service.AuthService, userRepo *repository.UserRepository) *AuthHandler {
	return &AuthHandler{authService: authService, userRepo: userRepo}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "INVALID_BODY", "body request tidak valid")
		return
	}

	user, err := h.authService.Register(r.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrValidation):
			Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		case errors.Is(err, service.ErrEmailTaken):
			Error(w, http.StatusConflict, "EMAIL_TAKEN", err.Error())
		default:
			Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		}
		return
	}

	JSON(w, http.StatusCreated, toUserResponse(user), nil)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "INVALID_BODY", "body request tidak valid")
		return
	}

	token, user, err := h.authService.Login(r.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCredentials):
			Error(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", err.Error())
		default:
			Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		}
		return
	}

	JSON(w, http.StatusOK, model.LoginResponse{Token: token, User: toUserResponse(user)}, nil)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.UserFromContext(r.Context())
	if !ok {
		Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "belum login")
		return
	}

	user, err := h.userRepo.GetByID(r.Context(), authUser.UserID)
	if err != nil {
		Error(w, http.StatusNotFound, "USER_NOT_FOUND", "user tidak ditemukan")
		return
	}

	JSON(w, http.StatusOK, toUserResponse(user), nil)
}

func (h *AuthHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.UserFromContext(r.Context())
	if !ok {
		Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "belum login")
		return
	}

	var req model.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "INVALID_BODY", "body request tidak valid")
		return
	}

	user, err := h.userRepo.UpdateName(r.Context(), authUser.UserID, req.Name)
	if err != nil {
		Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		return
	}

	JSON(w, http.StatusOK, toUserResponse(user), nil)
}

func toUserResponse(user *model.User) model.UserResponse {
	return model.UserResponse{
		ID:    user.ID,
		Email: user.Email,
		Name:  user.Name,
		Role:  user.Role,
	}
}
