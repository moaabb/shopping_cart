package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/moaabb/shopping_cart/domain"
	"github.com/moaabb/shopping_cart/infra/db"
)

type ProductSample struct {
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Price        float64 `json:"price"`
	CountInStock int     `json:"countInStock"`
	Rating       float64 `json:"rating"`
	NumReviews   int     `json:"numReviews"`
}

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: Could not load .env file: %v", err)
	}

	// Connect to database
	database, err := db.ConnectDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Read products.json
	file, err := os.ReadFile("seeder/products.json")
	if err != nil {
		log.Fatalf("Failed to read products.json: %v", err)
	}

	var samples []ProductSample
	if err := json.Unmarshal(file, &samples); err != nil {
		log.Fatalf("Failed to parse products.json: %v", err)
	}

	// Insert products
	for i, sample := range samples {
		pk, _ := uuid.NewV7()
		product := &domain.Product{
			ID:           pk.String(),
			Name:         sample.Name,
			Description:  sample.Description,
			Price:        sample.Price,
			CountInStock: sample.CountInStock,
			Rating:       sample.Rating,
			NumReviews:   sample.NumReviews,
		}

		// Insert into database
		query := `
			INSERT INTO products (id, name, description, price, count_in_stock, rating, num_reviews, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
		`

		if _, err := database.Exec(context.Background(), query, product.ID, product.Name, product.Description,
			product.Price, product.CountInStock, product.Rating, product.NumReviews); err != nil {
			log.Printf("Failed to insert product %d: %v", i+1, err)
			continue
		}

		fmt.Printf("✓ Inserted: %s\n", product.Name)
	}

	fmt.Println("\n✓ Seeding completed!")
}
