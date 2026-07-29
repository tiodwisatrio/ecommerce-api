package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"ecommerce-api/internal/model"
)

var (
	ErrProductSlugExists = errors.New("produk dengan nama serupa sudah ada")
	ErrProductNotFound   = errors.New("produk tidak ditemukan")
	ErrVariantDuplicate  = errors.New("kombinasi ukuran dan warna sudah ada untuk produk ini")
	ErrVariantNotFound   = errors.New("varian tidak ditemukan")
	ErrImageNotFound     = errors.New("gambar tidak ditemukan")
	ErrProductReferenced = errors.New("produk masih ada di keranjang pelanggan")
	ErrVariantReferenced = errors.New("varian masih ada di keranjang pelanggan")
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(ctx context.Context, product *model.Product) (*model.Product, error) {
	query := `
		INSERT INTO products (category_id, name, slug, description, price, discount_percent, image_url, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRowContext(ctx, query,
		product.CategoryID, product.Name, product.Slug, product.Description,
		product.Price, product.DiscountPercent, product.ImageURL, product.IsActive,
	).Scan(&product.ID, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrProductSlugExists
		}
		return nil, fmt.Errorf("simpan produk %s: %w", product.Name, err)
	}

	return product, nil
}

func (r *ProductRepository) GetByID(ctx context.Context, id int64) (*model.Product, error) {
	query := `
		SELECT id, category_id, name, slug, description, price, discount_percent, image_url, is_active, created_at, updated_at
		FROM products
		WHERE id = $1
	`

	product, err := scanProduct(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrProductNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("ambil produk id %d: %w", id, err)
	}

	return product, nil
}

func (r *ProductRepository) Update(ctx context.Context, id int64, product *model.Product) (*model.Product, error) {
	query := `
		UPDATE products
		SET category_id = $1, name = $2, slug = $3, description = $4, price = $5,
		    discount_percent = $6, image_url = $7, is_active = $8, updated_at = now()
		WHERE id = $9
		RETURNING id, category_id, name, slug, description, price, discount_percent, image_url, is_active, created_at, updated_at
	`

	updatedProduct, err := scanProduct(r.db.QueryRowContext(ctx, query,
		product.CategoryID, product.Name, product.Slug, product.Description,
		product.Price, product.DiscountPercent, product.ImageURL, product.IsActive, id,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrProductNotFound
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrProductSlugExists
		}
		return nil, fmt.Errorf("update produk id %d: %w", id, err)
	}

	return updatedProduct, nil
}

func (r *ProductRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM products WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return ErrProductReferenced
		}
		return fmt.Errorf("hapus produk id %d: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("cek hasil hapus produk id %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return ErrProductNotFound
	}

	return nil
}

type ProductListFilter struct {
	Search     string
	CategoryID *int64
	Sort       string
	Limit      int
	Offset     int
}

func (r *ProductRepository) List(ctx context.Context, filter ProductListFilter) ([]model.Product, int, error) {
	conditions := []string{"is_active = true"}
	args := []interface{}{}
	argIndex := 0

	if filter.Search != "" {
		argIndex++
		conditions = append(conditions, fmt.Sprintf("name ILIKE $%d", argIndex))
		args = append(args, "%"+filter.Search+"%")
	}
	if filter.CategoryID != nil {
		argIndex++
		conditions = append(conditions, fmt.Sprintf("category_id = $%d", argIndex))
		args = append(args, *filter.CategoryID)
	}

	whereClause := strings.Join(conditions, " AND ")

	orderBy := "created_at DESC" // default: "newest"
	switch filter.Sort {
	case "price_asc":
		orderBy = "price ASC"
	case "price_desc":
		orderBy = "price DESC"
	}

	countQuery := "SELECT COUNT(*) FROM products WHERE " + whereClause
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("hitung total produk: %w", err)
	}

	limitArgIndex := argIndex + 1
	offsetArgIndex := argIndex + 2
	listQuery := fmt.Sprintf(
		`SELECT id, category_id, name, slug, description, price, discount_percent, image_url, is_active, created_at, updated_at
		 FROM products
		 WHERE %s
		 ORDER BY %s
		 LIMIT $%d OFFSET $%d`,
		whereClause, orderBy, limitArgIndex, offsetArgIndex,
	)
	listArgs := append(args, filter.Limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("ambil daftar produk: %w", err)
	}
	defer rows.Close()

	products := []model.Product{}
	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan produk: %w", err)
		}
		products = append(products, *product)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterasi daftar produk: %w", err)
	}

	return products, total, nil
}

func (r *ProductRepository) GetVariantsByProductID(ctx context.Context, productID int64) ([]model.ProductVariant, error) {
	query := `
		SELECT id, product_id, size, color_name, color_hex, stock
		FROM product_variants
		WHERE product_id = $1
		ORDER BY size, color_name
	`

	rows, err := r.db.QueryContext(ctx, query, productID)
	if err != nil {
		return nil, fmt.Errorf("ambil varian produk id %d: %w", productID, err)
	}
	defer rows.Close()

	variants := []model.ProductVariant{}
	for rows.Next() {
		var variant model.ProductVariant
		if err := rows.Scan(&variant.ID, &variant.ProductID, &variant.Size, &variant.ColorName, &variant.ColorHex, &variant.Stock); err != nil {
			return nil, fmt.Errorf("scan varian produk id %d: %w", productID, err)
		}
		variants = append(variants, variant)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi varian produk id %d: %w", productID, err)
	}

	return variants, nil
}

func (r *ProductRepository) CreateVariant(ctx context.Context, variant *model.ProductVariant) (*model.ProductVariant, error) {
	query := `
		INSERT INTO product_variants (product_id, size, color_name, color_hex, stock)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	err := r.db.QueryRowContext(ctx, query,
		variant.ProductID, variant.Size, variant.ColorName, variant.ColorHex, variant.Stock,
	).Scan(&variant.ID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505":
				return nil, ErrVariantDuplicate
			case "23503":
				return nil, ErrProductNotFound
			}
		}
		return nil, fmt.Errorf("simpan varian produk id %d: %w", variant.ProductID, err)
	}

	return variant, nil
}

