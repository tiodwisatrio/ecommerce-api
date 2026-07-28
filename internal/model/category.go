package model

import "time"

type Category struct {
	ID        int64
	Name      string
	Slug      string
	CreatedAt time.Time
}

type CategoryRequest struct {
	Name string `json:"name"`
}

type CategoryResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}
