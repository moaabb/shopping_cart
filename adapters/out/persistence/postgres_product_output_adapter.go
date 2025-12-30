package persistence

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/moaabb/shopping_cart/domain"
)

type PostgresProductOutputAdapter struct {
	dbPool *pgxpool.Pool
}

// CreateProduct implements out.ProductRepository.
func (p *PostgresProductOutputAdapter) CreateProduct(product domain.Product) error {
	panic("unimplemented")
}

// DeleteProduct implements out.ProductRepository.
func (p *PostgresProductOutputAdapter) DeleteProduct(id string) error {
	panic("unimplemented")
}

// GetProductById implements out.ProductRepository.
func (p *PostgresProductOutputAdapter) GetProductById(id string) (domain.Product, error) {
	panic("unimplemented")
}

// ListProducts implements out.ProductRepository.
func (p *PostgresProductOutputAdapter) ListProducts(pageSize int, page int) ([]domain.Product, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	query := `
		SELECT id, name, description, price, count_in_stock, rating, num_reviews, created_at, updated_at
		FROM products
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := p.dbPool.Query(context.Background(), query, pageSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		var product domain.Product
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.CountInStock,
			&product.Rating,
			&product.NumReviews,
			&product.CreatedAt,
			&product.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

// UpdateProduct implements out.ProductRepository.
func (p *PostgresProductOutputAdapter) UpdateProduct(product domain.Product) error {
	panic("unimplemented")
}

func NewPostgresProductOutputAdapter(dbPool *pgxpool.Pool) *PostgresProductOutputAdapter {
	return &PostgresProductOutputAdapter{
		dbPool: dbPool,
	}
}
