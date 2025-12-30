package main

import (
	"github.com/gin-gonic/gin"
	"github.com/moaabb/shopping_cart/handlers"
)

func routes(productHandler *handlers.ProductHandler) *gin.Engine {
	r := gin.Default()

	productRoutes := r.Group("/v1/products")
	productRoutes.GET("", productHandler.ListProducts)

	return r
}
