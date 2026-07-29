package model

import "time"

type Product struct {
	ID              int64
	CategoryID      *int64
	Name            string
	Slug            string
	Description     string
	Price           int64
	DiscountPercent int
	ImageURL        string
	IsActive        bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type ProductVariant struct {
	ID        int64
	ProductID int64
	Size      string
	ColorName string
	ColorHex  string
	Stock     int
}

type ProductImage struct {
	ID        int64
	ProductID int64
	URL       string
	SortOrder int
}

type ProductRequest struct {
	CategoryID      *int64 `json:"category_id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	Price           int64  `json:"price"`
	DiscountPercent int    `json:"discount_percent"`
	ImageURL        string `json:"image_url"`
	IsActive        bool   `json:"is_active"`
}

type VariantRequest struct {
	Size      string `json:"size"`
	ColorName string `json:"color_name"`
	ColorHex  string `json:"color_hex"`
	Stock     int    `json:"stock"`
}

type VariantResponse struct {
	ID        int64  `json:"id"`
	Size      string `json:"size"`
	ColorName string `json:"color_name"`
	ColorHex  string `json:"color_hex"`
	Stock     int    `json:"stock"`
}

type ImageRequest struct {
	URL       string `json:"url"`
	SortOrder int    `json:"sort_order"`
}

type ImageReorderRequest struct {
	SortOrder int `json:"sort_order"`
}

type ImageResponse struct {
	ID        int64  `json:"id"`
	URL       string `json:"url"`
	SortOrder int    `json:"sort_order"`
}

type ProductResponse struct {
	ID              int64             `json:"id"`
	CategoryID      *int64            `json:"category_id"`
	Name            string            `json:"name"`
	Slug            string            `json:"slug"`
	Description     string            `json:"description"`
	Price           int64             `json:"price"`
	DiscountPercent int               `json:"discount_percent"`
	FinalPrice      int64             `json:"final_price"`
	ImageURL        string            `json:"image_url"`
	IsActive        bool              `json:"is_active"`
	Variants        []VariantResponse `json:"variants,omitempty"`
	Images          []ImageResponse   `json:"images,omitempty"`
}
