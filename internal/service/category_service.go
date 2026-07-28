package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"ecommerce-api/internal/model"
	"ecommerce-api/internal/repository"
)

var slugInvalidCharsPattern = regexp.MustCompile(`[^a-z0-9]+`)

func generateSlug(name string) string {
	slug := strings.ToLower(name)
	slug = slugInvalidCharsPattern.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")
	return slug
}

var ErrCategoryNameTaken = errors.New("kategori dengan nama serupa sudah ada")

type CategoryService struct {
	categoryRepo *repository.CategoryRepository
}

func NewCategoryService(categoryRepo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{categoryRepo: categoryRepo}
}

func (s *CategoryService) Create(ctx context.Context, req model.CategoryRequest) (*model.Category, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("%w: nama kategori wajib diisi", ErrValidation)
	}

	category := &model.Category{
		Name: req.Name,
		Slug: generateSlug(req.Name),
	}

	createdCategory, err := s.categoryRepo.Create(ctx, category)
	if err != nil {
		if errors.Is(err, repository.ErrCategorySlugExists) {
			return nil, ErrCategoryNameTaken
		}
		return nil, err
	}

	return createdCategory, nil
}

func (s *CategoryService) GetAll(ctx context.Context) ([]model.Category, error) {
	return s.categoryRepo.GetAll(ctx)
}

func (s *CategoryService) Update(ctx context.Context, id int64, req model.CategoryRequest) (*model.Category, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("%w: nama kategori wajib diisi", ErrValidation)
	}

	slug := generateSlug(req.Name)

	updatedCategory, err := s.categoryRepo.Update(ctx, id, req.Name, slug)
	if err != nil {
		if errors.Is(err, repository.ErrCategorySlugExists) {
			return nil, ErrCategoryNameTaken
		}
		return nil, err
	}

	return updatedCategory, nil
}

func (s *CategoryService) Delete(ctx context.Context, id int64) error {
	return s.categoryRepo.Delete(ctx, id)
}
