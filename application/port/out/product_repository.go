package out

import "github.com/moaabb/shopping_cart/domain"

type ProductRepository interface {
	GetProductById(id string) (domain.Product, error)
	ListProducts(pageSize int, page int) ([]domain.Product, error)
	CreateProduct(product domain.Product) error
	UpdateProduct(product domain.Product) error
	DeleteProduct(id string) error
}
