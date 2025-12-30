package domain

import (
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID           string    `db:"id" json:"id"`
	Name         string    `db:"name" json:"name"`
	Description  string    `db:"description" json:"description"`
	Price        float64   `db:"price" json:"price"`
	CountInStock int       `db:"count_in_stock" json:"countInStock"`
	Rating       float64   `db:"rating" json:"rating"`
	NumReviews   int       `db:"num_reviews" json:"numReviews"`
	CreatedAt    time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt    time.Time `db:"updated_at" json:"updatedAt"`
}

// NewProduct creates a new Product with auto-generated V7 UUID
func NewProduct(name, description string, price float64, countInStock int) *Product {
	now := time.Now()
	pk, _ := uuid.NewV7()

	return &Product{
		ID:           pk.String(),
		Name:         name,
		Description:  description,
		Price:        price,
		CountInStock: countInStock,
		Rating:       0,
		NumReviews:   0,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}
