package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"ecommerce-api/internal/model"
)

var (
	ErrCategorySlugExists = errors.New("kategori dengan nama serupa sudah ada")
	ErrCategoryNotFound   = errors.New("kategori tidak ditemukan")
	ErrCategoryReferenced = errors.New("kategori masih dipakai oleh produk lain")
)

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Create(ctx context.Context, category *model.Category) (*model.Category, error) {
	query := `
		INSERT INTO categories (name, slug)
		VALUES ($1, $2)
		RETURNING id, created_at
	`

	err := r.db.QueryRowContext(ctx, query, category.Name, category.Slug).
		Scan(&category.ID, &category.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrCategorySlugExists
		}
		return nil, fmt.Errorf("simpan kategori %s: %w", category.Name, err)
	}

	return category, nil
}

func (r *CategoryRepository) GetAll(ctx context.Context) ([]model.Category, error) {
	query := `SELECT id, name, slug, created_at FROM categories ORDER BY name`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("ambil semua kategori: %w", err)
	}
	defer rows.Close()

	categories := []model.Category{}
	for rows.Next() {
		var category model.Category
		if err := rows.Scan(&category.ID, &category.Name, &category.Slug, &category.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan kategori: %w", err)
		}
		categories = append(categories, category)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi kategori: %w", err)
	}

	return categories, nil
}

func (r *CategoryRepository) GetByID(ctx context.Context, id int64) (*model.Category, error) {
	query := `SELECT id, name, slug, created_at FROM categories WHERE id = $1`

	category := &model.Category{}
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&category.ID, &category.Name, &category.Slug, &category.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCategoryNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("ambil kategori id %d: %w", id, err)
	}

	return category, nil
}

func (r *CategoryRepository) Update(ctx context.Context, id int64, name string, slug string) (*model.Category, error) {
	query := `
		UPDATE categories
		SET name = $1, slug = $2
		WHERE id = $3
		RETURNING id, name, slug, created_at
	`

	category := &model.Category{}
	err := r.db.QueryRowContext(ctx, query, name, slug, id).
		Scan(&category.ID, &category.Name, &category.Slug, &category.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCategoryNotFound
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrCategorySlugExists
		}
		return nil, fmt.Errorf("update kategori id %d: %w", id, err)
	}

	return category, nil
}

func (r *CategoryRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM categories WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return ErrCategoryReferenced
		}
		return fmt.Errorf("hapus kategori id %d: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("cek hasil hapus kategori id %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return ErrCategoryNotFound
	}

	return nil
}
