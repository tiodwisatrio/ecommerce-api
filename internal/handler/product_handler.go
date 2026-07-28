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

type ProductHandler struct {
	productService *service.ProductService
}

func NewProductHandler(productService *service.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.ProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "INVALID_BODY", "body request tidak valid")
		return
	}

	product, err := h.productService.Create(r.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrValidation):
			Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		case errors.Is(err, service.ErrProductNameTaken):
			Error(w, http.StatusConflict, "PRODUCT_NAME_TAKEN", err.Error())
		default:
			Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		}
		return
	}

	JSON(w, http.StatusCreated, product, nil)
}

func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "INVALID_ID", "id tidak valid")
		return
	}

	product, err := h.productService.GetByID(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrProductNotFound):
			Error(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "produk tidak ditemukan")
		default:
			Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		}
		return
	}

	JSON(w, http.StatusOK, product, nil)
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "INVALID_ID", "id tidak valid")
		return
	}

	var req model.ProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "INVALID_BODY", "body request tidak valid")
		return
	}

	product, err := h.productService.Update(r.Context(), id, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrValidation):
			Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		case errors.Is(err, service.ErrProductNameTaken):
			Error(w, http.StatusConflict, "PRODUCT_NAME_TAKEN", err.Error())
		case errors.Is(err, repository.ErrProductNotFound):
			Error(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "produk tidak ditemukan")
		default:
			Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		}
		return
	}

	JSON(w, http.StatusOK, product, nil)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "INVALID_ID", "id tidak valid")
		return
	}

	err = h.productService.Delete(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrProductNotFound):
			Error(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "produk tidak ditemukan")
		default:
			Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		}
		return
	}

	JSON(w, http.StatusOK, map[string]string{"message": "produk berhasil dihapus"}, nil)
}
