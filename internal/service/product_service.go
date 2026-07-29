package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"ecommerce-api/internal/model"
	"ecommerce-api/internal/repository"
)

var ErrProductNameTaken = errors.New("produk dengan nama serupa sudah ada")

var colorHexPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

type ProductService struct {
	productRepo *repository.ProductRepository
}

func NewProductService(productRepo *repository.ProductRepository) *ProductService {
	return &ProductService{productRepo: productRepo}
}

func (s *ProductService) Create(ctx context.Context, req model.ProductRequest) (*model.ProductResponse, error) {
	if err := validateProductRequest(req); err != nil {
		return nil, err
	}

	product := &model.Product{
		CategoryID:      req.CategoryID,
		Name:            req.Name,
		Slug:            generateSlug(req.Name),
		Description:     req.Description,
		Price:           req.Price,
		DiscountPercent: req.DiscountPercent,
		ImageURL:        req.ImageURL,
		IsActive:        req.IsActive,
	}

	createdProduct, err := s.productRepo.Create(ctx, product)
	if err != nil {
		if errors.Is(err, repository.ErrProductSlugExists) {
			return nil, ErrProductNameTaken
		}
		return nil, err
	}

	response := toProductResponse(createdProduct)
	return &response, nil
}

func (s *ProductService) GetByID(ctx context.Context, id int64) (*model.ProductResponse, error) {
	product, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !product.IsActive {
		// produk nonaktif disamakan dengan "tidak ditemukan" untuk publik --
		// tidak ada endpoint admin terpisah untuk lihat detail produk nonaktif di PRD,
		// jadi admin kelola produk nonaktif lewat PUT/DELETE by id langsung tanpa perlu GET dulu.
		return nil, repository.ErrProductNotFound
	}

	variants, err := s.productRepo.GetVariantsByProductID(ctx, id)
	if err != nil {
		return nil, err
	}

	images, err := s.productRepo.GetImagesByProductID(ctx, id)
	if err != nil {
		return nil, err
	}

	response := toProductResponse(product)
	response.Variants = toVariantResponses(variants)
	response.Images = toImageResponses(images)

	return &response, nil
}

func (s *ProductService) Update(ctx context.Context, id int64, req model.ProductRequest) (*model.ProductResponse, error) {
	if err := validateProductRequest(req); err != nil {
		return nil, err
	}

	product := &model.Product{
		CategoryID:      req.CategoryID,
		Name:            req.Name,
		Slug:            generateSlug(req.Name),
		Description:     req.Description,
		Price:           req.Price,
		DiscountPercent: req.DiscountPercent,
		ImageURL:        req.ImageURL,
		IsActive:        req.IsActive,
	}

	updatedProduct, err := s.productRepo.Update(ctx, id, product)
	if err != nil {
		if errors.Is(err, repository.ErrProductSlugExists) {
			return nil, ErrProductNameTaken
		}
		return nil, err
	}

	response := toProductResponse(updatedProduct)
	return &response, nil
}

func (s *ProductService) Delete(ctx context.Context, id int64) error {
	return s.productRepo.Delete(ctx, id)
}

func (s *ProductService) ListVariants(ctx context.Context, productID int64) ([]model.VariantResponse, error) {
	product, err := s.productRepo.GetByID(ctx, productID)
	if err != nil {
		return nil, err
	}
	if !product.IsActive {
		return nil, repository.ErrProductNotFound
	}

	variants, err := s.productRepo.GetVariantsByProductID(ctx, productID)
	if err != nil {
		return nil, err
	}

	return toVariantResponses(variants), nil
}

func (s *ProductService) CreateVariant(ctx context.Context, productID int64, req model.VariantRequest) (*model.VariantResponse, error) {
	if err := validateVariantRequest(req); err != nil {
		return nil, err
	}

	variant := &model.ProductVariant{
		ProductID: productID,
		Size:      req.Size,
		ColorName: req.ColorName,
		ColorHex:  req.ColorHex,
		Stock:     req.Stock,
	}

	createdVariant, err := s.productRepo.CreateVariant(ctx, variant)
	if err != nil {
		return nil, err
	}

	response := toVariantResponses([]model.ProductVariant{*createdVariant})[0]
	return &response, nil
}

func (s *ProductService) UpdateVariant(ctx context.Context, productID int64, variantID int64, req model.VariantRequest) (*model.VariantResponse, error) {
	if err := validateVariantRequest(req); err != nil {
		return nil, err
	}

	variant := &model.ProductVariant{
		Size:      req.Size,
		ColorName: req.ColorName,
		ColorHex:  req.ColorHex,
		Stock:     req.Stock,
	}

	updatedVariant, err := s.productRepo.UpdateVariant(ctx, productID, variantID, variant)
	if err != nil {
		return nil, err
	}

	response := toVariantResponses([]model.ProductVariant{*updatedVariant})[0]
	return &response, nil
}

