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

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page, _ := strconv.Atoi(query.Get("page"))   // default & clamp ditangani di service
	limit, _ := strconv.Atoi(query.Get("limit")) // strconv.Atoi return 0 kalau string kosong/invalid -- sengaja dibiarkan, service anggap < 1 sebagai "pakai default"

	var categoryID *int64
	if categoryParam := query.Get("category"); categoryParam != "" {
		id, err := strconv.ParseInt(categoryParam, 10, 64)
		if err != nil {
			Error(w, http.StatusBadRequest, "INVALID_CATEGORY", "category harus berupa id angka")
			return
		}
		categoryID = &id
	}

	params := service.ProductListParams{
		Page:       page,
		Limit:      limit,
		Search:     query.Get("search"),
		CategoryID: categoryID,
		Sort:       query.Get("sort"),
	}

	result, err := h.productService.List(r.Context(), params)
	if err != nil {
		Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		return
	}

	meta := map[string]int{
		"page":  result.Page,
		"limit": result.Limit,
		"total": result.Total,
	}

	JSON(w, http.StatusOK, result.Products, meta)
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
		case errors.Is(err, repository.ErrProductReferenced):
			Error(w, http.StatusConflict, "PRODUCT_REFERENCED", err.Error())
		default:
			Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		}
		return
	}

	JSON(w, http.StatusOK, map[string]string{"message": "produk berhasil dihapus"}, nil)
}

func (h *ProductHandler) ListVariants(w http.ResponseWriter, r *http.Request) {
	productID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "INVALID_ID", "id produk tidak valid")
		return
	}

	variants, err := h.productService.ListVariants(r.Context(), productID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrProductNotFound):
			Error(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "produk tidak ditemukan")
		default:
			Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		}
		return
	}

	JSON(w, http.StatusOK, variants, nil)
}

func (h *ProductHandler) CreateVariant(w http.ResponseWriter, r *http.Request) {
	productID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "INVALID_ID", "id produk tidak valid")
		return
	}

	var req model.VariantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "INVALID_BODY", "body request tidak valid")
		return
	}

	variant, err := h.productService.CreateVariant(r.Context(), productID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrValidation):
			Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		case errors.Is(err, repository.ErrProductNotFound):
			Error(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "produk tidak ditemukan")
		case errors.Is(err, repository.ErrVariantDuplicate):
			Error(w, http.StatusConflict, "VARIANT_DUPLICATE", err.Error())
		default:
			Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		}
		return
	}

	JSON(w, http.StatusCreated, variant, nil)
}

func (h *ProductHandler) UpdateVariant(w http.ResponseWriter, r *http.Request) {
	productID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "INVALID_ID", "id produk tidak valid")
		return
	}

	variantID, err := strconv.ParseInt(r.PathValue("variantId"), 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "INVALID_ID", "id varian tidak valid")
		return
	}

	var req model.VariantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "INVALID_BODY", "body request tidak valid")
		return
	}

	variant, err := h.productService.UpdateVariant(r.Context(), productID, variantID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrValidation):
			Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		case errors.Is(err, repository.ErrVariantNotFound):
			Error(w, http.StatusNotFound, "VARIANT_NOT_FOUND", "varian tidak ditemukan")
		case errors.Is(err, repository.ErrVariantDuplicate):
			Error(w, http.StatusConflict, "VARIANT_DUPLICATE", err.Error())
		default:
			Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		}
		return
	}

	JSON(w, http.StatusOK, variant, nil)
}

func (h *ProductHandler) DeleteVariant(w http.ResponseWriter, r *http.Request) {
	productID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "INVALID_ID", "id produk tidak valid")
		return
	}

	variantID, err := strconv.ParseInt(r.PathValue("variantId"), 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "INVALID_ID", "id varian tidak valid")
		return
	}

	err = h.productService.DeleteVariant(r.Context(), productID, variantID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrVariantNotFound):
			Error(w, http.StatusNotFound, "VARIANT_NOT_FOUND", "varian tidak ditemukan")
		case errors.Is(err, repository.ErrVariantReferenced):
			Error(w, http.StatusConflict, "VARIANT_REFERENCED", err.Error())
		default:
			Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		}
		return
	}

	JSON(w, http.StatusOK, map[string]string{"message": "varian berhasil dihapus"}, nil)
}

func (h *ProductHandler) CreateImage(w http.ResponseWriter, r *http.Request) {
	productID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "INVALID_ID", "id produk tidak valid")
		return
	}

	var req model.ImageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "INVALID_BODY", "body request tidak valid")
		return
	}

	image, err := h.productService.CreateImage(r.Context(), productID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrValidation):
			Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		case errors.Is(err, repository.ErrProductNotFound):
			Error(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "produk tidak ditemukan")
		default:
			Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		}
		return
	}

	JSON(w, http.StatusCreated, image, nil)
}

func (h *ProductHandler) UpdateImage(w http.ResponseWriter, r *http.Request) {
	productID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "INVALID_ID", "id produk tidak valid")
		return
	}

	imageID, err := strconv.ParseInt(r.PathValue("imageId"), 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "INVALID_ID", "id gambar tidak valid")
		return
	}

	var req model.ImageReorderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "INVALID_BODY", "body request tidak valid")
		return
	}

	image, err := h.productService.UpdateImageOrder(r.Context(), productID, imageID, req)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrImageNotFound):
			Error(w, http.StatusNotFound, "IMAGE_NOT_FOUND", "gambar tidak ditemukan")
		default:
			Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		}
		return
	}

	JSON(w, http.StatusOK, image, nil)
}

func (h *ProductHandler) DeleteImage(w http.ResponseWriter, r *http.Request) {
	productID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "INVALID_ID", "id produk tidak valid")
		return
	}

	imageID, err := strconv.ParseInt(r.PathValue("imageId"), 10, 64)
	if err != nil {
		Error(w, http.StatusBadRequest, "INVALID_ID", "id gambar tidak valid")
		return
	}

	err = h.productService.DeleteImage(r.Context(), productID, imageID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrImageNotFound):
			Error(w, http.StatusNotFound, "IMAGE_NOT_FOUND", "gambar tidak ditemukan")
		default:
			Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan pada server")
		}
		return
	}

	JSON(w, http.StatusOK, map[string]string{"message": "gambar berhasil dihapus"}, nil)
}
