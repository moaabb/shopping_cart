package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/moaabb/shopping_cart/application/usecase"
	"go.uber.org/zap"
)

type ProductHandler struct {
	// Add necessary fields like service layer, logger, etc.
	l  *zap.Logger
	pu usecase.ProductUseCase
}

func NewProductHandler(logger *zap.Logger, pu usecase.ProductUseCase) *ProductHandler {
	return &ProductHandler{
		l:  logger,
		pu: pu,
	}
}

func (ph *ProductHandler) ListProducts(c *gin.Context) {
	page := 1
	pageSize := 10

	pageQuery, _ := c.GetQuery("page")
	if value, err := strconv.Atoi(pageQuery); err == nil {
		page = value
	}

	pageSizeQuery, _ := c.GetQuery("page_size")
	if value, err := strconv.Atoi(pageSizeQuery); err == nil {
		pageSize = value
	}

	products, _ := ph.pu.ListProducts(pageSize, page)

	c.JSON(200, products)
}
