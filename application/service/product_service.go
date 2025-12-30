package service

import (
	"github.com/moaabb/shopping_cart/application/port/out"
	"github.com/moaabb/shopping_cart/domain"
	"go.uber.org/zap"
)

type ProductService struct {
	pr out.ProductRepository
	l  *zap.Logger
}

// CreateProduct implements usecase.ProductUseCase.
func (p *ProductService) CreateProduct(product domain.Product) error {
	panic("unimplemented")
}

// DeleteProduct implements usecase.ProductUseCase.
func (p *ProductService) DeleteProduct(id string) error {
	panic("unimplemented")
}

// GetProductById implements usecase.ProductUseCase.
func (p *ProductService) GetProductById(id string) (domain.Product, error) {
	panic("unimplemented")
}

// ListProducts implements usecase.ProductUseCase.
func (p *ProductService) ListProducts(pageSize int, page int) ([]domain.Product, error) {
	p.l.Info("fetching products",
		zap.Int("pageSize", pageSize),
		zap.Int("page", page),
	)

	products, err := p.pr.ListProducts(pageSize, page)
	if err != nil {
		p.l.Error("failed to list products",
			zap.Error(err),
			zap.Int("pageSize", pageSize),
			zap.Int("page", page),
		)
		return nil, err
	}

	p.l.Info("products fetched successfully",
		zap.Int("count", len(products)),
		zap.Int("pageSize", pageSize),
		zap.Int("page", page),
	)

	return products, nil
}

// UpdateProduct implements usecase.ProductUseCase.
func (p *ProductService) UpdateProduct(product domain.Product) error {
	panic("unimplemented")
}

func NewProductService(pr out.ProductRepository, logger *zap.Logger) *ProductService {
	return &ProductService{
		pr: pr,
		l:  logger,
	}
}
