package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"ecommerce-api/internal/model"
	"ecommerce-api/internal/repository"
	"ecommerce-api/internal/service"
)

type CategoryHandler struct {
	categoryService *service.CategoryService
}

func NewCategoryHandler(categoryService *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	categories, err := h.categoryService.GetAll(r.Context())
	if err != nil {
		Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		return
	}

	responses := make([]model.CategoryResponse, 0, len(categories))
	for _, category := range categories {
		responses = append(responses, toCategoryResponse(&category))
	}

	JSON(w, http.StatusOK, responses, nil)
}

func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "INVALID_BODY", "body request tidak valid")
		return
	}

	category, err := h.categoryService.Create(r.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrValidation):
			Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		case errors.Is(err, service.ErrCategoryNameTaken):
			Error(w, http.StatusConflict, "CATEGORY_NAME_TAKEN", err.Error())
		default:
			Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		}
		return
	}

	JSON(w, http.StatusCreated, toCategoryResponse(category), nil)
}

func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "INVALID_ID", "id tidak valid")
		return
	}

	var req model.CategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "INVALID_BODY", "body request tidak valid")
		return
	}

	category, err := h.categoryService.Update(r.Context(), id, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrValidation):
			Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		case errors.Is(err, service.ErrCategoryNameTaken):
			Error(w, http.StatusConflict, "CATEGORY_NAME_TAKEN", err.Error())
		case errors.Is(err, repository.ErrCategoryNotFound):
			Error(w, http.StatusNotFound, "CATEGORY_NOT_FOUND", "kategori tidak ditemukan")
		default:
			Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		}
		return
	}

	JSON(w, http.StatusOK, toCategoryResponse(category), nil)
}

func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "INVALID_ID", "id tidak valid")
		return
	}

	err = h.categoryService.Delete(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrCategoryNotFound):
			Error(w, http.StatusNotFound, "CATEGORY_NOT_FOUND", "kategori tidak ditemukan")
		case errors.Is(err, repository.ErrCategoryReferenced):
			Error(w, http.StatusConflict, "CATEGORY_REFERENCED", err.Error())
		default:
			Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		}
		return
	}

	JSON(w, http.StatusOK, map[string]string{"message": "kategori berhasil dihapus"}, nil)
}

func toCategoryResponse(category *model.Category) model.CategoryResponse {
	return model.CategoryResponse{
		ID:   category.ID,
		Name: category.Name,
		Slug: category.Slug,
	}
}