func (r *ProductRepository) UpdateVariant(ctx context.Context, productID int64, variantID int64, variant *model.ProductVariant) (*model.ProductVariant, error) {
	query := `
		UPDATE product_variants
		SET size = $1, color_name = $2, color_hex = $3, stock = $4, updated_at = now()
		WHERE id = $5 AND product_id = $6
		RETURNING id, product_id, size, color_name, color_hex, stock
	`

	var updatedVariant model.ProductVariant
	err := r.db.QueryRowContext(ctx, query,
		variant.Size, variant.ColorName, variant.ColorHex, variant.Stock, variantID, productID,
	).Scan(
		&updatedVariant.ID, &updatedVariant.ProductID, &updatedVariant.Size,
		&updatedVariant.ColorName, &updatedVariant.ColorHex, &updatedVariant.Stock,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrVariantNotFound
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrVariantDuplicate
		}
		return nil, fmt.Errorf("update varian id %d: %w", variantID, err)
	}

	return &updatedVariant, nil
}

func (r *ProductRepository) DeleteVariant(ctx context.Context, productID int64, variantID int64) error {
	query := `DELETE FROM product_variants WHERE id = $1 AND product_id = $2`

	result, err := r.db.ExecContext(ctx, query, variantID, productID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return ErrVariantReferenced
		}
		return fmt.Errorf("hapus varian id %d: %w", variantID, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("cek hasil hapus varian id %d: %w", variantID, err)
	}
	if rowsAffected == 0 {
		return ErrVariantNotFound
	}

	return nil
}

func (r *ProductRepository) GetImagesByProductID(ctx context.Context, productID int64) ([]model.ProductImage, error) {
	query := `
		SELECT id, product_id, url, sort_order
		FROM product_images
		WHERE product_id = $1
		ORDER BY sort_order
	`

	rows, err := r.db.QueryContext(ctx, query, productID)
	if err != nil {
		return nil, fmt.Errorf("ambil gambar produk id %d: %w", productID, err)
	}
	defer rows.Close()

	images := []model.ProductImage{}
	for rows.Next() {
		var image model.ProductImage
		if err := rows.Scan(&image.ID, &image.ProductID, &image.URL, &image.SortOrder); err != nil {
			return nil, fmt.Errorf("scan gambar produk id %d: %w", productID, err)
		}
		images = append(images, image)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi gambar produk id %d: %w", productID, err)
	}

	return images, nil
}

func (r *ProductRepository) CreateImage(ctx context.Context, image *model.ProductImage) (*model.ProductImage, error) {
	query := `
		INSERT INTO product_images (product_id, url, sort_order)
		VALUES ($1, $2, $3)
		RETURNING id
	`

	err := r.db.QueryRowContext(ctx, query, image.ProductID, image.URL, image.SortOrder).Scan(&image.ID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return nil, ErrProductNotFound
		}
		return nil, fmt.Errorf("simpan gambar produk id %d: %w", image.ProductID, err)
	}

	return image, nil
}

func (r *ProductRepository) UpdateImageSortOrder(ctx context.Context, productID int64, imageID int64, sortOrder int) (*model.ProductImage, error) {
	query := `
		UPDATE product_images
		SET sort_order = $1
		WHERE id = $2 AND product_id = $3
		RETURNING id, product_id, url, sort_order
	`

	var updatedImage model.ProductImage
	err := r.db.QueryRowContext(ctx, query, sortOrder, imageID, productID).Scan(
		&updatedImage.ID, &updatedImage.ProductID, &updatedImage.URL, &updatedImage.SortOrder,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrImageNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update urutan gambar id %d: %w", imageID, err)
	}

	return &updatedImage, nil
}

func (r *ProductRepository) DeleteImage(ctx context.Context, productID int64, imageID int64) error {
	query := `DELETE FROM product_images WHERE id = $1 AND product_id = $2`

	result, err := r.db.ExecContext(ctx, query, imageID, productID)
	if err != nil {
		return fmt.Errorf("hapus gambar id %d: %w", imageID, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("cek hasil hapus gambar id %d: %w", imageID, err)
	}
	if rowsAffected == 0 {
		return ErrImageNotFound
	}

	return nil
}

// rowScanner disamakan dengan method Scan yang dipunyai *sql.Row (baris tunggal)
// maupun *sql.Rows (dalam loop) -- supaya scanProduct bisa dipakai untuk keduanya.
type rowScanner interface {
	Scan(dest ...interface{}) error
}

// scanProduct menangani category_id, description, dan image_url yang nullable di DB
// (beda dari users/categories yang semua kolomnya NOT NULL) lewat sql.NullInt64/sql.NullString,
// baru dikonversi ke tipe polos di model.Product (NULL description/image_url dianggap sama dengan string kosong).
func scanProduct(row rowScanner) (*model.Product, error) {
	var product model.Product
	var categoryID sql.NullInt64
	var description sql.NullString
	var imageURL sql.NullString

	err := row.Scan(
		&product.ID, &categoryID, &product.Name, &product.Slug, &description,
		&product.Price, &product.DiscountPercent, &imageURL, &product.IsActive,
		&product.CreatedAt, &product.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if categoryID.Valid {
		id := categoryID.Int64
		product.CategoryID = &id
	}
	product.Description = description.String
	product.ImageURL = imageURL.String

	return &product, nil
}
