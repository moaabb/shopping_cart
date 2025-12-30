package main

import (
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/moaabb/shopping_cart/adapters/out/persistence"
	"github.com/moaabb/shopping_cart/application/service"
	"github.com/moaabb/shopping_cart/handlers"
	"github.com/moaabb/shopping_cart/infra/db"
	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewProduction()

	defer logger.Sync()

	logger.Info("Starting the e-commerce application...")

	err := godotenv.Load()
	if err != nil {
		logger.Fatal("Error loading .env file")
	}

	logger.Info("Connecting to database...")
	dbPool, err := db.ConnectDB()
	if err != nil {
		logger.Fatal("Fatal Error, failed to connect to database", zap.Error(err))
	}

	dbAdapter := persistence.NewPostgresProductOutputAdapter(dbPool)
	svc := service.NewProductService(dbAdapter, logger)
	productHandler := handlers.NewProductHandler(logger, svc)

	httpMux := routes(productHandler)

	httpAddress := os.Getenv("HTTP_PORT")
	if httpAddress == "" {
		httpAddress = ":9999"
	}

	srv := http.Server{
		Addr:    httpAddress,
		Handler: httpMux,
	}

	logger.Sugar().Infof("Server running on %s", srv.Addr)

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatal("Server failed to start", zap.Error(err))
	}
}