func (s *ProductService) DeleteVariant(ctx context.Context, productID int64, variantID int64) error {
	return s.productRepo.DeleteVariant(ctx, productID, variantID)
}

func (s *ProductService) CreateImage(ctx context.Context, productID int64, req model.ImageRequest) (*model.ImageResponse, error) {
	if req.URL == "" {
		return nil, fmt.Errorf("%w: url wajib diisi", ErrValidation)
	}

	image := &model.ProductImage{
		ProductID: productID,
		URL:       req.URL,
		SortOrder: req.SortOrder,
	}

	createdImage, err := s.productRepo.CreateImage(ctx, image)
	if err != nil {
		return nil, err
	}

	response := toImageResponses([]model.ProductImage{*createdImage})[0]
	return &response, nil
}

func (s *ProductService) UpdateImageOrder(ctx context.Context, productID int64, imageID int64, req model.ImageReorderRequest) (*model.ImageResponse, error) {
	updatedImage, err := s.productRepo.UpdateImageSortOrder(ctx, productID, imageID, req.SortOrder)
	if err != nil {
		return nil, err
	}

	response := toImageResponses([]model.ProductImage{*updatedImage})[0]
	return &response, nil
}

func (s *ProductService) DeleteImage(ctx context.Context, productID int64, imageID int64) error {
	return s.productRepo.DeleteImage(ctx, productID, imageID)
}

type ProductListParams struct {
	Page       int
	Limit      int
	Search     string
	CategoryID *int64
	Sort       string
}

type ProductListResult struct {
	Products []model.ProductResponse
	Page     int
	Limit    int
	Total    int
}

func (s *ProductService) List(ctx context.Context, params ProductListParams) (*ProductListResult, error) {
	page := params.Page
	if page < 1 {
		page = 1
	}

	limit := params.Limit
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	filter := repository.ProductListFilter{
		Search:     params.Search,
		CategoryID: params.CategoryID,
		Sort:       params.Sort,
		Limit:      limit,
		Offset:     (page - 1) * limit,
	}

	products, total, err := s.productRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	responses := make([]model.ProductResponse, 0, len(products))
	for _, product := range products {
		responses = append(responses, toProductResponse(&product))
	}

	return &ProductListResult{
		Products: responses,
		Page:     page,
		Limit:    limit,
		Total:    total,
	}, nil
}

func validateProductRequest(req model.ProductRequest) error {
	if req.Name == "" {
		return fmt.Errorf("%w: nama produk wajib diisi", ErrValidation)
	}
	if req.Price <= 0 {
		return fmt.Errorf("%w: harga produk harus lebih dari 0", ErrValidation)
	}
	if req.DiscountPercent < 0 || req.DiscountPercent > 90 {
		return fmt.Errorf("%w: discount_percent harus di antara 0-90", ErrValidation)
	}
	return nil
}

func validateVariantRequest(req model.VariantRequest) error {
	if req.Size == "" {
		return fmt.Errorf("%w: size wajib diisi", ErrValidation)
	}
	if req.ColorName == "" {
		return fmt.Errorf("%w: color_name wajib diisi", ErrValidation)
	}
	if !colorHexPattern.MatchString(req.ColorHex) {
		return fmt.Errorf("%w: color_hex harus berformat #RRGGBB", ErrValidation)
	}
	if req.Stock < 0 {
		return fmt.Errorf("%w: stock tidak boleh negatif", ErrValidation)
	}
	return nil
}

func toProductResponse(product *model.Product) model.ProductResponse {
	finalPrice := product.Price - (product.Price * int64(product.DiscountPercent) / 100)

	return model.ProductResponse{
		ID:              product.ID,
		CategoryID:      product.CategoryID,
		Name:            product.Name,
		Slug:            product.Slug,
		Description:     product.Description,
		Price:           product.Price,
		DiscountPercent: product.DiscountPercent,
		FinalPrice:      finalPrice,
		ImageURL:        product.ImageURL,
		IsActive:        product.IsActive,
	}
}

func toVariantResponses(variants []model.ProductVariant) []model.VariantResponse {
	responses := make([]model.VariantResponse, 0, len(variants))
	for _, variant := range variants {
		responses = append(responses, model.VariantResponse{
			ID:        variant.ID,
			Size:      variant.Size,
			ColorName: variant.ColorName,
			ColorHex:  variant.ColorHex,
			Stock:     variant.Stock,
		})
	}
	return responses
}

func toImageResponses(images []model.ProductImage) []model.ImageResponse {
	responses := make([]model.ImageResponse, 0, len(images))
	for _, image := range images {
		responses = append(responses, model.ImageResponse{
			ID:        image.ID,
			URL:       image.URL,
			SortOrder: image.SortOrder,
		})
	}
	return responses
}
